package service

import (
	"LisaGo/internal/azure"
	"LisaGo/internal/database"
	"LisaGo/internal/models"
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"LisaGo/internal/config"

	"gorm.io/gorm"
)

// TaskSet 任务集合，用于去重
var TaskSet = make(map[string]bool)
var TaskQueue = make(chan string, 1000)
var TaskMutex sync.RWMutex

// TaskScheduler 任务调度器
type TaskScheduler struct {
	interval time.Duration
}

// NewTaskScheduler 创建新的任务调度器
func NewTaskScheduler(interval time.Duration) *TaskScheduler {
	return &TaskScheduler{
		interval: interval,
	}
}

// InitTaskScheduler 初始化任务调度器
func InitTaskScheduler() {
	// 创建任务调度器
	scheduler := NewTaskScheduler(10 * time.Second)

	// 检查数据库中未完成的任务
	scheduler.LoadUnfinishedTasks()

	// 启动任务调度器
	go scheduler.Start()
	log.Println("任务调度器已启动")
}

// Heartbeat 心跳检测
func (s *TaskScheduler) Heartbeat(ctx context.Context) {
	ticker := time.NewTicker(s.interval)
	defer ticker.Stop()

	// 创建检查未完成任务的定时器（每5分钟检查一次）
	checkUnfinishedTicker := time.NewTicker(5 * time.Minute)
	defer checkUnfinishedTicker.Stop()

	// 创建打印队列状态的定时器（每30秒打印一次）
	printQueueTicker := time.NewTicker(30 * time.Second)
	defer printQueueTicker.Stop()

	for {
		log.Println("Heartbeat------------")
		select {
		case <-ctx.Done():
			log.Println("任务调度器心跳停止")
			return
		case <-ticker.C:
			// 处理队列中的任务
			select {
			case taskID := <-TaskQueue:
				go s.processTaskByID(taskID)
			default:
				// 队列为空，检查TaskSet中是否有需要处理的任务
				s.processTasksInSet()
			}
		case <-checkUnfinishedTicker.C:
			// 定期检查未完成的任务
			log.Println("定期检查未完成的任务...")
			s.checkAndAddUnfinishedTasks()
		case <-printQueueTicker.C:
			// 定期打印当前任务队列状态
			s.printQueueStatus()
		}
	}
}

func (s *TaskScheduler) processTaskByID(taskID string) {
	var task models.Video
	tx := database.DB.Model(&models.Video{}).First(&task, "id = ?", taskID)
	if errors.Is(tx.Error, gorm.ErrRecordNotFound) {
		log.Printf("Task %s not found in database", taskID)
		// 从任务集合中移除不存在的任务
		TaskMutex.Lock()
		delete(TaskSet, taskID)
		TaskMutex.Unlock()
		return
	}

	// 检查任务状态，如果已经完成或失败，从TaskSet中移除
	if task.Status == models.VideoStatusSucceeded || task.Status == models.VideoStatusFailed || task.Status == models.VideoStatusArchive {
		log.Printf("任务 %s 状态为 %s，从任务集合中移除", taskID, task.Status)
		TaskMutex.Lock()
		delete(TaskSet, taskID)
		TaskMutex.Unlock()
		return
	}

	// 处理Azure转录任务
	if len(task.AzureUrl) > 0 {
		status, rawText := azure.GetAzureSentence(task.AzureUrl, taskID)
		log.Printf("任务 %s Azure状态: %s", taskID, status)

		// 处理不同的状态
		switch status {
		case "Running", "NotStarted":
			log.Printf("Azure任务状态: %s，继续等待...", status)
			// 任务继续在TaskSet中，下次心跳时会继续处理
		case "Succeeded":
			log.Printf("Azure任务完成，开始处理转录数据...")
			// 处理Azure转录数据
			if err := s.processAzureTranscriptionData(taskID, rawText); err != nil {
				log.Printf("处理Azure转录数据失败: %v", err)
				// 更新状态为失败
				failedUpdateData := map[string]interface{}{
					"Status":    models.VideoStatusFailed,
					"UpdatedAt": time.Now(),
				}
				if err := database.DB.Model(&models.Video{}).Where("id = ?", taskID).Updates(failedUpdateData).Error; err != nil {
					log.Printf("Error updating task %s status to Failed: %v", taskID, err)
				}
				// 从任务集合中移除失败的任务
				TaskMutex.Lock()
				delete(TaskSet, taskID)
				TaskMutex.Unlock()
			} else {
				// 更新状态为Succeeded，转录完成
				successData := map[string]interface{}{
					"Status":    models.VideoStatusSucceeded,
					"UpdatedAt": time.Now(),
				}
				if err := database.DB.Model(&models.Video{}).Where("id = ?", taskID).Updates(successData).Error; err != nil {
					log.Printf("Error updating task %s status to Succeeded: %v", taskID, err)
				} else {
					log.Printf("任务 %s Azure转录数据处理完成，已标记为Succeeded状态", taskID)
					// 从任务集合中移除，表示任务完成
					TaskMutex.Lock()
					delete(TaskSet, taskID)
					TaskMutex.Unlock()
				}
			}
		case "Failed":
			log.Printf("Azure任务失败: %s", rawText)
			// 更新状态为失败
			failedUpdateData := map[string]interface{}{
				"Status":    models.VideoStatusFailed,
				"UpdatedAt": time.Now(),
			}
			if err := database.DB.Model(&models.Video{}).Where("id = ?", taskID).Updates(failedUpdateData).Error; err != nil {
				log.Printf("Error updating task %s status to Failed: %v", taskID, err)
			}
			// 从任务集合中移除失败的任务
			TaskMutex.Lock()
			delete(TaskSet, taskID)
			TaskMutex.Unlock()
		default:
			log.Printf("未知的Azure任务状态: %s", status)
		}
	} else {
		// 没有Azure URL的任务，标记为失败并从TaskSet中移除
		log.Printf("任务 %s 没有Azure URL，标记为失败", taskID)
		failedUpdateData := map[string]interface{}{
			"Status":    models.VideoStatusFailed,
			"UpdatedAt": time.Now(),
		}
		if err := database.DB.Model(&models.Video{}).Where("id = ?", taskID).Updates(failedUpdateData).Error; err != nil {
			log.Printf("Error updating task %s status to Failed: %v", taskID, err)
		}
		TaskMutex.Lock()
		delete(TaskSet, taskID)
		TaskMutex.Unlock()
	}
}

// processChannelWordStatistics 处理单个频道的单词统计
func (s *TaskScheduler) processChannelWordStatistics(channelText *models.ChannelText) error {
	log.Printf("处理频道 %d 的单词统计，包含 %d 个句子", channelText.Channel, len(channelText.Sentences))

	// 创建单词计数器映射
	wordCounterMap := make(map[string]int)

	// 第一遍：统计所有单词在当前频道中的出现次数
	for _, sentence := range channelText.Sentences {
		for _, myWord := range sentence.MyWords {
			for _, innerWord := range myWord.InnerWords {
				// 直接使用原始单词进行统计
				if innerWord.Word != "" {
					wordCounterMap[innerWord.Word]++
				}
			}
		}
	}

	// 第二遍：更新InnerWord的Counter并匹配词典
	for i := range channelText.Sentences {
		for j := range channelText.Sentences[i].MyWords {
			for k := range channelText.Sentences[i].MyWords[j].InnerWords {
				innerWord := &channelText.Sentences[i].MyWords[j].InnerWords[k]

				// 更新Counter为在当前频道中的总出现次数
				if count, exists := wordCounterMap[innerWord.Word]; exists {
					innerWord.Counter = count
				}

				// 匹配词典数据
				if err := s.matchDictionaryForWord(innerWord, innerWord.Word); err != nil {
					log.Printf("匹配词典失败，单词: %s, 错误: %v", innerWord.Word, err)
					// 继续处理其他单词，不中断整个流程
				}
			}
		}
	}

	log.Printf("频道 %d 单词统计完成，共统计了 %d 个唯一单词", channelText.Channel, len(wordCounterMap))
	return nil
}

// matchDictionaryForWord 为单词匹配词典数据
func (s *TaskScheduler) matchDictionaryForWord(innerWord *models.InnerWord, cleanWord string) error {
	// 查询数据库中的词典
	var dictionary models.Dictionary
	if err := database.DB.Where("word = ?", cleanWord).First(&dictionary).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			// 词典中找不到该单词，设置为空
			innerWord.DictId = 0
			innerWord.Translation = ""
			return nil
		}
		return fmt.Errorf("查询词典失败: %v", err)
	}

	// 找到词典数据，设置到InnerWord中
	innerWord.DictId = dictionary.ID
	innerWord.Translation = dictionary.Translation
	return nil
}

// AddTaskToQueue 添加任务到队列
func (s *TaskScheduler) AddTaskToQueue(taskID string) {
	TaskMutex.Lock()
	defer TaskMutex.Unlock()

	if !TaskSet[taskID] {
		TaskSet[taskID] = true
		select {
		case TaskQueue <- taskID:
			log.Printf("Added task %s to queue", taskID)
		default:
			log.Printf("Task queue is full, cannot add task %s", taskID)
		}
	}
}

// RemoveTaskFromQueue 从队列中移除任务
func (s *TaskScheduler) RemoveTaskFromQueue(taskID string) {
	TaskMutex.Lock()
	defer TaskMutex.Unlock()

	delete(TaskSet, taskID)
	log.Printf("Removed task %s from queue", taskID)
}

func (s *TaskScheduler) processTask(task models.Video) error {
	return nil
}

// processAzureTranscriptionData 处理Azure转录数据
func (s *TaskScheduler) processAzureTranscriptionData(videoID, rawText string) error {
	log.Printf("开始处理视频 %s 的Azure转录数据", videoID)

	// 检查是否已经存在转录数据，避免重复处理
	var existingChannelCount int64
	if err := database.DB.Model(&models.ChannelText{}).Where("video_id = ?", videoID).Count(&existingChannelCount).Error; err != nil {
		return fmt.Errorf("检查现有Channel数据时出错: %v", err)
	}

	if existingChannelCount > 0 {
		log.Printf("视频 %s 已存在 %d 个Channel，跳过重复处理", videoID, existingChannelCount)
		return nil // 不是错误，只是跳过重复处理
	}

	// 解析Azure转录数据
	channelTexts, err := models.ParseAzureJSON([]byte(rawText))
	if err != nil {
		return fmt.Errorf("解析Azure转录数据失败: %v", err)
	}

	// 对每个channel中的innerWord进行统计和字典查询
	for i := range channelTexts {
		channelText := &channelTexts[i]
		log.Printf("处理频道 %d 的词汇统计和字典查询", channelText.Channel)

		// 统计当前channel中每个word的出现次数
		wordCounter := make(map[string]int)
		for _, sentence := range channelText.Sentences {
			for i, myWord := range sentence.MyWords {
				sentence.MyWords[i].VideoID = videoID
				for _, innerWord := range myWord.InnerWords {
					wordCounter[innerWord.Word]++
				}
			}
		}

		// 更新每个innerWord的Counter和字典信息
		for j := range channelText.Sentences {
			channelText.Sentences[j].VideoID = videoID
			for k := range channelText.Sentences[j].MyWords {
				for l := range channelText.Sentences[j].MyWords[k].InnerWords {
					innerWord := &channelText.Sentences[j].MyWords[k].InnerWords[l]

					// 更新Counter（当前channel中的出现次数）
					innerWord.Counter = wordCounter[innerWord.Word]

					// 查询字典数据
					var dictionary models.Dictionary
					err := database.DB.Where("word = ?", innerWord.Word).First(&dictionary).Error
					if err == nil {
						// 找到匹配的字典数据
						innerWord.DictId = dictionary.ID
						innerWord.Translation = dictionary.Translation
						log.Printf("为单词 '%s' 找到字典匹配: ID=%d, Translation=%s",
							innerWord.Word, dictionary.ID, dictionary.Translation)
					} else if err == gorm.ErrRecordNotFound {
						// 没有找到匹配的字典数据
						innerWord.DictId = 0
						innerWord.Translation = ""
						log.Printf("单词 '%s' 在字典中未找到匹配", innerWord.Word)
					} else {
						// 数据库查询错误
						log.Printf("查询单词 '%s' 的字典数据时出错: %v", innerWord.Word, err)
						innerWord.DictId = 0
						innerWord.Translation = ""
					}
				}
			}
		}
	}

	// 设置VideoID并保存ChannelText（检查重复）
	for i := range channelTexts {
		channelText := &channelTexts[i]
		channelText.VideoID = videoID // 设置VideoID

		// 检查是否已存在相同的ChannelText
		var existingChannel models.ChannelText
		err := database.DB.Where("video_id = ? AND channel = ? AND timestamp = ?",
			videoID, channelText.Channel, channelText.Timestamp).First(&existingChannel).Error

		if err == gorm.ErrRecordNotFound {
			// 不存在，可以创建
			err := database.DB.Create(channelText).Error
			if err != nil {
				return fmt.Errorf("保存ChannelText失败: %v", err)
			}
			log.Printf("成功保存新的ChannelText: VideoID=%s, Channel=%d", videoID, channelText.Channel)
		} else if err == nil {
			// 已存在，跳过并记录日志
			log.Printf("跳过重复的ChannelText: VideoID=%s, Channel=%d, 已存在ID=%s",
				videoID, channelText.Channel, existingChannel.ID)
		} else {
			// 查询出错
			return fmt.Errorf("检查ChannelText是否存在时出错: %v", err)
		}
	}

	//db.Create(&media).Error

	// 将处理后的转录数据保存到Video模型的JSONB字段
	// 使用新的数据结构格式

	/*
		channelTextData := models.ChannelTextData{
			Version:  "raw",
			Channels: channelTexts,
		}
		jsonData, err := json.Marshal(channelTextData)
		if err != nil {
			return fmt.Errorf("序列化转录数据失败: %v", err)
		}

		// 保存JSON原始文件到WORK_PATH目录
		// 获取WORK_PATH环境变量
		workPath := os.Getenv("WORK_PATH")
		if workPath == "" {
			panic("WORK_PATH 没有设置")
		}
		// 构建完整目录路径
		fullPath := fmt.Sprintf("%s/%s", workPath, videoID)
		err = utils.EnsureDirectoryExists(fullPath)
		if err != nil {
			fmt.Printf("错误: %v\n", err)
		}
		// 生成JSON文件路径
		jsonFilePath := filepath.Join(fullPath, "work_raw.json")
		// 写入JSON文件
		if err := os.WriteFile(jsonFilePath, jsonData, 0644); err != nil {
			return fmt.Errorf("写入JSON文件失败: %v", err)
		}

		// 更新数据库中的JSON文件路径列表
		if err := AddJsonFileToVideo(videoID, "work_raw.json"); err != nil {
			log.Printf("警告：更新视频JSON文件路径失败: %v", err)
		}
	*/

	//log.Printf("成功保存处理后的JSON数据到: %s", jsonFilePath)
	log.Printf("成功处理视频 %s: 转录数据已保存到文件，包含词汇统计和字典查询", videoID)
	return nil
}

// Start 启动任务调度器
func (s *TaskScheduler) Start() {
	ctx := context.Background()
	s.Heartbeat(ctx)
}

// LoadUnfinishedTasks 加载数据库中未完成的任务
func (s *TaskScheduler) LoadUnfinishedTasks() {
	log.Println("开始检查数据库中未完成的任务...")

	// 查询所有未完成的任务
	var unfinishedTasks []models.Video
	err := database.DB.Where("status IN ? ",
		[]string{
			models.VideoStatusNotStarted,
			models.VideoStatusRunning,
		}).Find(&unfinishedTasks).Error

	if err != nil {
		log.Printf("查询未完成任务失败: %v", err)
		return
	}

	log.Printf("找到 %d 个未完成的任务", len(unfinishedTasks))

	// 将未完成的任务添加到队列中
	for _, task := range unfinishedTasks {
		log.Printf("添加未完成任务到队列: %s (状态: %s)", task.ID, task.Status)

		// 添加到任务集合中，避免重复
		TaskMutex.Lock()
		if !TaskSet[task.ID] {
			TaskSet[task.ID] = true
			select {
			case TaskQueue <- task.ID:
				log.Printf("成功添加任务到队列: %s", task.ID)
			default:
				log.Printf("任务队列已满，无法添加任务: %s", task.ID)
			}
		}
		TaskMutex.Unlock()
	}

	log.Printf("未完成任务加载完成，共添加 %d 个任务到队列", len(unfinishedTasks))
}

// StartWithContext 使用上下文启动任务调度器
func (s *TaskScheduler) StartWithContext(ctx context.Context) {
	s.Heartbeat(ctx)
}

// ImagePathService 图片路径服务
type ImagePathService struct{}

// NewImagePathService 创建新的图片路径服务
func NewImagePathService() *ImagePathService {
	return &ImagePathService{}
}

// GetThumbnailURL 获取统一的缩略图URL
// 优先检查本地文件，如果存在则返回本地路径，否则返回默认图片
func (s *ImagePathService) GetThumbnailURL(videoID string) string {
	uploadDir := config.GetWorkPath()

	// 检查多种可能的缩略图文件格式
	thumbnailFormats := []string{
		videoID + ".jpg",         // 标准格式
		videoID + "_thumb.jpg",   // 带_thumb后缀
		videoID + "/preview.jpg", // 预览格式
	}

	for _, format := range thumbnailFormats {
		thumbPath := filepath.Join(uploadDir, format)
		if _, err := os.Stat(thumbPath); err == nil {
			// 根据文件路径格式返回对应的URL
			if strings.Contains(format, "/preview.jpg") {
				return "/assets/" + format
			} else {
				return "/static/thumbnails/" + format
			}
		}
	}

	// 返回默认空图片
	return "/static/empty.jpg"
}

// GetVideoThumbnailURL 获取视频缩略图URL（专门用于视频相关页面）
func (s *ImagePathService) GetVideoThumbnailURL(videoID string) string {
	uploadDir := config.GetWorkPath()

	// 优先检查预览图片（视频详情页专用）
	previewPath := filepath.Join(uploadDir, videoID, "preview.jpg")
	if _, err := os.Stat(previewPath); err == nil {
		return "/assets/" + videoID + "/preview.jpg"
	}

	// 检查多种可能的缩略图文件格式
	thumbnailFormats := []string{
		videoID + ".jpg",       // 标准格式
		videoID + "_thumb.jpg", // 带_thumb后缀
	}

	for _, format := range thumbnailFormats {
		thumbPath := filepath.Join(uploadDir, format)
		if _, err := os.Stat(thumbPath); err == nil {
			return "/static/thumbnails/" + format
		}
	}

	// 返回默认空图片
	return "/static/empty.jpg"
}

// GetLineArtThumbnailURL 获取线稿缩略图URL（专门用于线稿相关页面）
func (s *ImagePathService) GetLineArtThumbnailURL(videoID string) string {
	uploadDir := config.GetWorkPath()

	// 检查多种可能的缩略图文件格式
	thumbnailFormats := []string{
		videoID + ".jpg",       // 标准格式
		videoID + "_thumb.jpg", // 带_thumb后缀
	}

	for _, format := range thumbnailFormats {
		thumbPath := filepath.Join(uploadDir, format)
		if _, err := os.Stat(thumbPath); err == nil {
			return "/static/thumbnails/" + format
		}
	}

	// 返回默认空图片
	return "/static/empty.jpg"
}

// checkAndAddUnfinishedTasks 检查并添加未完成的任务到队列
func (s *TaskScheduler) checkAndAddUnfinishedTasks() {
	log.Println("开始检查数据库中未完成的任务...")

	// 首先清理已完成的任务
	s.cleanupCompletedTasks()

	// 查询所有未完成的任务
	var unfinishedTasks []models.Video
	err := database.DB.Where("status IN ? AND azure_url != ''",
		[]string{
			models.VideoStatusNotStarted,
			models.VideoStatusRunning,
		}).Find(&unfinishedTasks).Error

	if err != nil {
		log.Printf("查询未完成任务失败: %v", err)
		return
	}

	log.Printf("找到 %d 个未完成的任务", len(unfinishedTasks))

	// 将未完成的任务添加到队列中
	addedCount := 0
	for _, task := range unfinishedTasks {
		// 添加到任务集合中，避免重复
		TaskMutex.Lock()
		if !TaskSet[task.ID] {
			TaskSet[task.ID] = true
			select {
			case TaskQueue <- task.ID:
				log.Printf("添加未完成任务到队列: %s (状态: %s)", task.ID, task.Status)
				addedCount++
			default:
				log.Printf("任务队列已满，无法添加任务: %s", task.ID)
			}
		} else {
			log.Printf("任务 %s 已在队列中，跳过", task.ID)
		}
		TaskMutex.Unlock()
	}

	log.Printf("检查完成，新增 %d 个任务到队列", addedCount)
}

// cleanupCompletedTasks 清理已完成的任务
func (s *TaskScheduler) cleanupCompletedTasks() {
	TaskMutex.Lock()
	defer TaskMutex.Unlock()

	// 获取当前TaskSet中的所有任务ID
	taskIDs := make([]string, 0, len(TaskSet))
	for taskID := range TaskSet {
		taskIDs = append(taskIDs, taskID)
	}

	// 检查每个任务的状态
	for _, taskID := range taskIDs {
		var task models.Video
		if err := database.DB.Model(&models.Video{}).First(&task, "id = ?", taskID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				// 任务不存在，从TaskSet中移除
				delete(TaskSet, taskID)
				log.Printf("任务 %s 不存在，已从TaskSet中移除", taskID)
			}
			continue
		}

		// 如果任务已完成或失败，从TaskSet中移除
		if task.Status == models.VideoStatusSucceeded || task.Status == models.VideoStatusFailed || task.Status == models.VideoStatusArchive {
			delete(TaskSet, taskID)
			log.Printf("任务 %s 状态为 %s，已从TaskSet中移除", taskID, task.Status)
		}
	}
}

// processTasksInSet 处理TaskSet中的任务
func (s *TaskScheduler) processTasksInSet() {
	TaskMutex.RLock()
	taskIDs := make([]string, 0, len(TaskSet))
	for taskID := range TaskSet {
		taskIDs = append(taskIDs, taskID)
	}
	TaskMutex.RUnlock()

	// 处理TaskSet中的任务
	for _, taskID := range taskIDs {
		// 检查任务是否仍在TaskSet中（避免重复处理）
		TaskMutex.RLock()
		if !TaskSet[taskID] {
			TaskMutex.RUnlock()
			continue
		}
		TaskMutex.RUnlock()

		// 异步处理任务
		go s.processTaskByID(taskID)
	}
}

// printQueueStatus 打印当前任务队列状态
func (s *TaskScheduler) printQueueStatus() {
	TaskMutex.RLock()
	defer TaskMutex.RUnlock()

	// 获取队列长度
	queueLength := len(TaskQueue)

	// 获取任务集合中的任务数量
	taskSetCount := len(TaskSet)

	// 获取任务集合中的所有任务ID
	taskIDs := make([]string, 0, taskSetCount)
	for taskID := range TaskSet {
		taskIDs = append(taskIDs, taskID)
	}

	log.Printf("=== 任务队列状态 ===")
	log.Printf("等待处理的任务数量: %d", queueLength)
	log.Printf("总任务数量（包括处理中）: %d", taskSetCount)

	if taskSetCount > queueLength {
		log.Printf("正在处理的任务数量: %d", taskSetCount-queueLength)
	}

	if len(taskIDs) > 0 {
		log.Printf("所有任务ID: %v", taskIDs)
	} else {
		log.Printf("当前没有任务")
	}
	log.Printf("==================")
}
