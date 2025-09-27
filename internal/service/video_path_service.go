package service

import (
	"LisaGo/internal/config"
	"os"
	"path/filepath"
	"strings"
)

// VideoPathService 视频路径服务
type VideoPathService struct{}

// NewVideoPathService 创建新的视频路径服务
func NewVideoPathService() *VideoPathService {
	return &VideoPathService{}
}

// GetVideoURL 获取视频URL
// 优先检查本地文件，如果存在则返回本地流媒体路径，否则使用original_key
func (s *VideoPathService) GetVideoURL(videoID, originalKey string) string {
	// 首先检查本地视频文件是否存在
	uploadDir := config.GetWorkPath()
	videoWorkDir := filepath.Join(uploadDir, videoID)

	// 检查多种可能的本地视频文件路径
	localVideoPaths := []string{
		filepath.Join(videoWorkDir, "raw.mp4"),              // 标准路径
		filepath.Join(uploadDir, videoID+".mp4"),            // 旧路径格式
		filepath.Join(uploadDir, "uploads", videoID+".mp4"), // 带uploads子目录的路径
	}

	for _, videoPath := range localVideoPaths {
		if _, err := os.Stat(videoPath); err == nil {
			// 本地文件存在，返回流媒体路径
			if strings.Contains(videoPath, videoWorkDir) {
				return "/stream/" + videoID + "/raw.mp4"
			} else {
				// 对于其他路径格式，返回对应的流媒体路径
				fileName := filepath.Base(videoPath)
				return "/stream/" + videoID + "/" + fileName
			}
		}
	}

	// 本地文件不存在，使用original_key
	if originalKey != "" {
		// 检查original_key是否是本地路径
		if strings.HasPrefix(originalKey, "/") || strings.Contains(originalKey, ":\\") {
			// 本地路径，返回流媒体路径
			fileName := filepath.Base(originalKey)
			return "/stream/" + videoID + "/" + fileName
		} else {
			// 七牛云路径，返回完整的URL
			return s.getQiniuVideoURL(originalKey)
		}
	}

	// 都没有找到，返回空字符串
	return ""
}

// getQiniuVideoURL 获取七牛云视频URL
func (s *VideoPathService) getQiniuVideoURL(key string) string {
	// 使用七牛云的私有URL生成功能
	return PrivateUrl(key, false)
}

// GetMP3URL 获取MP3文件URL
func (s *VideoPathService) GetMP3URL(videoID string) string {
	uploadDir := config.GetWorkPath()
	videoWorkDir := filepath.Join(uploadDir, videoID)

	// 检查多种可能的MP3文件路径
	mp3Paths := []string{
		filepath.Join(videoWorkDir, "raw.mp3"),              // 规范路径格式：{WORK_PATH}/{videoID}/raw.mp3
		filepath.Join(uploadDir, videoID+".mp3"),            // 旧路径格式（向后兼容）
		filepath.Join(uploadDir, "uploads", videoID+".mp3"), // 带uploads子目录的路径（向后兼容）
	}

	for _, mp3Path := range mp3Paths {
		if _, err := os.Stat(mp3Path); err == nil {
			// 文件存在，返回流媒体路径
			if strings.Contains(mp3Path, videoWorkDir) {
				// 规范路径格式，返回 /stream/{videoID}/raw.mp3
				return "/stream/" + videoID + "/raw.mp3"
			} else {
				// 旧路径格式，返回对应的流媒体路径
				fileName := filepath.Base(mp3Path)
				return "/stream/" + fileName
			}
		}
	}

	// 没有找到MP3文件
	return ""
}
