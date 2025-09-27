package utils

import (
	"encoding/json"
	"fmt"
	"log"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
)

// AudioInfo 音频信息结构
type AudioInfo struct {
	Channels    int    `json:"channels"`     // 声道数量
	SampleRate  int    `json:"sample_rate"`  // 采样率
	Codec       string `json:"codec"`        // 编码格式
	BitRate     string `json:"bit_rate"`     // 比特率
	Duration    string `json:"duration"`     // 时长
	ChannelInfo string `json:"channel_info"` // 声道详细信息
	Width       int    `json:"width"`        // 视频宽度
	Height      int    `json:"height"`       // 视频高度
}

// GetVideoAudioInfo 使用FFmpeg获取视频的音频信息和尺寸信息
func GetVideoAudioInfo(videoPath string) (*AudioInfo, error) {
	// 构建FFmpeg命令来获取视频信息
	cmd := exec.Command("ffmpeg", "-i", videoPath, "-hide_banner", "-f", "null", "-")

	// 获取stderr输出（FFmpeg的信息输出在stderr）
	output, err := cmd.CombinedOutput()
	if err != nil {
		// FFmpeg在获取信息时通常会返回错误码，这是正常的
		// 我们需要从输出中解析信息
	}

	outputStr := string(output)

	// 解析音频和视频信息
	audioInfo := &AudioInfo{}

	// 解析声道数量 - 使用多种正则表达式模式来提高准确性
	channelPatterns := []string{
		`Audio:.*?(\d+)\s*channels?`, // 标准格式：Audio: aac, 48000 Hz, stereo, 2 channels
		`(\d+)\s*channels?.*?Audio`,  // 声道数在前：2 channels, Audio: aac
		`stereo.*?(\d+)\s*channels?`, // 立体声格式
		`mono.*?(\d+)\s*channels?`,   // 单声道格式
		`Audio:.*?stereo`,            // 检测立体声（2声道）
		`Audio:.*?mono`,              // 检测单声道（1声道）
	}

	for _, pattern := range channelPatterns {
		if channelsMatch := regexp.MustCompile(pattern).FindStringSubmatch(outputStr); len(channelsMatch) > 1 {
			if channels, err := strconv.Atoi(channelsMatch[1]); err == nil && channels > 0 && channels <= 8 {
				audioInfo.Channels = channels
				break
			}
		} else if strings.Contains(strings.ToLower(pattern), "stereo") && strings.Contains(strings.ToLower(outputStr), "stereo") {
			// 检测到stereo但没有数字，默认为2声道
			audioInfo.Channels = 2
			break
		} else if strings.Contains(strings.ToLower(pattern), "mono") && strings.Contains(strings.ToLower(outputStr), "mono") {
			// 检测到mono但没有数字，默认为1声道
			audioInfo.Channels = 1
			break
		}
	}

	// 如果还是没有检测到，尝试更宽松的匹配
	if audioInfo.Channels == 0 {
		// 查找任何包含数字和"channel"的文本
		if channelsMatch := regexp.MustCompile(`(\d+)\s*channels?`).FindStringSubmatch(outputStr); len(channelsMatch) > 1 {
			if channels, err := strconv.Atoi(channelsMatch[1]); err == nil && channels > 0 && channels <= 8 {
				audioInfo.Channels = channels
			}
		}
	}

	// 解析采样率
	if sampleRateMatch := regexp.MustCompile(`(\d+) Hz`).FindStringSubmatch(outputStr); len(sampleRateMatch) > 1 {
		if sampleRate, err := strconv.Atoi(sampleRateMatch[1]); err == nil {
			audioInfo.SampleRate = sampleRate
		}
	}

	// 解析编码格式
	if codecMatch := regexp.MustCompile(`Audio: ([^,]+)`).FindStringSubmatch(outputStr); len(codecMatch) > 1 {
		audioInfo.Codec = strings.TrimSpace(codecMatch[1])
	}

	// 解析比特率
	if bitRateMatch := regexp.MustCompile(`(\d+) kb/s`).FindStringSubmatch(outputStr); len(bitRateMatch) > 1 {
		audioInfo.BitRate = bitRateMatch[1] + " kb/s"
	}

	// 解析时长
	if durationMatch := regexp.MustCompile(`Duration: ([0-9:.]+)`).FindStringSubmatch(outputStr); len(durationMatch) > 1 {
		audioInfo.Duration = durationMatch[1]
	}

	// 解析视频尺寸 - 查找视频流中的尺寸信息
	// 尝试多种正则表达式模式来匹配视频尺寸
	videoSizePatterns := []string{
		`Video:.*?(\d+)x(\d+)`,         // 标准格式
		`Stream.*?Video.*?(\d+)x(\d+)`, // 流格式
		`(\d+)x(\d+).*?Video`,          // 尺寸在前
	}

	for _, pattern := range videoSizePatterns {
		if sizeMatch := regexp.MustCompile(pattern).FindStringSubmatch(outputStr); len(sizeMatch) > 2 {
			if width, err := strconv.Atoi(sizeMatch[1]); err == nil && width > 0 && width < 10000 {
				audioInfo.Width = width
			}
			if height, err := strconv.Atoi(sizeMatch[2]); err == nil && height > 0 && height < 10000 {
				audioInfo.Height = height
			}
			// 如果成功解析到有效的尺寸，跳出循环
			if audioInfo.Width > 0 && audioInfo.Height > 0 {
				break
			}
		}
	}

	// 如果还是没有找到，尝试更宽松的匹配
	if audioInfo.Width == 0 || audioInfo.Height == 0 {
		if sizeMatch := regexp.MustCompile(`(\d{3,4})x(\d{3,4})`).FindStringSubmatch(outputStr); len(sizeMatch) > 2 {
			if width, err := strconv.Atoi(sizeMatch[1]); err == nil && width > 0 && width < 10000 {
				audioInfo.Width = width
			}
			if height, err := strconv.Atoi(sizeMatch[2]); err == nil && height > 0 && height < 10000 {
				audioInfo.Height = height
			}
		}
	}

	// 构建声道详细信息
	audioInfo.ChannelInfo = buildChannelInfo(audioInfo)

	log.Printf("视频信息解析完成: 声道数=%d, 采样率=%dHz, 编码=%s, 尺寸=%dx%d",
		audioInfo.Channels, audioInfo.SampleRate, audioInfo.Codec, audioInfo.Width, audioInfo.Height)

	return audioInfo, nil
}

// buildChannelInfo 构建声道详细信息
func buildChannelInfo(info *AudioInfo) string {
	details := []string{}

	if info.Channels > 0 {
		details = append(details, fmt.Sprintf("声道数: %d", info.Channels))
	}

	if info.SampleRate > 0 {
		details = append(details, fmt.Sprintf("采样率: %dHz", info.SampleRate))
	}

	if info.Codec != "" {
		details = append(details, fmt.Sprintf("编码: %s", info.Codec))
	}

	if info.BitRate != "" {
		details = append(details, fmt.Sprintf("比特率: %s", info.BitRate))
	}

	if info.Duration != "" {
		details = append(details, fmt.Sprintf("时长: %s", info.Duration))
	}

	// 添加视频尺寸信息
	if info.Width > 0 && info.Height > 0 {
		details = append(details, fmt.Sprintf("视频尺寸: %dx%d", info.Width, info.Height))
	}

	// 添加声道类型描述
	if info.Channels == 1 {
		details = append(details, "声道类型: 单声道")
	} else if info.Channels == 2 {
		details = append(details, "声道类型: 立体声")
	} else if info.Channels > 2 {
		details = append(details, fmt.Sprintf("声道类型: 多声道(%d个)", info.Channels))
	}

	return strings.Join(details, ", ")
}

// GetAudioInfoJSON 获取音频信息的JSON字符串
func GetAudioInfoJSON(info *AudioInfo) string {
	if info == nil {
		return "{}"
	}

	jsonBytes, err := json.Marshal(info)
	if err != nil {
		log.Printf("音频信息JSON序列化失败: %v", err)
		return "{}"
	}

	return string(jsonBytes)
}
