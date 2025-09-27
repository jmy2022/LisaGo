package handlers

import (
	"LisaGo/internal/service"
	"LisaGo/internal/utils"
	"log"
	"os"
	"path/filepath"

	"github.com/gofiber/fiber/v2"
)

// GenerateScreenshotHandler 生成单个句子的截图
func GenerateScreenshotHandler(c *fiber.Ctx) error {
	videoID := c.Params("videoId")
	sentenceID := c.Params("sentenceId")

	if videoID == "" || sentenceID == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"message": "缺少必要参数: videoId 或 sentenceId",
		})
	}

	log.Printf("请求为视频 %s 的句子 %s 生成截图", videoID, sentenceID)

	// 使用按需截图服务生成截图
	if err := service.GlobalOnDemandScreenshotService.GenerateScreenshotForSentence(videoID, sentenceID); err != nil {
		log.Printf("生成截图失败: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"message": "生成截图失败: " + err.Error(),
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"message": "截图生成成功",
		"data": fiber.Map{
			"videoId":    videoID,
			"sentenceId": sentenceID,
		},
	})
}

// GenerateAllScreenshotsHandler 为视频的所有句子生成截图
func GenerateAllScreenshotsHandler(c *fiber.Ctx) error {
	videoID := c.Params("videoId")

	if videoID == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"message": "缺少必要参数: videoId",
		})
	}

	log.Printf("请求为视频 %s 生成所有句子截图", videoID)

	// 使用按需截图服务生成所有截图
	if err := service.GlobalOnDemandScreenshotService.GenerateScreenshotsForVideo(videoID); err != nil {
		log.Printf("生成所有截图失败: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"message": "生成所有截图失败: " + err.Error(),
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"message": "所有截图生成成功",
		"data": fiber.Map{
			"videoId": videoID,
		},
	})
}

// GetScreenshotHandler 获取句子的截图
func GetScreenshotHandler(c *fiber.Ctx) error {
	sentenceID := c.Params("sentenceId")
	screenshotTime := c.Query("time", "0")

	if sentenceID == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"message": "缺少必要参数: sentenceId",
		})
	}

	// 构建截图路径
	// 获取WORK_PATH
	workPath := os.Getenv("WORK_PATH")
	if workPath == "" {
		workPath = "./tmp"
	}
	screenshotPath := filepath.Join(workPath, "sentence_cache", sentenceID, "screenshot_"+screenshotTime+".jpg")

	// 检查文件是否存在
	if !service.GlobalOnDemandScreenshotService.IsScreenshotExists(sentenceID, 0) {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"success": false,
			"message": "截图不存在，请先生成截图",
		})
	}

	// 返回截图文件
	return c.SendFile(screenshotPath)
}

// GetScreenshotStatusHandler 获取截图状态
func GetScreenshotStatusHandler(c *fiber.Ctx) error {
	videoID := c.Params("videoId")
	sentenceID := c.Params("sentenceId")

	if videoID == "" || sentenceID == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"message": "缺少必要参数: videoId 或 sentenceId",
		})
	}

	// 检查截图是否存在
	exists := service.GlobalOnDemandScreenshotService.IsScreenshotExists(sentenceID, 0)

	return c.JSON(fiber.Map{
		"success": true,
		"data": fiber.Map{
			"videoId":    videoID,
			"sentenceId": sentenceID,
			"exists":     exists,
		},
	})
}

// GetScreenshotCacheStatsHandler 获取截图缓存统计信息
func GetScreenshotCacheStatsHandler(c *fiber.Ctx) error {
	stats := service.GlobalOnDemandScreenshotService.GetCacheStats()

	return c.JSON(fiber.Map{
		"success": true,
		"data":    stats,
	})
}

// ClearScreenshotCacheHandler 清除截图缓存
func ClearScreenshotCacheHandler(c *fiber.Ctx) error {
	service.GlobalOnDemandScreenshotService.ClearCache()

	return c.JSON(fiber.Map{
		"success": true,
		"message": "截图缓存已清除",
	})
}

// GetFFmpegInfoHandler 获取FFmpeg信息
func GetFFmpegInfoHandler(c *fiber.Ctx) error {
	videoID := c.Params("videoId")

	if videoID == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"message": "缺少必要参数: videoId",
		})
	}

	// 获取视频文件路径 - 使用统一的规范路径格式
	workPath := os.Getenv("WORK_PATH")
	if workPath == "" {
		workPath = "./tmp/uploads"
	}
	videoPath := filepath.Join(workPath, videoID, "raw.mp4")

	// 获取视频信息
	info, err := utils.GlobalFFmpegScreenshotTool.GetVideoInfo(videoPath)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"message": "获取视频信息失败: " + err.Error(),
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    info,
	})
}

// GetFFmpegToolStatsHandler 获取FFmpeg工具统计信息
func GetFFmpegToolStatsHandler(c *fiber.Ctx) error {
	// 获取内存文件系统统计
	mfs := utils.NewMemoryFileSystem()
	mfsStats := mfs.GetStats()
	memoryUsage := mfs.GetMemoryUsage()

	// 获取磁盘I/O统计
	diskMonitor := utils.NewDiskIOMonitor()
	diskStats := diskMonitor.GetDiskIOStats()
	realDiskStats := diskMonitor.GetRealDiskIOStats()

	return c.JSON(fiber.Map{
		"success": true,
		"data": fiber.Map{
			"memory_file_system": mfsStats,
			"memory_usage":       memoryUsage,
			"disk_io_stats":      diskStats,
			"real_disk_stats":    realDiskStats,
			"should_throttle":    diskMonitor.ShouldThrottle(),
		},
	})
}
