package handlers

import (
	"LisaGo/internal/database"
	"LisaGo/internal/models"
	"strconv"
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/session"
	"github.com/unknwon/paginater"
)

// DictionaryWithDuration 包含时长信息的词典结构
type DictionaryWithDuration struct {
	models.Dictionary
	Duration uint `json:"duration"` // 音频时长（毫秒）
}

// DictionaryResponse 词典响应结构体，用于API响应
type DictionaryResponse struct {
	ID          uint   `json:"id"`
	Word        string `json:"word"`
	Phonetic    string `json:"phonetic"`
	Definition  string `json:"definition"`
	Translation string `json:"translation"`
	Pos         string `json:"pos"`
	Collins     int    `json:"collins"`
	Oxford      int    `json:"oxford"`
	Tag         string `json:"tag"`
	Bnc         int    `json:"bnc"`
	Frq         int    `json:"frq"`
	Exchange    string `json:"exchange"`
	Detail      string `json:"detail"`
	Audio       string `json:"audio"`
	Duration    uint   `json:"duration"` // 音频时长（毫秒）
	CreatedAt   string `json:"created_at"`
	UpdatedAt   string `json:"updated_at"`
}

// convertDictionaryToResponse 将数据库模型转换为API响应格式
func convertDictionaryToResponse(dict models.Dictionary) DictionaryResponse {
	// 获取该单词的音频时长信息
	var duration uint
	var myWord models.MyWord
	if err := database.DB.Joins("JOIN inner_words ON my_words.id = inner_words.word_id").
		Where("inner_words.word = ?", dict.Word).
		First(&myWord).Error; err == nil {
		duration = myWord.Duration
	}

	return DictionaryResponse{
		ID:          dict.ID,
		Word:        dict.Word,
		Phonetic:    dict.Phonetic,
		Definition:  dict.Definition,  // 保持原样，前端可以处理换行符
		Translation: dict.Translation, // 保持原样，前端可以处理换行符
		Pos:         dict.Pos,
		Collins:     dict.Collins,
		Oxford:      dict.Oxford,
		Tag:         dict.Tag,
		Bnc:         dict.Bnc,
		Frq:         dict.Frq,
		Exchange:    dict.Exchange,
		Detail:      dict.Detail, // 保持原样，前端可以处理换行符
		Audio:       dict.Audio,
		Duration:    duration,
		CreatedAt:   dict.CreatedAt.Format("2006-01-02 15:04:05"),
		UpdatedAt:   dict.UpdatedAt.Format("2006-01-02 15:04:05"),
	}
}

// convertDictionariesToResponse 批量转换词典数据
func convertDictionariesToResponse(dictionaries []models.Dictionary) []DictionaryResponse {
	var responses []DictionaryResponse
	for _, dict := range dictionaries {
		responses = append(responses, convertDictionaryToResponse(dict))
	}
	return responses
}

func DictionaryHandler(c *fiber.Ctx) error {
	store := c.Locals("session").(*session.Store)
	sess, err := store.Get(c)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"message": "会话错误",
		})
	}
	userName := sess.Get("user_name").(string)

	// 获取查询参数
	page, _ := strconv.Atoi(c.Query("page", "1"))
	//pageSize, _ := strconv.Atoi(c.Query("page_size", "20"))
	search := c.Query("search", "")

	var dictionaries []models.Dictionary
	var total int64
	//var wordCount int64
	//var phraseCount int64

	query := database.DB.Model(&models.Dictionary{})

	// 搜索条件
	if search != "" {
		query = query.Where("word LIKE ? OR definition LIKE ?", "%"+search+"%", "%"+search+"%")
	}

	// 统计总数
	if err := query.Count(&total).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"message": "获取词典总数失败",
		})
	}

	limit := 12
	offset := (page - 1) * limit
	query.Offset(offset).Limit(limit).Order("created_at DESC").Find(&dictionaries)

	// 为每个词典条目添加时长信息
	var dictionariesWithDuration []DictionaryWithDuration
	for _, dict := range dictionaries {
		dwd := DictionaryWithDuration{
			Dictionary: dict,
			Duration:   0,
		}

		// 查询该单词的音频时长
		var myWord models.MyWord
		if err := database.DB.Joins("JOIN inner_words ON my_words.id = inner_words.word_id").
			Where("inner_words.word = ?", dict.Word).
			First(&myWord).Error; err == nil {
			dwd.Duration = myWord.Duration
		}

		dictionariesWithDuration = append(dictionariesWithDuration, dwd)
	}

	p := paginater.New(int(total), limit, page, 3)

	return c.Render("dictionary", fiber.Map{
		"title":    "English Dictionary - AndyColoring Admin",
		"userName": userName,
		"Page":     p,
		"page":     "dictionary",
		"words":    dictionariesWithDuration,
		"search":   search,
	})
}

// buildQueryString 构建查询字符串
func buildQueryString(params map[string]string) string {
	if len(params) == 0 {
		return ""
	}

	var pairs []string
	for k, v := range params {
		if v != "" {
			pairs = append(pairs, k+"="+v)
		}
	}

	return strings.Join(pairs, "&")
}

// GetDictionaryListAPI 获取词典列表API
func GetDictionaryListAPI(c *fiber.Ctx) error {
	page, _ := strconv.Atoi(c.Query("page", "1"))
	pageSize, _ := strconv.Atoi(c.Query("page_size", "20"))
	search := c.Query("search", "")
	level := c.Query("level", "")
	isPhraseStr := c.Query("is_phrase", "")

	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	var dictionaries []models.Dictionary
	var total int64
	var wordCount int64
	var phraseCount int64

	query := database.DB.Model(&models.Dictionary{})

	// 搜索条件
	if search != "" {
		query = query.Where("word LIKE ? OR definition LIKE ?", "%"+search+"%", "%"+search+"%")
	}

	// 等级过滤
	if level != "" {
		query = query.Where("level = ?", level)
	}

	// 类型过滤（单词/词组）
	if isPhraseStr != "" {
		isPhrase := isPhraseStr == "true"
		query = query.Where("is_phrase = ?", isPhrase)
	}

	// 统计总数
	if err := query.Count(&total).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"message": "获取词典总数失败",
		})
	}

	// 统计单词和词组数量
	if err := database.DB.Model(&models.Dictionary{}).Where("is_phrase = ?", false).Count(&wordCount).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"message": "获取单词统计失败",
		})
	}
	if err := database.DB.Model(&models.Dictionary{}).Where("is_phrase = ?", true).Count(&phraseCount).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"message": "获取词组统计失败",
		})
	}

	// 分页查询
	offset := (page - 1) * pageSize
	err := query.Order("word ASC").Offset(offset).Limit(pageSize).Find(&dictionaries).Error
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"message": "获取词典列表失败",
		})
	}

	// 转换为API响应格式
	dictionaryResponses := convertDictionariesToResponse(dictionaries)

	return c.JSON(fiber.Map{
		"success": true,
		"data": fiber.Map{
			"words": dictionaryResponses,
			"pagination": fiber.Map{
				"page":        page,
				"page_size":   pageSize,
				"total":       total,
				"total_pages": (int(total) + pageSize - 1) / pageSize,
			},
			"stats": fiber.Map{
				"total":   total,
				"words":   wordCount,
				"phrases": phraseCount,
			},
		},
	})
}
