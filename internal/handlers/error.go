package handlers

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/gofiber/fiber/v2"
)

// NotFoundHandler 404错误处理器
func NotFoundHandler(c *fiber.Ctx) error {
	// 获取请求路径
	path := c.Path()

	// 检查是否是文件请求
	if strings.HasPrefix(path, "/stream/") || strings.HasPrefix(path, "/assets/") {
		return handleFileNotFound(c, path)
	}

	// 检查是否是视频详情页面
	if strings.HasPrefix(path, "/admin/video/detail/") {
		return handleVideoNotFound(c, path)
	}

	// 默认404页面
	return c.Status(fiber.StatusNotFound).Render("404", fiber.Map{
		"title":         "404 - 页面未找到",
		"error_message": "抱歉，您访问的页面不存在。",
	})
}

// handleFileNotFound 处理文件不存在的情况
func handleFileNotFound(c *fiber.Ctx, path string) error {
	// 提取文件名
	var filename string
	if strings.HasPrefix(path, "/stream/") {
		filename = strings.TrimPrefix(path, "/stream/")
	} else if strings.HasPrefix(path, "/assets/") {
		filename = strings.TrimPrefix(path, "/assets/")
	}

	// 获取工作路径
	uploadDir := os.Getenv("WORK_PATH")
	if uploadDir == "" {
		uploadDir = "./tmp/uploads"
	}

	// 构建文件路径
	filePath := filepath.Join(uploadDir, filename)

	// 确定文件类型
	fileType := "未知"
	if strings.HasSuffix(filename, ".mp4") {
		fileType = "视频文件"
	} else if strings.HasSuffix(filename, ".mp3") {
		fileType = "音频文件"
	} else if strings.HasSuffix(filename, ".jpg") || strings.HasSuffix(filename, ".png") {
		fileType = "图片文件"
	} else if strings.HasSuffix(filename, ".json") {
		fileType = "JSON文件"
	}

	// 提取视频ID（如果文件名是UUID格式）
	videoID := ""
	if len(filename) > 0 {
		// 移除文件扩展名
		baseName := filename
		if dotIndex := strings.LastIndex(filename, "."); dotIndex > 0 {
			baseName = filename[:dotIndex]
		}
		// 检查是否是UUID格式
		if len(baseName) == 36 && strings.Count(baseName, "-") == 4 {
			videoID = baseName
		}
	}

	// 构建错误消息
	errorMessage := "请求的文件不存在。"
	if fileType != "未知" {
		errorMessage = fileType + "不存在。"
	}

	return c.Status(fiber.StatusNotFound).Render("404", fiber.Map{
		"title":         "404 - 文件未找到",
		"error_message": errorMessage,
		"file_path":     filePath,
		"file_type":     fileType,
		"video_id":      videoID,
	})
}

// handleVideoNotFound 处理视频不存在的情况
func handleVideoNotFound(c *fiber.Ctx, path string) error {
	// 提取视频ID
	parts := strings.Split(path, "/")
	var videoID string
	if len(parts) >= 4 {
		videoID = parts[3]
	}

	return c.Status(fiber.StatusNotFound).Render("404", fiber.Map{
		"title":         "404 - 视频未找到",
		"error_message": "请求的视频不存在或已被删除。",
		"video_id":      videoID,
	})
}

// FileNotFoundHandler 专门处理文件不存在的API响应
func FileNotFoundHandler(c *fiber.Ctx) error {
	filename := c.Params("filename")
	if filename == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   "文件名不能为空",
		})
	}

	// 获取工作路径
	uploadDir := os.Getenv("WORK_PATH")
	if uploadDir == "" {
		uploadDir = "./tmp/uploads"
	}

	// 构建文件路径
	filePath := filepath.Join(uploadDir, filename)

	// 确定文件类型
	fileType := "未知"
	if strings.HasSuffix(filename, ".mp4") {
		fileType = "视频文件"
	} else if strings.HasSuffix(filename, ".mp3") {
		fileType = "音频文件"
	} else if strings.HasSuffix(filename, ".jpg") || strings.HasSuffix(filename, ".png") {
		fileType = "图片文件"
	} else if strings.HasSuffix(filename, ".json") {
		fileType = "JSON文件"
	}

	return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
		"success":   false,
		"error":     "文件不存在",
		"file_path": filePath,
		"file_type": fileType,
		"filename":  filename,
		"message":   fileType + "不存在，请检查文件是否已上传或处理完成。",
	})
}

// VideoNotFoundHandler 专门处理视频不存在的API响应
func VideoNotFoundHandler(c *fiber.Ctx) error {
	videoID := c.Params("id")

	return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
		"success":  false,
		"error":    "视频不存在",
		"video_id": videoID,
		"message":  "请求的视频不存在或已被删除。",
	})
}
