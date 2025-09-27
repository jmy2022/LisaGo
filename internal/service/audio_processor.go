package service

import (
	"encoding/json"
	"fmt"
	"github.com/gofiber/fiber/v2"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
)

// AudioProcessor 音频处理器
type AudioProcessor struct {
	ffmpegPath string
	workPath   string
	gpuInfo    *GPUInfo
}

// GPUInfo GPU信息结构
type GPUInfo struct {
	Name        string `json:"name"`
	Memory      string `json:"memory"`
	Usage       string `json:"usage"`
	Temp        string `json:"temp"`
	MemoryUsage string `json:"memory_usage"`
	Driver      string `json:"driver"`
	Status      string `json:"status"`
	Type        string `json:"type"` // nvidia, amd, intel, none
}

// AudioInfo 音频信息
type AudioInfo struct {
	Duration   float64 `json:"duration"`
	Bitrate    int     `json:"bitrate"`
	SampleRate int     `json:"sample_rate"`
	Channels   int     `json:"channels"`
	Format     string  `json:"format"`
	Codec      string  `json:"codec"`
	FileSize   int64   `json:"file_size"`
	Title      string  `json:"title,omitempty"`
	Artist     string  `json:"artist,omitempty"`
	Album      string  `json:"album,omitempty"`
	Year       string  `json:"year,omitempty"`
}

// AudioConversionOptions 音频转换选项
type AudioConversionOptions struct {
	Format     string  `json:"format"`      // 输出格式 (mp3, wav, ogg, m4a)
	Bitrate    int     `json:"bitrate"`     // 比特率 (kbps)
	SampleRate int     `json:"sample_rate"` // 采样率 (Hz)
	Channels   int     `json:"channels"`    // 声道数
	Quality    int     `json:"quality"`     // 质量 (0-9)
	StartTime  float64 `json:"start_time"`  // 开始时间 (秒)
	Duration   float64 `json:"duration"`    // 持续时间 (秒)
	UseGPU     bool    `json:"use_gpu"`     // 是否使用GPU加速
}

// NewAudioProcessor 创建新的音频处理器
func NewAudioProcessor(workPath string) *AudioProcessor {
	ap := &AudioProcessor{
		ffmpegPath: "ffmpeg", // 假设 ffmpeg 在 PATH 中
		workPath:   workPath,
	}

	// 检测GPU信息
	ap.gpuInfo = ap.detectGPU()

	return ap
}

// GetGPUInfo 获取GPU信息
func (ap *AudioProcessor) GetGPUInfo() *GPUInfo {
	return ap.gpuInfo
}

// detectGPU 检测GPU
func (ap *AudioProcessor) detectGPU() *GPUInfo {
	// 首先尝试获取NVIDIA GPU信息
	nvidiaInfo := ap.getNvidiaGPUInfo()
	if nvidiaInfo.Status == "available" {
		nvidiaInfo.Type = "nvidia"
		return nvidiaInfo
	}

	// 尝试获取AMD GPU信息
	amdInfo := ap.getAMDGPUInfo()
	if amdInfo.Status == "available" {
		amdInfo.Type = "amd"
		return amdInfo
	}

	// 尝试获取Intel GPU信息
	intelInfo := ap.getIntelGPUInfo()
	if intelInfo.Status == "available" {
		intelInfo.Type = "intel"
		return intelInfo
	}

	// 如果没有找到任何GPU，返回无GPU信息
	return &GPUInfo{
		Name:        "无GPU",
		Memory:      "N/A",
		Usage:       "N/A",
		Temp:        "N/A",
		MemoryUsage: "N/A",
		Driver:      "N/A",
		Status:      "not_available",
		Type:        "none",
	}
}

// getNvidiaGPUInfo 获取NVIDIA GPU信息
func (ap *AudioProcessor) getNvidiaGPUInfo() *GPUInfo {
	// 检查nvidia-smi是否可用
	_, err := exec.LookPath("nvidia-smi")
	if err != nil {
		return &GPUInfo{Status: "not_available"}
	}

	var cmd *exec.Cmd
	if runtime.GOOS == "windows" {
		cmd = exec.Command("nvidia-smi", "--query-gpu=name,memory.total,memory.used,utilization.gpu,temperature.gpu,driver_version", "--format=csv,noheader,nounits")
	} else {
		cmd = exec.Command("nvidia-smi", "--query-gpu=name,memory.total,memory.used,utilization.gpu,temperature.gpu,driver_version", "--format=csv,noheader,nounits")
	}

	output, err := cmd.Output()
	if err != nil {
		return &GPUInfo{Status: "error"}
	}

	lines := strings.Split(strings.TrimSpace(string(output)), "\n")
	if len(lines) == 0 {
		return &GPUInfo{Status: "no_output"}
	}

	// 解析第一行GPU信息
	parts := strings.Split(lines[0], ", ")
	if len(parts) < 6 {
		return &GPUInfo{Status: "format_error"}
	}

	name := strings.TrimSpace(parts[0])
	memoryTotal, _ := strconv.Atoi(strings.TrimSpace(parts[1]))
	memoryUsed, _ := strconv.Atoi(strings.TrimSpace(parts[2]))
	usage, _ := strconv.Atoi(strings.TrimSpace(parts[3]))
	temp, _ := strconv.Atoi(strings.TrimSpace(parts[4]))
	driver := strings.TrimSpace(parts[5])

	// 计算内存使用率
	memoryUsagePercent := 0.0
	if memoryTotal > 0 {
		memoryUsagePercent = float64(memoryUsed) / float64(memoryTotal) * 100
	}

	return &GPUInfo{
		Name:        name,
		Memory:      fmt.Sprintf("%d/%d MB", memoryUsed, memoryTotal),
		Usage:       fmt.Sprintf("%d%%", usage),
		Temp:        fmt.Sprintf("%d°C", temp),
		MemoryUsage: fmt.Sprintf("%.1f%%", memoryUsagePercent),
		Driver:      driver,
		Status:      "available",
	}
}

// getAMDGPUInfo 获取AMD GPU信息
func (ap *AudioProcessor) getAMDGPUInfo() *GPUInfo {
	// 检查rocm-smi是否可用
	_, err := exec.LookPath("rocm-smi")
	if err != nil {
		return &GPUInfo{Status: "not_available"}
	}

	cmd := exec.Command("rocm-smi", "--showproductname", "--showmeminfo", "vram", "--showtemp", "--showutilization")
	output, err := cmd.Output()
	if err != nil {
		return &GPUInfo{Status: "error"}
	}

	// 解析AMD GPU信息（简化版本）
	outputStr := string(output)
	if strings.Contains(outputStr, "GPU") {
		return &GPUInfo{
			Name:        "AMD GPU",
			Memory:      "N/A",
			Usage:       "N/A",
			Temp:        "N/A",
			MemoryUsage: "N/A",
			Driver:      "ROCm",
			Status:      "available",
		}
	}

	return &GPUInfo{Status: "not_available"}
}

// getIntelGPUInfo 获取Intel GPU信息
func (ap *AudioProcessor) getIntelGPUInfo() *GPUInfo {
	// 在Linux上尝试获取Intel GPU信息
	if runtime.GOOS == "linux" {
		// 检查是否存在Intel GPU设备
		cmd := exec.Command("lspci")
		output, err := cmd.Output()
		if err == nil && strings.Contains(string(output), "Intel") {
			return &GPUInfo{
				Name:        "Intel GPU",
				Memory:      "N/A",
				Usage:       "N/A",
				Temp:        "N/A",
				MemoryUsage: "N/A",
				Driver:      "i915",
				Status:      "available",
			}
		}
	}

	return &GPUInfo{Status: "not_available"}
}

// buildGPUArgs 构建GPU加速参数
func (ap *AudioProcessor) buildGPUArgs(options AudioConversionOptions) []string {
	var args []string

	if !options.UseGPU || ap.gpuInfo.Status != "available" {
		return args
	}

	switch ap.gpuInfo.Type {
	case "nvidia":
		// NVIDIA GPU加速
		args = append(args, "-hwaccel", "cuda")
		args = append(args, "-hwaccel_output_format", "cuda")
		// 使用NVIDIA编码器
		if options.Format == "mp3" {
			args = append(args, "-c:a", "aac") // NVIDIA不支持直接MP3编码，使用AAC
		} else if options.Format == "aac" {
			args = append(args, "-c:a", "aac")
		} else if options.Format == "m4a" {
			args = append(args, "-c:a", "aac")
		}
	case "amd":
		// AMD GPU加速
		args = append(args, "-hwaccel", "amf")
		args = append(args, "-hwaccel_output_format", "amf")
		// 使用AMD编码器
		if options.Format == "mp3" {
			args = append(args, "-c:a", "aac")
		} else if options.Format == "aac" {
			args = append(args, "-c:a", "aac")
		} else if options.Format == "m4a" {
			args = append(args, "-c:a", "aac")
		}
	case "intel":
		// Intel GPU加速
		args = append(args, "-hwaccel", "qsv")
		args = append(args, "-hwaccel_output_format", "qsv")
		// 使用Intel编码器
		if options.Format == "mp3" {
			args = append(args, "-c:a", "aac")
		} else if options.Format == "aac" {
			args = append(args, "-c:a", "aac")
		} else if options.Format == "m4a" {
			args = append(args, "-c:a", "aac")
		}
	}

	return args
}

// GetAudioInfo 获取音频文件信息
func (ap *AudioProcessor) GetAudioInfo(filePath string) (*AudioInfo, error) {
	// 检查文件是否存在
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		return nil, fmt.Errorf("文件不存在: %s", filePath)
	}

	// 使用 ffprobe 获取音频信息
	cmd := exec.Command("ffprobe",
		"-v", "quiet",
		"-print_format", "json",
		"-show_format",
		"-show_streams",
		filePath)

	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("ffprobe 执行失败: %v", err)
	}

	// 解析 JSON 输出
	var probeResult struct {
		Format struct {
			Duration string `json:"duration"`
			Bitrate  string `json:"bit_rate"`
			Size     string `json:"size"`
			Tags     struct {
				Title  string `json:"title"`
				Artist string `json:"artist"`
				Album  string `json:"album"`
				Year   string `json:"date"`
			} `json:"tags"`
		} `json:"format"`
		Streams []struct {
			CodecType  string `json:"codec_type"`
			CodecName  string `json:"codec_name"`
			SampleRate string `json:"sample_rate"`
			Channels   int    `json:"channels"`
		} `json:"streams"`
	}

	if err := json.Unmarshal(output, &probeResult); err != nil {
		return nil, fmt.Errorf("解析音频信息失败: %v", err)
	}

	// 获取音频流信息
	var audioStream struct {
		CodecName  string `json:"codec_name"`
		SampleRate string `json:"sample_rate"`
		Channels   int    `json:"channels"`
	}

	for _, stream := range probeResult.Streams {
		if stream.CodecType == "audio" {
			audioStream.CodecName = stream.CodecName
			audioStream.SampleRate = stream.SampleRate
			audioStream.Channels = stream.Channels
			break
		}
	}

	// 解析数值
	duration, _ := strconv.ParseFloat(probeResult.Format.Duration, 64)
	bitrate, _ := strconv.Atoi(probeResult.Format.Bitrate)
	sampleRate, _ := strconv.Atoi(audioStream.SampleRate)
	fileSize, _ := strconv.ParseInt(probeResult.Format.Size, 10, 64)

	// 获取文件扩展名作为格式
	format := strings.ToUpper(strings.TrimPrefix(filepath.Ext(filePath), "."))

	return &AudioInfo{
		Duration:   duration,
		Bitrate:    bitrate,
		SampleRate: sampleRate,
		Channels:   audioStream.Channels,
		Format:     format,
		Codec:      audioStream.CodecName,
		FileSize:   fileSize,
		Title:      probeResult.Format.Tags.Title,
		Artist:     probeResult.Format.Tags.Artist,
		Album:      probeResult.Format.Tags.Album,
		Year:       probeResult.Format.Tags.Year,
	}, nil
}

// ConvertAudio 转换音频格式（支持GPU加速）
func (ap *AudioProcessor) ConvertAudio(inputPath, outputPath string, options AudioConversionOptions) error {
	// 构建 ffmpeg 命令
	args := []string{"-i", inputPath}

	// 添加GPU加速参数
	if options.UseGPU {
		gpuArgs := ap.buildGPUArgs(options)
		args = append(args, gpuArgs...)
	}

	// 添加音频过滤器
	var filters []string

	// 设置比特率
	if options.Bitrate > 0 {
		args = append(args, "-b:a", fmt.Sprintf("%dk", options.Bitrate))
	}

	// 设置采样率
	if options.SampleRate > 0 {
		filters = append(filters, fmt.Sprintf("aresample=%d", options.SampleRate))
	}

	// 设置声道数
	if options.Channels > 0 {
		filters = append(filters, fmt.Sprintf("aformat=channel_layouts=stereo"))
	}

	// 设置开始时间和持续时间
	if options.StartTime > 0 || options.Duration > 0 {
		startTime := options.StartTime
		duration := options.Duration
		if duration > 0 {
			filters = append(filters, fmt.Sprintf("atrim=start=%f:duration=%f", startTime, duration))
		} else {
			filters = append(filters, fmt.Sprintf("atrim=start=%f", startTime))
		}
	}

	// 添加过滤器
	if len(filters) > 0 {
		args = append(args, "-af", strings.Join(filters, ","))
	}

	// 设置质量
	if options.Quality > 0 {
		switch options.Format {
		case "mp3":
			args = append(args, "-q:a", strconv.Itoa(options.Quality))
		case "ogg":
			args = append(args, "-q:a", strconv.Itoa(options.Quality))
		}
	}

	// 输出文件
	args = append(args, outputPath)

	// 执行转换
	cmd := exec.Command("ffmpeg", args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	return cmd.Run()
}

// ConvertAudioWithGPU 使用GPU加速转换音频
func (ap *AudioProcessor) ConvertAudioWithGPU(inputPath, outputPath string, options AudioConversionOptions) error {
	// 强制启用GPU加速
	options.UseGPU = true
	return ap.ConvertAudio(inputPath, outputPath, options)
}

// ExtractAudioSegment 提取音频片段（支持GPU加速）
func (ap *AudioProcessor) ExtractAudioSegment(inputPath, outputPath string, startTime, duration float64, useGPU bool) error {
	args := []string{"-i", inputPath}

	// 添加GPU加速参数
	if useGPU && ap.gpuInfo.Status == "available" {
		gpuArgs := ap.buildGPUArgs(AudioConversionOptions{UseGPU: true})
		args = append(args, gpuArgs...)
	}

	args = append(args,
		"-ss", fmt.Sprintf("%f", startTime),
		"-t", fmt.Sprintf("%f", duration),
		"-c", "copy", // 复制编码，不重新编码
		outputPath,
	)

	cmd := exec.Command("ffmpeg", args...)
	return cmd.Run()
}

// GenerateWaveform 生成音频波形图
func (ap *AudioProcessor) GenerateWaveform(inputPath, outputPath string, width, height int) error {
	// 使用 ffmpeg 生成波形图
	args := []string{
		"-i", inputPath,
		"-filter_complex", fmt.Sprintf("showwavespic=s=%dx%d", width, height),
		"-frames:v", "1",
		outputPath,
	}

	cmd := exec.Command("ffmpeg", args...)
	return cmd.Run()
}

// AnalyzeAudio 分析音频特征
func (ap *AudioProcessor) AnalyzeAudio(filePath string) (map[string]interface{}, error) {
	info, err := ap.GetAudioInfo(filePath)
	if err != nil {
		return nil, err
	}

	// 计算音频特征
	analysis := map[string]interface{}{
		"basic_info": info,
		"analysis": map[string]interface{}{
			"duration_minutes": info.Duration / 60,
			"file_size_mb":     float64(info.FileSize) / (1024 * 1024),
			"bitrate_kbps":     info.Bitrate / 1000,
			"quality_score":    ap.calculateQualityScore(info),
		},
		"gpu_info": ap.gpuInfo,
	}

	return analysis, nil
}

// calculateQualityScore 计算音频质量分数
func (ap *AudioProcessor) calculateQualityScore(info *AudioInfo) float64 {
	score := 0.0

	// 基于比特率评分
	if info.Bitrate >= 320000 {
		score += 40
	} else if info.Bitrate >= 256000 {
		score += 35
	} else if info.Bitrate >= 192000 {
		score += 30
	} else if info.Bitrate >= 128000 {
		score += 25
	} else {
		score += 20
	}

	// 基于采样率评分
	if info.SampleRate >= 48000 {
		score += 30
	} else if info.SampleRate >= 44100 {
		score += 25
	} else if info.SampleRate >= 22050 {
		score += 20
	} else {
		score += 15
	}

	// 基于声道数评分
	if info.Channels >= 2 {
		score += 30
	} else {
		score += 15
	}

	return score
}

// BatchProcess 批量处理音频文件
func (ap *AudioProcessor) BatchProcess(inputDir, outputDir string, options AudioConversionOptions) error {
	files, err := filepath.Glob(filepath.Join(inputDir, "*.mp3"))
	if err != nil {
		return err
	}

	for _, file := range files {
		filename := filepath.Base(file)
		outputPath := filepath.Join(outputDir, filename)

		// 处理文件
		if err := ap.ConvertAudio(file, outputPath, options); err != nil {
			// 记录错误但继续处理其他文件
			continue
		}
	}

	return nil
}

// GetAudioInfoHandler HTTP处理器
func (ap *AudioProcessor) GetAudioInfoHandler(c *fiber.Ctx) error {
	filename := c.Params("filename")
	if filename == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "文件名不能为空",
		})
	}

	filePath := filepath.Join(ap.workPath, filename)
	info, err := ap.GetAudioInfo(filePath)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    info,
	})
}

// ConvertAudioHandler HTTP处理器
func (ap *AudioProcessor) ConvertAudioHandler(c *fiber.Ctx) error {
	var request struct {
		InputFile  string                 `json:"input_file"`
		OutputFile string                 `json:"output_file"`
		Options    AudioConversionOptions `json:"options"`
	}

	if err := c.BodyParser(&request); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "无效的请求格式",
		})
	}

	inputPath := filepath.Join(ap.workPath, request.InputFile)
	outputPath := filepath.Join(ap.workPath, request.OutputFile)

	if err := ap.ConvertAudio(inputPath, outputPath, request.Options); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"message": "音频转换完成",
	})
}

// GetGPUInfoHandler GPU信息处理器
func (ap *AudioProcessor) GetGPUInfoHandler(c *fiber.Ctx) error {
	return c.JSON(fiber.Map{
		"success": true,
		"data":    ap.gpuInfo,
	})
}
