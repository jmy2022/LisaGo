package service

import (
	"LisaGo/internal/config"
	"LisaGo/internal/database"
	"LisaGo/internal/models"
	"LisaGo/internal/utils"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// OnDemandScreenshotService 按需截图服务
type OnDemandScreenshotService struct {
	cache map[string]bool // 缓存已生成的截图状态
	mux   sync.RWMutex
}

// NewOnDemandScreenshotService 创建新的按需截图服务
func NewOnDemandScreenshotService() *OnDemandScreenshotService {
	return &OnDemandScreenshotService{
		cache: make(map[string]bool),
	}
}

// GenerateScreenshotForSentence 为指定句子生成截图
func (s *OnDemandScreenshotService) GenerateScreenshotForSentence(videoID, sentenceID string) error {
	// 检查缓存
	s.mux.RLock()
	if s.cache[videoID+"_"+sentenceID] {
		s.mux.RUnlock()
		return nil // 已生成
	}
	s.mux.RUnlock()

	// 获取视频数据
	var video models.Video
	if err := database.DB.Preload("Channels.Sentences").First(&video, "id = ?", videoID).Error; err != nil {
		return fmt.Errorf("获取视频数据失败: %v", err)
	}

	// 检查转录数据是否存在
	if len(video.Channels) == 0 {
		return fmt.Errorf("视频 %s 没有转录数据", videoID)
	}

	// 查找指定句子
	var targetSentence *models.MySentence
	for _, channel := range video.Channels {
		for _, sentence := range channel.Sentences {
			if sentence.ID == sentenceID {
				targetSentence = &sentence
				break
			}
		}
		if targetSentence != nil {
			break
		}
	}

	if targetSentence == nil {
		return fmt.Errorf("未找到句子 %s", sentenceID)
	}

	// 获取视频文件路径
	workPath := config.GetWorkPath()
	// 使用统一的规范路径格式
	videoPath := filepath.Join(workPath, videoID, "raw.mp4")
	if _, err := os.Stat(videoPath); err != nil {
		// 尝试其他可能的视频文件路径（向后兼容）
		videoPath = filepath.Join(workPath, "uploads", videoID+".mp4")
		if _, err := os.Stat(videoPath); err != nil {
			videoPath = filepath.Join(workPath, videoID+".mp4")
			if _, err := os.Stat(videoPath); err != nil {
				return fmt.Errorf("视频文件不存在: %s", videoPath)
			}
		}
	}

	// 创建句子缓存目录
	sentenceCacheDir := filepath.Join(workPath, "sentence_cache", sentenceID)
	if err := os.MkdirAll(sentenceCacheDir, 0755); err != nil {
		return fmt.Errorf("创建句子缓存目录失败: %v", err)
	}

	// 计算截图时间点（句子中间位置）
	sentenceOffsetSeconds := float64(targetSentence.Offset) / 1000.0
	sentenceDurationSeconds := float64(targetSentence.Duration) / 1000.0
	screenshotTime := sentenceOffsetSeconds + (sentenceDurationSeconds / 2)

	// 生成截图文件名和路径
	screenshotFilename := fmt.Sprintf("screenshot_%.3f.jpg", screenshotTime)
	screenshotPath := filepath.Join(sentenceCacheDir, screenshotFilename)

	// 检查截图是否已存在
	if _, err := os.Stat(screenshotPath); err == nil {
		// 截图已存在，更新缓存
		s.mux.Lock()
		s.cache[videoID+"_"+sentenceID] = true
		s.mux.Unlock()
		return nil
	}

	// 使用FFmpeg工具类生成截图
	task := utils.ScreenshotTask{
		VideoPath:      videoPath,
		ScreenshotPath: screenshotPath,
		Time:           screenshotTime,
		SentenceID:     sentenceID,
		SentenceIndex:  0,
		SentenceText:   targetSentence.Display,
	}

	if err := utils.GlobalFFmpegScreenshotTool.GenerateSingleScreenshot(task); err != nil {
		return fmt.Errorf("生成截图失败: %v", err)
	}

	// 更新缓存
	s.mux.Lock()
	s.cache[videoID+"_"+sentenceID] = true
	s.mux.Unlock()

	log.Printf("成功为句子 %s 生成截图: %s", sentenceID, screenshotPath)
	return nil
}

// GenerateScreenshotsForVideo 为视频的所有句子生成截图（按需批量生成）
func (s *OnDemandScreenshotService) GenerateScreenshotsForVideo(videoID string) error {
	// 获取视频数据
	//var video models.Video
	//if err := database.DB.First(&video, "id = ?", videoID).Error; err != nil {
	//	return fmt.Errorf("获取视频数据失败: %v", err)
	//}
	//
	//// 检查转录数据是否存在
	//if video.ChannelTexts == nil || len(video.ChannelTexts) == 0 {
	//	return fmt.Errorf("视频 %s 没有转录数据", videoID)
	//}
	//
	//// 获取视频文件路径
	//workPath := config.GetWorkPath()
	//videoPath := filepath.Join(workPath, "uploads", videoID+".mp4")
	//if _, err := os.Stat(videoPath); err != nil {
	//	// 尝试其他可能的视频文件路径
	//	videoPath = filepath.Join(workPath, videoID+".mp4")
	//	if _, err := os.Stat(videoPath); err != nil {
	//		return fmt.Errorf("视频文件不存在: %s", videoPath)
	//	}
	//}
	//
	//// 收集所有需要生成截图的句子
	//var screenshotTasks []utils.ScreenshotTask
	//for _, channel := range video.ChannelTexts {
	//	if channel.Channel != 0 {
	//		continue // 只处理channel 0
	//	}
	//
	//	for _, sentence := range channel.Sentences {
	//		// 创建句子缓存目录
	//		sentenceCacheDir := filepath.Join(workPath, "sentence_cache", sentence.ID)
	//		if err := os.MkdirAll(sentenceCacheDir, 0755); err != nil {
	//			log.Printf("创建句子缓存目录失败: %v", err)
	//			continue
	//		}
	//
	//		// 计算句子的截图时间点（句子中间位置）
	//		sentenceOffsetSeconds := float64(sentence.Offset) / 1000.0
	//		sentenceDurationSeconds := float64(sentence.Duration) / 1000.0
	//		screenshotTime := sentenceOffsetSeconds + (sentenceDurationSeconds / 2)
	//
	//		// 生成截图文件名和路径
	//		screenshotFilename := fmt.Sprintf("screenshot_%.3f.jpg", screenshotTime)
	//		screenshotPath := filepath.Join(sentenceCacheDir, screenshotFilename)
	//
	//		// 检查截图是否已存在
	//		if _, err := os.Stat(screenshotPath); err == nil {
	//			// 截图已存在，跳过
	//			continue
	//		}
	//
	//		// 添加任务
	//		task := utils.ScreenshotTask{
	//			VideoPath:      videoPath,
	//			ScreenshotPath: screenshotPath,
	//			Time:           screenshotTime,
	//			SentenceID:     sentence.ID,
	//			SentenceIndex:  0,
	//			SentenceText:   sentence.Display,
	//		}
	//		screenshotTasks = append(screenshotTasks, task)
	//	}
	//}
	//
	//if len(screenshotTasks) == 0 {
	//	log.Printf("视频 %s 的所有句子截图都已存在", videoID)
	//	return nil
	//}
	//
	//log.Printf("视频 %s 需要生成 %d 张句子截图", videoID, len(screenshotTasks))
	//
	//// 使用CPU一半数量作为并发数
	//numCPU := runtime.NumCPU()
	//concurrency := numCPU / 2
	//if concurrency < 1 {
	//	concurrency = 1
	//}
	//// 限制最大并发数，避免I/O竞争
	//if concurrency > 4 {
	//	concurrency = 4
	//}
	//if concurrency > len(screenshotTasks) {
	//	concurrency = len(screenshotTasks)
	//}
	//
	//// 创建磁盘I/O监控器
	//diskMonitor := utils.NewDiskIOMonitor()
	//
	//// 根据磁盘I/O状态调整并发数
	//optimalConcurrency := diskMonitor.GetOptimalConcurrency(concurrency)
	//if optimalConcurrency != concurrency {
	//	log.Printf("根据磁盘I/O状态调整并发数: %d -> %d", concurrency, optimalConcurrency)
	//	concurrency = optimalConcurrency
	//}
	//
	//log.Printf("使用 %d 个Goroutine并行生成截图", concurrency)
	//
	//// 创建内存文件系统
	//mfs := utils.NewMemoryFileSystem()
	//
	//// 将任务分批处理
	//batchSize := 10 // 每批处理10个任务
	//batches := s.splitTasksIntoBatches(screenshotTasks, batchSize)
	//
	//log.Printf("将 %d 个任务分成 %d 批处理，每批最多 %d 个任务", len(screenshotTasks), len(batches), batchSize)
	//
	//// 创建批次任务通道
	//taskChan := make(chan []utils.ScreenshotTask, len(batches))
	//resultChan := make(chan utils.ScreenshotResult, len(screenshotTasks))
	//
	//// 启动工作Goroutine进行批量处理
	//var wg sync.WaitGroup
	//for i := 0; i < concurrency; i++ {
	//	wg.Add(1)
	//	go func(workerID int) {
	//		defer wg.Done()
	//		for batch := range taskChan {
	//			// 使用FFmpeg工具类的优化批量处理
	//			if err := utils.GlobalFFmpegScreenshotTool.GenerateOptimizedBatchScreenshots(videoPath, batch, mfs); err != nil {
	//				log.Printf("工作Goroutine %d: 批量处理失败: %v", workerID, err)
	//				// 发送失败结果
	//				for _, task := range batch {
	//					result := utils.ScreenshotResult{
	//						Success:       false,
	//						Error:         err,
	//						WorkerID:      workerID,
	//						SentenceID:    task.SentenceID,
	//						SentenceIndex: task.SentenceIndex,
	//						SentenceText:  task.SentenceText,
	//					}
	//					resultChan <- result
	//				}
	//			} else {
	//				// 发送成功结果
	//				for _, task := range batch {
	//					result := utils.ScreenshotResult{
	//						Success:       true,
	//						Error:         nil,
	//						WorkerID:      workerID,
	//						SentenceID:    task.SentenceID,
	//						SentenceIndex: task.SentenceIndex,
	//						SentenceText:  task.SentenceText,
	//					}
	//					resultChan <- result
	//				}
	//			}
	//		}
	//	}(i)
	//}
	//
	//// 发送任务批次
	//go func() {
	//	defer close(taskChan)
	//	for _, batch := range batches {
	//		taskChan <- batch
	//	}
	//}()
	//
	//// 等待所有工作Goroutine完成
	//go func() {
	//	wg.Wait()
	//	close(resultChan)
	//}()
	//
	//// 收集结果
	//successCount := 0
	//errorCount := 0
	//for result := range resultChan {
	//	if result.Success {
	//		successCount++
	//		// 更新缓存
	//		s.mux.Lock()
	//		s.cache[videoID+"_"+result.SentenceID] = true
	//		s.mux.Unlock()
	//	} else {
	//		errorCount++
	//		log.Printf("生成截图失败 - 句子ID: %s, 错误: %v", result.SentenceID, result.Error)
	//	}
	//}
	//
	//log.Printf("视频 %s 截图生成完成 - 成功: %d, 失败: %d", videoID, successCount, errorCount)
	//
	//if errorCount > 0 {
	//	return fmt.Errorf("部分截图生成失败: %d 个失败", errorCount)
	//}

	return nil
}

// splitTasksIntoBatches 将任务分批
func (s *OnDemandScreenshotService) splitTasksIntoBatches(tasks []utils.ScreenshotTask, batchSize int) [][]utils.ScreenshotTask {
	var batches [][]utils.ScreenshotTask
	for i := 0; i < len(tasks); i += batchSize {
		end := i + batchSize
		if end > len(tasks) {
			end = len(tasks)
		}
		batches = append(batches, tasks[i:end])
	}
	return batches
}

// GetScreenshotPath 获取句子的截图路径
func (s *OnDemandScreenshotService) GetScreenshotPath(sentenceID string, screenshotTime float64) string {
	// 获取WORK_PATH
	workPath := os.Getenv("WORK_PATH")
	if workPath == "" {
		workPath = "./tmp"
	}
	screenshotFilename := fmt.Sprintf("screenshot_%.3f.jpg", screenshotTime)
	return filepath.Join(workPath, "sentence_cache", sentenceID, screenshotFilename)
}

// IsScreenshotExists 检查截图是否存在
func (s *OnDemandScreenshotService) IsScreenshotExists(sentenceID string, screenshotTime float64) bool {
	screenshotPath := s.GetScreenshotPath(sentenceID, screenshotTime)
	_, err := os.Stat(screenshotPath)
	return err == nil
}

// ClearCache 清除缓存
func (s *OnDemandScreenshotService) ClearCache() {
	s.mux.Lock()
	defer s.mux.Unlock()
	s.cache = make(map[string]bool)
}

// GetCacheStats 获取缓存统计信息
func (s *OnDemandScreenshotService) GetCacheStats() map[string]interface{} {
	s.mux.RLock()
	defer s.mux.RUnlock()

	return map[string]interface{}{
		"cache_size": len(s.cache),
		"timestamp":  time.Now().Format(time.RFC3339),
	}
}

// 全局按需截图服务实例
var GlobalOnDemandScreenshotService = NewOnDemandScreenshotService()
