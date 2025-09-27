package handlers

import (
	"LisaGo/internal/service"
	"fmt"
	"github.com/gofiber/fiber/v2"
	"os"
	"path/filepath"
	"strconv"
	"time"
)

// GPUAccelerationHandler GPU加速处理器
type GPUAccelerationHandler struct {
	audioProcessor *service.AudioProcessor
}

// NewGPUAccelerationHandler 创建新的GPU加速处理器
func NewGPUAccelerationHandler(audioProcessor *service.AudioProcessor) *GPUAccelerationHandler {
	return &GPUAccelerationHandler{
		audioProcessor: audioProcessor,
	}
}

// TestGPUConversionHandler 测试GPU转换处理器
func (h *GPUAccelerationHandler) TestGPUConversionHandler(c *fiber.Ctx) error {
	// 获取上传的文件
	file, err := c.FormFile("file")
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   "文件上传失败: " + err.Error(),
		})
	}

	// 获取转换参数
	useGPU := c.FormValue("use_gpu") == "true"
	format := c.FormValue("format")
	bitrateStr := c.FormValue("bitrate")
	qualityStr := c.FormValue("quality")

	// 解析参数
	bitrate := 128
	if bitrateStr != "" {
		if b, err := strconv.Atoi(bitrateStr); err == nil {
			bitrate = b
		}
	}

	quality := 5
	if qualityStr != "" {
		if q, err := strconv.Atoi(qualityStr); err == nil {
			quality = q
		}
	}

	// 保存上传的文件
	workPath := os.Getenv("WORK_PATH")
	if workPath == "" {
		workPath = "./tmp"
	}

	// 确保目录存在
	if err := os.MkdirAll(workPath, 0755); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"error":   "创建目录失败: " + err.Error(),
		})
	}

	// 生成输入和输出文件路径
	inputPath := filepath.Join(workPath, "test_input_"+file.Filename)
	outputPath := filepath.Join(workPath, "test_output."+format)

	// 保存上传的文件
	if err := c.SaveFile(file, inputPath); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"error":   "保存文件失败: " + err.Error(),
		})
	}

	// 设置转换选项
	options := service.AudioConversionOptions{
		Format:  format,
		Bitrate: bitrate,
		Quality: quality,
		UseGPU:  useGPU,
	}

	// 执行转换
	if err := h.audioProcessor.ConvertAudio(inputPath, outputPath, options); err != nil {
		// 清理临时文件
		os.Remove(inputPath)
		os.Remove(outputPath)

		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"error":   "音频转换失败: " + err.Error(),
		})
	}

	// 获取输出文件信息
	outputInfo, err := h.audioProcessor.GetAudioInfo(outputPath)
	if err != nil {
		outputInfo = nil
	}

	// 清理临时文件
	os.Remove(inputPath)
	os.Remove(outputPath)

	// 返回成功结果
	result := fiber.Map{
		"success": true,
		"message": "GPU转换测试成功完成",
		"data": fiber.Map{
			"use_gpu":  useGPU,
			"format":   format,
			"bitrate":  bitrate,
			"quality":  quality,
			"gpu_info": h.audioProcessor.GetGPUInfo(),
		},
	}

	if outputInfo != nil {
		result["data"].(fiber.Map)["output_info"] = outputInfo
	}

	return c.JSON(result)
}

// GetGPUInfoHandler 获取GPU信息处理器
func (h *GPUAccelerationHandler) GetGPUInfoHandler(c *fiber.Ctx) error {
	gpuInfo := h.audioProcessor.GetGPUInfo()
	return c.JSON(fiber.Map{
		"success": true,
		"data":    gpuInfo,
	})
}

// BatchGPUConversionHandler 批量GPU转换处理器
func (h *GPUAccelerationHandler) BatchGPUConversionHandler(c *fiber.Ctx) error {
	var request struct {
		InputFiles []string                       `json:"input_files"`
		OutputDir  string                         `json:"output_dir"`
		Options    service.AudioConversionOptions `json:"options"`
	}

	if err := c.BodyParser(&request); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   "无效的请求格式",
		})
	}

	// 验证输入文件
	if len(request.InputFiles) == 0 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   "没有指定输入文件",
		})
	}

	// 确保输出目录存在
	if err := os.MkdirAll(request.OutputDir, 0755); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"error":   "创建输出目录失败: " + err.Error(),
		})
	}

	// 执行批量转换
	results := make([]fiber.Map, 0)
	successCount := 0
	failCount := 0

	for _, inputFile := range request.InputFiles {
		// 检查输入文件是否存在
		if _, err := os.Stat(inputFile); os.IsNotExist(err) {
			results = append(results, fiber.Map{
				"file":   inputFile,
				"status": "error",
				"error":  "文件不存在",
			})
			failCount++
			continue
		}

		// 生成输出文件路径
		filename := filepath.Base(inputFile)
		nameWithoutExt := filename[:len(filename)-len(filepath.Ext(filename))]
		outputFile := filepath.Join(request.OutputDir, nameWithoutExt+"."+request.Options.Format)

		// 执行转换
		if err := h.audioProcessor.ConvertAudio(inputFile, outputFile, request.Options); err != nil {
			results = append(results, fiber.Map{
				"file":   inputFile,
				"status": "error",
				"error":  err.Error(),
			})
			failCount++
		} else {
			results = append(results, fiber.Map{
				"file":   inputFile,
				"status": "success",
				"output": outputFile,
			})
			successCount++
		}
	}

	return c.JSON(fiber.Map{
		"success": true,
		"message": fmt.Sprintf("批量转换完成，成功: %d, 失败: %d", successCount, failCount),
		"data": fiber.Map{
			"total_files":   len(request.InputFiles),
			"success_count": successCount,
			"fail_count":    failCount,
			"results":       results,
			"gpu_info":      h.audioProcessor.GetGPUInfo(),
		},
	})
}

// GPUPerformanceTestHandler GPU性能测试处理器
func (h *GPUAccelerationHandler) GPUPerformanceTestHandler(c *fiber.Ctx) error {
	var request struct {
		InputFile string                           `json:"input_file"`
		Tests     []service.AudioConversionOptions `json:"tests"`
	}

	if err := c.BodyParser(&request); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   "无效的请求格式",
		})
	}

	// 检查输入文件
	if _, err := os.Stat(request.InputFile); os.IsNotExist(err) {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   "输入文件不存在",
		})
	}

	// 执行性能测试
	results := make([]fiber.Map, 0)
	workPath := os.Getenv("WORK_PATH")
	if workPath == "" {
		workPath = "./tmp"
	}

	for i, test := range request.Tests {
		// 生成输出文件路径
		outputFile := filepath.Join(workPath, fmt.Sprintf("perf_test_%d.%s", i, test.Format))

		// 记录开始时间
		startTime := time.Now()

		// 执行转换
		err := h.audioProcessor.ConvertAudio(request.InputFile, outputFile, test)

		// 计算处理时间
		duration := time.Since(startTime)

		result := fiber.Map{
			"test_index": i,
			"options":    test,
			"duration":   duration.Seconds(),
			"success":    err == nil,
		}

		if err != nil {
			result["error"] = err.Error()
		} else {
			// 获取输出文件信息
			if info, err := h.audioProcessor.GetAudioInfo(outputFile); err == nil {
				result["output_info"] = info
			}
		}

		results = append(results, result)

		// 清理临时文件
		os.Remove(outputFile)
	}

	return c.JSON(fiber.Map{
		"success": true,
		"message": "GPU性能测试完成",
		"data": fiber.Map{
			"input_file": request.InputFile,
			"tests":      results,
			"gpu_info":   h.audioProcessor.GetGPUInfo(),
		},
	})
}
