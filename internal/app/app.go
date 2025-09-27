package app

import (
	"LisaGo/internal/database"
	"LisaGo/internal/handlers"
	"LisaGo/internal/middleware"
	"LisaGo/internal/service"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/compress"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/session"
	"github.com/gofiber/storage/redis"
	"github.com/gofiber/template/html/v2"
)

// App 应用结构
type App struct {
	app                 *fiber.App
	safeShutdownService *service.SafeShutdownService
}

// New 创建新的应用实例
func New() (*App, error) {
	// 初始化数据库
	if err := database.Init(); err != nil {
		return nil, fmt.Errorf("failed to initialize database: %v", err)
	}

	// 创建模板引擎
	engine := html.New("./templates", ".gohtml")

	// 创建并注册模板函数
	templateFuncs := NewTemplateFunctions()
	templateFuncs.RegisterAll()

	// 将模板函数注册到引擎
	if err := templateFuncs.RegisterToEngine(engine); err != nil {
		log.Printf("警告: 模板函数注册失败: %v", err)
	}

	// 创建 Fiber 应用
	app := fiber.New(fiber.Config{
		Views:       engine,
		ViewsLayout: "layout_main",
		BodyLimit:   3 * 1024 * 1024 * 1024, // 3GB 文件上传限制
	})

	// 创建安全关机服务
	safeShutdownService := service.NewSafeShutdownService(app)

	// 启动关机监控
	safeShutdownService.StartShutdownMonitor()

	// 配置日志中间件
	app.Use(logger.New())

	// 配置 CORS
	app.Use(cors.New())

	// 配置 UTF-8 编码中间件
	app.Use(middleware.UTF8Middleware())

	// 配置缓存控制中间件（开发环境禁用缓存）
	//app.Use(middleware.DevCacheMiddleware())

	// 配置 Redis session 存储
	redisHost := os.Getenv("REDIS_HOST")
	if redisHost == "" {
		redisHost = "localhost" // 本地开发默认值
		store := session.New(session.Config{
			KeyLookup:  "cookie:lisago",
			Expiration: 24 * time.Hour,
		})
		app.Use(func(c *fiber.Ctx) error {
			c.Locals("session", store)
			return c.Next()
		})
	} else {
		redisPort := 6379
		if portStr := os.Getenv("REDIS_PORT"); portStr != "" {
			if port, err := strconv.Atoi(portStr); err == nil {
				redisPort = port
			}
		}

		log.Printf("Connecting to Redis at %s:%d", redisHost, redisPort)
		//
		redisStore := redis.New(redis.Config{
			Host:     redisHost,
			Port:     redisPort,
			Username: "",
			Password: "",
			Database: 0,
		})

		store := session.New(session.Config{
			KeyLookup:  "cookie:lisago",
			Expiration: 24 * time.Hour,
			Storage:    redisStore,
		})
		app.Use(func(c *fiber.Ctx) error {
			c.Locals("session", store)
			return c.Next()
		})
	}
	WorkPath := os.Getenv("WORK_PATH")
	if WorkPath == "" {
		panic("web_path error")
	}

	// 设置静态文件服务
	//app.Static("/audio", WorkPath)
	//app.Static("/media", WorkPath)
	// 配置静态文件
	app.Static("/static", "./static")
	// 配置缩略图静态文件
	uploadDir := os.Getenv("WORK_PATH")
	if uploadDir == "" {
		uploadDir = "./tmp/uploads"
	}
	app.Static("/assets", uploadDir)
	app.Static("/static/thumbnails", uploadDir)
	//app.Static("/audio", "./tmp/audio")
	// 使用压缩中间件 - 这会压缩所有响应，包括模板渲染结果
	// 支持的压缩算法: gzip, deflate, brotli
	app.Use(compress.New(compress.Config{
		Level: compress.LevelBestSpeed, // 压缩级别: 最快速度
		// Level: compress.LevelBestCompression, // 最高压缩比
	}))
	// 设置路由
	setupRoutes(app, safeShutdownService)

	// 设置404错误处理
	app.Use(handlers.NotFoundHandler)

	return &App{
		app:                 app,
		safeShutdownService: safeShutdownService,
	}, nil
}

// setupRoutes 设置路由
func setupRoutes(app *fiber.App, safeShutdownService *service.SafeShutdownService) {
	// 获取工作路径
	WorkPath := os.Getenv("WORK_PATH")
	if WorkPath == "" {
		panic("web_path error")
	}

	// 初始化安全关机服务
	handlers.InitSafeShutdownService(safeShutdownService)

	// 初始化流媒体服务
	streamingService := service.NewStreamingService(WorkPath)
	audioProcessor := service.NewAudioProcessor(WorkPath)

	// 启动缓存清理
	streamingService.CleanupCache()

	// 公共路由
	app.Get("/", handlers.HomeHandler)
	app.Get("/login", handlers.LoginPageHandler)
	app.Post("/login", handlers.LoginHandler)
	app.Get("/logout", handlers.LogoutHandler)
	app.Post("/qiniu/video/callback", handlers.HandleQiniuCallback)

	// 流媒体相关路由
	app.Get("/stream/:filename", streamingService.StreamHandler)
	app.Get("/stream/:videoID/:filename", streamingService.StreamHandler)
	app.Get("/api/audio/info/:filename", audioProcessor.GetAudioInfoHandler)
	app.Post("/api/audio/convert", audioProcessor.ConvertAudioHandler)
	app.Get("/api/streaming/stats", func(c *fiber.Ctx) error {
		return c.JSON(streamingService.GetCacheStats())
	})

	// 音频路由 - 分别处理句子和词汇音频
	app.Get("/audio/sentence/:sentenceID", streamingService.SentenceAudioHandler)
	app.Get("/audio/word/:wordID", streamingService.WordAudioHandler)

	// 截图静态文件服务
	workPath := os.Getenv("WORK_PATH")
	if workPath == "" {
		workPath = "./tmp"
	}
	// 截图存储在WORK_PATH下的 sentence_cache 目录
	sentenceCachePath := filepath.Join(workPath, "sentence_cache")
	app.Static("/screenshots", sentenceCachePath)

	// GPU加速相关路由
	app.Get("/api/gpu/info", audioProcessor.GetGPUInfoHandler)

	// 创建GPU加速处理器
	gpuHandler := handlers.NewGPUAccelerationHandler(audioProcessor)
	app.Post("/api/gpu/test-conversion", gpuHandler.TestGPUConversionHandler)
	app.Post("/api/gpu/batch-conversion", gpuHandler.BatchGPUConversionHandler)
	app.Post("/api/gpu/performance-test", gpuHandler.GPUPerformanceTestHandler)
	// 添加一个测试路由来检查会话状态
	app.Get("/test-session", func(c *fiber.Ctx) error {
		store := c.Locals("session").(*session.Store)
		sess, err := store.Get(c)
		if err != nil {
			return c.JSON(fiber.Map{
				"error":   "会话错误",
				"details": err.Error(),
			})
		}

		userID := sess.Get("user_id")
		userName := sess.Get("user_name")
		userRole := sess.Get("user_role")

		return c.JSON(fiber.Map{
			"user_id":    userID,
			"user_name":  userName,
			"user_role":  userRole,
			"session_id": sess.ID(),
		})
	})
	// 需要认证的路由组
	admin := app.Group("/admin", middleware.AuthMiddleware())
	{
		// 仪表板
		admin.Get("/", handlers.DashboardHandler)
		admin.Get("/dashboard", handlers.DashboardHandler)
		admin.Get("/api/sysinfo", handlers.SysInfoHandler)
		admin.Get("/test-seek-time", handlers.TestSeekTimePageHandler)
		admin.Get("/streaming", handlers.StreamingPageHandler)
		admin.Get("/gpu-acceleration", handlers.GPUAccelerationPageHandler)
		admin.Get("/system-info", handlers.SystemInfoPageHandler)
		admin.Get("/disk-monitor", handlers.DiskMonitorPageHandler)
		// 线稿管理
		admin.Get("/line-arts", handlers.LineArtsPageHandler)
		//admin.Get("/line-arts/:view", handlers.LineArtsPageHandler)
		//admin.Get("/line-arts/:view/:filter", handlers.LineArtsPageHandler)
		//admin.Get("/line-arts/:view/:filter/:page", handlers.LineArtsPageHandler)
		//admin.Post("/line-arts/filter", handlers.LineArtsFilterHandler)
		admin.Get("/api/line-arts", handlers.GetLineArtsHandler)
		admin.Post("/api/line-arts", handlers.CreateLineArtHandler)
		admin.Put("/api/line-arts/:id", handlers.UpdateLineArtHandler)
		admin.Delete("/api/line-arts/:id", handlers.DeleteLineArtHandler)
		admin.Post("/line-arts/:id/delete", handlers.DeleteLineArtPageHandler)
		//admin.Get("/line-arts/add", handlers.AddLineArtPageHandler)
		//admin.Get("/line-arts/add", handlers.UploadLineArtPageHandler)

		// AI处理中管理
		admin.Get("/ai-processed", handlers.AIProcessedPageHandler)
		admin.Get("/api/ai-processed", handlers.GetAIProcessedVideosHandler)

		// 分类管理
		admin.Get("/videos", handlers.CategoriesPageHandler)
		admin.Get("/api/categories", handlers.GetCategoriesHandler)
		admin.Get("/api/categories/:id", handlers.GetCategoryHandler)
		admin.Post("/api/categories", handlers.CreateCategoryHandler)
		admin.Put("/api/categories/:id", handlers.UpdateCategoryHandler)
		admin.Delete("/api/categories/:id", handlers.DeleteCategoryHandler)
		//video
		admin.Post("/videos/upload", handlers.UploadVideoHandler)
		admin.Get("/categories/:categoriesID", handlers.CategoriesVideoPageHandler)
		admin.Get("/video/:categoriesID/add", handlers.AddVideoPageHandler)
		admin.Get("/video/:categoriesID/add-http", handlers.AddVideoHttpPageHandler)
		admin.Get("/api/categories/:categoryID/videos", handlers.GetCategoryVideosHandler)
		// 线稿详情页
		admin.Get("/video/detail/:id", handlers.VideoDetailPageHandler)
		// 视频1页面
		admin.Get("/video/:id/video1", handlers.Video1PageHandler)
		// 句子详情页
		admin.Get("/sentence/:id", handlers.SentenceDetailPageHandler)
		// 句子调整页
		admin.Get("/sentence/adaptive/:id", handlers.SentenceAdaptivePageHandler)
		// Azure转录数据API
		//admin.Get("/api/video/:id/transcription", handlers.GetAzureTranscriptionHandler)
		//admin.Post("/api/video/channel-texts/save", handlers.SaveChannelTextsHandler)

		// 句子媒体提取API
		admin.Post("/api/sentence/:videoId/:sentenceId/extract", handlers.ExtractSentenceMediaHandler)
		admin.Get("/api/sentence/:videoId/:sentenceId/media", handlers.GetSentenceMediaHandler)
		admin.Get("/api/sentence/:videoId/:sentenceId/download/:type", handlers.DownloadSentenceMediaHandler)

		// 单词关键词管理API
		admin.Put("/sentence/keyword/:wordId", handlers.UpdateWordKeywordHandler)

		// 句子中文翻译管理API
		admin.Put("/sentence/chinese/:sentenceId", handlers.UpdateSentenceChineseHandler)

		// 句子调整API
		admin.Post("/api/sentence/move-word-to-prev", handlers.MoveWordToPrevSentenceHandler)
		admin.Post("/api/sentence/move-word-to-next", handlers.MoveWordToNextSentenceHandler)
		admin.Post("/api/sentence/move-word-to-current-start", handlers.MoveWordToCurrentStartHandler)
		admin.Post("/api/sentence/move-word-to-current-end", handlers.MoveWordToCurrentEndHandler)
		admin.Post("/api/sentence/create-next-sentence", handlers.CreateNextSentenceAndMoveWordHandler)
		admin.Post("/api/sentence/split-sentence", handlers.SplitSentenceHandler)
		admin.Delete("/api/sentence/delete-empty", handlers.DeleteEmptySentenceHandler)

		// InnerWord编辑API
		admin.Put("/api/inner-word/:id", handlers.UpdateInnerWordHandler)

		// MyWord编辑API
		admin.Put("/api/myword/:id", handlers.UpdateMyWordHandler)

		// GPU 加速相关API
		admin.Get("/api/gpu/status", handlers.GetGPUStatusHandler)
		admin.Post("/api/gpu/validate", handlers.ValidateGPUConfigHandler)
		admin.Get("/api/system/info", handlers.GetSystemInfoHandler)

		// 删除MP3文件API - 已禁用
		// admin.Delete("/api/video/:videoId/mp3", handlers.DeleteMP3FileHandler)

		// 导出音频和视频API
		admin.Post("/api/export/audio", handlers.ExportAudioHandler)
		admin.Post("/api/export/video", handlers.ExportVideoHandler)

		// 用户作品管理 - 暂时禁用
		// admin.Get("/artworks", handlers.ArtworksPageHandler)
		// admin.Get("/api/artworks", handlers.GetArtworksHandler)

		// 用户管理
		admin.Get("/users", handlers.UsersPageHandler)
		admin.Get("/api/users", handlers.GetUsersHandler)

		// 评论管理 - 暂时禁用
		// admin.Get("/comments", handlers.CommentsPageHandler)
		// admin.Get("/api/comments", handlers.GetCommentsHandler)
		// admin.Put("/api/comments/:id/approve", handlers.ApproveCommentHandler)
		// admin.Put("/api/comments/:id/reject", handlers.RejectCommentHandler)
		// admin.Delete("/api/comments/:id", handlers.DeleteCommentHandler)

		// 数据统计
		admin.Get("/analytics", handlers.AnalyticsPageHandler)
		admin.Get("/api/analytics", handlers.GetAnalyticsHandler)

		// 词典导入管理
		admin.Get("/dictionary", handlers.DictionaryHandler)
		admin.Get("/api/dictionary/list", handlers.GetDictionaryListAPI)
		//admin.Delete("/api/dictionary/:id", handlers.DeleteDictionaryAPI)

		// 按需截图管理
		admin.Post("/api/screenshot/:videoId/:sentenceId", handlers.GenerateScreenshotHandler)
		admin.Post("/api/screenshot/:videoId", handlers.GenerateAllScreenshotsHandler)
		admin.Get("/api/screenshot/:sentenceId", handlers.GetScreenshotHandler)
		admin.Get("/api/screenshot/:videoId/:sentenceId/status", handlers.GetScreenshotStatusHandler)
		admin.Get("/api/screenshot/cache/stats", handlers.GetScreenshotCacheStatsHandler)
		admin.Delete("/api/screenshot/cache", handlers.ClearScreenshotCacheHandler)

		// FFmpeg工具管理
		admin.Get("/api/ffmpeg/:videoId/info", handlers.GetFFmpegInfoHandler)
		admin.Get("/api/ffmpeg/tool/stats", handlers.GetFFmpegToolStatsHandler)

		// 安全关机管理
		admin.Get("/api/shutdown/status", handlers.GetShutdownStatusHandler)
		admin.Post("/api/shutdown/user-initiated", handlers.UserInitiatedShutdownHandler)
		admin.Post("/api/shutdown/emergency", handlers.EmergencyShutdownHandler)
		admin.Get("/api/shutdown/history", handlers.GetShutdownHistoryHandler)
		admin.Post("/api/shutdown/register-callback", handlers.RegisterSaveDataCallbackHandler)
	}
}

// Run 运行应用
func (app *App) Run(addr string) error {
	return app.app.Listen(addr)
}
