package service

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"log"
	"math"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"LisaGo/internal/database"
	"LisaGo/internal/models"

	"github.com/gofiber/fiber/v2"
)

// StreamingService 流媒体服务
type StreamingService struct {
	cache     map[string]*AudioCache
	cacheMux  sync.RWMutex
	maxCache  int
	workPath  string
	rateLimit *RateLimiter
}

// AudioCache 音频缓存
type AudioCache struct {
	Data       []byte
	Size       int64
	LastAccess time.Time
	MimeType   string
}

// RateLimiter 速率限制器
type RateLimiter struct {
	requests map[string][]time.Time
	mux      sync.RWMutex
	limit    int
	window   time.Duration
}

// NewStreamingService 创建新的流媒体服务
func NewStreamingService(workPath string) *StreamingService {
	return &StreamingService{
		cache:    make(map[string]*AudioCache),
		maxCache: 100, // 最大缓存100个文件
		workPath: workPath,
		rateLimit: &RateLimiter{
			requests: make(map[string][]time.Time),
			limit:    1000, // 每分钟1000个请求，适合视频流媒体
			window:   time.Minute,
		},
	}
}

// StreamHandler 流媒体处理器
func (s *StreamingService) StreamHandler(c *fiber.Ctx) error {
	// 检查是否有videoID参数（嵌套路径）
	videoID := c.Params("videoID")
	filename := c.Params("filename")

	if filename == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "文件名不能为空",
		})
	}

	// 速率限制检查
	clientIP := c.IP()
	if !s.rateLimit.Allow(clientIP) {
		return c.Status(fiber.StatusTooManyRequests).JSON(fiber.Map{
			"error": "请求过于频繁，请稍后再试",
		})
	}

	// 构建文件路径
	var filePath string
	if videoID != "" {
		// 嵌套路径：/stream/{videoID}/{filename}
		// 安全检查：防止路径遍历攻击
		if strings.Contains(videoID, "..") || strings.Contains(videoID, "/") ||
			strings.Contains(filename, "..") || strings.Contains(filename, "/") {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error": "无效的文件路径",
			})
		}
		filePath = filepath.Join(s.workPath, videoID, filename)
	} else {
		// 单层路径：/stream/{filename}
		// 安全检查：防止路径遍历攻击
		if strings.Contains(filename, "..") || strings.Contains(filename, "/") {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error": "无效的文件名",
			})
		}
		filePath = filepath.Join(s.workPath, filename)
	}
	// 检查文件是否存在
	fileInfo, err := os.Stat(filePath)
	if err != nil {
		if os.IsNotExist(err) {
			// 返回404错误页面而不是JSON
			displayVideoID := videoID
			if displayVideoID == "" {
				displayVideoID = s.extractVideoID(filename)
			}
			return c.Status(fiber.StatusNotFound).Render("404", fiber.Map{
				"title":         "404 - 文件未找到",
				"error_message": "请求的文件不存在。",
				"file_path":     filePath,
				"file_type":     s.getFileType(filename),
				"video_id":      displayVideoID,
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "服务器错误",
		})
	}
	// 获取文件MIME类型
	mimeType := s.getMimeType(filename)
	// 处理Range请求
	rangeHeader := c.Get("Range")
	if rangeHeader == "" {
		return s.serveFullFile(c, filePath, fileInfo, mimeType)
	}
	return s.serveRangeRequest(c, filePath, fileInfo, mimeType, rangeHeader)
}

// serveFullFile 提供完整文件
func (s *StreamingService) serveFullFile(c *fiber.Ctx, filePath string, fileInfo os.FileInfo, mimeType string) error {
	// 检查缓存
	if cached := s.getFromCache(filePath); cached != nil {
		c.Set("Content-Type", cached.MimeType)
		c.Set("Content-Length", strconv.FormatInt(cached.Size, 10))
		c.Set("Cache-Control", "public, max-age=3600")
		return c.Send(cached.Data)
	}

	// 读取文件
	data, err := os.ReadFile(filePath)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "读取文件失败",
		})
	}

	// 缓存文件
	s.addToCache(filePath, &AudioCache{
		Data:       data,
		Size:       fileInfo.Size(),
		LastAccess: time.Now(),
		MimeType:   mimeType,
	})

	c.Set("Content-Type", mimeType)
	c.Set("Content-Length", strconv.FormatInt(fileInfo.Size(), 10))
	c.Set("Cache-Control", "public, max-age=3600")
	return c.Send(data)
}

// serveRangeRequest 处理Range请求
func (s *StreamingService) serveRangeRequest(c *fiber.Ctx, filePath string, fileInfo os.FileInfo, mimeType string, rangeHeader string) error {
	ranges, err := s.parseRange(rangeHeader, fileInfo.Size())
	if err != nil {
		return c.Status(fiber.StatusRequestedRangeNotSatisfiable).JSON(fiber.Map{
			"error": "无效的Range请求",
		})
	}

	// 目前只处理单范围请求
	start, end := ranges[0].start, ranges[0].end
	contentLength := end - start + 1

	// 打开文件
	file, err := os.Open(filePath)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "打开文件失败",
		})
	}
	defer file.Close()

	// 定位到指定位置
	if _, err := file.Seek(start, io.SeekStart); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "文件定位失败",
		})
	}

	// 设置响应头
	c.Set("Content-Type", mimeType)
	c.Set("Accept-Ranges", "bytes")
	c.Set("Content-Range", fmt.Sprintf("bytes %d-%d/%d", start, end, fileInfo.Size()))
	c.Set("Content-Length", strconv.FormatInt(contentLength, 10))
	c.Set("Cache-Control", "public, max-age=3600")
	c.Status(http.StatusPartialContent)

	// 发送文件片段
	_, err = io.CopyN(c.Response().BodyWriter(), file, contentLength)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "发送文件失败",
		})
	}

	return nil
}

// getMimeType 获取文件MIME类型
func (s *StreamingService) getMimeType(filename string) string {
	ext := strings.ToLower(filepath.Ext(filename))
	switch ext {
	case ".mp3":
		return "audio/mpeg"
	case ".wav":
		return "audio/wav"
	case ".ogg":
		return "audio/ogg"
	case ".m4a":
		return "audio/mp4"
	case ".flac":
		return "audio/flac"
	case ".aac":
		return "audio/aac"
	default:
		return "audio/mpeg"
	}
}

// getFileType 获取文件类型描述
func (s *StreamingService) getFileType(filename string) string {
	ext := strings.ToLower(filepath.Ext(filename))
	switch ext {
	case ".mp4":
		return "视频文件"
	case ".mp3":
		return "音频文件"
	case ".wav":
		return "音频文件"
	case ".ogg":
		return "音频文件"
	case ".m4a":
		return "音频文件"
	case ".flac":
		return "音频文件"
	case ".aac":
		return "音频文件"
	case ".jpg", ".jpeg", ".png", ".gif":
		return "图片文件"
	case ".json":
		return "JSON文件"
	default:
		return "未知文件"
	}
}

// extractVideoID 从文件名中提取视频ID
func (s *StreamingService) extractVideoID(filename string) string {
	if len(filename) == 0 {
		return ""
	}

	// 移除文件扩展名
	baseName := filename
	if dotIndex := strings.LastIndex(filename, "."); dotIndex > 0 {
		baseName = filename[:dotIndex]
	}

	// 检查是否是UUID格式
	if len(baseName) == 36 && strings.Count(baseName, "-") == 4 {
		return baseName
	}

	return ""
}

// parseRange 解析Range头
type byteRange struct {
	start int64
	end   int64
}

func (s *StreamingService) parseRange(rangeHeader string, fileSize int64) ([]byteRange, error) {
	if !strings.HasPrefix(rangeHeader, "bytes=") {
		return nil, errors.New("invalid range format")
	}

	rangeStr := strings.TrimPrefix(rangeHeader, "bytes=")
	ranges := strings.Split(rangeStr, ",")
	result := make([]byteRange, 0, len(ranges))

	for _, r := range ranges {
		r = strings.TrimSpace(r)
		if r == "" {
			continue
		}

		var start, end int64
		switch strings.Count(r, "-") {
		case 1:
			parts := strings.Split(r, "-")
			if len(parts[0]) > 0 {
				// 格式: start-end
				start, err := strconv.ParseInt(parts[0], 10, 64)
				if err != nil || start < 0 || start >= fileSize {
					return nil, errors.New("invalid start position")
				}

				if len(parts[1]) > 0 {
					end, err := strconv.ParseInt(parts[1], 10, 64)
					if err != nil || end < start || end >= fileSize {
						return nil, errors.New("invalid end position")
					}
				} else {
					// 格式: start- （从start到文件末尾）
					end = fileSize - 1
				}
			} else {
				// 格式: -end （最后end个字节）
				endBytes, err := strconv.ParseInt(parts[1], 10, 64)
				if err != nil || endBytes <= 0 || endBytes > fileSize {
					return nil, errors.New("invalid end bytes")
				}
				start = fileSize - endBytes
				end = fileSize - 1
			}
			result = append(result, byteRange{start, end})
		default:
			return nil, errors.New("invalid range format")
		}
	}

	if len(result) == 0 {
		return nil, errors.New("no valid ranges")
	}

	return result, nil
}

// 缓存管理
func (s *StreamingService) getFromCache(filePath string) *AudioCache {
	s.cacheMux.RLock()
	defer s.cacheMux.RUnlock()

	if cached, exists := s.cache[filePath]; exists {
		cached.LastAccess = time.Now()
		return cached
	}
	return nil
}

func (s *StreamingService) addToCache(filePath string, cache *AudioCache) {
	s.cacheMux.Lock()
	defer s.cacheMux.Unlock()

	// 如果缓存已满，删除最旧的条目
	if len(s.cache) >= s.maxCache {
		var oldestKey string
		var oldestTime time.Time

		for key, cached := range s.cache {
			if oldestKey == "" || cached.LastAccess.Before(oldestTime) {
				oldestKey = key
				oldestTime = cached.LastAccess
			}
		}

		if oldestKey != "" {
			delete(s.cache, oldestKey)
		}
	}

	s.cache[filePath] = cache
}

// 速率限制
func (rl *RateLimiter) Allow(clientIP string) bool {
	rl.mux.Lock()
	defer rl.mux.Unlock()

	now := time.Now()
	windowStart := now.Add(-rl.window)

	// 清理过期的请求记录
	if requests, exists := rl.requests[clientIP]; exists {
		var validRequests []time.Time
		for _, reqTime := range requests {
			if reqTime.After(windowStart) {
				validRequests = append(validRequests, reqTime)
			}
		}
		rl.requests[clientIP] = validRequests
	}

	// 检查是否超过限制
	if len(rl.requests[clientIP]) >= rl.limit {
		return false
	}

	// 添加新请求
	rl.requests[clientIP] = append(rl.requests[clientIP], now)
	return true
}

// 清理过期缓存
func (s *StreamingService) CleanupCache() {
	ticker := time.NewTicker(10 * time.Minute)
	go func() {
		for range ticker.C {
			s.cacheMux.Lock()
			now := time.Now()
			for key, cached := range s.cache {
				// 删除超过1小时未访问的缓存
				if now.Sub(cached.LastAccess) > time.Hour {
					delete(s.cache, key)
				}
			}
			s.cacheMux.Unlock()
		}
	}()
}

// 获取缓存统计信息
func (s *StreamingService) GetCacheStats() fiber.Map {
	s.cacheMux.RLock()
	defer s.cacheMux.RUnlock()

	totalSize := int64(0)
	for _, cached := range s.cache {
		totalSize += cached.Size
	}

	return fiber.Map{
		"cached_files": len(s.cache),
		"total_size":   totalSize,
		"max_cache":    s.maxCache,
	}
}

// AudioSegmentHandler 音频片段流媒体处理器
func (s *StreamingService) AudioSegmentHandler(c *fiber.Ctx) error {
	videoID := c.Params("videoId")
	if videoID == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "视频ID不能为空",
		})
	}

	// 获取查询参数
	offsetStr := c.Query("offset", "0")
	durationStr := c.Query("duration", "0")
	format := c.Query("format", "mp3") // 支持 mp3, wav, aac

	// 解析参数
	offset, err := strconv.ParseFloat(offsetStr, 64)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "无效的offset参数",
		})
	}

	duration, err := strconv.ParseFloat(durationStr, 64)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "无效的duration参数",
		})
	}

	// 参数验证
	if offset < 0 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "offset不能为负数",
		})
	}

	if duration <= 0 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "duration必须大于0",
		})
	}

	// 限制最大时长（防止滥用）
	if duration > 60 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "duration不能超过60秒",
		})
	}

	// 构建音频文件路径 - 使用统一的规范路径格式
	audioFilePath := filepath.Join(s.workPath, videoID, "raw.mp3")

	// 检查音频文件是否存在
	if _, err := os.Stat(audioFilePath); err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "音频文件不存在",
		})
	}

	// 使用FFmpeg提取音频片段
	audioSegment, err := s.extractAudioSegment(audioFilePath, offset, duration, format)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": fmt.Sprintf("提取音频片段失败: %v", err),
		})
	}

	// 设置响应头
	c.Set("Content-Type", s.getMimeType("audio."+format))
	c.Set("Content-Length", strconv.Itoa(len(audioSegment)))
	c.Set("Accept-Ranges", "bytes")
	c.Set("Cache-Control", "public, max-age=3600") // 缓存1小时

	// 返回音频片段
	return c.Send(audioSegment)
}

// extractAudioSegment 使用FFmpeg提取音频片段
func (s *StreamingService) extractAudioSegment(audioFilePath string, offset, duration float64, format string) ([]byte, error) {
	// 构建FFmpeg命令
	var args []string

	// 输入文件
	args = append(args, "-i", audioFilePath)

	// 设置时间偏移和持续时间，使用高精度
	args = append(args, "-ss", fmt.Sprintf("%.6f", offset))

	// 计算精确的结束时间，避免浮点数精度问题
	endTime := offset + duration
	args = append(args, "-to", fmt.Sprintf("%.6f", endTime))

	// 添加调试日志
	log.Printf("提取音频片段: 文件=%s, 偏移=%.6f, 结束时间=%.6f, 持续时间=%.6f", audioFilePath, offset, endTime, duration)

	// 添加精确的时间控制参数
	args = append(args, "-avoid_negative_ts", "make_zero")
	args = append(args, "-fflags", "+genpts")

	// 音频编码设置
	switch format {
	case "mp3":
		args = append(args, "-acodec", "libmp3lame", "-ab", "128k")
	case "wav":
		args = append(args, "-acodec", "pcm_s16le")
	case "aac":
		args = append(args, "-acodec", "aac", "-ab", "128k")
	default:
		args = append(args, "-acodec", "libmp3lame", "-ab", "128k")
	}

	// 输出到stdout
	args = append(args, "-f", format, "pipe:1")

	// 执行FFmpeg命令
	cmd := exec.Command("ffmpeg", args...)

	// 捕获输出
	var stdout bytes.Buffer
	var stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	// 运行命令
	err := cmd.Run()
	if err != nil {
		return nil, fmt.Errorf("FFmpeg执行失败: %v, stderr: %s", err, stderr.String())
	}

	return stdout.Bytes(), nil
}

// getAudioDuration 获取音频文件时长
func (s *StreamingService) getAudioDuration(audioFilePath string) (float64, error) {
	cmd := exec.Command("ffprobe",
		"-v", "quiet",
		"-show_entries", "format=duration",
		"-of", "csv=p=0",
		audioFilePath)

	var stdout bytes.Buffer
	var stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()
	if err != nil {
		return 0, fmt.Errorf("获取音频时长失败: %v, stderr: %s", err, stderr.String())
	}

	durationStr := strings.TrimSpace(stdout.String())
	duration, err := strconv.ParseFloat(durationStr, 64)
	if err != nil {
		return 0, fmt.Errorf("解析音频时长失败: %v", err)
	}

	return duration, nil
}

// SentenceAudioHandler 句子音频处理器
func (s *StreamingService) SentenceAudioHandler(c *fiber.Ctx) error {
	sentenceID := c.Params("sentenceID")

	log.Printf("句子音频处理器被调用: 句子ID=%s", sentenceID)

	if sentenceID == "" {
		log.Printf("参数验证失败: sentenceID=%s", sentenceID)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "句子ID不能为空",
		})
	}

	// 从数据库获取句子信息
	var sentence models.MySentence
	if err := database.DB.First(&sentence, "id = ?", sentenceID).Error; err != nil {
		log.Printf("查询句子失败: %v", err)
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "句子不存在",
		})
	}

	// 将毫秒转换为秒
	offset := float64(sentence.Offset) / 1000.0
	duration := float64(sentence.Duration) / 1000.0

	log.Printf("从数据库获取句子时间信息: 偏移=%.6f秒, 持续时间=%.6f秒", offset, duration)

	// 构建音频文件路径 - 使用统一的规范路径格式
	audioFilePath := filepath.Join(s.workPath, sentence.VideoID, "raw.mp3")

	// 检查音频文件是否存在
	if _, err := os.Stat(audioFilePath); err != nil {
		log.Printf("音频文件不存在: %s", audioFilePath)
		log.Printf("当前工作路径: %s", s.workPath)
		log.Printf("视频ID: %s", sentence.VideoID)

		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "音频文件不存在",
			"debug": fiber.Map{
				"work_path":  s.workPath,
				"video_id":   sentence.VideoID,
				"audio_path": audioFilePath,
			},
		})
	}

	log.Printf("找到音频文件: %s", audioFilePath)

	// 提取句子音频片段
	audioSegment, err := s.extractAudioSegment(audioFilePath, offset, duration, "mp3")
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": fmt.Sprintf("提取句子音频失败: %v", err),
		})
	}

	// 添加调试信息
	log.Printf("音频片段提取完成: 视频ID=%s, 偏移=%.6f, 持续时间=%.6f, 音频数据大小=%d字节",
		sentence.VideoID, offset, duration, len(audioSegment))

	// 验证音频片段时长（可选，用于调试）
	if len(audioSegment) > 0 {
		// 将音频数据写入临时文件以检查时长
		tempFile := filepath.Join(os.TempDir(), fmt.Sprintf("temp_audio_%s.mp3", sentence.VideoID))
		if err := os.WriteFile(tempFile, audioSegment, 0644); err == nil {
			if actualDuration, err := s.getAudioDuration(tempFile); err == nil {
				log.Printf("音频片段实际时长: %.3f秒 (期望: %.3f秒)", actualDuration, duration)
				if math.Abs(actualDuration-duration) > 0.1 {
					log.Printf("警告: 音频片段时长与期望不符，差异: %.3f秒", math.Abs(actualDuration-duration))
				}
			}
			// 清理临时文件
			os.Remove(tempFile)
		}
	}

	// 设置响应头
	c.Set("Content-Type", "audio/mpeg")
	c.Set("Content-Length", strconv.Itoa(len(audioSegment)))
	c.Set("Accept-Ranges", "bytes")
	c.Set("Cache-Control", "public, max-age=3600")

	// 返回音频片段
	return c.Send(audioSegment)
}

// WordAudioHandler 词汇音频处理器
func (s *StreamingService) WordAudioHandler(c *fiber.Ctx) error {
	wordID := c.Params("wordID")

	log.Printf("词汇音频处理器被调用: 词汇ID=%s", wordID)

	if wordID == "" {
		log.Printf("参数验证失败: wordID=%s", wordID)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "词汇ID不能为空",
		})
	}

	// 从数据库获取词汇信息
	var word models.MyWord
	if err := database.DB.First(&word, "id = ?", wordID).Error; err != nil {
		log.Printf("查询词汇失败: %v", err)
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "词汇不存在",
		})
	}

	// 将毫秒转换为秒
	offset := float64(word.Offset) / 1000.0
	duration := float64(word.Duration) / 1000.0

	log.Printf("从数据库获取词汇时间信息: 偏移=%.6f秒, 持续时间=%.6f秒", offset, duration)

	// 构建音频文件路径 - 使用统一的规范路径格式
	audioFilePath := filepath.Join(s.workPath, word.VideoID, "raw.mp3")

	// 检查音频文件是否存在
	if _, err := os.Stat(audioFilePath); err != nil {
		log.Printf("音频文件不存在: %s", audioFilePath)
		log.Printf("当前工作路径: %s", s.workPath)
		log.Printf("视频ID: %s", word.VideoID)

		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "音频文件不存在",
			"debug": fiber.Map{
				"work_path":  s.workPath,
				"video_id":   word.VideoID,
				"audio_path": audioFilePath,
			},
		})
	}

	log.Printf("找到音频文件: %s", audioFilePath)

	// 提取词汇音频片段
	audioSegment, err := s.extractAudioSegment(audioFilePath, offset, duration, "mp3")
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": fmt.Sprintf("提取词汇音频失败: %v", err),
		})
	}

	// 添加调试信息
	log.Printf("词汇音频片段提取完成: 视频ID=%s, 偏移=%.6f, 持续时间=%.6f, 音频数据大小=%d字节",
		word.VideoID, offset, duration, len(audioSegment))

	// 验证音频片段时长（可选，用于调试）
	if len(audioSegment) > 0 {
		// 将音频数据写入临时文件以检查时长
		tempFile := filepath.Join(os.TempDir(), fmt.Sprintf("temp_audio_%s.mp3", word.VideoID))
		if err := os.WriteFile(tempFile, audioSegment, 0644); err == nil {
			if actualDuration, err := s.getAudioDuration(tempFile); err == nil {
				log.Printf("音频片段实际时长: %.3f秒 (期望: %.3f秒)", actualDuration, duration)
				if math.Abs(actualDuration-duration) > 0.1 {
					log.Printf("警告: 音频片段时长与期望不符，差异: %.3f秒", math.Abs(actualDuration-duration))
				}
			}
			// 清理临时文件
			os.Remove(tempFile)
		}
	}

	// 设置响应头
	c.Set("Content-Type", "audio/mpeg")
	c.Set("Content-Length", strconv.Itoa(len(audioSegment)))
	c.Set("Accept-Ranges", "bytes")
	c.Set("Cache-Control", "public, max-age=3600")

	// 返回音频片段
	return c.Send(audioSegment)
}
