package handlers

import (
	"LisaGo/internal/database"
	"LisaGo/internal/models"
	"LisaGo/internal/service"
	"LisaGo/internal/utils"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/session"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// SentenceDetailPageHandler 句子详情页处理器
func SentenceDetailPageHandler(c *fiber.Ctx) error {
	store := c.Locals("session").(*session.Store)
	sess, err := store.Get(c)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"message": "会话错误",
		})
	}
	userName := sess.Get("user_name").(string)

	// 获取URL参数
	sentenceID := c.Params("id")
	activeTab := c.Query("tab", "audio") // 获取当前激活的tab

	// 验证必要参数
	if sentenceID == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"message": "缺少句子ID参数",
		})
	}
	result, err := GetSentenceWithNeighbors(sentenceID)
	if err != nil {
		// 处理错误，返回适当的HTTP响应而不是panic
		if err.Error() == "句子不存在" {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
				"success": false,
				"message": "句子不存在",
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"message": "获取句子信息失败: " + err.Error(),
		})
	}

	var video models.Video

	err = database.DB.First(&video, "id = ?", result.Current.VideoID).Error
	if err != nil {
		return c.Status(fiber.StatusNotFound).SendString("未找到该视频")
	}

	// 获取频道信息
	var channelText models.ChannelText
	err = database.DB.First(&channelText, "id = ?", result.Current.ChannelID).Error
	if err != nil {
		log.Printf("获取频道信息失败: %v", err)
		// 如果获取频道信息失败，使用默认值
		channelText.Channel = 0
	}

	// 直接从数据库获取句子及其关联数据
	//sentence, channelText, video, err := getSingleSentenceWithRelations(sentenceID)
	//if err != nil {
	//	return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
	//		"success": false,
	//		"message": err.Error(),
	//	})
	//}
	// 获取当前频道中的所有句子，用于导航
	//var currentChannelSentences []models.MySentence
	//result := database.DB.
	//	Where("channel_id = ?", channelText.ID).
	//	Order("offset_ms ASC").
	//	Find(&currentChannelSentences)
	//
	//if result.Error != nil {
	//	return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
	//		"success": false,
	//		"message": "获取频道句子失败",
	//	})
	//}
	//
	//// 找到当前句子在频道中的索引
	//var sentenceIndex = -1
	//for i, s := range currentChannelSentences {
	//	if s.ID == sentence.ID {
	//		sentenceIndex = i
	//		break
	//	}
	//}
	//
	//// 获取相邻句子（用于导航）
	//var prevSentence, nextSentence *models.MySentence
	//if sentenceIndex > 0 {
	//	prevSentence = &currentChannelSentences[sentenceIndex-1]
	//}
	//if sentenceIndex < len(currentChannelSentences)-1 {
	//	nextSentence = &currentChannelSentences[sentenceIndex+1]
	//}

	// 使用视频路径服务设置视频和音频URL
	videoPathService := service.NewVideoPathService()
	video.VideoUrl = videoPathService.GetVideoURL(video.ID, video.OriginalKey)
	video.Mp3Url = videoPathService.GetMP3URL(video.ID)

	// 计算句子的时间信息
	startTime := float64(result.Current.Offset) / 1000.0
	endTime := float64(result.Current.Offset+result.Current.Duration) / 1000.0

	// 检查句子的截图
	screenshotPath := checkExistingScreenshots(result.Current.ID, *result.Current)

	// 查询所有单词的详情信息（用于单词详情显示和vocabulary tab）
	var wordDetails []fiber.Map
	if result.Current.MyWords != nil {
		startTime := time.Now()

		// 收集所有需要查询的DictId
		var dictIds []uint
		var innerWords []models.InnerWord

		for _, myWord := range result.Current.MyWords {
			for _, innerWord := range myWord.InnerWords {
				if innerWord.DictId > 0 {
					dictIds = append(dictIds, innerWord.DictId)
				}
				innerWords = append(innerWords, innerWord)
			}
		}

		// 去重DictId，避免重复查询
		dictIdSet := make(map[uint]bool)
		var uniqueDictIds []uint
		for _, id := range dictIds {
			if !dictIdSet[id] {
				dictIdSet[id] = true
				uniqueDictIds = append(uniqueDictIds, id)
			}
		}

		// 批量查询词典信息
		var dictionaries []models.Dictionary
		if len(uniqueDictIds) > 0 {
			if err := database.DB.Where("id IN ?", uniqueDictIds).Find(&dictionaries).Error; err != nil {
				log.Printf("批量查询词典信息失败: %v", err)
			} else {
				log.Printf("批量查询词典信息成功，查询了 %d 个词典条目，耗时: %v", len(dictionaries), time.Since(startTime))
			}
		}

		// 创建词典映射，便于快速查找
		dictMap := make(map[uint]models.Dictionary)
		for _, dict := range dictionaries {
			dictMap[dict.ID] = dict
		}

		// 构建单词详情信息
		for _, myWord := range result.Current.MyWords {
			for _, innerWord := range myWord.InnerWords {
				wordDetail := fiber.Map{
					"word":        innerWord.Word,
					"wordId":      myWord.ID,      // 添加wordId字段，用于音频播放
					"keyword":     myWord.Keyword, // 添加关键词字段
					"dict_id":     innerWord.DictId,
					"confidence":  innerWord.Confidence,
					"counter":     innerWord.Counter,
					"translation": innerWord.Translation,
					"offset":      myWord.Offset,
					"duration":    myWord.Duration,
					"details":     nil,
				}

				// 从映射中查找词典详情
				if innerWord.DictId > 0 {
					if dict, exists := dictMap[innerWord.DictId]; exists {
						wordDetail["details"] = fiber.Map{
							"id":          dict.ID,
							"word":        dict.Word,
							"phonetic":    dict.Phonetic,
							"definition":  dict.Definition,
							"translation": dict.Translation,
							"pos":         dict.Pos,
							"collins":     dict.Collins,
							"oxford":      dict.Oxford,
							"tag":         dict.Tag,
							"bnc":         dict.Bnc,
							"frq":         dict.Frq,
							"exchange":    dict.Exchange,
							"detail":      dict.Detail,
							"audio":       dict.Audio,
						}
					}
				}

				wordDetails = append(wordDetails, wordDetail)
			}
		}

		log.Printf("词汇详情查询完成，处理了 %d 个单词，总耗时: %v", len(wordDetails), time.Since(startTime))
	}

	return c.Render("sentence_detail", fiber.Map{
		"title":          "句子详情 - AndyColoring",
		"userName":       userName,
		"page":           "categories",
		"video":          video,
		"sentence":       result.Current,
		"sentenceIndex":  result.currentIndex,
		"channel":        channelText.Channel,
		"startTime":      startTime,
		"endTime":        endTime,
		"prevSentence":   result.Prev,
		"nextSentence":   result.Next,
		"totalSentences": result.sentencesCount,
		"activeTab":      activeTab,
		"screenshotPath": screenshotPath,
		"wordDetails":    wordDetails,
	})
}

// checkExistingScreenshots 检查已存在的截图，如果不存在则创建，返回截图路径
func checkExistingScreenshots(sentenceID string, sentence models.MySentence) string {
	// 句子缓存目录 - 截图存储在WORK_PATH下的 sentence_cache 目录
	workPath := os.Getenv("WORK_PATH")
	if workPath == "" {
		workPath = "./tmp"
	}
	sentenceCacheDir := filepath.Join(workPath, "sentence_cache", sentenceID)

	// 为句子检查截图
	// 计算句子的截图时间点（句子中间位置）
	sentenceOffsetSeconds := float64(sentence.Offset) / 1000.0
	sentenceDurationSeconds := float64(sentence.Duration) / 1000.0
	screenshotTime := sentenceOffsetSeconds + (sentenceDurationSeconds / 2)

	// 生成截图文件名和路径
	screenshotFilename := fmt.Sprintf("screenshot_%.3f.jpg", screenshotTime)
	screenshotPath := filepath.Join(sentenceCacheDir, screenshotFilename)

	// 检查截图是否存在
	if _, err := os.Stat(screenshotPath); err == nil {
		// 截图存在，返回路径
		return "/screenshots/" + sentenceID + "/" + screenshotFilename
	}

	// 截图不存在，尝试创建截图
	// 首先创建缓存目录
	if err := os.MkdirAll(sentenceCacheDir, 0755); err != nil {
		log.Printf("创建句子缓存目录失败: %v", err)
		return ""
	}

	// 获取视频信息
	var video models.Video
	if err := database.DB.First(&video, "id = ?", sentence.VideoID).Error; err != nil {
		log.Printf("获取视频信息失败: %v", err)
		return ""
	}

	// 获取视频文件路径
	videoPath := filepath.Join(workPath, video.ID, "raw.mp4")
	if _, err := os.Stat(videoPath); err != nil {
		log.Printf("视频文件不存在: %s", videoPath)
		return ""
	}

	// 使用FFmpeg工具生成截图
	if err := utils.GlobalFFmpegScreenshotTool.GenerateScreenshot(videoPath, screenshotPath, screenshotTime); err != nil {
		log.Printf("生成截图失败: %v", err)
		return ""
	}

	log.Printf("成功为句子 %s 生成截图: %s", sentenceID, screenshotPath)
	return "/screenshots/" + sentenceID + "/" + screenshotFilename
}

// SentenceAdaptivePageHandler 句子调整页面处理器
func SentenceAdaptivePageHandler(c *fiber.Ctx) error {
	store := c.Locals("session").(*session.Store)
	sess, err := store.Get(c)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"message": "会话错误",
		})
	}
	userName := sess.Get("user_name").(string)

	// 获取URL参数
	sentenceID := c.Params("id")

	// 验证必要参数
	if sentenceID == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"message": "缺少句子ID参数",
		})
	}

	// 获取句子及其相邻句子信息
	result, err := GetSentenceWithNeighbors(sentenceID)
	if err != nil {
		if err.Error() == "句子不存在" {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
				"success": false,
				"message": "句子不存在",
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"message": "获取句子信息失败: " + err.Error(),
		})
	}

	// 获取视频信息
	var video models.Video
	err = database.DB.First(&video, "id = ?", result.Current.VideoID).Error
	if err != nil {
		return c.Status(fiber.StatusNotFound).SendString("未找到该视频")
	}

	// 设置音频URL
	videoPathService := service.NewVideoPathService()
	video.Mp3Url = videoPathService.GetMP3URL(video.ID)

	// 获取频道信息
	var channelText models.ChannelText
	err = database.DB.First(&channelText, "id = ?", result.Current.ChannelID).Error
	if err != nil {
		log.Printf("获取频道信息失败: %v", err)
		channelText.Channel = 0
	}

	// 计算时间信息
	startTime := float64(result.Current.Offset) / 1000.0
	endTime := startTime + float64(result.Current.Duration)/1000.0

	return c.Render("sentence_adaptive", fiber.Map{
		"title":          "句子调整 - AndyColoring",
		"userName":       userName,
		"page":           "categories",
		"video":          video,
		"sentence":       result.Current,
		"sentenceIndex":  result.currentIndex,
		"channel":        channelText.Channel,
		"startTime":      startTime,
		"endTime":        endTime,
		"prevSentence":   result.Prev,
		"nextSentence":   result.Next,
		"totalSentences": result.sentencesCount,
	})
}

// SplitSentenceHandler 在指定单词位置断句
func SplitSentenceHandler(c *fiber.Ctx) error {
	var req struct {
		WordID     string `json:"word_id"`
		SentenceID string `json:"sentence_id"`
		WordIndex  int    `json:"word_index"`
	}

	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"message": "请求参数解析失败",
		})
	}

	fmt.Printf("[DEBUG] SplitSentenceHandler 开始执行\n")
	fmt.Printf("[DEBUG] 请求参数: WordID=%s, SentenceID=%s, WordIndex=%d\n",
		req.WordID, req.SentenceID, req.WordIndex)

	// 使用事务确保数据一致性
	tx := database.DB.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// 1. 获取原句子及其单词
	var originalSentence models.MySentence
	if err := tx.Preload("MyWords", func(db *gorm.DB) *gorm.DB {
		return db.Order("offset_ms ASC")
	}).First(&originalSentence, "id = ?", req.SentenceID).Error; err != nil {
		tx.Rollback()
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"success": false,
			"message": "找不到指定的句子",
		})
	}

	fmt.Printf("[DEBUG] 获取原句子成功: ID=%s, 单词数量=%d\n",
		originalSentence.ID, len(originalSentence.MyWords))

	// 2. 验证单词索引
	if req.WordIndex < 0 || req.WordIndex >= len(originalSentence.MyWords) {
		tx.Rollback()
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"message": "单词索引无效",
		})
	}

	// 3. 分割单词列表
	wordsForOriginal := originalSentence.MyWords[:req.WordIndex+1] // 包含当前单词
	wordsForNew := originalSentence.MyWords[req.WordIndex+1:]      // 剩余单词

	fmt.Printf("[DEBUG] 分割结果: 原句子保留%d个单词, 新句子%d个单词\n",
		len(wordsForOriginal), len(wordsForNew))

	// 4. 创建新句子
	newSentence := models.MySentence{
		ID:         uuid.New().String(),
		ChannelID:  originalSentence.ChannelID,
		VideoID:    originalSentence.VideoID,
		Locale:     originalSentence.Locale,
		Confidence: originalSentence.Confidence,
		Speaker:    originalSentence.Speaker,
		Chinese:    "",
		PrevID:     &originalSentence.ID,
		NextID:     originalSentence.NextID,
	}

	// 5. 计算新句子的时间信息
	if len(wordsForNew) > 0 {
		// 有单词的情况：从第一个单词开始到原句子结束
		firstNewWord := wordsForNew[0]
		newSentence.Offset = firstNewWord.Offset
		newSentence.Duration = (originalSentence.Offset + originalSentence.Duration) - firstNewWord.Offset

		// 构建新句子的显示文本
		var displayTexts []string
		for _, word := range wordsForNew {
			displayTexts = append(displayTexts, word.DisplayText)
		}
		newSentence.Display = strings.Join(displayTexts, " ")
	} else {
		// 空句子的情况：时间设置在原句子结束位置
		newSentence.Offset = originalSentence.Offset + originalSentence.Duration
		newSentence.Duration = 100 // 给空句子一个很短的持续时间
		newSentence.Display = ""
	}

	// 6. 更新原句子的时间和显示文本
	if len(wordsForOriginal) > 0 {
		lastOriginalWord := wordsForOriginal[len(wordsForOriginal)-1]
		originalSentence.Duration = (lastOriginalWord.Offset + lastOriginalWord.Duration) - originalSentence.Offset

		// 构建原句子的显示文本
		var displayTexts []string
		for _, word := range wordsForOriginal {
			displayTexts = append(displayTexts, word.DisplayText)
		}
		originalSentence.Display = strings.Join(displayTexts, " ")
	}

	// 7. 更新原句子的NextID
	originalSentence.NextID = &newSentence.ID

	// 8. 保存新句子
	if err := tx.Create(&newSentence).Error; err != nil {
		fmt.Printf("[DEBUG] 创建新句子失败: %v\n", err)
		tx.Rollback()
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"message": "创建新句子失败",
		})
	}

	// 9. 更新后续单词的句子ID
	for i := range wordsForNew {
		wordsForNew[i].SentenceID = newSentence.ID
		if err := tx.Save(&wordsForNew[i]).Error; err != nil {
			fmt.Printf("[DEBUG] 更新单词句子ID失败: %v\n", err)
			tx.Rollback()
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"success": false,
				"message": "更新单词关联失败",
			})
		}
	}

	// 10. 更新原句子
	if err := tx.Model(&originalSentence).Select("display", "duration_ms", "next_id", "updated_at").Updates(map[string]interface{}{
		"display":     originalSentence.Display,
		"duration_ms": originalSentence.Duration,
		"next_id":     originalSentence.NextID,
		"updated_at":  time.Now(),
	}).Error; err != nil {
		fmt.Printf("[DEBUG] 更新原句子失败: %v\n", err)
		tx.Rollback()
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"message": "更新原句子失败",
		})
	}

	// 11. 更新下一句的PrevID（如果存在）
	if newSentence.NextID != nil {
		if err := tx.Model(&models.MySentence{}).Where("id = ?", *newSentence.NextID).Update("prev_id", newSentence.ID).Error; err != nil {
			fmt.Printf("[DEBUG] 更新下一句PrevID失败: %v\n", err)
			tx.Rollback()
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"success": false,
				"message": "更新句子关系失败",
			})
		}
	}

	// 提交事务
	if err := tx.Commit().Error; err != nil {
		fmt.Printf("[DEBUG] 事务提交失败: %v\n", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"message": "断句操作失败",
		})
	}

	fmt.Printf("[DEBUG] 断句操作成功完成\n")

	return c.JSON(fiber.Map{
		"success": true,
		"message": "句子断句成功",
		"data": fiber.Map{
			"original_sentence_id": originalSentence.ID,
			"new_sentence_id":      newSentence.ID,
		},
	})
}

// DeleteEmptySentenceHandler 删除空句子
func DeleteEmptySentenceHandler(c *fiber.Ctx) error {
	var req struct {
		SentenceID string `json:"sentence_id"`
	}

	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"message": "请求参数解析失败",
		})
	}

	fmt.Printf("[DEBUG] DeleteEmptySentenceHandler 开始执行, SentenceID=%s\n", req.SentenceID)

	// 使用事务确保数据一致性
	tx := database.DB.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// 1. 获取要删除的句子
	var sentenceToDelete models.MySentence
	if err := tx.Preload("MyWords").First(&sentenceToDelete, "id = ?", req.SentenceID).Error; err != nil {
		tx.Rollback()
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"success": false,
			"message": "找不到指定的句子",
		})
	}

	// 2. 检查是否为空句子
	if len(sentenceToDelete.MyWords) > 0 {
		tx.Rollback()
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"message": "只能删除空句子",
		})
	}

	// 3. 更新前一句的NextID
	if sentenceToDelete.PrevID != nil {
		if err := tx.Model(&models.MySentence{}).Where("id = ?", *sentenceToDelete.PrevID).Update("next_id", sentenceToDelete.NextID).Error; err != nil {
			fmt.Printf("[DEBUG] 更新前一句NextID失败: %v\n", err)
			tx.Rollback()
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"success": false,
				"message": "更新句子关系失败",
			})
		}
	}

	// 4. 更新后一句的PrevID
	if sentenceToDelete.NextID != nil {
		if err := tx.Model(&models.MySentence{}).Where("id = ?", *sentenceToDelete.NextID).Update("prev_id", sentenceToDelete.PrevID).Error; err != nil {
			fmt.Printf("[DEBUG] 更新后一句PrevID失败: %v\n", err)
			tx.Rollback()
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"success": false,
				"message": "更新句子关系失败",
			})
		}
	}

	// 5. 软删除句子
	if err := tx.Delete(&sentenceToDelete).Error; err != nil {
		fmt.Printf("[DEBUG] 删除句子失败: %v\n", err)
		tx.Rollback()
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"message": "删除句子失败",
		})
	}

	// 提交事务
	if err := tx.Commit().Error; err != nil {
		fmt.Printf("[DEBUG] 事务提交失败: %v\n", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"message": "删除操作失败",
		})
	}

	fmt.Printf("[DEBUG] 空句子删除成功完成\n")

	return c.JSON(fiber.Map{
		"success": true,
		"message": "空句子删除成功",
	})
}

// MoveWordToPrevSentenceHandler 将当前句子的第一个单词移动到上一句的末尾
func MoveWordToPrevSentenceHandler(c *fiber.Ctx) error {
	var req struct {
		SentenceID string `json:"sentence_id"`
		WordID     string `json:"word_id"`
	}

	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"message": "请求参数错误",
		})
	}

	// 开始数据库事务
	tx := database.DB.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// 获取当前句子
	var currentSentence models.MySentence
	if err := tx.Preload("MyWords", func(db *gorm.DB) *gorm.DB {
		return db.Order("offset_ms ASC")
	}).First(&currentSentence, "id = ?", req.SentenceID).Error; err != nil {
		tx.Rollback()
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"success": false,
			"message": "句子不存在",
		})
	}

	// 获取要移动的单词
	var wordToMove models.MyWord
	if err := tx.First(&wordToMove, "id = ?", req.WordID).Error; err != nil {
		tx.Rollback()
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"success": false,
			"message": "单词不存在",
		})
	}

	// 检查单词是否属于当前句子
	if wordToMove.SentenceID != req.SentenceID {
		tx.Rollback()
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"message": "单词不属于当前句子",
		})
	}

	// 检查是否是第一个单词
	if len(currentSentence.MyWords) == 0 || currentSentence.MyWords[0].ID != req.WordID {
		tx.Rollback()
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"message": "只有句子的第一个单词才能移动到上一句",
		})
	}

	// 获取上一句
	var prevSentence models.MySentence
	if err := tx.Where("channel_id = ? AND offset_ms < ?", currentSentence.ChannelID, currentSentence.Offset).
		Order("offset_ms DESC").First(&prevSentence).Error; err != nil {
		tx.Rollback()
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"message": "没有找到上一句",
		})
	}

	// 更新单词的句子ID
	wordToMove.SentenceID = prevSentence.ID

	// 保存单词
	if err := tx.Save(&wordToMove).Error; err != nil {
		tx.Rollback()
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"message": "保存单词失败",
		})
	}

	// 重新加载两个句子的单词并更新时间和显示文本
	if err := tx.Preload("MyWords", func(db *gorm.DB) *gorm.DB {
		return db.Order("offset_ms ASC")
	}).First(&currentSentence, "id = ?", currentSentence.ID).Error; err != nil {
		tx.Rollback()
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"message": "重新加载当前句子失败",
		})
	}

	if err := tx.Preload("MyWords", func(db *gorm.DB) *gorm.DB {
		return db.Order("offset_ms ASC")
	}).First(&prevSentence, "id = ?", prevSentence.ID).Error; err != nil {
		tx.Rollback()
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"message": "重新加载上一句失败",
		})
	}

	// 重新计算当前句子的时间范围和显示文本
	if len(currentSentence.MyWords) > 0 {
		firstWord := currentSentence.MyWords[0]
		lastWord := currentSentence.MyWords[len(currentSentence.MyWords)-1]
		currentSentence.Offset = firstWord.Offset
		currentSentence.Duration = (lastWord.Offset + lastWord.Duration) - firstWord.Offset

		var displayTexts []string
		for _, word := range currentSentence.MyWords {
			displayTexts = append(displayTexts, word.DisplayText)
		}
		currentSentence.Display = strings.Join(displayTexts, " ")
	}

	// 重新计算上一句的时间范围和显示文本
	if len(prevSentence.MyWords) > 0 {
		firstWord := prevSentence.MyWords[0]
		lastWord := prevSentence.MyWords[len(prevSentence.MyWords)-1]
		prevSentence.Offset = firstWord.Offset
		prevSentence.Duration = (lastWord.Offset + lastWord.Duration) - firstWord.Offset

		var displayTexts []string
		for _, word := range prevSentence.MyWords {
			displayTexts = append(displayTexts, word.DisplayText)
		}
		prevSentence.Display = strings.Join(displayTexts, " ")
	}

	// 保存更新后的句子
	if err := tx.Save(&currentSentence).Error; err != nil {
		tx.Rollback()
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"message": "更新当前句子失败",
		})
	}

	if err := tx.Save(&prevSentence).Error; err != nil {
		tx.Rollback()
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"message": "更新上一句失败",
		})
	}

	// 提交事务
	if err := tx.Commit().Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"message": "保存失败",
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"message": "单词移动成功",
	})
}

// MoveWordToNextSentenceHandler 将当前句子的最后一个单词移动到下一句的开头
func MoveWordToNextSentenceHandler(c *fiber.Ctx) error {
	var req struct {
		SentenceID string `json:"sentence_id"`
		WordID     string `json:"word_id"`
	}

	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"message": "请求参数错误",
		})
	}

	// 开始数据库事务
	tx := database.DB.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// 获取当前句子
	var currentSentence models.MySentence
	if err := tx.Preload("MyWords", func(db *gorm.DB) *gorm.DB {
		return db.Order("offset_ms ASC")
	}).First(&currentSentence, "id = ?", req.SentenceID).Error; err != nil {
		tx.Rollback()
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"success": false,
			"message": "句子不存在",
		})
	}

	// 获取要移动的单词
	var wordToMove models.MyWord
	if err := tx.First(&wordToMove, "id = ?", req.WordID).Error; err != nil {
		tx.Rollback()
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"success": false,
			"message": "单词不存在",
		})
	}

	// 检查单词是否属于当前句子
	if wordToMove.SentenceID != req.SentenceID {
		tx.Rollback()
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"message": "单词不属于当前句子",
		})
	}

	// 检查是否是最后一个单词
	if len(currentSentence.MyWords) == 0 || currentSentence.MyWords[len(currentSentence.MyWords)-1].ID != req.WordID {
		tx.Rollback()
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"message": "只有句子的最后一个单词才能移动到下一句",
		})
	}

	// 获取下一句
	var nextSentence models.MySentence
	if err := tx.Where("channel_id = ? AND offset_ms > ?", currentSentence.ChannelID, currentSentence.Offset).
		Order("offset_ms ASC").First(&nextSentence).Error; err != nil {
		tx.Rollback()
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"message": "没有找到下一句",
		})
	}

	// 更新单词的句子ID
	wordToMove.SentenceID = nextSentence.ID

	// 保存单词
	if err := tx.Save(&wordToMove).Error; err != nil {
		tx.Rollback()
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"message": "保存单词失败",
		})
	}

	// 重新加载两个句子的单词并更新时间和显示文本
	if err := tx.Preload("MyWords", func(db *gorm.DB) *gorm.DB {
		return db.Order("offset_ms ASC")
	}).First(&currentSentence, "id = ?", currentSentence.ID).Error; err != nil {
		tx.Rollback()
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"message": "重新加载当前句子失败",
		})
	}

	if err := tx.Preload("MyWords", func(db *gorm.DB) *gorm.DB {
		return db.Order("offset_ms ASC")
	}).First(&nextSentence, "id = ?", nextSentence.ID).Error; err != nil {
		tx.Rollback()
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"message": "重新加载下一句失败",
		})
	}

	// 重新计算当前句子的时间范围和显示文本
	if len(currentSentence.MyWords) > 0 {
		firstWord := currentSentence.MyWords[0]
		lastWord := currentSentence.MyWords[len(currentSentence.MyWords)-1]
		currentSentence.Offset = firstWord.Offset
		currentSentence.Duration = (lastWord.Offset + lastWord.Duration) - firstWord.Offset

		var displayTexts []string
		for _, word := range currentSentence.MyWords {
			displayTexts = append(displayTexts, word.DisplayText)
		}
		currentSentence.Display = strings.Join(displayTexts, " ")
	}

	// 重新计算下一句的时间范围和显示文本
	if len(nextSentence.MyWords) > 0 {
		firstWord := nextSentence.MyWords[0]
		lastWord := nextSentence.MyWords[len(nextSentence.MyWords)-1]
		nextSentence.Offset = firstWord.Offset
		nextSentence.Duration = (lastWord.Offset + lastWord.Duration) - firstWord.Offset

		var displayTexts []string
		for _, word := range nextSentence.MyWords {
			displayTexts = append(displayTexts, word.DisplayText)
		}
		nextSentence.Display = strings.Join(displayTexts, " ")
	}

	// 保存更新后的句子
	if err := tx.Save(&currentSentence).Error; err != nil {
		tx.Rollback()
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"message": "更新当前句子失败",
		})
	}

	if err := tx.Save(&nextSentence).Error; err != nil {
		tx.Rollback()
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"message": "更新下一句失败",
		})
	}

	// 提交事务
	if err := tx.Commit().Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"message": "保存失败",
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"message": "单词移动成功",
	})
}

// UpdateInnerWordHandler 更新InnerWord内容
func UpdateInnerWordHandler(c *fiber.Ctx) error {
	innerWordID := c.Params("id")
	if innerWordID == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"message": "InnerWord ID不能为空",
		})
	}

	var request struct {
		Word        string  `json:"word"`
		Translation string  `json:"translation"`
		Confidence  float32 `json:"confidence"`
		Counter     int     `json:"counter"`
		DictId      *uint   `json:"dict_id"`
	}

	if err := c.BodyParser(&request); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"message": "请求参数格式错误",
		})
	}

	// 验证数据
	if request.Word == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"message": "单词内容不能为空",
		})
	}

	if request.Confidence < 0 || request.Confidence > 1 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"message": "置信度必须在0-1之间",
		})
	}

	if request.Counter < 1 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"message": "出现次数必须大于0",
		})
	}

	// 查找并更新InnerWord
	var innerWord models.InnerWord
	if err := database.DB.First(&innerWord, "id = ?", innerWordID).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"success": false,
			"message": "InnerWord不存在",
		})
	}

	// 更新字段
	innerWord.Word = request.Word
	innerWord.Translation = request.Translation
	innerWord.Confidence = request.Confidence
	innerWord.Counter = request.Counter
	if request.DictId != nil {
		innerWord.DictId = *request.DictId
	}

	if err := database.DB.Save(&innerWord).Error; err != nil {
		log.Printf("更新InnerWord失败: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"message": "更新失败",
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"message": "InnerWord更新成功",
		"data": fiber.Map{
			"id":          innerWord.ID,
			"word":        innerWord.Word,
			"translation": innerWord.Translation,
			"confidence":  innerWord.Confidence,
			"counter":     innerWord.Counter,
			"dict_id":     innerWord.DictId,
		},
	})
}

// UpdateMyWordHandler 更新MyWord内容
func UpdateMyWordHandler(c *fiber.Ctx) error {
	myWordID := c.Params("id")
	if myWordID == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"message": "MyWord ID不能为空",
		})
	}

	var request struct {
		DisplayText string `json:"display_text"`
		Keyword     bool   `json:"keyword"`
		Offset      uint   `json:"offset"`
		Duration    uint   `json:"duration"`
	}

	if err := c.BodyParser(&request); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"message": "请求参数格式错误",
		})
	}

	// 验证数据
	if request.DisplayText == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"message": "显示文本不能为空",
		})
	}

	// 查找并更新MyWord
	var myWord models.MyWord
	if err := database.DB.First(&myWord, "id = ?", myWordID).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"success": false,
			"message": "MyWord不存在",
		})
	}

	// 更新字段
	myWord.DisplayText = request.DisplayText
	myWord.Keyword = request.Keyword
	myWord.Offset = request.Offset
	myWord.Duration = request.Duration

	if err := database.DB.Save(&myWord).Error; err != nil {
		log.Printf("更新MyWord失败: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"message": "更新失败",
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"message": "MyWord更新成功",
		"data": fiber.Map{
			"id":           myWord.ID,
			"display_text": myWord.DisplayText,
			"keyword":      myWord.Keyword,
			"offset":       myWord.Offset,
			"duration":     myWord.Duration,
		},
	})
}

// CreateNextSentenceAndMoveWordHandler 创建下一句并移动单词
func CreateNextSentenceAndMoveWordHandler(c *fiber.Ctx) error {
	var req struct {
		CurrentSentenceID string `json:"current_sentence_id"`
		WordID            string `json:"word_id"`
	}

	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"message": "请求参数错误",
		})
	}

	// 开始数据库事务
	tx := database.DB.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// 获取当前句子
	var currentSentence models.MySentence
	if err := tx.Preload("MyWords", func(db *gorm.DB) *gorm.DB {
		return db.Order("offset_ms ASC")
	}).First(&currentSentence, "id = ?", req.CurrentSentenceID).Error; err != nil {
		tx.Rollback()
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"success": false,
			"message": "当前句子不存在",
		})
	}

	// 获取要移动的单词
	var wordToMove models.MyWord
	if err := tx.First(&wordToMove, "id = ?", req.WordID).Error; err != nil {
		tx.Rollback()
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"success": false,
			"message": "单词不存在",
		})
	}

	// 检查单词是否属于当前句子
	if wordToMove.SentenceID != req.CurrentSentenceID {
		tx.Rollback()
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"message": "单词不属于当前句子",
		})
	}

	// 检查是否只有最后一个单词才能移动到下一句
	// 找到单词在句子中的位置
	var wordIndex = -1
	for i, word := range currentSentence.MyWords {
		if word.ID == req.WordID {
			wordIndex = i
			break
		}
	}

	if wordIndex == -1 {
		tx.Rollback()
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"message": "单词不在当前句子中",
		})
	}

	if wordIndex != len(currentSentence.MyWords)-1 {
		tx.Rollback()
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"message": "只有句子的最后一个单词才能移动到下一句",
		})
	}

	// 创建新的下一句
	// 新句子的偏移时间和持续时间应该基于移动的单词
	newNextSentence := models.MySentence{
		VideoID:   currentSentence.VideoID,
		ChannelID: currentSentence.ChannelID,
		Offset:    wordToMove.Offset,   // 使用单词的实际偏移时间
		Duration:  wordToMove.Duration, // 使用单词的实际持续时间
		Locale:    currentSentence.Locale,
		Display:   wordToMove.DisplayText, // 初始显示文本
		Chinese:   "",                     // 初始为空，后续可以更新
	}

	// 保存新句子
	if err := tx.Create(&newNextSentence).Error; err != nil {
		tx.Rollback()
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"message": "创建新句子失败",
		})
	}

	// 更新单词的句子ID
	wordToMove.SentenceID = newNextSentence.ID

	// 保存单词
	if err := tx.Save(&wordToMove).Error; err != nil {
		tx.Rollback()
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"message": "保存单词失败",
		})
	}

	// 重新计算当前句子的偏移时间和持续时间（基于剩余单词）
	if len(currentSentence.MyWords) > 1 { // 移动最后一个词后还有剩余单词
		firstWord := currentSentence.MyWords[0]
		lastWord := currentSentence.MyWords[len(currentSentence.MyWords)-2] // 新的最后一个词
		currentSentence.Offset = firstWord.Offset
		currentSentence.Duration = (lastWord.Offset + lastWord.Duration) - firstWord.Offset
	} else {
		// 如果移动后没有剩余单词，句子应该被删除或合并
		// 这里暂时保持原有逻辑，但实际应该删除空句子
	}

	// 重新构建当前句子的显示文本
	var displayTexts []string
	for _, word := range currentSentence.MyWords {
		if word.ID != req.WordID { // 跳过要移动的单词
			displayTexts = append(displayTexts, word.DisplayText)
		}
	}
	currentSentence.Display = strings.Join(displayTexts, " ")

	// 保存当前句子
	if err := tx.Save(&currentSentence).Error; err != nil {
		tx.Rollback()
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"message": "更新当前句子失败",
		})
	}

	// 提交事务
	if err := tx.Commit().Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"message": "保存失败",
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"message": "新句子创建成功，单词已移动",
		"data": fiber.Map{
			"new_sentence_id": newNextSentence.ID,
			"moved_word_id":   wordToMove.ID,
		},
	})
}

// MoveWordToCurrentStartHandler 将上一句的最后一个单词移动到当前句子的开头
func MoveWordToCurrentStartHandler(c *fiber.Ctx) error {
	var req struct {
		WordID            string `json:"word_id"`
		PrevSentenceID    string `json:"prev_sentence_id"`    // 上一句ID
		CurrentSentenceID string `json:"current_sentence_id"` // 当前句子ID（目标句子）
	}

	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"message": "请求参数错误",
		})
	}

	fmt.Printf("[DEBUG] MoveWordToCurrentStartHandler 开始执行\n")
	fmt.Printf("[DEBUG] 请求参数: WordID=%s, PrevSentenceID='%s', CurrentSentenceID='%s'\n",
		req.WordID, req.PrevSentenceID, req.CurrentSentenceID)

	// 检查参数是否为空
	if req.PrevSentenceID == "" {
		fmt.Printf("[DEBUG] 错误: PrevSentenceID 为空\n")
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"message": "上一句ID不能为空",
		})
	}

	if req.CurrentSentenceID == "" {
		fmt.Printf("[DEBUG] 错误: CurrentSentenceID 为空\n")
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"message": "当前句子ID不能为空",
		})
	}

	// 开始数据库事务
	tx := database.DB.Begin()
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("[DEBUG] 发生panic: %v\n", r)
			tx.Rollback()
		}
	}()

	// 1. 根据上一句ID获取上一句（A句）
	var prevSentence models.MySentence
	if err := tx.Preload("MyWords", func(db *gorm.DB) *gorm.DB {
		return db.Order("offset_ms ASC")
	}).First(&prevSentence, "id = ?", req.PrevSentenceID).Error; err != nil {
		fmt.Printf("[DEBUG] 获取上一句失败: %v\n", err)
		tx.Rollback()
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"success": false,
			"message": "上一句不存在",
		})
	}
	fmt.Printf("[DEBUG] 获取到上一句: ID=%s, Display=%s, Offset=%d, Duration=%d, 单词数量=%d\n",
		prevSentence.ID, prevSentence.Display, prevSentence.Offset, prevSentence.Duration, len(prevSentence.MyWords))

	// 2. 根据单词ID获取要移动的单词（上一句的最后一个词）
	var wordToMove models.MyWord
	if err := tx.First(&wordToMove, "id = ?", req.WordID).Error; err != nil {
		fmt.Printf("[DEBUG] 获取单词失败: %v\n", err)
		tx.Rollback()
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"success": false,
			"message": "单词不存在",
		})
	}
	fmt.Printf("[DEBUG] 获取到单词: ID=%s, DisplayText=%s, Offset=%d, Duration=%d\n",
		wordToMove.ID, wordToMove.DisplayText, wordToMove.Offset, wordToMove.Duration)

	// 验证单词是否属于上一句
	if wordToMove.SentenceID != req.PrevSentenceID {
		fmt.Printf("[DEBUG] 错误: 单词不属于上一句, 单词句子ID=%s, 上一句ID=%s\n", wordToMove.SentenceID, req.PrevSentenceID)
		tx.Rollback()
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"message": "单词不属于上一句",
		})
	}

	// 验证单词是否是上一句的最后一个词
	if len(prevSentence.MyWords) == 0 || prevSentence.MyWords[len(prevSentence.MyWords)-1].ID != req.WordID {
		fmt.Printf("[DEBUG] 错误: 单词不是上一句的最后一个词\n")
		tx.Rollback()
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"message": "只有上一句的最后一个单词才能移动到当前句子开头",
		})
	}
	fmt.Printf("[DEBUG] 验证通过: 单词是上一句的最后一个词\n")
	fmt.Printf("[DEBUG] 上一句最后一个词确认: %s (ID: %s)\n",
		prevSentence.MyWords[len(prevSentence.MyWords)-1].DisplayText,
		prevSentence.MyWords[len(prevSentence.MyWords)-1].ID)

	// 3. 获取当前句子（B句）- 目标句子
	var currentSentence models.MySentence
	if err := tx.Preload("MyWords", func(db *gorm.DB) *gorm.DB {
		return db.Order("offset_ms ASC")
	}).First(&currentSentence, "id = ?", req.CurrentSentenceID).Error; err != nil {
		fmt.Printf("[DEBUG] 获取当前句子失败: %v\n", err)
		tx.Rollback()
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"success": false,
			"message": "当前句子不存在",
		})
	}
	fmt.Printf("[DEBUG] 获取到当前句子: ID=%s, Display=%s, Offset=%d, Duration=%d, 单词数量=%d\n",
		currentSentence.ID, currentSentence.Display, currentSentence.Offset, currentSentence.Duration, len(currentSentence.MyWords))

	// 4. A句子的duration_ms 需要减去单词x的duration_ms
	fmt.Printf("[DEBUG] 步骤4: A句原始Duration=%d, 单词Duration=%d\n", prevSentence.Duration, wordToMove.Duration)
	prevSentence.Duration -= wordToMove.Duration
	fmt.Printf("[DEBUG] 步骤4: A句新Duration=%d\n", prevSentence.Duration)

	// 5. A的display需要重新计算（移除最后一个词）
	var prevDisplayTexts []string
	for i, word := range prevSentence.MyWords {
		if i != len(prevSentence.MyWords)-1 { // 跳过最后一个词
			prevDisplayTexts = append(prevDisplayTexts, word.DisplayText)
		}
	}
	oldPrevDisplay := prevSentence.Display
	prevSentence.Display = strings.Join(prevDisplayTexts, " ")
	fmt.Printf("[DEBUG] 步骤5: A句Display从 '%s' 改为 '%s'\n", oldPrevDisplay, prevSentence.Display)

	// 6. 单词x的句子id引用改为B（当前句子）
	oldWordSentenceID := wordToMove.SentenceID
	wordToMove.SentenceID = currentSentence.ID
	fmt.Printf("[DEBUG] 步骤6: 单词SentenceID从 '%s' 改为 '%s'\n", oldWordSentenceID, wordToMove.SentenceID)

	// 7. B句的offset_ms为单词x的offset_ms
	oldCurrentOffset := currentSentence.Offset
	currentSentence.Offset = wordToMove.Offset
	fmt.Printf("[DEBUG] 步骤7: B句Offset从 %d 改为 %d\n", oldCurrentOffset, currentSentence.Offset)

	// 8. B句的duration_ms需要加上单词x的duration_ms
	oldCurrentDuration := currentSentence.Duration
	currentSentence.Duration += wordToMove.Duration
	fmt.Printf("[DEBUG] 步骤8: B句Duration从 %d 改为 %d\n", oldCurrentDuration, currentSentence.Duration)

	// 9. 重新计算B的display（将单词x添加到开头）
	var currentDisplayTexts []string
	currentDisplayTexts = append(currentDisplayTexts, wordToMove.DisplayText)
	for _, word := range currentSentence.MyWords {
		currentDisplayTexts = append(currentDisplayTexts, word.DisplayText)
	}
	oldCurrentDisplay := currentSentence.Display
	currentSentence.Display = strings.Join(currentDisplayTexts, " ")
	fmt.Printf("[DEBUG] 步骤9: B句Display从 '%s' 改为 '%s'\n", oldCurrentDisplay, currentSentence.Display)

	// 保存所有更改
	fmt.Printf("[DEBUG] 开始保存数据到数据库...\n")

	if err := tx.Save(&wordToMove).Error; err != nil {
		fmt.Printf("[DEBUG] 保存单词失败: %v\n", err)
		tx.Rollback()
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"message": "保存单词失败",
		})
	}
	fmt.Printf("[DEBUG] 单词保存成功\n")

	// 只更新句子的基本信息，避免GORM自动保存关联的MyWords导致冲突
	if err := tx.Model(&prevSentence).Select("display", "duration_ms", "updated_at").Updates(map[string]interface{}{
		"display":     prevSentence.Display,
		"duration_ms": prevSentence.Duration,
		"updated_at":  time.Now(),
	}).Error; err != nil {
		fmt.Printf("[DEBUG] 更新上一句失败: %v\n", err)
		tx.Rollback()
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"message": "更新上一句失败",
		})
	}
	fmt.Printf("[DEBUG] 上一句更新成功\n")

	if err := tx.Model(&currentSentence).Select("display", "offset_ms", "duration_ms", "updated_at").Updates(map[string]interface{}{
		"display":     currentSentence.Display,
		"offset_ms":   currentSentence.Offset,
		"duration_ms": currentSentence.Duration,
		"updated_at":  time.Now(),
	}).Error; err != nil {
		fmt.Printf("[DEBUG] 更新当前句子失败: %v\n", err)
		tx.Rollback()
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"message": "更新当前句子失败",
		})
	}
	fmt.Printf("[DEBUG] 当前句子更新成功\n")

	// 提交事务
	if err := tx.Commit().Error; err != nil {
		fmt.Printf("[DEBUG] 提交事务失败: %v\n", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"message": "保存失败",
		})
	}
	fmt.Printf("[DEBUG] 事务提交成功，操作完成\n")

	// 最终验证：检查单词是否真的移动到了目标句子
	var finalWord models.MyWord
	if err := database.DB.First(&finalWord, "id = ?", req.WordID).Error; err == nil {
		fmt.Printf("[DEBUG] 最终验证: 单词现在属于句子 %s\n", finalWord.SentenceID)
		if finalWord.SentenceID == req.CurrentSentenceID {
			fmt.Printf("[DEBUG] ✓ 确认: 单词已成功移动到目标句子\n")
		} else {
			fmt.Printf("[DEBUG] ✗ 警告: 单词移动可能失败，仍属于 %s\n", finalWord.SentenceID)
		}
	}

	return c.JSON(fiber.Map{
		"success": true,
		"message": "单词移动成功",
	})
}

// MoveWordToCurrentEndHandler 将下一句的第一个单词移动到当前句子的末尾
func MoveWordToCurrentEndHandler(c *fiber.Ctx) error {
	var req struct {
		WordID            string `json:"word_id"`
		SentenceID        string `json:"sentence_id"`         // 当前句子ID（目标句子）
		NextSentenceID    string `json:"next_sentence_id"`    // 下一句ID（源句子）
		CurrentSentenceID string `json:"current_sentence_id"` // 当前句子ID（目标句子，兼容性字段）
	}

	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"message": "请求参数错误",
		})
	}

	// 兼容性处理：如果有CurrentSentenceID，使用它作为SentenceID
	if req.CurrentSentenceID != "" {
		req.SentenceID = req.CurrentSentenceID
	}

	fmt.Printf("[DEBUG] MoveWordToCurrentEndHandler 开始执行\n")
	fmt.Printf("[DEBUG] 请求参数: WordID=%s, SentenceID='%s', NextSentenceID='%s'\n",
		req.WordID, req.SentenceID, req.NextSentenceID)

	// 开始数据库事务
	tx := database.DB.Begin()
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("[DEBUG] 发生panic: %v\n", r)
			tx.Rollback()
		}
	}()

	// 获取要移动的单词
	var wordToMove models.MyWord
	if err := tx.First(&wordToMove, "id = ?", req.WordID).Error; err != nil {
		fmt.Printf("[DEBUG] 获取单词失败: %v\n", err)
		tx.Rollback()
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"success": false,
			"message": "单词不存在",
		})
	}
	fmt.Printf("[DEBUG] 获取到单词: ID=%s, DisplayText=%s, 原句子ID=%s\n",
		wordToMove.ID, wordToMove.DisplayText, wordToMove.SentenceID)

	// 获取源句子（下一句）
	var sourceSentence models.MySentence
	if err := tx.Preload("MyWords", func(db *gorm.DB) *gorm.DB {
		return db.Order("offset_ms ASC")
	}).First(&sourceSentence, "id = ?", wordToMove.SentenceID).Error; err != nil {
		fmt.Printf("[DEBUG] 获取源句子失败: %v\n", err)
		tx.Rollback()
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"success": false,
			"message": "源句子不存在",
		})
	}
	fmt.Printf("[DEBUG] 获取到源句子: ID=%s, Display=%s, 单词数量=%d\n",
		sourceSentence.ID, sourceSentence.Display, len(sourceSentence.MyWords))

	// 检查是否是源句子的第一个单词
	if len(sourceSentence.MyWords) == 0 || sourceSentence.MyWords[0].ID != req.WordID {
		tx.Rollback()
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"message": "只有句子的第一个单词才能移动到当前句子末尾",
		})
	}

	// 获取目标句子（当前句子）
	var targetSentence models.MySentence
	if err := tx.Preload("MyWords", func(db *gorm.DB) *gorm.DB {
		return db.Order("offset_ms ASC")
	}).First(&targetSentence, "id = ?", req.SentenceID).Error; err != nil {
		fmt.Printf("[DEBUG] 获取目标句子失败: %v\n", err)
		tx.Rollback()
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"success": false,
			"message": "目标句子不存在",
		})
	}
	fmt.Printf("[DEBUG] 获取到目标句子: ID=%s, Display=%s, 单词数量=%d\n",
		targetSentence.ID, targetSentence.Display, len(targetSentence.MyWords))

	// 更新单词的句子ID
	wordToMove.SentenceID = targetSentence.ID

	// 保存单词
	if err := tx.Save(&wordToMove).Error; err != nil {
		fmt.Printf("[DEBUG] 保存单词失败: %v\n", err)
		tx.Rollback()
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"message": "保存单词失败",
		})
	}
	fmt.Printf("[DEBUG] 单词保存成功\n")

	// 重新加载两个句子的单词并更新时间和显示文本
	if err := tx.Preload("MyWords", func(db *gorm.DB) *gorm.DB {
		return db.Order("offset_ms ASC")
	}).First(&targetSentence, "id = ?", targetSentence.ID).Error; err != nil {
		tx.Rollback()
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"message": "重新加载目标句子失败",
		})
	}

	if err := tx.Preload("MyWords", func(db *gorm.DB) *gorm.DB {
		return db.Order("offset_ms ASC")
	}).First(&sourceSentence, "id = ?", sourceSentence.ID).Error; err != nil {
		tx.Rollback()
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"message": "重新加载源句子失败",
		})
	}

	// 重新计算目标句子的时间范围和显示文本
	if len(targetSentence.MyWords) > 0 {
		firstWord := targetSentence.MyWords[0]
		lastWord := targetSentence.MyWords[len(targetSentence.MyWords)-1]
		targetSentence.Offset = firstWord.Offset
		targetSentence.Duration = (lastWord.Offset + lastWord.Duration) - firstWord.Offset

		var displayTexts []string
		for _, word := range targetSentence.MyWords {
			displayTexts = append(displayTexts, word.DisplayText)
		}
		targetSentence.Display = strings.Join(displayTexts, " ")
	}

	// 重新计算源句子的时间范围和显示文本
	if len(sourceSentence.MyWords) > 0 {
		firstWord := sourceSentence.MyWords[0]
		lastWord := sourceSentence.MyWords[len(sourceSentence.MyWords)-1]
		sourceSentence.Offset = firstWord.Offset
		sourceSentence.Duration = (lastWord.Offset + lastWord.Duration) - firstWord.Offset

		var displayTexts []string
		for _, word := range sourceSentence.MyWords {
			displayTexts = append(displayTexts, word.DisplayText)
		}
		sourceSentence.Display = strings.Join(displayTexts, " ")
	}

	// 保存更新后的句子
	if err := tx.Save(&targetSentence).Error; err != nil {
		tx.Rollback()
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"message": "更新目标句子失败",
		})
	}

	if err := tx.Save(&sourceSentence).Error; err != nil {
		tx.Rollback()
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"message": "更新源句子失败",
		})
	}

	// 提交事务
	if err := tx.Commit().Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"message": "保存失败",
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"message": "单词移动成功",
	})
}
