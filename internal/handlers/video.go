package handlers

import (
	"LisaGo/internal/database"
	"LisaGo/internal/models"
	"LisaGo/internal/service"
	"errors"
	"fmt"
	"log"
	"strconv"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/session"
	"gorm.io/gorm"
)

// MoveFirstWordToPreviousSentence 将指定句子的第一个词移到上一句末尾
func MoveFirstWordToPreviousSentence(sentenceID string) error {

	// 使用事务确保数据一致性
	return database.DB.Transaction(func(tx *gorm.DB) error {
		// 1. 获取当前句子及关联的单词
		var currentSentence models.MySentence
		if err := tx.Preload("MyWords", func(db *gorm.DB) *gorm.DB {
			return db.Order("offset_ms ASC")
		}).First(&currentSentence, "id = ?", sentenceID).Error; err != nil {
			return err
		}

		// 检查当前句子是否有单词
		if len(currentSentence.MyWords) == 0 {
			return errors.New("当前句子没有单词可移动")
		}

		// 2. 获取上一句
		var prevSentence models.MySentence
		if err := tx.
			Where("channel_id = ? AND offset_ms < ?", currentSentence.ChannelID, currentSentence.Offset).
			Order("offset_ms DESC").
			First(&prevSentence).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return errors.New("没有上一个句子")
			}
			return err
		}

		// 3. 获取要移动的单词（第一个词）
		firstWord := currentSentence.MyWords[0]

		// 4. 调整单词所属句子
		firstWord.SentenceID = prevSentence.ID
		if err := tx.Save(&firstWord).Error; err != nil {
			return err
		}

		// 5. 更新当前句子的单词列表（移除第一个词）
		currentSentence.MyWords = currentSentence.MyWords[1:]

		// 6. 调整句子时间（假设第一个词的持续时间是总时长的一部分）
		// 实际应用中需要根据单词的时间戳精确计算
		timeAdjustment := uint(100) // 示例调整值，实际应基于单词时间计算
		currentSentence.Offset += timeAdjustment
		currentSentence.Duration -= timeAdjustment
		prevSentence.Duration += timeAdjustment

		// 7. 更新句子内容显示
		currentSentence.Display = rebuildSentenceDisplay(currentSentence.MyWords)
		if err := tx.Save(&currentSentence).Error; err != nil {
			return err
		}

		// 8. 加载上一句的单词并更新显示
		if err := tx.Preload("MyWords", func(db *gorm.DB) *gorm.DB {
			return db.Order("offset_ms ASC")
		}).First(&prevSentence, "id = ?", prevSentence.ID).Error; err != nil {
			return err
		}
		prevSentence.Display = rebuildSentenceDisplay(prevSentence.MyWords)
		if err := tx.Save(&prevSentence).Error; err != nil {
			return err
		}

		return nil
	})
}

// MoveLastWordToNextSentence 将指定句子的最后一个词移到下一句开头
func MoveLastWordToNextSentence(sentenceID string) error {
	// 使用事务确保数据一致性
	return database.DB.Transaction(func(tx *gorm.DB) error {
		// 1. 获取当前句子及关联的单词
		var currentSentence models.MySentence
		if err := tx.Preload("MyWords", func(db *gorm.DB) *gorm.DB {
			return db.Order("offset_ms ASC")
		}).First(&currentSentence, "id = ?", sentenceID).Error; err != nil {
			return err
		}

		// 检查当前句子是否有单词
		if len(currentSentence.MyWords) == 0 {
			return errors.New("当前句子没有单词可移动")
		}

		// 2. 获取下一句
		var nextSentence models.MySentence
		if err := tx.
			Where("channel_id = ? AND offset_ms > ?", currentSentence.ChannelID, currentSentence.Offset).
			Order("offset_ms ASC").
			First(&nextSentence).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return errors.New("没有下一个句子")
			}
			return err
		}

		// 3. 获取要移动的单词（最后一个词）
		lastWordIndex := len(currentSentence.MyWords) - 1
		lastWord := currentSentence.MyWords[lastWordIndex]

		// 4. 调整单词所属句子
		lastWord.SentenceID = nextSentence.ID
		if err := tx.Save(&lastWord).Error; err != nil {
			return err
		}

		// 5. 更新当前句子的单词列表（移除最后一个词）
		currentSentence.MyWords = currentSentence.MyWords[:lastWordIndex]

		// 6. 调整句子时间
		// 实际应用中需要根据单词的时间戳精确计算
		timeAdjustment := uint(100) // 示例调整值，实际应基于单词时间计算
		currentSentence.Duration -= timeAdjustment
		nextSentence.Offset -= timeAdjustment
		nextSentence.Duration += timeAdjustment

		// 7. 更新句子内容显示
		currentSentence.Display = rebuildSentenceDisplay(currentSentence.MyWords)
		if err := tx.Save(&currentSentence).Error; err != nil {
			return err
		}

		// 8. 加载下一句的单词并更新显示
		if err := tx.Preload("MyWords", func(db *gorm.DB) *gorm.DB {
			return db.Order("offset_ms ASC")
		}).First(&nextSentence, "id = ?", nextSentence.ID).Error; err != nil {
			return err
		}
		nextSentence.Display = rebuildSentenceDisplay(nextSentence.MyWords)
		if err := tx.Save(&nextSentence).Error; err != nil {
			return err
		}
		return nil
	})
}

// 辅助函数：根据单词重建句子显示内容
func rebuildSentenceDisplay(words []models.MyWord) string {
	display := ""
	for i, word := range words {
		if i > 0 {
			display += " "
		}
		// 假设MyWord有Text字段存储单词内容
		display += word.DisplayText // 需要根据实际MyWord结构调整
	}
	return display
}

// 获取指定video_id下的所有ChannelText，并加载每个频道的关联数据
func getAllChannelsWithRelations(videoId string) ([]models.ChannelText, error) {
	var channels []models.ChannelText

	// 1. 筛选条件：属于目标video_id的所有频道
	// 2. 预加载关联数据：每个频道的Sentences -> MyWords -> InnerWords
	result := database.DB.
		Where("video_id = ?", videoId). // 仅按video_id筛选，获取所有频道
		Preload("Sentences", func(db *gorm.DB) *gorm.DB {
			return db.Order("offset_ms ASC")
		}).Preload("Sentences.MyWords", func(db *gorm.DB) *gorm.DB {
		return db.Order("offset_ms ASC")
	}).Preload("Sentences.MyWords.InnerWords"). // 嵌套预加载关联数据
							Find(&channels) // 查询多条记录，返回数组

	if result.Error != nil {
		return nil, fmt.Errorf("查询失败: %w", result.Error)
	}

	// 可选：如果需要按channel编号排序（如0,1,2...）
	// database.DB.Order("channel ASC").Find(&channels)

	return channels, nil
}

// SentenceWithNeighbors 包含当前句子及其上下句
type SentenceWithNeighbors struct {
	sentencesCount int
	currentIndex   int
	Current        *models.MySentence `json:"current"` // 当前句子
	Prev           *models.MySentence `json:"prev"`    // 上一句（可能为nil）
	Next           *models.MySentence `json:"next"`    // 下一句（可能为nil）
}

// GetSentenceWithNeighbors 根据句子ID查询句子及其上下句
func GetSentenceWithNeighbors(sentenceID string) (*SentenceWithNeighbors, error) {
	// 1. 查询当前句子信息（含PrevID和NextID）
	var currentSentence models.MySentence
	if err := database.DB.Preload("MyWords", func(db *gorm.DB) *gorm.DB {
		return db.Order("offset_ms ASC")
	}).Preload("MyWords.InnerWords").First(&currentSentence, "id = ?", sentenceID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("句子不存在")
		}
		return nil, err
	}

	// 2. 初始化结果
	result := &SentenceWithNeighbors{
		Current: &currentSentence,
	}

	// 3. 如果有上一句ID，查询上一句
	if currentSentence.PrevID != nil {
		var prevSentence models.MySentence
		if err := database.DB.Preload("MyWords", func(db *gorm.DB) *gorm.DB {
			return db.Order("offset_ms ASC")
		}).Preload("MyWords.InnerWords").First(&prevSentence, "id = ?", *currentSentence.PrevID).Error; err == nil {
			result.Prev = &prevSentence
		}
	}

	// 4. 如果有下一句ID，查询下一句
	if currentSentence.NextID != nil {
		var nextSentence models.MySentence
		if err := database.DB.Preload("MyWords", func(db *gorm.DB) *gorm.DB {
			return db.Order("offset_ms ASC")
		}).Preload("MyWords.InnerWords").First(&nextSentence, "id = ?", *currentSentence.NextID).Error; err == nil {
			result.Next = &nextSentence
		}
	}

	// 5. 为了保持向后兼容，仍然计算总数和索引（可选）
	// 如果需要这些信息，可以查询整个频道
	var allSentences []models.MySentence
	if err := database.DB.
		Where("channel_id = ?", currentSentence.ChannelID).
		Order("offset_ms ASC").
		Find(&allSentences).Error; err == nil {
		result.sentencesCount = len(allSentences)
		// 找到当前句子的索引
		for i, s := range allSentences {
			if s.ID == sentenceID {
				result.currentIndex = i
				break
			}
		}
	}

	return result, nil
}

// VideoDetailPageHandler 视频详情页处理器
func VideoDetailPageHandler(c *fiber.Ctx) error {
	id := c.Params("id")
	var video models.Video

	err := database.DB.Preload("Category").Preload("User").Preload("Channels", "channel = ?", 0).First(&video, "id = ?", id).Error
	if err != nil {
		return c.Status(fiber.StatusNotFound).SendString("未找到该视频")
	}

	store := c.Locals("session").(*session.Store)
	sess, err := store.Get(c)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).SendString("会话错误")
	}
	userName := sess.Get("user_name").(string)

	// 检查本地缩略图文件是否存在（使用统一的图片路径服务）
	imageService := service.NewImagePathService()
	video.ThumbUrl = imageService.GetVideoThumbnailURL(video.ID)

	// 使用视频路径服务设置视频和音频URL
	videoPathService := service.NewVideoPathService()
	video.VideoUrl = videoPathService.GetVideoURL(video.ID, video.OriginalKey)
	video.Mp3Url = videoPathService.GetMP3URL(video.ID)

	channelTexts, err := getAllChannelsWithRelations(video.ID)
	if err != nil {
		return err
	}

	//val2, err := rdb.Get(ctx, "key2").Result()
	//if err == redis.Nil {
	//	fmt.Println("key2 does not exist")
	//} else if err != nil {
	//	panic(err)
	//} else {
	//	fmt.Println("key2", val2)
	//}

	//switch {
	//case err == redis.Nil:
	//	fmt.Println("key不存在")
	//case err != nil:
	//	fmt.Println("错误", err)
	//case val == "":
	//	fmt.Println("值是空字符串")
	//}

	//if err != nil {
	//	return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
	//		"error": "检查键失败: " + err.Error(),
	//	})
	//}

	// 获取URL参数来控制toggleFullText和toggleHeader状态
	// 默认为true（开启），只有当明确设置为false时才关闭
	toggleFullText := c.Query("toggleFullText", "true")
	isToggleFullText := toggleFullText != "false"

	toggleHeader := c.Query("toggleHeader", "true")
	isToggleHeader := toggleHeader != "false"

	toggleSentence := c.Query("toggleSentence", "true")
	isToggleSentence := toggleSentence != "false"

	toggleVocabulary := c.Query("toggleVocabulary", "true")
	isToggleVocabulary := toggleVocabulary != "false"

	// 获取显示模式参数，默认为simplicity
	displayMode := c.Query("displayMode", "simplicity")

	// 获取当前选中的频道
	currentChannel := c.Query("currentChannel", "")

	// 如果没有指定currentChannel且有频道数据，默认选择第一个频道
	if currentChannel == "" && len(channelTexts) > 0 {
		// 获取第一个频道的Channel值
		firstChannel := channelTexts[0].Channel
		currentChannel = fmt.Sprintf("%d", firstChannel)
	}

	// 获取URL参数
	//channel := c.Query("channel", "0") // 默认为视频的第一个channel

	//// 根据currentChannel筛选出对应的Sentences数据
	//var currentChannelSentences []models.MySentence
	//if currentChannel != "" && len(channelTexts) > 0 {
	//	// 将currentChannel转换为uint8进行比较
	//	currentChannelInt, err := strconv.ParseUint(currentChannel, 10, 8)
	//	if err == nil {
	//		// 安全检查：确保索引在有效范围内
	//		if int(currentChannelInt) < len(channelTexts) {
	//			// 直接使用数组索引访问
	//			currentChannelSentences = channelTexts[int(currentChannelInt)].Sentences
	//		} else {
	//			// 如果索引超出范围，使用第一个频道作为默认值
	//			log.Printf("警告：currentChannel %d 超出范围，使用默认频道 0", currentChannelInt)
	//			if len(channelTexts) > 0 {
	//				currentChannelSentences = channelTexts[0].Sentences
	//				// 更新currentChannel为第一个频道的值
	//				currentChannel = fmt.Sprintf("%d", channelTexts[0].Channel)
	//			}
	//		}
	//	} else {
	//		// 如果解析失败，使用第一个频道作为默认值
	//		log.Printf("警告：无法解析currentChannel %s，使用默认频道", currentChannel)
	//		if len(channelTexts) > 0 {
	//			currentChannelSentences = channelTexts[0].Sentences
	//			currentChannel = fmt.Sprintf("%d", channelTexts[0].Channel)
	//		}
	//	}
	//}

	// 单词统计和词典匹配现在在processTaskByID中处理
	// 这里只需要从已处理的数据中提取词汇信息用于显示
	var allVocabulary []models.InnerWord
	var vocabularyGroups [][]models.InnerWord

	// 从已处理的数据中提取当前频道的词汇
	if len(channelTexts) > 0 && currentChannel != "" {
		currentChannelInt, err := strconv.ParseUint(currentChannel, 10, 8)
		if err == nil {
			for _, channelText := range channelTexts {
				// 只处理当前选中的频道
				if channelText.Channel == uint8(currentChannelInt) {
					wordMap := make(map[string]models.InnerWord)

					for _, sentence := range channelText.Sentences {
						for _, myWord := range sentence.MyWords {
							for _, innerWord := range myWord.InnerWords {
								// 使用Word作为key进行去重，Counter已经在processTaskByID中计算过
								if existing, exists := wordMap[innerWord.Word]; !exists {
									wordMap[innerWord.Word] = innerWord
								} else {
									// 如果已存在，使用Counter较大的那个（通常Counter已经是最新的）
									if innerWord.Counter > existing.Counter {
										wordMap[innerWord.Word] = innerWord
									}
								}
							}
						}
					}

					// 将map转换为slice
					for _, word := range wordMap {
						allVocabulary = append(allVocabulary, word)
					}
					break // 找到目标频道后退出循环
				}
			}
		}

		// 将词汇按10个一组进行分组
		const groupSize = 10
		for i := 0; i < len(allVocabulary); i += groupSize {
			end := i + groupSize
			if end > len(allVocabulary) {
				end = len(allVocabulary)
			}
			vocabularyGroups = append(vocabularyGroups, allVocabulary[i:end])
		}
	}

	return c.Render("video_detail", fiber.Map{
		"title":        video.Title + " - 视频详情",
		"userName":     userName,
		"page":         "categories",
		"video":        video,
		"channelTexts": channelTexts,
		//"currentChannelSentences": currentChannelSentences,
		//"allVocabulary":           allVocabulary,
		//"vocabularyGroups":        vocabularyGroups,
		"toggleVocabulary": isToggleVocabulary,
		"toggleFullText":   isToggleFullText,
		"toggleHeader":     isToggleHeader,
		"toggleSentence":   isToggleSentence,
		"displayMode":      displayMode,
		"currentChannel":   currentChannel,
	})
}

// Video1PageHandler 视频1页面处理器
func Video1PageHandler(c *fiber.Ctx) error {
	videoID := c.Params("id")
	var video models.Video

	// 获取视频信息
	err := database.DB.Preload("Category").Preload("User").First(&video, "id = ?", videoID).Error
	if err != nil {
		return c.Status(fiber.StatusNotFound).SendString("未找到该视频")
	}

	store := c.Locals("session").(*session.Store)
	sess, err := store.Get(c)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).SendString("会话错误")
	}
	userName := sess.Get("user_name").(string)

	// 检查本地缩略图文件是否存在
	imageService := service.NewImagePathService()
	video.ThumbUrl = imageService.GetVideoThumbnailURL(video.ID)

	// 使用视频路径服务设置视频URL
	videoPathService := service.NewVideoPathService()
	video.VideoUrl = videoPathService.GetVideoURL(video.ID, video.OriginalKey)

	// 从video表获取音频声道数量
	channelCount := video.AudioChannels
	if channelCount <= 0 {
		channelCount = 1 // 默认至少有一个频道
	}
	log.Printf("视频 %s 共有 %d 个音频声道", video.ID, channelCount)

	// 生成声道索引数组用于模板循环
	var channelIndices []int
	for i := 0; i < channelCount; i++ {
		channelIndices = append(channelIndices, i)
	}

	// 获取频道文本数据（用于字幕显示）
	var channelTexts []models.ChannelText
	var channelText models.ChannelText
	channelParam := c.Query("channel", "0")
	channelParamInt := 0
	if channelParam != "" {
		if parsed, err := strconv.Atoi(channelParam); err == nil {
			channelParamInt = parsed
		}
	}
	log.Printf("正在获取视频 %s 的频道 %s 数据，转换后的整数: %d", video.ID, channelParam, channelParamInt)
	err = database.DB.Where("video_id = ? AND channel = ?", video.ID, channelParam).Preload("Sentences").First(&channelText).Error
	if err != nil {
		log.Printf("获取指定频道文本数据失败: %v", err)
		channelTexts = []models.ChannelText{}
	} else {
		log.Printf("成功获取频道数据，句子数量: %d", len(channelText.Sentences))
		channelTexts = []models.ChannelText{channelText}
	}

	return c.Render("video1", fiber.Map{
		"title":          video.Title + " - 视频1",
		"userName":       userName,
		"page":           "video1",
		"video":          video,
		"channelTexts":   channelTexts,
		"channelCount":   channelCount,
		"channelIndices": channelIndices,
		"channelParam":   channelParamInt,
	})
}
