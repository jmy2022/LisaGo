package handlers

import (
	"LisaGo/internal/database"
	"LisaGo/internal/models"
	"LisaGo/internal/service"
	"LisaGo/internal/utils"
	"encoding/json"
	"fmt"
	"log"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/session"
	"github.com/unknwon/paginater"
)

// DashboardHandler 仪表板页面处理器
func DashboardHandler(c *fiber.Ctx) error {
	store := c.Locals("session").(*session.Store)
	sess, err := store.Get(c)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"message": "会话错误",
		})
	}
	userName := sess.Get("user_name").(string)
	log.Println("Rendering about page with template: dashboard.tmpl")

	// 设置UTF-8编码的Content-Type
	//c.Set("Content-Type", "text/html; charset=utf-8")
	return c.Render("dashboard", fiber.Map{
		"title":    "仪表板 - AndyColoring 管理后台",
		"userName": userName,
		"page":     "dashboard",
	})
}

// DeleteLineArtPageHandler 删除线稿页面处理器
func DeleteLineArtPageHandler(c *fiber.Ctx) error {
	id := c.Params("id")

	// 删除线稿
	if err := database.DB.Delete(&models.Video{}, "id = ?", id).Error; err != nil {
		// 删除失败，重定向回列表页面并显示错误
		return c.Redirect("/admin/line-arts?error=删除失败")
	}

	// 删除成功，重定向回列表页面
	return c.Redirect("/admin/line-arts?success=删除成功")
}

// LineArtsPageHandler 线稿管理页面处理器
func LineArtsPageHandler(c *fiber.Ctx) error {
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
	categoryID := c.Query("category", "")
	difficulty := c.Query("difficulty", "")
	view := c.Query("view", "grid") // grid, list
	page, _ := strconv.Atoi(c.Query("page", "1"))
	limit := 12

	// 获取消息参数
	success := c.Query("success", "")
	error := c.Query("error", "")

	// 构建查询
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

	// 为每个 lineArt 生成缩略图URL（使用统一的图片路径服务）
	imageService := service.NewImagePathService()
	for i := range lineArts {
		lineArts[i].ThumbUrl = imageService.GetLineArtThumbnailURL(lineArts[i].ID)
	}

	// 计算总页数
	totalPages := int((total + int64(limit) - 1) / int64(limit))

	// 获取分类数据用于筛选
	var categories []models.Category
	database.DB.Where("is_active = ?", true).Order("display_order ASC").Find(&categories)

	// 构建视图切换URL
	var filterURLs = make(map[string]string)

	// 视图切换URL
	gridParams := url.Values{}
	listParams := url.Values{}
	if categoryID != "" {
		gridParams.Set("category", categoryID)
		listParams.Set("category", categoryID)
	}
	if difficulty != "" {
		gridParams.Set("difficulty", difficulty)
		listParams.Set("difficulty", difficulty)
	}

	gridParams.Set("view", "grid")
	listParams.Set("view", "list")

	filterURLs["view_grid"] = "/admin/line-arts?" + gridParams.Encode()
	filterURLs["view_list"] = "/admin/line-arts?" + listParams.Encode()
	filterURLs["clear"] = "/admin/line-arts"

	// 使用原有的分页器
	p := paginater.New(int(total), limit, page, 3)

	log.Println("Rendering line arts page with template: line_arts.tmpl")

	return c.Render("line_arts", fiber.Map{
		"title":       "线稿管理 - AndyColoring 管理后台",
		"userName":    userName,
		"page":        "line_arts",
		"lineArts":    lineArts,
		"categories":  categories,
		"filterURLs":  filterURLs,
		"Page":        p,
		"currentPage": page,
		"totalPages":  totalPages,
		"total":       total,
		"view":        view,
		"categoryID":  categoryID,
		"difficulty":  difficulty,
		"limit":       limit,
		"hasNextPage": page < totalPages,
		"hasPrevPage": page > 1,
		"nextPage":    page + 1,
		"prevPage":    page - 1,
		"success":     success,
		"error":       error,
	})
}

// 添加线稿页面
//func AddLineArtPageHandler(c *fiber.Ctx) error {
//	store := c.Locals("session").(*session.Store)
//	sess, err := store.Get(c)
//	if err != nil {
//		return c.Status(fiber.StatusInternalServerError).SendString("会话错误")
//	}
//	userId := sess.Get("user_id").(string)
//	userName := sess.Get("user_name").(string)
//	token := qiniu.GetQiniuUploadToken(userId)
//	return c.Render("add_line_art", fiber.Map{
//		"title":    "添加线稿 - AndyColoring 管理后台",
//		"userName": userName,
//		"Token":    token,
//		"userId":   userId,
//		"page":     "add_line_art",
//	})
//}

// CategoriesPageHandler 分类管理页面处理器
func CategoriesPageHandler(c *fiber.Ctx) error {
	store := c.Locals("session").(*session.Store)
	sess, err := store.Get(c)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"message": "会话错误",
		})
	}
	userName := sess.Get("user_name").(string)

	// 获取分类数据
	var categories []models.Category
	database.DB.Order("display_order ASC, created_at ASC").Find(&categories)

	log.Println("Rendering categories page with template: categories.tmpl")
	// 使用原有的分页器
	p := paginater.New(int(30), 12, 5, 3)

	return c.Render("categories", fiber.Map{
		"title":      "分类管理 - AndyColoring 管理后台",
		"userName":   userName,
		"page":       "categories",
		"Page":       p,
		"categories": categories,
	})
}

// UsersPageHandler 用户管理页面处理器
func UsersPageHandler(c *fiber.Ctx) error {
	store := c.Locals("session").(*session.Store)
	sess, err := store.Get(c)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"message": "会话错误",
		})
	}
	userName := sess.Get("user_name").(string)
	log.Println("Rendering about page with template: users.tmpl")
	// 设置UTF-8编码的Content-Type
	//c.Set("Content-Type", "text/html; charset=utf-8")
	return c.Render("users", fiber.Map{
		"title":    "用户管理 - AndyColoring 管理后台",
		"userName": userName,
		"page":     "users",
	})
}

// GPUAccelerationPageHandler GPU 加速页面处理器
func GPUAccelerationPageHandler(c *fiber.Ctx) error {
	store := c.Locals("session").(*session.Store)
	sess, err := store.Get(c)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"message": "会话错误",
		})
	}
	userName := sess.Get("user_name").(string)
	log.Println("Rendering GPU acceleration page with template: gpu_acceleration.tmpl")
	return c.Render("gpu_acceleration", fiber.Map{
		"title":    "GPU 加速管理 - AndyColoring 管理后台",
		"userName": userName,
		"page":     "gpu_acceleration",
	})
}

// AnalyticsPageHandler 数据统计页面处理器
func AnalyticsPageHandler(c *fiber.Ctx) error {
	store := c.Locals("session").(*session.Store)
	sess, err := store.Get(c)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"message": "会话错误",
		})
	}
	userName := sess.Get("user_name").(string)
	log.Println("Rendering about page with template: analytics.tmpl")
	// 设置UTF-8编码的Content-Type
	//c.Set("Content-Type", "text/html; charset=utf-8")
	return c.Render("analytics", fiber.Map{
		"title":    "数据统计 - AndyColoring 管理后台",
		"userName": userName,
		"page":     "analytics",
	})
}

// saveChannelTextsToVideo 将转录数据保存到Video模型的JSONB字段
func saveChannelTextsToVideo(videoID string, channelTexts []models.ChannelText) error {
	// 将ChannelTexts序列化为JSON字符串
	jsonData, err := json.Marshal(channelTexts)
	if err != nil {
		return fmt.Errorf("序列化转录数据失败: %v", err)
	}

	// 直接更新数据库中的JSONB字段
	err = database.DB.Model(&models.Video{}).
		Where("id = ?", videoID).
		Update("channel_texts", string(jsonData)).Error
	if err != nil {
		return fmt.Errorf("保存转录数据到Video模型失败: %v", err)
	}

	log.Printf("成功将转录数据保存到Video模型 %s 的JSONB字段", videoID)
	return nil
}

// CategoriesVideoPageHandler 分类视频管理页面处理器
func CategoriesVideoPageHandler(c *fiber.Ctx) error {
	store := c.Locals("session").(*session.Store)
	sess, err := store.Get(c)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"message": "会话错误",
		})
	}
	userName := sess.Get("user_name").(string)
	categoriesID := c.Params("categoriesID")

	// 获取查询参数
	page, _ := strconv.Atoi(c.Query("page", "1"))
	limit := 12
	search := c.Query("search", "")
	status := c.Query("status", "")

	var category models.Category

	if err := database.DB.First(&category, "id = ?", categoriesID).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(models.ApiResponse{
			Success: false,
			Error:   "分类不存在",
		})
	}

	// 构建查询
	query := database.DB.Model(&models.Video{}).Where("category_id = ?", categoriesID).Preload("Category")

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

	// 为每个视频生成缩略图URL（使用统一的图片路径服务）
	imageService := service.NewImagePathService()
	for i := range videos {
		videos[i].ThumbUrl = imageService.GetVideoThumbnailURL(videos[i].ID)
	}

	// 计算总页数
	totalPages := int((total + int64(limit) - 1) / int64(limit))

	// 使用分页器
	p := paginater.New(int(total), limit, page, 3)

	log.Println("Rendering categories video page with template: categories_video.tmpl")

	return c.Render("categories_video", fiber.Map{
		"title":       category.Name + " - 视频管理 - AndyColoring 管理后台",
		"userName":    userName,
		"page":        "categories",
		"Page":        p,
		"Data":        category,
		"videos":      videos,
		"currentPage": page,
		"totalPages":  totalPages,
		"total":       total,
		"limit":       limit,
		"hasNextPage": page < totalPages,
		"hasPrevPage": page > 1,
		"nextPage":    page + 1,
		"prevPage":    page - 1,
		"search":      search,
		"status":      status,
	})
}

// CategoriesPageHandler 分类管理页面处理器
func AddVideoPageHandler(c *fiber.Ctx) error {
	store := c.Locals("session").(*session.Store)
	sess, err := store.Get(c)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"message": "会话错误",
		})
	}
	userName := sess.Get("user_name").(string)
	categoriesID := c.Params("categoriesID")
	var category models.Category

	if err := database.DB.First(&category, "id = ?", categoriesID).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(models.ApiResponse{
			Success: false,
			Error:   "分类不存在",
		})
	}

	userID := sess.Get("user_id").(string)
	token := service.GetQiniuUploadToken(userID, categoriesID)

	//// 获取分类数据
	//var categories []models.Category
	//database.DB.Order("display_order ASC, created_at ASC").Find(&categories)
	//
	//log.Println("Rendering categories page with template: categories.tmpl")
	// 使用原有的分页器
	//p := paginater.New(int(30), 12, 5, 3)

	return c.Render("add_video", fiber.Map{
		"title":    "分类管理 - AndyColoring 管理后台",
		"userName": userName,
		"page":     "categories",
		"token":    token,
		"Data":     category,
	})
}

// AddVideoHttpPageHandler HTTP视频上传页面处理器
func AddVideoHttpPageHandler(c *fiber.Ctx) error {
	store := c.Locals("session").(*session.Store)
	sess, err := store.Get(c)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"message": "会话错误",
		})
	}
	userName := sess.Get("user_name").(string)
	categoriesID := c.Params("categoriesID")
	var category models.Category

	if err := database.DB.First(&category, "id = ?", categoriesID).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(models.ApiResponse{
			Success: false,
			Error:   "分类不存在",
		})
	}

	return c.Render("add_video_http", fiber.Map{
		"title":    "HTTP上传视频 - AndyColoring 管理后台",
		"userName": userName,
		"page":     "categories",
		"Data":     category,
	})
}

// TestSeekTimePageHandler Seek时间测试页面处理器
func TestSeekTimePageHandler(c *fiber.Ctx) error {
	store := c.Locals("session").(*session.Store)
	sess, err := store.Get(c)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"message": "会话错误",
		})
	}
	userName := sess.Get("user_name").(string)

	return c.Render("test_seek_time", fiber.Map{
		"title":    "Seek时间测试 - AndyColoring 管理后台",
		"page":     "test_seek_time",
		"userName": userName,
	})
}

// StreamingPageHandler 流媒体管理页面处理器
func StreamingPageHandler(c *fiber.Ctx) error {
	store := c.Locals("session").(*session.Store)
	sess, err := store.Get(c)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"message": "会话错误",
		})
	}
	userName := sess.Get("user_name").(string)

	return c.Render("streaming", fiber.Map{
		"title":    "流媒体管理 - AndyColoring 管理后台",
		"userName": userName,
		"page":     "streaming",
	})
}

// DiskMonitorPageHandler 磁盘监控页面处理器
func DiskMonitorPageHandler(c *fiber.Ctx) error {
	store := c.Locals("session").(*session.Store)
	sess, err := store.Get(c)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"message": "会话错误",
		})
	}
	userName := sess.Get("user_name").(string)

	return c.Render("disk_monitor", fiber.Map{
		"title":    "磁盘监控 - AndyColoring 管理后台",
		"userName": userName,
		"page":     "disk_monitor",
	})
}

// SystemInfoPageHandler 系统信息页面处理器
func SystemInfoPageHandler(c *fiber.Ctx) error {
	store := c.Locals("session").(*session.Store)
	sess, err := store.Get(c)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"message": "会话错误",
		})
	}
	userName := sess.Get("user_name").(string)

	return c.Render("system_info", fiber.Map{
		"title":    "系统信息 - AndyColoring 管理后台",
		"userName": userName,
		"page":     "system_info",
	})
}

// handleScreenshotRequest 处理截图请求
func handleScreenshotRequest(c *fiber.Ctx, videoID, sentenceID string) error {
	timeStr := c.Query("time")

	if timeStr == "" {
		return c.Status(400).JSON(fiber.Map{
			"success": false,
			"message": "缺少时间参数",
		})
	}

	// 解析时间参数
	time, err := strconv.ParseFloat(timeStr, 64)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{
			"success": false,
			"message": "时间参数格式错误",
		})
	}

	// 获取工作路径
	workPath := os.Getenv("WORK_PATH")
	if workPath == "" {
		workPath = "./tmp"
	}

	// 创建句子缓存目录 - 截图存储在WORK_PATH下的 sentence_cache 目录
	sentenceCacheDir := filepath.Join(workPath, "sentence_cache", sentenceID)
	if err := os.MkdirAll(sentenceCacheDir, 0755); err != nil {
		log.Printf("创建句子缓存目录失败: %v", err)
		return c.Status(500).JSON(fiber.Map{
			"success": false,
			"message": "创建缓存目录失败",
		})
	}

	// 生成截图文件名
	screenshotFilename := fmt.Sprintf("screenshot_%.3f.jpg", time)
	screenshotPath := filepath.Join(sentenceCacheDir, screenshotFilename)

	// 检查截图是否已存在
	if _, err := os.Stat(screenshotPath); err == nil {
		// 截图已存在，直接返回
		return c.SendFile(screenshotPath)
	}

	// 查找视频文件 - 使用统一的规范路径格式
	videoPath := filepath.Join(workPath, videoID, "raw.mp4")
	if _, err := os.Stat(videoPath); err != nil {
		// 尝试其他可能的视频文件路径（向后兼容）
		videoPath = filepath.Join(workPath, "uploads", videoID+".mp4")
		if _, err := os.Stat(videoPath); err != nil {
			videoPath = filepath.Join(workPath, videoID+".mp4")
			if _, err := os.Stat(videoPath); err != nil {
				return c.Status(404).JSON(fiber.Map{
					"success": false,
					"message": "视频文件不存在",
				})
			}
		}
	}

	// 使用FFmpeg生成截图
	if err := generateScreenshot(videoPath, screenshotPath, time); err != nil {
		log.Printf("生成截图失败: %v", err)
		return c.Status(500).JSON(fiber.Map{
			"success": false,
			"message": "生成截图失败",
		})
	}

	// 返回生成的截图
	return c.SendFile(screenshotPath)
}

// generateScreenshot 使用FFmpeg生成截图
func generateScreenshot(videoPath, outputPath string, time float64) error {
	// 使用统一的FFmpeg工具类
	return utils.GlobalFFmpegScreenshotTool.GenerateScreenshot(videoPath, outputPath, time)
}

// AIProcessedPageHandler AI处理中页面处理器
func AIProcessedPageHandler(c *fiber.Ctx) error {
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
	status := c.Query("status", "")
	page, _ := strconv.Atoi(c.Query("page", "1"))
	limit := 12

	// 获取消息参数
	success := c.Query("success", "")
	error := c.Query("error", "")

	// 构建查询 - 查询Azure处理中的视频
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

	// 获取分类数据用于筛选
	var categories []models.Category
	database.DB.Where("is_active = ?", true).Order("display_order ASC").Find(&categories)

	log.Println("Rendering AI processed page with template: ai_processed.gohtml")

	return c.Render("ai_processed", fiber.Map{
		"title":       "AI处理中 - AndyColoring 管理后台",
		"userName":    userName,
		"page":        "ai_processed",
		"videos":      videos,
		"categories":  categories,
		"currentPage": page,
		"totalPages":  totalPages,
		"total":       total,
		"limit":       limit,
		"status":      status,
		"success":     success,
		"error":       error,
		"statusOptions": map[string]string{
			models.VideoStatusNotStarted: "未开始",
			models.VideoStatusRunning:    "处理中",
			models.VideoStatusSucceeded:  "转录完成",

			models.VideoStatusFailed: "失败",
		},
	})
}
