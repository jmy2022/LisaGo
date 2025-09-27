package service

import (
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// FFmpegService ffmpeg服务
type FFmpegService struct {
	workPath   string
	gpuService *GPUAccelerationService
}

// NewFFmpegService 创建新的ffmpeg服务
func NewFFmpegService(workPath string) *FFmpegService {
	return &FFmpegService{
		workPath:   workPath,
		gpuService: NewGPUAccelerationService(),
	}
}

// ExtractSentenceMedia 根据句子信息提取媒体文件
func (s *FFmpegService) ExtractSentenceMedia(videoID, sentenceID string, offset, duration uint, videoPath, audioPath string) (*SentenceMedia, error) {
	// 创建输出目录
	outputDir := filepath.Join(s.workPath, "sentences", videoID, sentenceID)
	if err := os.MkdirAll(outputDir, 0755); err != nil {
		return nil, fmt.Errorf("创建输出目录失败: %v", err)
	}

	// 计算时间参数（毫秒转秒）
	startTime := float64(offset) / 1000.0
	durationTime := float64(duration) / 1000.0

	// 生成输出文件路径
	audioOutputPath := filepath.Join(outputDir, "audio.mp3")
	videoOutputPath := filepath.Join(outputDir, "video.mp4")
	thumbnailOutputPath := filepath.Join(outputDir, "thumbnail.jpg")

	// 提取音频
	if err := s.extractAudio(audioPath, audioOutputPath, startTime, durationTime); err != nil {
		return nil, fmt.Errorf("提取音频失败: %v", err)
	}

	// 提取视频
	if err := s.extractVideo(videoPath, videoOutputPath, startTime, durationTime); err != nil {
		return nil, fmt.Errorf("提取视频失败: %v", err)
	}

	// 提取关键帧图片
	if err := s.extractThumbnail(videoPath, thumbnailOutputPath, startTime); err != nil {
		return nil, fmt.Errorf("提取关键帧失败: %v", err)
	}

	// 获取文件信息
	audioInfo, err := s.GetFileInfo(audioOutputPath)
	if err != nil {
		log.Printf("获取音频文件信息失败: %v", err)
	}

	videoInfo, err := s.GetFileInfo(videoOutputPath)
	if err != nil {
		log.Printf("获取视频文件信息失败: %v", err)
	}

	thumbnailInfo, err := s.GetFileInfo(thumbnailOutputPath)
	if err != nil {
		log.Printf("获取图片文件信息失败: %v", err)
	}

	return &SentenceMedia{
		VideoID:       videoID,
		SentenceID:    sentenceID,
		StartTime:     startTime,
		Duration:      durationTime,
		AudioPath:     audioOutputPath,
		VideoPath:     videoOutputPath,
		ThumbnailPath: thumbnailOutputPath,
		AudioInfo:     audioInfo,
		VideoInfo:     videoInfo,
		ThumbnailInfo: thumbnailInfo,
		CreatedAt:     time.Now(),
	}, nil
}

// extractAudio 提取音频片段
func (s *FFmpegService) extractAudio(inputPath, outputPath string, startTime, duration float64) error {
	// 检查输入文件是否存在
	if _, err := os.Stat(inputPath); os.IsNotExist(err) {
		return fmt.Errorf("音频文件不存在: %s", inputPath)
	}

	// 确保输出目录存在
	outputDir := filepath.Dir(outputPath)
	if err := os.MkdirAll(outputDir, 0755); err != nil {
		return fmt.Errorf("创建输出目录失败: %v", err)
	}

	// 获取 GPU 加速参数
	gpuArgs := s.gpuService.GetFFmpegGPUArgs()

	// 构建ffmpeg命令
	args := []string{}
	args = append(args, gpuArgs...) // 添加 GPU 加速参数
	args = append(args,
		"-i", inputPath,
		"-ss", fmt.Sprintf("%.3f", startTime),
		"-t", fmt.Sprintf("%.3f", duration),
		"-c:a", "mp3",
		"-b:a", "128k",
		"-y", // 覆盖输出文件
		outputPath,
	)

	cmd := exec.Command("ffmpeg", args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	log.Printf("执行音频提取命令: ffmpeg %s", strings.Join(args, " "))

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("ffmpeg音频提取失败: %v", err)
	}

	log.Printf("音频提取成功: %s", outputPath)
	return nil
}

// ExtractAudioSegment 提取音频片段（公共方法）
func (s *FFmpegService) ExtractAudioSegment(inputPath, outputPath string, startTime, duration float64) error {
	return s.extractAudio(inputPath, outputPath, startTime, duration)
}

// extractVideo 提取视频片段
func (s *FFmpegService) extractVideo(inputPath, outputPath string, startTime, duration float64) error {
	// 检查输入文件是否存在
	if _, err := os.Stat(inputPath); os.IsNotExist(err) {
		return fmt.Errorf("视频文件不存在: %s", inputPath)
	}

	// 确保输出目录存在
	outputDir := filepath.Dir(outputPath)
	if err := os.MkdirAll(outputDir, 0755); err != nil {
		return fmt.Errorf("创建输出目录失败: %v", err)
	}

	// 暂时禁用GPU加速，避免命令参数问题
	// gpuArgs := s.gpuService.GetFFmpegGPUArgs()

	// 构建ffmpeg命令
	args := []string{}
	// args = append(args, gpuArgs...) // 暂时注释掉GPU加速参数
	args = append(args,
		"-i", inputPath,
		"-ss", fmt.Sprintf("%.3f", startTime),
		"-t", fmt.Sprintf("%.3f", duration),
		"-c:v", "libx264",
		"-c:a", "aac",
		"-preset", "fast",
		"-crf", "23",
		"-y", // 覆盖输出文件
		outputPath,
	)

	cmd := exec.Command("ffmpeg", args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	log.Printf("执行视频提取命令: ffmpeg %s", strings.Join(args, " "))

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("ffmpeg视频提取失败: %v", err)
	}

	log.Printf("视频提取成功: %s", outputPath)
	return nil
}

// extractThumbnail 提取关键帧图片
func (s *FFmpegService) extractThumbnail(inputPath, outputPath string, startTime float64) error {
	// 检查输入文件是否存在
	if _, err := os.Stat(inputPath); os.IsNotExist(err) {
		return fmt.Errorf("视频文件不存在: %s", inputPath)
	}

	// 确保输出目录存在
	outputDir := filepath.Dir(outputPath)
	if err := os.MkdirAll(outputDir, 0755); err != nil {
		return fmt.Errorf("创建输出目录失败: %v", err)
	}

	// 获取 GPU 加速参数
	gpuArgs := s.gpuService.GetFFmpegGPUArgs()

	// 构建ffmpeg命令
	args := []string{}
	args = append(args, gpuArgs...) // 添加 GPU 加速参数
	args = append(args,
		"-i", inputPath,
		"-ss", fmt.Sprintf("%.3f", startTime),
		"-vframes", "1",
		"-q:v", "2",
		"-y", // 覆盖输出文件
		outputPath,
	)

	cmd := exec.Command("ffmpeg", args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	log.Printf("执行关键帧提取命令: ffmpeg %s", strings.Join(args, " "))

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("ffmpeg关键帧提取失败: %v", err)
	}

	log.Printf("关键帧提取成功: %s", outputPath)
	return nil
}

// GetFileInfo 获取文件信息
func (s *FFmpegService) GetFileInfo(filePath string) (*FileInfo, error) {
	fileInfo, err := os.Stat(filePath)
	if err != nil {
		return nil, err
	}

	// 获取文件大小
	size := fileInfo.Size()

	// 获取视频/音频时长（如果适用）
	var duration float64
	if strings.HasSuffix(filePath, ".mp3") || strings.HasSuffix(filePath, ".mp4") {
		duration, _ = s.getMediaDuration(filePath)
	}

	return &FileInfo{
		Path:     filePath,
		Size:     size,
		Duration: duration,
		ModTime:  fileInfo.ModTime(),
	}, nil
}

// getMediaDuration 获取媒体文件时长
func (s *FFmpegService) getMediaDuration(filePath string) (float64, error) {
	args := []string{
		"-i", filePath,
		"-show_entries", "format=duration",
		"-v", "quiet",
		"-of", "csv=p=0",
	}

	cmd := exec.Command("ffprobe", args...)
	output, err := cmd.Output()
	if err != nil {
		return 0, err
	}

	durationStr := strings.TrimSpace(string(output))
	duration, err := strconv.ParseFloat(durationStr, 64)
	if err != nil {
		return 0, err
	}

	return duration, nil
}

// CheckFFmpegAvailable 检查ffmpeg是否可用
func (s *FFmpegService) CheckFFmpegAvailable() bool {
	cmd := exec.Command("ffmpeg", "-version")
	if err := cmd.Run(); err != nil {
		return false
	}
	return true
}

// SentenceMedia 句子媒体信息
type SentenceMedia struct {
	VideoID       string    `json:"video_id"`
	SentenceID    string    `json:"sentence_id"`
	StartTime     float64   `json:"start_time"`
	Duration      float64   `json:"duration"`
	AudioPath     string    `json:"audio_path"`
	VideoPath     string    `json:"video_path"`
	ThumbnailPath string    `json:"thumbnail_path"`
	AudioInfo     *FileInfo `json:"audio_info,omitempty"`
	VideoInfo     *FileInfo `json:"video_info,omitempty"`
	ThumbnailInfo *FileInfo `json:"thumbnail_info,omitempty"`
	CreatedAt     time.Time `json:"created_at"`
}

// FileInfo 文件信息
type FileInfo struct {
	Path     string    `json:"path"`
	Size     int64     `json:"size"`
	Duration float64   `json:"duration,omitempty"`
	ModTime  time.Time `json:"mod_time"`
}
