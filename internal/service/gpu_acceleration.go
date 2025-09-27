package service

import (
	"LisaGo/internal/config"
	"fmt"
	"log"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
)

// GPUAccelerationService GPU 加速服务
type GPUAccelerationService struct {
	config *config.GPUAccelerationConfig
}

// NewGPUAccelerationService 创建新的 GPU 加速服务
func NewGPUAccelerationService() *GPUAccelerationService {
	return &GPUAccelerationService{
		config: &config.AppConfig.GPUAcceleration,
	}
}

// IsEnabled 检查 GPU 加速是否启用
func (s *GPUAccelerationService) IsEnabled() bool {
	return s.config.Enabled
}

// GetDevice 获取 GPU 设备类型
func (s *GPUAccelerationService) GetDevice() string {
	return s.config.Device
}

// GetMemoryLimit 获取 GPU 内存限制
func (s *GPUAccelerationService) GetMemoryLimit() string {
	return s.config.MemoryLimit
}

// GetThreads 获取 GPU 线程数
func (s *GPUAccelerationService) GetThreads() int {
	return s.config.Threads
}

// DetectGPU 检测可用的 GPU
func (s *GPUAccelerationService) DetectGPU() ([]string, error) {
	var gpus []string

	// 检测 CUDA GPU
	if cudaGPUs, err := s.detectCUDAGPU(); err == nil {
		gpus = append(gpus, cudaGPUs...)
	}

	// 检测 OpenCL GPU
	if openclGPUs, err := s.detectOpenCLGPU(); err == nil {
		gpus = append(gpus, openclGPUs...)
	}

	return gpus, nil
}

// detectCUDAGPU 检测 CUDA GPU
func (s *GPUAccelerationService) detectCUDAGPU() ([]string, error) {
	var gpus []string

	// 尝试运行 nvidia-smi 命令
	cmd := exec.Command("nvidia-smi", "--list-gpus")
	output, err := cmd.Output()
	if err != nil {
		return gpus, fmt.Errorf("nvidia-smi 不可用: %v", err)
	}

	lines := strings.Split(string(output), "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if strings.Contains(line, "GPU") {
			gpus = append(gpus, "CUDA:"+line)
		}
	}

	log.Printf("检测到 %d 个 CUDA GPU", len(gpus))
	return gpus, nil
}

// detectOpenCLGPU 检测 OpenCL GPU
func (s *GPUAccelerationService) detectOpenCLGPU() ([]string, error) {
	var gpus []string

	// 尝试运行 clinfo 命令
	cmd := exec.Command("clinfo")
	output, err := cmd.Output()
	if err != nil {
		return gpus, fmt.Errorf("clinfo 不可用: %v", err)
	}

	lines := strings.Split(string(output), "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if strings.Contains(line, "Device Name") {
			parts := strings.Split(line, ":")
			if len(parts) > 1 {
				deviceName := strings.TrimSpace(parts[1])
				gpus = append(gpus, "OpenCL:"+deviceName)
			}
		}
	}

	log.Printf("检测到 %d 个 OpenCL GPU", len(gpus))
	return gpus, nil
}

// GetFFmpegGPUArgs 获取 FFmpeg GPU 加速参数
func (s *GPUAccelerationService) GetFFmpegGPUArgs() []string {
	if !s.IsEnabled() {
		return []string{}
	}

	var args []string

	switch s.config.Device {
	case "cuda":
		args = append(args, "-hwaccel", "cuda")
		args = append(args, "-hwaccel_output_format", "cuda")
	case "opencl":
		args = append(args, "-hwaccel", "opencl")
		args = append(args, "-hwaccel_output_format", "opencl")
	case "auto":
		// 自动检测，优先使用 CUDA
		if _, err := exec.LookPath("nvidia-smi"); err == nil {
			args = append(args, "-hwaccel", "cuda")
			args = append(args, "-hwaccel_output_format", "cuda")
		} else if _, err := exec.LookPath("clinfo"); err == nil {
			args = append(args, "-hwaccel", "opencl")
			args = append(args, "-hwaccel_output_format", "opencl")
		}
	}

	// 设置线程数
	if s.config.Threads > 0 {
		args = append(args, "-threads", strconv.Itoa(s.config.Threads))
	}

	return args
}

// GetSystemInfo 获取系统 GPU 信息
func (s *GPUAccelerationService) GetSystemInfo() map[string]interface{} {
	info := make(map[string]interface{})

	// 基本配置信息
	info["enabled"] = s.IsEnabled()
	info["device"] = s.GetDevice()
	info["memory_limit"] = s.GetMemoryLimit()
	info["threads"] = s.GetThreads()

	// 系统信息
	info["cpu_cores"] = runtime.NumCPU()
	info["go_version"] = runtime.Version()
	info["os"] = runtime.GOOS
	info["arch"] = runtime.GOARCH

	// GPU 检测信息
	if gpus, err := s.DetectGPU(); err == nil {
		info["detected_gpus"] = gpus
		info["gpu_count"] = len(gpus)
	} else {
		info["detected_gpus"] = []string{}
		info["gpu_count"] = 0
		info["gpu_error"] = err.Error()
	}

	return info
}

// ValidateConfig 验证 GPU 加速配置
func (s *GPUAccelerationService) ValidateConfig() error {
	if !s.IsEnabled() {
		return nil // 如果禁用，不需要验证
	}

	// 验证设备类型
	validDevices := []string{"auto", "cuda", "opencl", "none"}
	deviceValid := false
	for _, device := range validDevices {
		if s.config.Device == device {
			deviceValid = true
			break
		}
	}

	if !deviceValid {
		return fmt.Errorf("无效的 GPU 设备类型: %s，有效值: %v", s.config.Device, validDevices)
	}

	// 验证线程数
	if s.config.Threads < 1 || s.config.Threads > runtime.NumCPU()*2 {
		return fmt.Errorf("无效的线程数: %d，应在 1-%d 之间", s.config.Threads, runtime.NumCPU()*2)
	}

	// 验证内存限制格式
	if s.config.MemoryLimit != "" {
		if !strings.HasSuffix(strings.ToUpper(s.config.MemoryLimit), "GB") &&
			!strings.HasSuffix(strings.ToUpper(s.config.MemoryLimit), "MB") {
			return fmt.Errorf("无效的内存限制格式: %s，应为 'XGB' 或 'XMB'", s.config.MemoryLimit)
		}
	}

	return nil
}
