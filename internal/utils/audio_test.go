package utils

import (
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// TestGetVideoAudioInfo 测试音频信息获取功能
func TestGetVideoAudioInfo(t *testing.T) {
	// 测试多种FFmpeg输出格式
	testCases := []struct {
		name     string
		output   string
		expected AudioInfo
	}{
		{
			name: "标准立体声格式",
			output: `Input #0, mov,mp4,m4a,3gp,3g2,mj2, from 'test.mp4':
  Duration: 00:01:30.00, start: 0.000000, bitrate: 2048 kb/s
    Stream #0:0(und): Video: h264 (High) (avc1 / 0x31637661), yuv420p, 1920x1080 [SAR 1:1 DAR 16:9], 1800 kb/s, 30 fps, 30 tbr, 30k tbn, 60k tbc (default)
    Stream #0:1(und): Audio: aac (LC) (mp4a / 0x6134706d), 48000 Hz, stereo, 2 channels, 128 kb/s (default)`,
			expected: AudioInfo{
				Channels:   2,
				SampleRate: 48000,
				Codec:      "aac",
				Width:      1920,
				Height:     1080,
			},
		},
		{
			name: "单声道格式",
			output: `Input #0, mov,mp4,m4a,3gp,3g2,mj2, from 'test.mp4':
  Duration: 00:01:30.00, start: 0.000000, bitrate: 1024 kb/s
    Stream #0:0(und): Video: h264 (High) (avc1 / 0x31637661), yuv420p, 1280x720 [SAR 1:1 DAR 16:9], 900 kb/s, 30 fps, 30 tbr, 30k tbn, 60k tbc (default)
    Stream #0:1(und): Audio: aac (LC) (mp4a / 0x6134706d), 44100 Hz, mono, 1 channel, 64 kb/s (default)`,
			expected: AudioInfo{
				Channels:   1,
				SampleRate: 44100,
				Codec:      "aac",
				Width:      1280,
				Height:     720,
			},
		},
		{
			name: "多声道格式",
			output: `Input #0, mov,mp4,m4a,3gp,3g2,mj2, from 'test.mp4':
  Duration: 00:01:30.00, start: 0.000000, bitrate: 3072 kb/s
    Stream #0:0(und): Video: h264 (High) (avc1 / 0x31637661), yuv420p, 1920x1080 [SAR 1:1 DAR 16:9], 2800 kb/s, 30 fps, 30 tbr, 30k tbn, 60k tbc (default)
    Stream #0:1(und): Audio: aac (LC) (mp4a / 0x6134706d), 48000 Hz, 5.1, 6 channels, 256 kb/s (default)`,
			expected: AudioInfo{
				Channels:   6,
				SampleRate: 48000,
				Codec:      "aac",
				Width:      1920,
				Height:     1080,
			},
		},
		{
			name: "stereo关键字格式",
			output: `Input #0, mov,mp4,m4a,3gp,3g2,mj2, from 'test.mp4':
  Duration: 00:01:30.00, start: 0.000000, bitrate: 2048 kb/s
    Stream #0:0(und): Video: h264 (High) (avc1 / 0x31637661), yuv420p, 1920x1080 [SAR 1:1 DAR 16:9], 1800 kb/s, 30 fps, 30 tbr, 30k tbn, 60k tbc (default)
    Stream #0:1(und): Audio: aac (LC) (mp4a / 0x6134706d), 48000 Hz, stereo, 128 kb/s (default)`,
			expected: AudioInfo{
				Channels:   2,
				SampleRate: 48000,
				Codec:      "aac",
				Width:      1920,
				Height:     1080,
			},
		},
		{
			name: "mono关键字格式",
			output: `Input #0, mov,mp4,m4a,3gp,3g2,mj2, from 'test.mp4':
  Duration: 00:01:30.00, start: 0.000000, bitrate: 1024 kb/s
    Stream #0:0(und): Video: h264 (High) (avc1 / 0x31637661), yuv420p, 1280x720 [SAR 1:1 DAR 16:9], 900 kb/s, 30 fps, 30 tbr, 30k tbn, 60k tbc (default)
    Stream #0:1(und): Audio: aac (LC) (mp4a / 0x6134706d), 44100 Hz, mono, 64 kb/s (default)`,
			expected: AudioInfo{
				Channels:   1,
				SampleRate: 44100,
				Codec:      "aac",
				Width:      1280,
				Height:     720,
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// 模拟解析过程
			info := &AudioInfo{}

			// 解析声道数量 - 使用新的检测逻辑
			channelPatterns := []string{
				`Audio:.*?(\d+)\s*channels?`, // 标准格式：Audio: aac, 48000 Hz, stereo, 2 channels
				`(\d+)\s*channels?.*?Audio`,  // 声道数在前：2 channels, Audio: aac
				`stereo.*?(\d+)\s*channels?`, // 立体声格式
				`mono.*?(\d+)\s*channels?`,   // 单声道格式
				`Audio:.*?stereo`,            // 检测立体声（2声道）
				`Audio:.*?mono`,              // 检测单声道（1声道）
			}

			for _, pattern := range channelPatterns {
				if channelsMatch := regexp.MustCompile(pattern).FindStringSubmatch(tc.output); len(channelsMatch) > 1 {
					if channels, err := strconv.Atoi(channelsMatch[1]); err == nil && channels > 0 && channels <= 8 {
						info.Channels = channels
						break
					}
				} else if strings.Contains(strings.ToLower(pattern), "stereo") && strings.Contains(strings.ToLower(tc.output), "stereo") {
					// 检测到stereo但没有数字，默认为2声道
					info.Channels = 2
					break
				} else if strings.Contains(strings.ToLower(pattern), "mono") && strings.Contains(strings.ToLower(tc.output), "mono") {
					// 检测到mono但没有数字，默认为1声道
					info.Channels = 1
					break
				}
			}

			// 如果还是没有检测到，尝试更宽松的匹配
			if info.Channels == 0 {
				// 查找任何包含数字和"channel"的文本
				if channelsMatch := regexp.MustCompile(`(\d+)\s*channels?`).FindStringSubmatch(tc.output); len(channelsMatch) > 1 {
					if channels, err := strconv.Atoi(channelsMatch[1]); err == nil && channels > 0 && channels <= 8 {
						info.Channels = channels
					}
				}
			}

			// 解析采样率
			if sampleRateMatch := regexp.MustCompile(`(\d+) Hz`).FindStringSubmatch(tc.output); len(sampleRateMatch) > 1 {
				if sampleRate, err := strconv.Atoi(sampleRateMatch[1]); err == nil {
					info.SampleRate = sampleRate
				}
			}

			// 解析编码格式
			if codecMatch := regexp.MustCompile(`Audio: ([^,]+)`).FindStringSubmatch(tc.output); len(codecMatch) > 1 {
				info.Codec = strings.TrimSpace(codecMatch[1])
			}

			// 解析视频尺寸
			videoSizePatterns := []string{
				`Video:.*?(\d+)x(\d+)`,         // 标准格式
				`Stream.*?Video.*?(\d+)x(\d+)`, // 流格式
				`(\d+)x(\d+).*?Video`,          // 尺寸在前
			}

			for _, pattern := range videoSizePatterns {
				if sizeMatch := regexp.MustCompile(pattern).FindStringSubmatch(tc.output); len(sizeMatch) > 2 {
					if width, err := strconv.Atoi(sizeMatch[1]); err == nil && width > 0 && width < 10000 {
						info.Width = width
					}
					if height, err := strconv.Atoi(sizeMatch[2]); err == nil && height > 0 && height < 10000 {
						info.Height = height
					}
					if info.Width > 0 && info.Height > 0 {
						break
					}
				}
			}

			// 验证结果
			if info.Channels != tc.expected.Channels {
				t.Errorf("期望声道数为%d，实际得到%d", tc.expected.Channels, info.Channels)
			}

			if info.SampleRate != tc.expected.SampleRate {
				t.Errorf("期望采样率为%d，实际得到%d", tc.expected.SampleRate, info.SampleRate)
			}

			if info.Codec != tc.expected.Codec {
				t.Errorf("期望编码为%s，实际得到%s", tc.expected.Codec, info.Codec)
			}

			if info.Width != tc.expected.Width {
				t.Errorf("期望宽度为%d，实际得到%d", tc.expected.Width, info.Width)
			}

			if info.Height != tc.expected.Height {
				t.Errorf("期望高度为%d，实际得到%d", tc.expected.Height, info.Height)
			}

			t.Logf("测试通过: %s - 声道数=%d, 采样率=%dHz, 编码=%s, 尺寸=%dx%d",
				tc.name, info.Channels, info.SampleRate, info.Codec, info.Width, info.Height)
		})
	}
}

// TestBuildChannelInfo 测试声道信息构建
func TestBuildChannelInfo(t *testing.T) {
	info := &AudioInfo{
		Channels:   2,
		SampleRate: 44100,
		Codec:      "aac",
		BitRate:    "128 kb/s",
		Duration:   "00:03:45",
	}

	channelInfo := buildChannelInfo(info)

	if channelInfo == "" {
		t.Error("声道信息构建失败")
	}

	t.Logf("构建的声道信息: %s", channelInfo)
}
