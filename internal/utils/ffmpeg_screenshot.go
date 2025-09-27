package utils

import (
	"bufio"
	"bytes"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"
)

// ScreenshotTask 截图任务结构体
type ScreenshotTask struct {
	VideoPath      string
	ScreenshotPath string
	Time           float64
	SentenceID     string
	SentenceIndex  int
	SentenceText   string
}

// ScreenshotResult 截图结果结构体
type ScreenshotResult struct {
	Success       bool
	Error         error
	WorkerID      int
	SentenceID    string
	SentenceIndex int
	SentenceText  string
}

// FFmpegScreenshotTool FFmpeg截图工具类
type FFmpegScreenshotTool struct {
	ffmpegPath string
	mux        sync.RWMutex
}

// NewFFmpegScreenshotTool 创建新的FFmpeg截图工具
func NewFFmpegScreenshotTool() *FFmpegScreenshotTool {
	ffmpegPath := "ffmpeg"

	// 检查ffmpeg是否可用
	if err := checkFFmpegAvailable(ffmpegPath); err != nil {
		log.Printf("警告: ffmpeg不可用: %v", err)
		// 尝试其他可能的路径
		possiblePaths := []string{
			"/usr/bin/ffmpeg",
			"/usr/local/bin/ffmpeg",
			"C:\\ffmpeg\\bin\\ffmpeg.exe",
			"./ffmpeg",
		}

		for _, path := range possiblePaths {
			if err := checkFFmpegAvailable(path); err == nil {
				ffmpegPath = path
				log.Printf("找到ffmpeg: %s", path)
				break
			}
		}
	}

	return &FFmpegScreenshotTool{
		ffmpegPath: ffmpegPath,
	}
}

// checkFFmpegAvailable 检查ffmpeg是否可用
func checkFFmpegAvailable(path string) error {
	cmd := exec.Command(path, "-version")
	return cmd.Run()
}

// GenerateSingleScreenshot 生成单个截图
func (t *FFmpegScreenshotTool) GenerateSingleScreenshot(task ScreenshotTask) error {
	// 确保输出目录存在
	outputDir := filepath.Dir(task.ScreenshotPath)
	if err := os.MkdirAll(outputDir, 0755); err != nil {
		return fmt.Errorf("创建输出目录失败: %v", err)
	}

	// 构建ffmpeg命令
	args := []string{
		"-i", task.VideoPath,
		"-ss", fmt.Sprintf("%.3f", task.Time),
		"-vframes", "1",
		"-q:v", "2", // 高质量
		"-y", // 覆盖输出文件
		task.ScreenshotPath,
	}

	// 执行ffmpeg命令
	cmd := exec.Command(t.ffmpegPath, args...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("ffmpeg执行失败: %v, stderr: %s", err, stderr.String())
	}

	// 验证输出文件是否存在
	if _, err := os.Stat(task.ScreenshotPath); err != nil {
		return fmt.Errorf("截图文件生成失败: %v", err)
	}

	return nil
}

// GenerateBatchScreenshots 批量生成截图
func (t *FFmpegScreenshotTool) GenerateBatchScreenshots(videoPath string, tasks []ScreenshotTask) error {
	if len(tasks) == 0 {
		return nil
	}

	// 使用CPU一半数量作为并发数
	numCPU := runtime.NumCPU()
	concurrency := numCPU / 2
	if concurrency < 1 {
		concurrency = 1
	}
	// 限制最大并发数，避免I/O竞争
	if concurrency > 4 {
		concurrency = 4
	}
	if concurrency > len(tasks) {
		concurrency = len(tasks)
	}

	log.Printf("使用 %d 个Goroutine并行生成截图 (CPU核心数: %d)", concurrency, numCPU)

	// 创建任务通道
	taskChan := make(chan ScreenshotTask, len(tasks))
	resultChan := make(chan ScreenshotResult, len(tasks))

	// 启动工作Goroutine
	var wg sync.WaitGroup
	for i := 0; i < concurrency; i++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()
			for task := range taskChan {
				err := t.GenerateSingleScreenshot(task)
				result := ScreenshotResult{
					Success:       err == nil,
					Error:         err,
					WorkerID:      workerID,
					SentenceID:    task.SentenceID,
					SentenceIndex: task.SentenceIndex,
					SentenceText:  task.SentenceText,
				}
				resultChan <- result
			}
		}(i)
	}

	// 发送任务
	go func() {
		defer close(taskChan)
		for _, task := range tasks {
			taskChan <- task
		}
	}()

	// 等待所有工作Goroutine完成
	go func() {
		wg.Wait()
		close(resultChan)
	}()

	// 收集结果
	successCount := 0
	errorCount := 0
	for result := range resultChan {
		if result.Success {
			successCount++
		} else {
			errorCount++
			log.Printf("生成截图失败 - 句子ID: %s, 错误: %v", result.SentenceID, result.Error)
		}
	}

	log.Printf("批量截图生成完成 - 成功: %d, 失败: %d", successCount, errorCount)

	if errorCount > 0 {
		return fmt.Errorf("部分截图生成失败: %d 个失败", errorCount)
	}

	return nil
}

// GenerateOptimizedBatchScreenshots 优化的批量截图生成（使用内存文件系统）
func (t *FFmpegScreenshotTool) GenerateOptimizedBatchScreenshots(videoPath string, tasks []ScreenshotTask, mfs *MemoryFileSystem) error {
	if len(tasks) == 0 {
		return nil
	}

	// 使用CPU一半数量作为并发数
	numCPU := runtime.NumCPU()
	concurrency := numCPU / 2
	if concurrency < 1 {
		concurrency = 1
	}
	// 限制最大并发数，避免I/O竞争
	if concurrency > 4 {
		concurrency = 4
	}
	if concurrency > len(tasks) {
		concurrency = len(tasks)
	}

	// 创建磁盘I/O监控器
	diskMonitor := NewDiskIOMonitor()

	// 根据磁盘I/O状态调整并发数
	optimalConcurrency := diskMonitor.GetOptimalConcurrency(concurrency)
	if optimalConcurrency != concurrency {
		log.Printf("根据磁盘I/O状态调整并发数: %d -> %d", concurrency, optimalConcurrency)
		concurrency = optimalConcurrency
	}

	log.Printf("使用 %d 个Goroutine并行生成截图", concurrency)

	// 将任务分批处理
	batchSize := 10 // 每批处理10个任务
	batches := t.splitTasksIntoBatches(tasks, batchSize)

	log.Printf("将 %d 个任务分成 %d 批处理，每批最多 %d 个任务", len(tasks), len(batches), batchSize)

	// 创建批次任务通道
	taskChan := make(chan []ScreenshotTask, len(batches))
	resultChan := make(chan ScreenshotResult, len(tasks))

	// 启动工作Goroutine进行批量处理
	var wg sync.WaitGroup
	for i := 0; i < concurrency; i++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()
			for batch := range taskChan {
				// 使用批量处理
				if err := t.generateScreenshotsBatchOptimized(videoPath, batch, mfs); err != nil {
					log.Printf("工作Goroutine %d: 批量处理失败: %v", workerID, err)
					// 发送失败结果
					for _, task := range batch {
						result := ScreenshotResult{
							Success:       false,
							Error:         err,
							WorkerID:      workerID,
							SentenceID:    task.SentenceID,
							SentenceIndex: task.SentenceIndex,
							SentenceText:  task.SentenceText,
						}
						resultChan <- result
					}
				} else {
					// 发送成功结果
					for _, task := range batch {
						result := ScreenshotResult{
							Success:       true,
							Error:         nil,
							WorkerID:      workerID,
							SentenceID:    task.SentenceID,
							SentenceIndex: task.SentenceIndex,
							SentenceText:  task.SentenceText,
						}
						resultChan <- result
					}
				}
			}
		}(i)
	}

	// 发送任务批次
	go func() {
		defer close(taskChan)
		for _, batch := range batches {
			taskChan <- batch
		}
	}()

	// 等待所有工作Goroutine完成
	go func() {
		wg.Wait()
		close(resultChan)
	}()

	// 收集结果
	successCount := 0
	errorCount := 0
	for result := range resultChan {
		if result.Success {
			successCount++
		} else {
			errorCount++
			log.Printf("生成截图失败 - 句子ID: %s, 错误: %v", result.SentenceID, result.Error)
		}
	}

	log.Printf("优化批量截图生成完成 - 成功: %d, 失败: %d", successCount, errorCount)

	if errorCount > 0 {
		return fmt.Errorf("部分截图生成失败: %d 个失败", errorCount)
	}

	return nil
}

// generateScreenshotsBatchOptimized 优化的批量截图生成实现
func (t *FFmpegScreenshotTool) generateScreenshotsBatchOptimized(videoPath string, tasks []ScreenshotTask, mfs *MemoryFileSystem) error {
	// 按时间排序任务，减少视频文件寻址
	t.sortTasksByTime(tasks)

	// 批量处理截图
	for _, task := range tasks {
		// 确保输出目录存在
		outputDir := filepath.Dir(task.ScreenshotPath)
		if err := os.MkdirAll(outputDir, 0755); err != nil {
			return fmt.Errorf("创建输出目录失败: %v", err)
		}

		// 构建ffmpeg命令
		args := []string{
			"-i", videoPath,
			"-ss", fmt.Sprintf("%.3f", task.Time),
			"-vframes", "1",
			"-q:v", "2", // 高质量
			"-y", // 覆盖输出文件
			task.ScreenshotPath,
		}

		// 执行ffmpeg命令
		cmd := exec.Command(t.ffmpegPath, args...)
		var stderr bytes.Buffer
		cmd.Stderr = &stderr

		if err := cmd.Run(); err != nil {
			return fmt.Errorf("ffmpeg执行失败: %v, stderr: %s", err, stderr.String())
		}

		// 验证输出文件是否存在
		if _, err := os.Stat(task.ScreenshotPath); err != nil {
			return fmt.Errorf("截图文件生成失败: %v", err)
		}

		// 如果使用内存文件系统，将文件写入内存
		if mfs != nil {
			if data, err := os.ReadFile(task.ScreenshotPath); err == nil {
				mfs.WriteFile(task.ScreenshotPath, data)
			}
		}
	}

	return nil
}

// sortTasksByTime 按时间排序任务
func (t *FFmpegScreenshotTool) sortTasksByTime(tasks []ScreenshotTask) {
	for i := 0; i < len(tasks)-1; i++ {
		for j := i + 1; j < len(tasks); j++ {
			if tasks[i].Time > tasks[j].Time {
				tasks[i], tasks[j] = tasks[j], tasks[i]
			}
		}
	}
}

// splitTasksIntoBatches 将任务分批
func (t *FFmpegScreenshotTool) splitTasksIntoBatches(tasks []ScreenshotTask, batchSize int) [][]ScreenshotTask {
	var batches [][]ScreenshotTask
	for i := 0; i < len(tasks); i += batchSize {
		end := i + batchSize
		if end > len(tasks) {
			end = len(tasks)
		}
		batches = append(batches, tasks[i:end])
	}
	return batches
}

// GetVideoInfo 获取视频信息
func (t *FFmpegScreenshotTool) GetVideoInfo(videoPath string) (map[string]interface{}, error) {
	args := []string{
		"-i", videoPath,
		"-f", "null",
		"-",
	}

	cmd := exec.Command(t.ffmpegPath, args...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr

	// 执行命令（预期会失败，因为输出到null）
	cmd.Run()

	// 解析stderr输出获取视频信息
	info := make(map[string]interface{})
	scanner := bufio.NewScanner(strings.NewReader(stderr.String()))

	for scanner.Scan() {
		line := scanner.Text()

		// 解析时长
		if strings.Contains(line, "Duration:") {
			if duration := t.parseDuration(line); duration > 0 {
				info["duration"] = duration
			}
		}

		// 解析分辨率
		if strings.Contains(line, "Video:") {
			if width, height := t.parseResolution(line); width > 0 && height > 0 {
				info["width"] = width
				info["height"] = height
			}
		}

		// 解析帧率
		if strings.Contains(line, "fps") {
			if fps := t.parseFPS(line); fps > 0 {
				info["fps"] = fps
			}
		}
	}

	return info, nil
}

// parseDuration 解析视频时长
func (t *FFmpegScreenshotTool) parseDuration(line string) float64 {
	// 查找 "Duration: 00:01:23.45" 格式
	if idx := strings.Index(line, "Duration:"); idx != -1 {
		durationStr := strings.TrimSpace(line[idx+9:])
		if idx = strings.Index(durationStr, ","); idx != -1 {
			durationStr = strings.TrimSpace(durationStr[:idx])
		}

		// 解析 HH:MM:SS.mmm 格式
		parts := strings.Split(durationStr, ":")
		if len(parts) == 3 {
			hours, _ := strconv.Atoi(parts[0])
			minutes, _ := strconv.Atoi(parts[1])
			seconds, _ := strconv.ParseFloat(parts[2], 64)

			return float64(hours*3600+minutes*60) + seconds
		}
	}
	return 0
}

// parseResolution 解析视频分辨率
func (t *FFmpegScreenshotTool) parseResolution(line string) (int, int) {
	// 查找 "1920x1080" 格式
	if idx := strings.Index(line, "Video:"); idx != -1 {
		videoPart := line[idx:]
		if idx = strings.Index(videoPart, ","); idx != -1 {
			videoPart = videoPart[:idx]
		}

		// 查找分辨率模式
		resPatterns := []string{"x", "X"}
		for _, pattern := range resPatterns {
			if idx = strings.Index(videoPart, pattern); idx != -1 {
				// 向前查找数字
				start := idx - 1
				for start >= 0 && (videoPart[start] >= '0' && videoPart[start] <= '9') {
					start--
				}
				start++

				// 向后查找数字
				end := idx + 1
				for end < len(videoPart) && (videoPart[end] >= '0' && videoPart[end] <= '9') {
					end++
				}

				if start < idx && end > idx {
					widthStr := videoPart[start:idx]
					heightStr := videoPart[idx+1 : end]

					width, _ := strconv.Atoi(widthStr)
					height, _ := strconv.Atoi(heightStr)

					if width > 0 && height > 0 {
						return width, height
					}
				}
			}
		}
	}
	return 0, 0
}

// parseFPS 解析帧率
func (t *FFmpegScreenshotTool) parseFPS(line string) float64 {
	// 查找 "25 fps" 格式
	if idx := strings.Index(line, "fps"); idx != -1 {
		// 向前查找数字
		start := idx - 1
		for start >= 0 && (line[start] >= '0' && line[start] <= '9' || line[start] == '.') {
			start--
		}
		start++

		if start < idx {
			fpsStr := line[start:idx]
			if fps, err := strconv.ParseFloat(fpsStr, 64); err == nil {
				return fps
			}
		}
	}
	return 0
}

// GenerateScreenshot 生成单个截图（简化版本）
func (t *FFmpegScreenshotTool) GenerateScreenshot(videoPath, outputPath string, time float64) error {
	// 确保输出目录存在
	outputDir := filepath.Dir(outputPath)
	if err := os.MkdirAll(outputDir, 0755); err != nil {
		return fmt.Errorf("创建输出目录失败: %v", err)
	}

	// 构建ffmpeg命令
	args := []string{
		"-ss", fmt.Sprintf("%.3f", time),
		"-i", videoPath,
		"-vframes", "1",
		"-q:v", "2", // 高质量
		"-y", // 覆盖输出文件
		outputPath,
	}

	// 执行ffmpeg命令
	cmd := exec.Command(t.ffmpegPath, args...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("FFmpeg执行失败: %v, 输出: %s", err, stderr.String())
	}

	// 验证输出文件是否存在
	if _, err := os.Stat(outputPath); err != nil {
		return fmt.Errorf("截图文件生成失败: %v", err)
	}

	return nil
}

// MemoryFileSystem 内存文件系统
type MemoryFileSystem struct {
	files map[string][]byte
	mux   sync.RWMutex
}

// NewMemoryFileSystem 创建新的内存文件系统
func NewMemoryFileSystem() *MemoryFileSystem {
	return &MemoryFileSystem{
		files: make(map[string][]byte),
	}
}

// WriteFile 写入文件到内存
func (mfs *MemoryFileSystem) WriteFile(filename string, data []byte) error {
	mfs.mux.Lock()
	defer mfs.mux.Unlock()
	mfs.files[filename] = data
	return nil
}

// ReadFile 从内存读取文件
func (mfs *MemoryFileSystem) ReadFile(filename string) ([]byte, error) {
	mfs.mux.RLock()
	defer mfs.mux.RUnlock()

	if data, exists := mfs.files[filename]; exists {
		return data, nil
	}
	return nil, fmt.Errorf("文件不存在: %s", filename)
}

// FlushToDisk 将内存文件刷新到磁盘
func (mfs *MemoryFileSystem) FlushToDisk(filename, diskPath string) error {
	mfs.mux.RLock()
	data, exists := mfs.files[filename]
	mfs.mux.RUnlock()

	if !exists {
		return fmt.Errorf("内存中不存在文件: %s", filename)
	}

	// 确保目录存在
	dir := filepath.Dir(diskPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("创建目录失败: %v", err)
	}

	// 写入磁盘
	if err := os.WriteFile(diskPath, data, 0644); err != nil {
		return fmt.Errorf("写入磁盘失败: %v", err)
	}

	return nil
}

// GetStats 获取统计信息
func (mfs *MemoryFileSystem) GetStats() map[string]interface{} {
	mfs.mux.RLock()
	defer mfs.mux.RUnlock()

	totalSize := 0
	for _, data := range mfs.files {
		totalSize += len(data)
	}

	return map[string]interface{}{
		"file_count": len(mfs.files),
		"total_size": totalSize,
		"timestamp":  time.Now().Format(time.RFC3339),
	}
}

// GetMemoryUsage 获取内存使用情况
func (mfs *MemoryFileSystem) GetMemoryUsage() map[string]interface{} {
	mfs.mux.RLock()
	defer mfs.mux.RUnlock()

	totalSize := 0
	for _, data := range mfs.files {
		totalSize += len(data)
	}

	return map[string]interface{}{
		"file_count":       len(mfs.files),
		"total_size_bytes": totalSize,
		"total_size_mb":    float64(totalSize) / 1024 / 1024,
	}
}

// ShouldFlushToDisk 判断是否应该刷新到磁盘
func (mfs *MemoryFileSystem) ShouldFlushToDisk() bool {
	mfs.mux.RLock()
	defer mfs.mux.RUnlock()

	totalSize := 0
	for _, data := range mfs.files {
		totalSize += len(data)
	}

	// 如果内存使用超过100MB，建议刷新到磁盘
	return totalSize > 100*1024*1024
}

// DiskIOMonitor 磁盘I/O监控器
type DiskIOMonitor struct {
	lastReadBytes  uint64
	lastWriteBytes uint64
	lastReadTime   time.Time
	lastWriteTime  time.Time
	mux            sync.RWMutex
}

// NewDiskIOMonitor 创建新的磁盘I/O监控器
func NewDiskIOMonitor() *DiskIOMonitor {
	return &DiskIOMonitor{
		lastReadTime:  time.Now(),
		lastWriteTime: time.Now(),
	}
}

// GetDiskIOStats 获取磁盘I/O统计信息
func (dim *DiskIOMonitor) GetDiskIOStats() map[string]interface{} {
	dim.mux.RLock()
	defer dim.mux.RUnlock()

	return map[string]interface{}{
		"last_read_bytes":  dim.lastReadBytes,
		"last_write_bytes": dim.lastWriteBytes,
		"last_read_time":   dim.lastReadTime.Format(time.RFC3339),
		"last_write_time":  dim.lastWriteTime.Format(time.RFC3339),
	}
}

// GetRealDiskIOStats 获取真实的磁盘I/O统计信息
func (dim *DiskIOMonitor) GetRealDiskIOStats() map[string]interface{} {
	// 这里可以集成真实的磁盘I/O监控
	// 目前返回模拟数据
	return map[string]interface{}{
		"read_bytes_per_sec":  1024 * 1024, // 1MB/s
		"write_bytes_per_sec": 512 * 1024,  // 512KB/s
		"io_utilization":      0.3,         // 30%
		"timestamp":           time.Now().Format(time.RFC3339),
	}
}

// ShouldThrottle 判断是否应该限制I/O
func (dim *DiskIOMonitor) ShouldThrottle() bool {
	stats := dim.GetRealDiskIOStats()
	if ioUtil, ok := stats["io_utilization"].(float64); ok {
		return ioUtil > 0.8 // 如果I/O利用率超过80%，建议限制
	}
	return false
}

// GetOptimalConcurrency 获取最优并发数
func (dim *DiskIOMonitor) GetOptimalConcurrency(baseConcurrency int) int {
	if dim.ShouldThrottle() {
		// 如果I/O压力大，减少并发数
		return max(1, baseConcurrency/2)
	}
	return baseConcurrency
}

// max 返回两个整数中的较大值
func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

// 全局FFmpeg截图工具实例
var GlobalFFmpegScreenshotTool = NewFFmpegScreenshotTool()
