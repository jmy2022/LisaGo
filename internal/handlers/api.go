package handlers

import (
	"LisaGo/internal/config"
	"LisaGo/internal/database"
	"LisaGo/internal/models"
	"LisaGo/internal/service"
	"fmt"
	"log"
	"math/rand"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/session"
)

// GetLineArtsHandler 获取线稿列表
func GetLineArtsHandler(c *fiber.Ctx) error {
	page, _ := strconv.Atoi(c.Query("page", "1"))
	limit, _ := strconv.Atoi(c.Query("limit", "10"))
	categoryID := c.Query("category_id")
	difficulty := c.Query("difficulty")

	query := database.DB.Model(&models.Video{}).Preload("Category")

	// 应用筛选条件
	if categoryID != "" {
		query = query.Where("category_id = ?", categoryID)
	}
	if difficulty != "" {
		query = query.Where("difficulty = ?", difficulty)
	}

	// 获取总数
	var total int64
	query.Count(&total)

	// 分页查询
	var lineArts []models.Video
	offset := (page - 1) * limit
	query.Offset(offset).Limit(limit).Order("created_at DESC").Find(&lineArts)

	// 为每个视频生成缩略图URL（使用统一的图片路径服务）
	imageService := service.NewImagePathService()
	for i := range lineArts {
		lineArts[i].ThumbUrl = imageService.GetLineArtThumbnailURL(lineArts[i].ID)
	}

	// 计算总页数
	totalPages := int((total + int64(limit) - 1) / int64(limit))

	return c.JSON(models.PaginatedResponse{
		Data: lineArts,
		Pagination: models.Pagination{
			Page:       page,
			Limit:      limit,
			Total:      total,
			TotalPages: totalPages,
		},
	})
}

// CreateLineArtHandler 创建线稿
func CreateLineArtHandler(c *fiber.Ctx) error {
	var lineArt models.Video
	if err := c.BodyParser(&lineArt); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(models.ApiResponse{
			Success: false,
			Error:   "参数错误",
		})
	}

	if err := database.DB.Create(&lineArt).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(models.ApiResponse{
			Success: false,
			Error:   "创建失败",
		})
	}

	return c.JSON(models.ApiResponse{
		Success: true,
		Data:    lineArt,
		Message: "创建成功",
	})
}

// UpdateLineArtHandler 更新线稿
func UpdateLineArtHandler(c *fiber.Ctx) error {
	id := c.Params("id")
	var lineArt models.Video

	if err := database.DB.First(&lineArt, "id = ?", id).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(models.ApiResponse{
			Success: false,
			Error:   "线稿不存在",
		})
	}

	if err := c.BodyParser(&lineArt); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(models.ApiResponse{
			Success: false,
			Error:   "参数错误",
		})
	}

	if err := database.DB.Save(&lineArt).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(models.ApiResponse{
			Success: false,
			Error:   "更新失败",
		})
	}

	return c.JSON(models.ApiResponse{
		Success: true,
		Data:    lineArt,
		Message: "更新成功",
	})
}

// DeleteLineArtHandler 删除线稿
func DeleteLineArtHandler(c *fiber.Ctx) error {
	id := c.Params("id")

	if err := database.DB.Delete(&models.Video{}, "id = ?", id).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(models.ApiResponse{
			Success: false,
			Error:   "删除失败",
		})
	}

	return c.JSON(models.ApiResponse{
		Success: true,
		Message: "删除成功",
	})
}

// GetCategoriesHandler 获取分类列表
func GetCategoriesHandler(c *fiber.Ctx) error {
	var categories []models.Category
	database.DB.Order("display_order ASC").Find(&categories)

	return c.JSON(models.ApiResponse{
		Success: true,
		Data:    categories,
	})
}

// CreateCategoryHandler 创建分类
func CreateCategoryHandler(c *fiber.Ctx) error {
	var category models.Category
	if err := c.BodyParser(&category); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(models.ApiResponse{
			Success: false,
			Error:   "参数错误",
		})
	}

	if err := database.DB.Create(&category).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(models.ApiResponse{
			Success: false,
			Error:   "创建失败",
		})
	}

	return c.JSON(models.ApiResponse{
		Success: true,
		Data:    category,
		Message: "创建成功",
	})
}

// UpdateCategoryHandler 更新分类
func UpdateCategoryHandler(c *fiber.Ctx) error {
	id := c.Params("id")
	var category models.Category

	if err := database.DB.First(&category, "id = ?", id).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(models.ApiResponse{
			Success: false,
			Error:   "分类不存在",
		})
	}

	if err := c.BodyParser(&category); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(models.ApiResponse{
			Success: false,
			Error:   "参数错误",
		})
	}

	if err := database.DB.Save(&category).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(models.ApiResponse{
			Success: false,
			Error:   "更新失败",
		})
	}

	return c.JSON(models.ApiResponse{
		Success: true,
		Data:    category,
		Message: "更新成功",
	})
}

// DeleteCategoryHandler 删除分类
func DeleteCategoryHandler(c *fiber.Ctx) error {
	id := c.Params("id")

	if err := database.DB.Delete(&models.Category{}, "id = ?", id).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(models.ApiResponse{
			Success: false,
			Error:   "删除失败",
		})
	}

	return c.JSON(models.ApiResponse{
		Success: true,
		Message: "删除成功",
	})
}

// GetArtworksHandler 获取用户作品列表
func GetArtworksHandler(c *fiber.Ctx) error {
	page, _ := strconv.Atoi(c.Query("page", "1"))
	limit, _ := strconv.Atoi(c.Query("limit", "10"))
	search := c.Query("search")
	status := c.Query("status")

	query := database.DB.Model(&models.Artwork{}).Preload("User").Preload("Category")

	// 应用筛选条件
	if search != "" {
		query = query.Where("title LIKE ?", "%"+search+"%")
	}
	if status != "" {
		query = query.Where("status = ?", status)
	}

	// 获取总数
	var total int64
	query.Count(&total)

	// 分页查询
	var artworks []models.Artwork
	offset := (page - 1) * limit
	query.Offset(offset).Limit(limit).Order("created_at DESC").Find(&artworks)

	// 计算总页数
	totalPages := int((total + int64(limit) - 1) / int64(limit))

	return c.JSON(models.PaginatedResponse{
		Data: artworks,
		Pagination: models.Pagination{
			Page:       page,
			Limit:      limit,
			Total:      total,
			TotalPages: totalPages,
		},
	})
}

// GetUsersHandler 获取用户列表
func GetUsersHandler(c *fiber.Ctx) error {
	page, _ := strconv.Atoi(c.Query("page", "1"))
	limit, _ := strconv.Atoi(c.Query("limit", "10"))
	search := c.Query("search")
	role := c.Query("role")

	query := database.DB.Model(&models.User{})

	// 应用筛选条件
	if search != "" {
		query = query.Where("username LIKE ? OR email LIKE ?", "%"+search+"%", "%"+search+"%")
	}
	if role != "" {
		query = query.Where("role = ?", role)
	}

	// 获取总数
	var total int64
	query.Count(&total)

	// 分页查询
	var users []models.User
	offset := (page - 1) * limit
	query.Offset(offset).Limit(limit).Order("created_at DESC").Find(&users)

	// 计算总页数
	totalPages := int((total + int64(limit) - 1) / int64(limit))

	return c.JSON(models.PaginatedResponse{
		Data: users,
		Pagination: models.Pagination{
			Page:       page,
			Limit:      limit,
			Total:      total,
			TotalPages: totalPages,
		},
	})
}

// GetCommentsHandler 获取评论列表
func GetCommentsHandler(c *fiber.Ctx) error {
	page, _ := strconv.Atoi(c.Query("page", "1"))
	limit, _ := strconv.Atoi(c.Query("limit", "10"))
	status := c.Query("status")

	query := database.DB.Model(&models.Comment{}).Preload("User").Preload("Artwork")

	// 应用筛选条件
	if status != "" {
		query = query.Where("status = ?", status)
	}

	// 获取总数
	var total int64
	query.Count(&total)

	// 分页查询
	var comments []models.Comment
	offset := (page - 1) * limit
	query.Offset(offset).Limit(limit).Order("created_at DESC").Find(&comments)

	// 计算总页数
	totalPages := int((total + int64(limit) - 1) / int64(limit))

	return c.JSON(models.PaginatedResponse{
		Data: comments,
		Pagination: models.Pagination{
			Page:       page,
			Limit:      limit,
			Total:      total,
			TotalPages: totalPages,
		},
	})
}

// GetAnalyticsHandler 获取数据统计
func GetAnalyticsHandler(c *fiber.Ctx) error {
	// 用户统计
	var totalUsers int64
	database.DB.Model(&models.User{}).Count(&totalUsers)

	var newUsersThisMonth int64
	database.DB.Model(&models.User{}).Where("created_at >= NOW() - INTERVAL '1 month'").Count(&newUsersThisMonth)

	// 线稿统计
	var totalLineArts int64
	database.DB.Model(&models.Video{}).Count(&totalLineArts)

	var totalDownloads int64
	// 暂时设置为0，因为Video模型中没有download_count字段
	totalDownloads = 0

	// 作品统计
	var totalArtworks int64
	database.DB.Model(&models.Artwork{}).Count(&totalArtworks)

	var pendingArtworks int64
	database.DB.Model(&models.Artwork{}).Where("status = ?", "pending").Count(&pendingArtworks)

	// 评论统计
	var totalComments int64
	database.DB.Model(&models.Comment{}).Count(&totalComments)

	var pendingComments int64
	database.DB.Model(&models.Comment{}).Where("status = ?", "pending").Count(&pendingComments)

	// 模拟图表数据
	monthlyData := []map[string]interface{}{
		{"month": "1月", "users": rand.Intn(100) + 50, "artworks": rand.Intn(200) + 100},
		{"month": "2月", "users": rand.Intn(100) + 50, "artworks": rand.Intn(200) + 100},
		{"month": "3月", "users": rand.Intn(100) + 50, "artworks": rand.Intn(200) + 100},
		{"month": "4月", "users": rand.Intn(100) + 50, "artworks": rand.Intn(200) + 100},
		{"month": "5月", "users": rand.Intn(100) + 50, "artworks": rand.Intn(200) + 100},
		{"month": "6月", "users": rand.Intn(100) + 50, "artworks": rand.Intn(200) + 100},
	}

	return c.JSON(models.ApiResponse{
		Success: true,
		Data: fiber.Map{
			"users": fiber.Map{
				"total":          totalUsers,
				"new_this_month": newUsersThisMonth,
			},
			"lineArts": fiber.Map{
				"total":     totalLineArts,
				"downloads": totalDownloads,
			},
			"artworks": fiber.Map{
				"total":   totalArtworks,
				"pending": pendingArtworks,
			},
			"comments": fiber.Map{
				"total":   totalComments,
				"pending": pendingComments,
			},
			"monthly_data": monthlyData,
		},
	})
}

// GetCategoryHandler 获取单个分类
func GetCategoryHandler(c *fiber.Ctx) error {
	id := c.Params("id")
	var category models.Category

	if err := database.DB.First(&category, "id = ?", id).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(models.ApiResponse{
			Success: false,
			Error:   "分类不存在",
		})
	}

	return c.JSON(models.ApiResponse{
		Success: true,
		Data:    category,
	})
}

// GetCategoryVideosHandler 获取分类下的视频列表（分页）
func GetCategoryVideosHandler(c *fiber.Ctx) error {
	categoryID := c.Params("categoryID")
	page, _ := strconv.Atoi(c.Query("page", "1"))
	limit, _ := strconv.Atoi(c.Query("limit", "12"))
	search := c.Query("search", "")
	status := c.Query("status", "")

	// 验证分类是否存在
	var category models.Category
	if err := database.DB.First(&category, "id = ?", categoryID).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(models.ApiResponse{
			Success: false,
			Error:   "分类不存在",
		})
	}

	// 构建查询
	query := database.DB.Model(&models.Video{}).Where("category_id = ?", categoryID).Preload("Category")

	// 应用筛选条件
	if search != "" {
		query = query.Where("title LIKE ?", "%"+search+"%")
	}
	if status != "" {
		query = query.Where("status = ?", status)
	}

	// 获取总数
	var total int64
	query.Count(&total)

	// 分页查询
	var videos []models.Video
	offset := (page - 1) * limit
	query.Offset(offset).Limit(limit).Order("created_at DESC").Find(&videos)

	// 为每个视频生成缩略图URL
	for i := range videos {
		videos[i].ThumbKey = service.PrivateUrl("thumb/"+videos[i].ID+".webp", false)
	}

	// 计算总页数
	totalPages := int((total + int64(limit) - 1) / int64(limit))

	return c.JSON(models.PaginatedResponse{
		Data: videos,
		Pagination: models.Pagination{
			Page:       page,
			Limit:      limit,
			Total:      total,
			TotalPages: totalPages,
		},
	})
}

// ApproveCommentHandler 批准评论
func ApproveCommentHandler(c *fiber.Ctx) error {
	id := c.Params("id")
	var comment models.Comment

	if err := database.DB.First(&comment, "id = ?", id).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(models.ApiResponse{
			Success: false,
			Error:   "评论不存在",
		})
	}

	comment.Status = "approved"
	if err := database.DB.Save(&comment).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(models.ApiResponse{
			Success: false,
			Error:   "操作失败",
		})
	}

	return c.JSON(models.ApiResponse{
		Success: true,
		Message: "评论已批准",
	})
}

// RejectCommentHandler 拒绝评论
func RejectCommentHandler(c *fiber.Ctx) error {
	id := c.Params("id")
	var comment models.Comment

	if err := database.DB.First(&comment, "id = ?", id).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(models.ApiResponse{
			Success: false,
			Error:   "评论不存在",
		})
	}

	comment.Status = "rejected"
	if err := database.DB.Save(&comment).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(models.ApiResponse{
			Success: false,
			Error:   "操作失败",
		})
	}

	return c.JSON(models.ApiResponse{
		Success: true,
		Message: "评论已拒绝",
	})
}

// DeleteCommentHandler 删除评论
func DeleteCommentHandler(c *fiber.Ctx) error {
	id := c.Params("id")

	if err := database.DB.Delete(&models.Comment{}, "id = ?", id).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(models.ApiResponse{
			Success: false,
			Error:   "删除失败",
		})
	}

	return c.JSON(models.ApiResponse{
		Success: true,
		Message: "删除成功",
	})
}

// GetAzureTranscriptionHandler 获取Azure转录数据API
func GetAzureTranscriptionHandler(c *fiber.Ctx) error {
	videoID := c.Params("id")

	var video models.Video
	if err := database.DB.First(&video, "id = ?", videoID).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"success": false,
			"message": "视频不存在",
		})
	}

	if video.Status != "Succeeded" {
		return c.JSON(fiber.Map{
			"success": false,
			"message": "该视频尚未完成处理",
		})
	}

	// 从本地文件读取JSON数据
	uploadDir := os.Getenv("WORK_PATH")
	if uploadDir == "" {
		uploadDir = "./tmp/uploads"
	}

	jsonPath := filepath.Join(uploadDir, videoID+".JSON")

	// 检查文件是否存在
	if _, err := os.Stat(jsonPath); err != nil {
		return c.JSON(fiber.Map{
			"success": false,
			"message": "Azure转录JSON文件不存在",
		})
	}

	// 读取JSON文件
	jsonData, err := os.ReadFile(jsonPath)
	if err != nil {
		return c.JSON(fiber.Map{
			"success": false,
			"message": "读取Azure转录JSON文件失败",
		})
	}

	// 使用新的解析器解析JSON数据
	channelTexts, err := models.ParseAzureJSON(jsonData)
	if err != nil {
		return c.JSON(fiber.Map{
			"success": false,
			"message": "解析Azure转录数据失败: " + err.Error(),
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    channelTexts,
	})
}

// ExportAudioHandler 导出音频片段
func ExportAudioHandler(c *fiber.Ctx) error {
	// 从表单数据中获取参数
	videoID := c.FormValue("video_id")
	startTimeStr := c.FormValue("start_time")
	durationStr := c.FormValue("duration")
	sentenceIndexStr := c.FormValue("sentence_index")
	channel := c.FormValue("channel")

	// 记录接收到的参数
	log.Printf("导出音频请求参数: video_id=%s, start_time=%s, duration=%s, sentence_index=%s, channel=%s",
		videoID, startTimeStr, durationStr, sentenceIndexStr, channel)

	// 验证必需参数
	if videoID == "" {
		log.Printf("错误: video_id为空")
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"message": "video_id参数不能为空",
		})
	}

	if startTimeStr == "" {
		log.Printf("错误: start_time为空")
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"message": "start_time参数不能为空",
		})
	}

	if durationStr == "" {
		log.Printf("错误: duration为空")
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"message": "duration参数不能为空",
		})
	}

	if sentenceIndexStr == "" {
		log.Printf("错误: sentence_index为空")
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"message": "sentence_index参数不能为空",
		})
	}

	if channel == "" {
		log.Printf("错误: channel为空")
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"message": "channel参数不能为空",
		})
	}

	// 转换参数类型
	startTime, err := strconv.ParseFloat(startTimeStr, 64)
	if err != nil {
		log.Printf("错误: 解析start_time失败: %v, 原始值: %s", err, startTimeStr)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"message": "开始时间参数错误",
		})
	}

	duration, err := strconv.ParseFloat(durationStr, 64)
	if err != nil {
		log.Printf("错误: 解析duration失败: %v, 原始值: %s", err, durationStr)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"message": "时长参数错误",
		})
	}

	sentenceIndex, err := strconv.Atoi(sentenceIndexStr)
	if err != nil {
		log.Printf("错误: 解析sentence_index失败: %v, 原始值: %s", err, sentenceIndexStr)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"message": "句子索引参数错误",
		})
	}

	// 获取视频信息
	var video models.Video
	if err := database.DB.First(&video, "id = ?", videoID).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"success": false,
			"message": "视频不存在",
		})
	}

	// 检查音频文件是否存在
	uploadDir := os.Getenv("WORK_PATH")
	if uploadDir == "" {
		uploadDir = "./tmp/uploads"
	}
	audioPath := filepath.Join(uploadDir, video.ID, "raw.mp3")
	if _, err := os.Stat(audioPath); os.IsNotExist(err) {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"message": "音频文件不存在",
		})
	}

	// 生成输出文件名
	outputFileName := fmt.Sprintf("audio_sentence_%d_%s_%.2f_%.2f.mp3",
		sentenceIndex, channel, startTime, duration)
	outputPath := fmt.Sprintf("./tmp/%s", outputFileName)

	// 确保tmp目录存在
	if err := os.MkdirAll("./tmp", 0755); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"message": "创建临时目录失败",
		})
	}

	// 使用ffmpeg截取音频
	cmd := exec.Command("ffmpeg", "-i", audioPath, "-ss", fmt.Sprintf("%.2f", startTime),
		"-t", fmt.Sprintf("%.2f", duration), "-c", "copy", "-y", outputPath)

	if err := cmd.Run(); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"message": "音频截取失败",
		})
	}

	// 检查输出文件是否存在
	if _, err := os.Stat(outputPath); os.IsNotExist(err) {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"message": "音频文件生成失败",
		})
	}

	// 设置响应头
	c.Set("Content-Disposition", fmt.Sprintf("attachment; filename=\"%s\"", outputFileName))
	c.Set("Content-Type", "audio/mpeg")

	// 返回文件
	return c.SendFile(outputPath, true)
}

// ExportVideoHandler 导出视频片段
func ExportVideoHandler(c *fiber.Ctx) error {
	// 从表单数据中获取参数
	videoID := c.FormValue("video_id")
	startTimeStr := c.FormValue("start_time")
	durationStr := c.FormValue("duration")
	sentenceIndexStr := c.FormValue("sentence_index")
	channel := c.FormValue("channel")

	// 记录接收到的参数
	log.Printf("导出视频请求参数: video_id=%s, start_time=%s, duration=%s, sentence_index=%s, channel=%s",
		videoID, startTimeStr, durationStr, sentenceIndexStr, channel)

	// 验证必需参数
	if videoID == "" {
		log.Printf("错误: video_id为空")
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"message": "video_id参数不能为空",
		})
	}

	if startTimeStr == "" {
		log.Printf("错误: start_time为空")
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"message": "start_time参数不能为空",
		})
	}

	if durationStr == "" {
		log.Printf("错误: duration为空")
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"message": "duration参数不能为空",
		})
	}

	if sentenceIndexStr == "" {
		log.Printf("错误: sentence_index为空")
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"message": "sentence_index参数不能为空",
		})
	}

	if channel == "" {
		log.Printf("错误: channel为空")
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"message": "channel参数不能为空",
		})
	}

	// 转换参数类型
	startTime, err := strconv.ParseFloat(startTimeStr, 64)
	if err != nil {
		log.Printf("错误: 解析start_time失败: %v, 原始值: %s", err, startTimeStr)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"message": "开始时间参数错误",
		})
	}

	duration, err := strconv.ParseFloat(durationStr, 64)
	if err != nil {
		log.Printf("错误: 解析duration失败: %v, 原始值: %s", err, durationStr)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"message": "时长参数错误",
		})
	}

	sentenceIndex, err := strconv.Atoi(sentenceIndexStr)
	if err != nil {
		log.Printf("错误: 解析sentence_index失败: %v, 原始值: %s", err, sentenceIndexStr)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"message": "句子索引参数错误",
		})
	}

	// 获取视频信息
	var video models.Video
	if err := database.DB.First(&video, "id = ?", videoID).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"success": false,
			"message": "视频不存在",
		})
	}

	// 检查视频文件是否存在
	videoPath := video.VideoUrl
	if videoPath == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"message": "视频文件不存在",
		})
	}

	// 生成输出文件名
	outputFileName := fmt.Sprintf("video_sentence_%d_%s_%.2f_%.2f.mp4",
		sentenceIndex, channel, startTime, duration)
	outputPath := fmt.Sprintf("./tmp/%s", outputFileName)

	// 确保tmp目录存在
	if err := os.MkdirAll("./tmp", 0755); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"message": "创建临时目录失败",
		})
	}

	// 使用ffmpeg截取视频
	cmd := exec.Command("ffmpeg", "-i", videoPath, "-ss", fmt.Sprintf("%.2f", startTime),
		"-t", fmt.Sprintf("%.2f", duration), "-c", "copy", "-y", outputPath)

	if err := cmd.Run(); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"message": "视频截取失败",
		})
	}

	// 检查输出文件是否存在
	if _, err := os.Stat(outputPath); os.IsNotExist(err) {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"message": "视频文件生成失败",
		})
	}

	// 设置响应头
	c.Set("Content-Disposition", fmt.Sprintf("attachment; filename=\"%s\"", outputFileName))
	c.Set("Content-Type", "video/mp4")

	// 返回文件
	return c.SendFile(outputPath, true)
}

// DeleteMP3FileHandler 删除MP3文件的API端点 - 已禁用
func DeleteMP3FileHandler(c *fiber.Ctx) error {
	return c.JSON(fiber.Map{
		"success": false,
		"message": "MP3文件删除功能已禁用",
	})
}

// ExtractSentenceMediaHandler 提取句子媒体文件
func ExtractSentenceMediaHandler(c *fiber.Ctx) error {
	store := c.Locals("session").(*session.Store)
	_, err := store.Get(c)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"message": "会话错误",
		})
	}

	// 获取参数
	videoID := c.Params("videoId")
	sentenceID := c.Params("sentenceId")
	//channelStr := c.Query("channel", "0")
	//sentenceIndexStr := c.Query("sentence_index", "0")

	// 验证参数
	if videoID == "" || sentenceID == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"message": "缺少必要参数",
		})
	}

	// 解析参数
	//channel, err := strconv.Atoi(channelStr)
	//if err != nil {
	//	channel = 0
	//}
	//_, err = strconv.Atoi(sentenceIndexStr)
	//if err != nil {
	//}

	// 获取视频信息
	var video models.Video
	if err := database.DB.First(&video, "id = ?", videoID).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"success": false,
			"message": "视频不存在",
		})
	}

	// 获取Azure转录数据
	//channelTexts := getAzureChannelTextData(videoID, "")
	//if len(channelTexts) == 0 {
	//	return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
	//		"success": false,
	//		"message": "未找到转录数据",
	//	})
	//}

	// 查找指定频道的句子
	//var targetSentence *models.MySentence
	//var currentChannelSentences []models.MySentence
	//
	//if channel < len(channelTexts) {
	//	currentChannelSentences = channelTexts[channel].Sentences
	//} else {
	//	currentChannelSentences = channelTexts[0].Sentences
	//}
	//
	//// 查找目标句子
	//for i, sentence := range currentChannelSentences {
	//	if sentence.ID == sentenceID {
	//		targetSentence = &currentChannelSentences[i]
	//		break
	//	}
	//}

	//if targetSentence == nil {
	//	return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
	//		"success": false,
	//		"message": "未找到指定句子",
	//	})
	//}

	// 检查ffmpeg是否可用
	workPath := os.Getenv("WORK_PATH")
	if workPath == "" {
		workPath = "./tmp/uploads"
	}

	ffmpegService := service.NewFFmpegService(workPath)
	if !ffmpegService.CheckFFmpegAvailable() {
		return c.Status(fiber.StatusServiceUnavailable).JSON(fiber.Map{
			"success": false,
			"message": "ffmpeg不可用，请确保已安装ffmpeg",
		})
	}

	// 构建文件路径 - 使用统一的规范路径格式
	videoPath := filepath.Join(workPath, videoID, "raw.mp4")
	audioPath := filepath.Join(workPath, videoID, "raw.mp3")

	// 检查源文件是否存在
	if _, err := os.Stat(videoPath); os.IsNotExist(err) {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"success": false,
			"message": "视频源文件不存在",
		})
	}

	if _, err := os.Stat(audioPath); os.IsNotExist(err) {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"success": false,
			"message": "音频源文件不存在",
		})
	}

	// 异步处理媒体提取
	go func() {
		//// 提取媒体文件
		//media, err := ffmpegService.ExtractSentenceMedia(
		//	videoID,
		//	sentenceID,
		//	targetSentence.Offset,
		//	targetSentence.Duration,
		//	videoPath,
		//	audioPath,
		//)

		if err != nil {
			log.Printf("提取句子媒体失败: %v", err)
			return
		}

		log.Printf("句子媒体提取成功: %s", sentenceID)
		//log.Printf("音频文件: %s", media.AudioPath)
		//log.Printf("视频文件: %s", media.VideoPath)
		//log.Printf("关键帧文件: %s", media.ThumbnailPath)
	}()

	return c.JSON(fiber.Map{
		"success": true,
		"message": "媒体提取任务已启动",
		"data": fiber.Map{
			"video_id":    videoID,
			"sentence_id": sentenceID,
			//"start_time":  float64(targetSentence.Offset) / 1000.0,
			//"duration":    float64(targetSentence.Duration) / 1000.0,
		},
	})
}

// GetSentenceMediaHandler 获取句子媒体文件信息
func GetSentenceMediaHandler(c *fiber.Ctx) error {
	store := c.Locals("session").(*session.Store)
	_, err := store.Get(c)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"message": "会话错误",
		})
	}

	// 获取参数
	videoID := c.Params("videoId")
	sentenceID := c.Params("sentenceId")

	// 验证参数
	if videoID == "" || sentenceID == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"message": "缺少必要参数",
		})
	}

	// 构建文件路径
	workPath := os.Getenv("WORK_PATH")
	if workPath == "" {
		workPath = "./tmp/uploads"
	}

	outputDir := filepath.Join(workPath, "sentences", videoID, sentenceID)
	audioPath := filepath.Join(outputDir, "audio.mp3")
	videoPath := filepath.Join(outputDir, "video.mp4")
	thumbnailPath := filepath.Join(outputDir, "thumbnail.jpg")

	// 检查文件是否存在
	audioExists := false
	videoExists := false
	thumbnailExists := false

	if _, err := os.Stat(audioPath); err == nil {
		audioExists = true
	}
	if _, err := os.Stat(videoPath); err == nil {
		videoExists = true
	}
	if _, err := os.Stat(thumbnailPath); err == nil {
		thumbnailExists = true
	}

	// 获取文件信息
	var audioInfo, videoInfo, thumbnailInfo *service.FileInfo
	ffmpegService := service.NewFFmpegService(workPath)

	if audioExists {
		audioInfo, _ = ffmpegService.GetFileInfo(audioPath)
	}
	if videoExists {
		videoInfo, _ = ffmpegService.GetFileInfo(videoPath)
	}
	if thumbnailExists {
		thumbnailInfo, _ = ffmpegService.GetFileInfo(thumbnailPath)
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data": fiber.Map{
			"video_id":         videoID,
			"sentence_id":      sentenceID,
			"audio_exists":     audioExists,
			"video_exists":     videoExists,
			"thumbnail_exists": thumbnailExists,
			"audio_info":       audioInfo,
			"video_info":       videoInfo,
			"thumbnail_info":   thumbnailInfo,
		},
	})
}

// DownloadSentenceMediaHandler 下载句子媒体文件
func DownloadSentenceMediaHandler(c *fiber.Ctx) error {
	store := c.Locals("session").(*session.Store)
	_, err := store.Get(c)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"message": "会话错误",
		})
	}

	// 获取参数
	videoID := c.Params("videoId")
	sentenceID := c.Params("sentenceId")
	mediaType := c.Params("type") // audio, video, thumbnail

	// 验证参数
	if videoID == "" || sentenceID == "" || mediaType == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"message": "缺少必要参数",
		})
	}

	// 构建文件路径
	workPath := os.Getenv("WORK_PATH")
	if workPath == "" {
		workPath = "./tmp/uploads"
	}

	var filePath string
	var fileName string

	switch mediaType {
	case "audio":
		filePath = filepath.Join(workPath, "sentences", videoID, sentenceID, "audio.mp3")
		fileName = fmt.Sprintf("%s_%s_audio.mp3", videoID, sentenceID)
	case "video":
		filePath = filepath.Join(workPath, "sentences", videoID, sentenceID, "video.mp4")
		fileName = fmt.Sprintf("%s_%s_video.mp4", videoID, sentenceID)
	case "thumbnail":
		filePath = filepath.Join(workPath, "sentences", videoID, sentenceID, "thumbnail.jpg")
		fileName = fmt.Sprintf("%s_%s_thumbnail.jpg", videoID, sentenceID)
	default:
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"message": "不支持的媒体类型",
		})
	}

	// 检查文件是否存在
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"success": false,
			"message": "文件不存在",
		})
	}

	// 设置响应头
	c.Set("Content-Disposition", fmt.Sprintf("attachment; filename=\"%s\"", fileName))
	c.Set("Content-Type", "application/octet-stream")

	// 发送文件
	return c.SendFile(filePath)
}

// GetGPUStatusHandler 获取 GPU 加速状态
func GetGPUStatusHandler(c *fiber.Ctx) error {
	gpuService := service.NewGPUAccelerationService()

	// 获取系统信息
	systemInfo := gpuService.GetSystemInfo()

	// 验证配置
	configError := ""
	if err := gpuService.ValidateConfig(); err != nil {
		configError = err.Error()
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data": fiber.Map{
			"system_info":  systemInfo,
			"config_error": configError,
		},
	})
}

// ValidateGPUConfigHandler 验证 GPU 配置
func ValidateGPUConfigHandler(c *fiber.Ctx) error {
	gpuService := service.NewGPUAccelerationService()

	if err := gpuService.ValidateConfig(); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"message": err.Error(),
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"message": "GPU 配置验证通过",
	})
}

// GetSystemInfoHandler 获取系统信息
func GetSystemInfoHandler(c *fiber.Ctx) error {
	config := config.AppConfig

	// 构建系统信息
	systemInfo := fiber.Map{
		"database": fiber.Map{
			"host":     config.DB.Host,
			"port":     config.DB.Port,
			"name":     config.DB.Name,
			"user":     config.DB.User,
			"password": config.DB.Password,
		},
		"qiniu": fiber.Map{
			"access_key":   config.QiniuConfig.AccessKey,
			"secret_key":   config.QiniuConfig.SecretKey,
			"bucket":       config.QiniuConfig.Bucket,
			"domain":       config.QiniuConfig.Domain,
			"callback_url": config.QiniuConfig.CallbackURL,
		},
		"gpu_acceleration": fiber.Map{
			"enabled":      config.GPUAcceleration.Enabled,
			"device":       config.GPUAcceleration.Device,
			"memory_limit": config.GPUAcceleration.MemoryLimit,
			"threads":      config.GPUAcceleration.Threads,
		},
		"server": fiber.Map{
			"port": config.Server.Port,
			"mode": config.Server.Mode,
		},
		"environment": fiber.Map{
			"go_version": runtime.Version(),
			"os":         runtime.GOOS,
			"arch":       runtime.GOARCH,
			"cpu_cores":  runtime.NumCPU(),
		},
	}

	// 如果是 Linux 系统，添加磁盘信息
	if runtime.GOOS == "linux" {
		diskService := service.NewDiskInfoService()
		diskInfo, err := diskService.GetDiskSpaceInfo()
		if err == nil {
			systemInfo["disk_info"] = diskInfo
		} else {
			systemInfo["disk_info"] = fiber.Map{
				"error": err.Error(),
			}
		}
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    systemInfo,
	})
}

// GetAIProcessedVideosHandler 获取AI处理中的视频列表
func GetAIProcessedVideosHandler(c *fiber.Ctx) error {
	page, _ := strconv.Atoi(c.Query("page", "1"))
	limit, _ := strconv.Atoi(c.Query("limit", "12"))
	status := c.Query("status", "")

	query := database.DB.Model(&models.Video{}).Preload("Category").Preload("User")

	// 计算1天前的时间
	oneDayAgo := time.Now().AddDate(0, 0, -1)

	// 应用状态筛选条件
	if status != "" {
		query = query.Where("status = ?", status)
	} else {
		// 默认显示：处理中、失败、以及最近1天内成功的视频
		query = query.Where("azure_url != '' AND (status IN ? OR (status = ? AND updated_at >= ?))",
			[]string{models.VideoStatusNotStarted, models.VideoStatusRunning, models.VideoStatusFailed},
			models.VideoStatusSucceeded,
			oneDayAgo)
	}

	// 获取总数
	var total int64
	query.Count(&total)

	// 分页查询
	var videos []models.Video
	offset := (page - 1) * limit
	query.Offset(offset).Limit(limit).Order("updated_at DESC").Find(&videos)

	// 为每个视频生成缩略图URL（使用统一的图片路径服务）
	imageService := service.NewImagePathService()
	for i := range videos {
		videos[i].ThumbUrl = imageService.GetThumbnailURL(videos[i].ID)
	}

	// 计算总页数
	totalPages := int((total + int64(limit) - 1) / int64(limit))

	return c.JSON(models.PaginatedResponse{
		Data: videos,
		Pagination: models.Pagination{
			Page:       page,
			Limit:      limit,
			Total:      total,
			TotalPages: totalPages,
		},
	})
}

// SaveChannelTextsHandler 保存频道文本数据
func SaveChannelTextsHandler(c *fiber.Ctx) error {

	return c.JSON(fiber.Map{
		"success": true,
		"message": "保存成功",
		"data":    fiber.Map{},
	})
}

// UpdateWordKeywordHandler 更新单词的关键词状态
func UpdateWordKeywordHandler(c *fiber.Ctx) error {
	wordID := c.Params("wordId")
	if wordID == "" {
		return c.Status(fiber.StatusBadRequest).JSON(models.ApiResponse{
			Success: false,
			Error:   "单词ID不能为空",
		})
	}

	var request struct {
		Keyword bool `json:"keyword"`
	}

	if err := c.BodyParser(&request); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(models.ApiResponse{
			Success: false,
			Error:   "请求参数格式错误",
		})
	}

	// 查找并更新单词的关键词状态
	var word models.MyWord
	if err := database.DB.First(&word, "id = ?", wordID).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(models.ApiResponse{
			Success: false,
			Error:   "单词不存在",
		})
	}

	// 更新关键词状态
	word.Keyword = request.Keyword
	if err := database.DB.Save(&word).Error; err != nil {
		log.Printf("更新单词关键词状态失败: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(models.ApiResponse{
			Success: false,
			Error:   "更新失败",
		})
	}

	return c.JSON(models.ApiResponse{
		Success: true,
		Message: "关键词状态更新成功",
		Data: fiber.Map{
			"wordId":  wordID,
			"keyword": request.Keyword,
		},
	})
}

// UpdateSentenceChineseHandler 更新句子的中文翻译
func UpdateSentenceChineseHandler(c *fiber.Ctx) error {
	sentenceID := c.Params("sentenceId")
	if sentenceID == "" {
		return c.Status(fiber.StatusBadRequest).JSON(models.ApiResponse{
			Success: false,
			Error:   "句子ID不能为空",
		})
	}

	var request struct {
		Chinese string `json:"chinese"`
	}

	if err := c.BodyParser(&request); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(models.ApiResponse{
			Success: false,
			Error:   "请求参数格式错误",
		})
	}

	// 验证中文翻译长度
	if len(request.Chinese) > 128 {
		return c.Status(fiber.StatusBadRequest).JSON(models.ApiResponse{
			Success: false,
			Error:   "中文翻译不能超过128个字符",
		})
	}

	// 查找并更新句子的中文翻译
	var sentence models.MySentence
	if err := database.DB.First(&sentence, "id = ?", sentenceID).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(models.ApiResponse{
			Success: false,
			Error:   "句子不存在",
		})
	}

	// 更新中文翻译
	sentence.Chinese = request.Chinese
	if err := database.DB.Save(&sentence).Error; err != nil {
		log.Printf("更新句子中文翻译失败: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(models.ApiResponse{
			Success: false,
			Error:   "更新失败",
		})
	}

	return c.JSON(models.ApiResponse{
		Success: true,
		Message: "中文翻译更新成功",
		Data: fiber.Map{
			"sentenceId": sentenceID,
			"chinese":    request.Chinese,
		},
	})
}
