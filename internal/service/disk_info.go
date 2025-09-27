package service

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
)

// DiskInfo 磁盘信息结构
type DiskInfo struct {
	Device       string  `json:"device"`
	MountPoint   string  `json:"mount_point"`
	FileSystem   string  `json:"file_system"`
	TotalSize    uint64  `json:"total_size"`
	UsedSize     uint64  `json:"used_size"`
	FreeSize     uint64  `json:"free_size"`
	UsagePercent float64 `json:"usage_percent"`
}

// DiskInfoService 磁盘信息服务
type DiskInfoService struct{}

// NewDiskInfoService 创建磁盘信息服务
func NewDiskInfoService() *DiskInfoService {
	return &DiskInfoService{}
}

// GetDiskInfo 获取磁盘信息
func (s *DiskInfoService) GetDiskInfo() ([]DiskInfo, error) {
	if runtime.GOOS != "linux" {
		return []DiskInfo{}, fmt.Errorf("磁盘信息功能仅支持 Linux 系统")
	}

	var diskInfos []DiskInfo

	// 获取挂载信息
	mounts, err := s.getMountInfo()
	if err != nil {
		return diskInfos, err
	}

	// 获取磁盘使用情况
	for _, mount := range mounts {
		diskInfo, err := s.getDiskUsage(mount.MountPoint)
		if err != nil {
			continue // 跳过无法获取信息的挂载点
		}
		diskInfo.Device = mount.Device
		diskInfo.MountPoint = mount.MountPoint
		diskInfo.FileSystem = mount.FileSystem
		diskInfos = append(diskInfos, diskInfo)
	}

	return diskInfos, nil
}

// GetProjectDiskInfo 获取项目所在磁盘信息
func (s *DiskInfoService) GetProjectDiskInfo() (*DiskInfo, error) {
	if runtime.GOOS != "linux" {
		return nil, fmt.Errorf("磁盘信息功能仅支持 Linux 系统")
	}

	// 获取当前工作目录
	currentDir, err := os.Getwd()
	if err != nil {
		return nil, err
	}

	// 获取项目所在磁盘信息
	diskInfo, err := s.getDiskUsage(currentDir)
	if err != nil {
		return nil, err
	}

	// 获取挂载点信息
	mounts, err := s.getMountInfo()
	if err != nil {
		return nil, err
	}

	// 找到项目目录对应的挂载点
	for _, mount := range mounts {
		if strings.HasPrefix(currentDir, mount.MountPoint) {
			diskInfo.Device = mount.Device
			diskInfo.MountPoint = mount.MountPoint
			diskInfo.FileSystem = mount.FileSystem
			break
		}
	}

	return &diskInfo, nil
}

// mountInfo 挂载信息结构
type mountInfo struct {
	Device     string
	MountPoint string
	FileSystem string
}

// getMountInfo 获取挂载信息
func (s *DiskInfoService) getMountInfo() ([]mountInfo, error) {
	var mounts []mountInfo

	// 读取 /proc/mounts 文件
	file, err := os.Open("/proc/mounts")
	if err != nil {
		return mounts, err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		fields := strings.Fields(line)
		if len(fields) >= 3 {
			// 只处理本地文件系统，跳过特殊文件系统
			if !strings.HasPrefix(fields[0], "/dev/") {
				continue
			}
			mounts = append(mounts, mountInfo{
				Device:     fields[0],
				MountPoint: fields[1],
				FileSystem: fields[2],
			})
		}
	}

	return mounts, scanner.Err()
}

// getDiskUsage 获取指定路径的磁盘使用情况
func (s *DiskInfoService) getDiskUsage(path string) (DiskInfo, error) {
	var diskInfo DiskInfo

	// 使用 df 命令获取磁盘使用情况
	cmd := exec.Command("df", "-B1", path) // 以字节为单位
	output, err := cmd.Output()
	if err != nil {
		return diskInfo, err
	}

	lines := strings.Split(string(output), "\n")
	if len(lines) < 2 {
		return diskInfo, fmt.Errorf("df 命令输出格式错误")
	}

	// 解析 df 输出
	fields := strings.Fields(lines[1])
	if len(fields) < 4 {
		return diskInfo, fmt.Errorf("df 命令输出字段不足")
	}

	// 解析大小信息
	total, err := strconv.ParseUint(fields[1], 10, 64)
	if err != nil {
		return diskInfo, err
	}

	used, err := strconv.ParseUint(fields[2], 10, 64)
	if err != nil {
		return diskInfo, err
	}

	free, err := strconv.ParseUint(fields[3], 10, 64)
	if err != nil {
		return diskInfo, err
	}

	diskInfo.TotalSize = total
	diskInfo.UsedSize = used
	diskInfo.FreeSize = free

	// 计算使用百分比
	if total > 0 {
		diskInfo.UsagePercent = float64(used) / float64(total) * 100
	}

	return diskInfo, nil
}

// GetDiskSpaceInfo 获取磁盘空间信息（格式化显示）
func (s *DiskInfoService) GetDiskSpaceInfo() (map[string]interface{}, error) {
	if runtime.GOOS != "linux" {
		return map[string]interface{}{
			"error": "磁盘信息功能仅支持 Linux 系统",
		}, nil
	}

	// 获取所有磁盘信息
	allDisks, err := s.GetDiskInfo()
	if err != nil {
		return map[string]interface{}{
			"error": err.Error(),
		}, nil
	}

	// 获取项目磁盘信息
	projectDisk, err := s.GetProjectDiskInfo()
	if err != nil {
		return map[string]interface{}{
			"error": err.Error(),
		}, nil
	}

	// 格式化磁盘信息
	var formattedDisks []map[string]interface{}
	for _, disk := range allDisks {
		formattedDisks = append(formattedDisks, map[string]interface{}{
			"device":          disk.Device,
			"mount_point":     disk.MountPoint,
			"file_system":     disk.FileSystem,
			"total_size":      s.formatBytes(disk.TotalSize),
			"used_size":       s.formatBytes(disk.UsedSize),
			"free_size":       s.formatBytes(disk.FreeSize),
			"usage_percent":   fmt.Sprintf("%.1f%%", disk.UsagePercent),
			"is_project_disk": disk.MountPoint == projectDisk.MountPoint,
		})
	}

	return map[string]interface{}{
		"all_disks": formattedDisks,
		"project_disk": map[string]interface{}{
			"device":        projectDisk.Device,
			"mount_point":   projectDisk.MountPoint,
			"file_system":   projectDisk.FileSystem,
			"total_size":    s.formatBytes(projectDisk.TotalSize),
			"used_size":     s.formatBytes(projectDisk.UsedSize),
			"free_size":     s.formatBytes(projectDisk.FreeSize),
			"usage_percent": fmt.Sprintf("%.1f%%", projectDisk.UsagePercent),
		},
	}, nil
}

// formatBytes 格式化字节大小
func (s *DiskInfoService) formatBytes(bytes uint64) string {
	const unit = 1024
	if bytes < unit {
		return fmt.Sprintf("%d B", bytes)
	}
	div, exp := uint64(unit), 0
	for n := bytes / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(bytes)/float64(div), "KMGTPE"[exp])
}
