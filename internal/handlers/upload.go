package handlers

import (
	"LisaGo/internal/azure"
	"LisaGo/internal/database"
	"LisaGo/internal/models"
	"LisaGo/internal/service"
	"LisaGo/internal/utils"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/session"
	"github.com/google/uuid"
)

// UploadVideoHandler 处理视频上传
func UploadVideoHandler(c *fiber.Ctx) error {
	// 获取用户ID
	store := c.Locals("session").(*session.Store)
	sess, err := store.Get(c)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"message": "会话错误",
		})
	}

	userID := sess.Get("user_id").(string)
	if userID == "" {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"success": false,
			"message": "用户未登录",
		})
	}

	// 获取表单数据
	remark := c.FormValue("remark")
	categoryID := c.FormValue("categoryId")
	seekTimeStr := c.FormValue("seekTime")

	// 解析seek时间，默认为1秒（与前端保持一致）
	seekTime := 1
	if seekTimeStr != "" {
		if parsed, err := strconv.Atoi(seekTimeStr); err == nil && parsed > 0 {
			seekTime = parsed
		} else {
			log.Printf("解析seek时间失败: %s, 使用默认值1秒", seekTimeStr)
		}
	} else {
		log.Printf("未接收到seek时间参数，使用默认值1秒")
	}

	// 验证分类ID
	if categoryID == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"message": "分类ID不能为空",
		})
	}

	// 获取上传的文件
	file, err := c.FormFile("file")
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"message": "请选择视频文件",
		})
	}
	log.Printf("视频上传 - 文件: %s, 分类: %s, 备注: %s, 截取时间: %d秒", file.Filename, categoryID, remark, seekTime)

	// 验证文件类型
	ext := strings.ToLower(filepath.Ext(file.Filename))
	if ext != ".mp4" && ext != ".avi" && ext != ".mov" && ext != ".mkv" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"message": "只支持 MP4、AVI、MOV、MKV 格式的视频文件",
		})
	}

	// 验证文件大小（2GB）
	if file.Size > 2*1024*1024*1024 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"message": "文件大小不能超过 2GB",
		})
	}

	// 生成唯一文件名
	fileID := uuid.New().String()

	// 确保上传目录存在
	uploadDir := os.Getenv("WORK_PATH")
	if uploadDir == "" {
		uploadDir = "./tmp/uploads"
	}
	if err := os.MkdirAll(uploadDir, 0755); err != nil {
		log.Printf("创建上传目录失败: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"message": "服务器错误",
		})
	}

	// 创建视频专用工作目录
	videoWorkDir := filepath.Join(uploadDir, fileID)
	if err := os.MkdirAll(videoWorkDir, 0755); err != nil {
		log.Printf("创建视频工作目录失败: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"message": "服务器错误",
		})
	}

	// 将视频文件重命名为 raw.{视频格式} 并保存到工作目录
	rawFileName := "raw" + ext
	localPath := filepath.Join(videoWorkDir, rawFileName)
	dst, err := os.Create(localPath)
	if err != nil {
		log.Printf("创建文件失败: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"message": "保存文件失败",
		})
	}
	defer dst.Close()

	src, err := file.Open()
	if err != nil {
		log.Printf("打开上传文件失败: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"message": "读取文件失败",
		})
	}
	defer src.Close()

	if _, err = io.Copy(dst, src); err != nil {
		log.Printf("复制文件失败: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"message": "保存文件失败",
		})
	}

	// 创建视频记录
	video := models.Video{
		ID:          fileID,
		CategoryID:  categoryID,
		Title:       file.Filename,
		FileSize:    uint(file.Size), // 转换为uint类型
		OriginalKey: localPath,       // 存储本地路径
		AuthorID:    userID,
		Status:      "NotStarted",
		Remark:      remark,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	if err := database.DB.Create(&video).Error; err != nil {
		log.Printf("保存视频记录失败: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"message": "保存记录失败",
		})
	}

	// 异步处理视频
	go func() {
		// 重新计算视频工作目录路径
		videoWorkDir := filepath.Join(uploadDir, fileID)

		// 检查 FFmpeg 是否可用
		ffmpegPath, err := exec.LookPath("ffmpeg")
		if err != nil {
			log.Printf("FFmpeg 未在PATH中找到，尝试直接执行: %v", err)
			// 尝试直接执行ffmpeg命令
			testCmd := exec.Command("ffmpeg", "-version")
			if err := testCmd.Run(); err != nil {
				log.Printf("FFmpeg 执行失败，跳过音频和预览图提取: %v", err)
				// 更新数据库记录，标记为已完成但无音频/预览图
				if err := database.DB.Model(&video).Updates(map[string]interface{}{
					"status":     "Completed",
					"error":      "FFmpeg 未安装或无法执行，无法提取音频和预览图",
					"updated_at": time.Now(),
				}).Error; err != nil {
					log.Printf("更新视频记录失败: %v", err)
				}
				return
			}
			log.Printf("FFmpeg 可用，路径: %s", ffmpegPath)
		} else {
			log.Printf("FFmpeg 找到，路径: %s", ffmpegPath)
		}

		// 检查原视频的音频信息
		log.Printf("开始检查视频音频和尺寸信息: %s", fileID)
		audioInfo, err := utils.GetVideoAudioInfo(localPath)
		if err != nil {
			log.Printf("Warning: 获取视频信息失败: %v", err)
			// 视频信息获取失败不影响主要流程
		} else {
			// 更新数据库中的音频和视频信息
			updateVideoData := map[string]interface{}{
				"AudioChannels":    audioInfo.Channels,
				"AudioChannelInfo": audioInfo.ChannelInfo,
				"AudioSampleRate":  audioInfo.SampleRate,
				"AudioCodec":       audioInfo.Codec,
				"Width":            audioInfo.Width,
				"Height":           audioInfo.Height,
			}

			if err := database.DB.Model(&video).Updates(updateVideoData).Error; err != nil {
				log.Printf("Warning: 更新视频信息到数据库失败: %v", err)
			} else {
				log.Printf("视频信息已更新到数据库: 声道数=%d, 采样率=%dHz, 编码=%s, 尺寸=%dx%d",
					audioInfo.Channels, audioInfo.SampleRate, audioInfo.Codec, audioInfo.Width, audioInfo.Height)
			}
		}

		// 提取MP3
		mp3Path := filepath.Join(videoWorkDir, "raw.mp3")
		log.Printf("开始提取MP3，输入文件: %s，输出文件: %s", localPath, mp3Path)
		mp3Cmd := exec.Command("ffmpeg", "-i", localPath, "-vn", "-acodec", "libmp3lame", "-y", mp3Path)
		if err := mp3Cmd.Run(); err != nil {
			log.Printf("提取MP3失败: %v", err)
			// 继续处理，不因为MP3提取失败而中断
			log.Printf("跳过MP3提取，继续处理其他部分")
		} else {
			log.Printf("MP3提取成功: %s", mp3Path)
		}

		// 提取预览图
		jpgPath := filepath.Join(videoWorkDir, "preview.jpg")
		// 将seek时间转换为时间格式 (HH:MM:SS)
		seekTimeStr := fmt.Sprintf("%02d:%02d:%02d", seekTime/3600, (seekTime%3600)/60, seekTime%60)
		log.Printf("开始提取预览图，输入文件: %s，输出文件: %s，截取时间: %d秒 (%s)", localPath, jpgPath, seekTime, seekTimeStr)

		// 构建FFmpeg命令
		jpgCmd := exec.Command("ffmpeg", "-i", localPath, "-ss", seekTimeStr, "-vframes", "1", "-q:v", "2", "-y", jpgPath)
		log.Printf("FFmpeg截图命令: %s", jpgCmd.String())
		if err := jpgCmd.Run(); err != nil {
			log.Printf("提取预览图失败: %v", err)
			// 继续处理，不因为预览图提取失败而中断
			log.Printf("跳过预览图提取，继续处理其他部分")
		} else {
			log.Printf("预览图提取成功: %s", jpgPath)
		}

		// 处理MP3文件（如果存在）
		mp3Key := fmt.Sprintf("audio/%s.mp3", video.ID)
		if _, err := os.Stat(mp3Path); err == nil {
			// MP3文件存在，读取并上传
			mp3Data, err := os.ReadFile(mp3Path)
			if err != nil {
				log.Printf("读取MP3文件失败: %v", err)
			} else {
				// 上传MP3到七牛
				if err := service.UploadImage(mp3Key, mp3Data); err != nil {
					log.Printf("上传MP3失败: %v", err)
					mp3Key = "" // 清空key，表示上传失败
				} else {
					log.Printf("MP3上传成功: %s", mp3Key)
				}
			}
		} else {
			logms := fmt.Sprintf("MP3文件不存在: %s", mp3Path)
			log.Printf(logms)
			// 不panic，只记录日志，继续处理其他文件
		}

		// 处理JPG文件（如果存在）
		jpgKey := "preview.jpg"

		// 更新数据库记录
		updateData := map[string]interface{}{
			"UpdatedAt": time.Now(),
		}

		if mp3Key != "" {
			updateData["AudioKey"] = mp3Key
		}
		if jpgKey != "" {
			updateData["ThumbKey"] = jpgKey
		}
		if err := database.DB.Model(&video).Updates(updateData).Error; err != nil {
			log.Printf("更新视频记录失败: %v", err)
			return
		}

		// 如果MP3上传成功，启动Azure语音转文字
		if mp3Key != "" {
			handleAzureTranscription(&video, mp3Key)
		}

		log.Printf("视频处理完成: %s, MP3状态: %s, JPG状态: %s", fileID, mp3Key, jpgKey)
	}()

	return c.JSON(fiber.Map{
		"success": true,
		"message": "视频上传成功，正在处理中",
		"data": fiber.Map{
			"id":        fileID,
			"title":     file.Filename,
			"file_size": file.Size,
			"status":    "NotStarted",
		},
	})
}

// TestUploadHandler 测试上传处理器（无需认证）
func TestUploadHandler(c *fiber.Ctx) error {
	// 获取表单数据
	_ = c.FormValue("remark") // 忽略备注字段
	categoryID := c.FormValue("categoryId")

	// 验证分类ID
	if categoryID == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"message": "分类ID不能为空",
		})
	}

	// 获取上传的文件
	file, err := c.FormFile("file")
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"message": "请选择视频文件",
		})
	}

	// 验证文件类型
	ext := strings.ToLower(filepath.Ext(file.Filename))
	if ext != ".mp4" && ext != ".avi" && ext != ".mov" && ext != ".mkv" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"message": "只支持 MP4、AVI、MOV、MKV 格式的视频文件",
		})
	}

	// 验证文件大小（2GB）
	if file.Size > 2*1024*1024*1024 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"message": "文件大小不能超过 2GB",
		})
	}

	// 生成唯一文件名
	fileID := uuid.New().String()
	fileName := fileID + ext

	// 确保上传目录存在
	uploadDir := os.Getenv("WORK_PATH")
	if uploadDir == "" {
		uploadDir = "./tmp/uploads"
	}
	if err := os.MkdirAll(uploadDir, 0755); err != nil {
		log.Printf("创建上传目录失败: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"message": "服务器错误",
		})
	}

	// 保存文件到本地
	localPath := filepath.Join(uploadDir, fileName)
	dst, err := os.Create(localPath)
	if err != nil {
		log.Printf("创建文件失败: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"message": "保存文件失败",
		})
	}
	defer dst.Close()

	src, err := file.Open()
	if err != nil {
		log.Printf("打开上传文件失败: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"message": "读取文件失败",
		})
	}
	defer src.Close()

	if _, err = io.Copy(dst, src); err != nil {
		log.Printf("复制文件失败: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"message": "保存文件失败",
		})
	}

	log.Printf("测试上传成功: %s, 大小: %d bytes", file.Filename, file.Size)

	return c.JSON(fiber.Map{
		"success": true,
		"message": "测试上传成功",
		"data": fiber.Map{
			"id":         fileID,
			"title":      file.Filename,
			"file_size":  file.Size,
			"status":     "TestSuccess",
			"local_path": localPath,
		},
	})
}

// handleAzureTranscription 处理Azure语音转文字
func handleAzureTranscription(video *models.Video, mp3Key string) {
	log.Printf("启动Azure语音转文字处理，视频ID: %s, MP3文件: %s", video.ID, mp3Key)

	// 生成Azure处理URL
	azureUrl := service.PrivateUrl(mp3Key, false)
	log.Printf("Azure处理URL: %s", azureUrl)

	// 调用Azure API创建转录任务，传入声道数量
	state, response := azure.Audio2txtCreate("en-US", video.ID, "", azureUrl, video.AudioChannels)

	// 处理Azure API响应
	if state == 201 {
		// 成功创建转录任务
		var result azure.Audio2txtCreateResult
		if err := json.Unmarshal([]byte(response), &result); err != nil {
			errorMsg := fmt.Sprintf("解析Azure响应失败: %v, 响应内容: %s", err, response)
			log.Printf(errorMsg)
			updateVideoWithError(video, models.VideoStatusFailed, errorMsg)
			return
		}

		log.Printf("Azure转录任务创建成功，状态: %s, URL: %s", result.Status, result.Self)

		// 根据Azure返回的状态更新视频记录
		switch result.Status {
		case models.VideoStatusNotStarted, models.VideoStatusRunning:
			// 正常状态，更新Azure URL和状态
			updateData := map[string]interface{}{
				"AzureUrl":  result.Self,
				"Status":    result.Status,
				"UpdatedAt": time.Now(),
				"Error":     "", // 清除之前的错误信息
			}
			if err := database.DB.Model(video).Updates(updateData).Error; err != nil {
				log.Printf("更新Azure状态失败: %v", err)
			} else {
				log.Printf("Azure状态更新成功: %s", result.Status)
			}

			// 添加到任务队列
			service.TaskMutex.Lock()
			if !service.TaskSet[video.ID] {
				service.TaskSet[video.ID] = true
				select {
				case service.TaskQueue <- video.ID:
					log.Printf("视频已添加到Azure处理队列: %s", video.ID)
				default:
					log.Printf("任务队列已满，无法添加视频: %s", video.ID)
				}
			}
			service.TaskMutex.Unlock()

		case models.VideoStatusSucceeded:
			// Azure直接返回完成状态（理论上不应该发生）
			errorMsg := fmt.Sprintf("Azure转录任务异常完成，状态: %s", result.Status)
			log.Printf(errorMsg)
			updateVideoWithError(video, models.VideoStatusFailed, errorMsg)

		case models.VideoStatusFailed:
			// Azure返回失败状态
			errorMsg := fmt.Sprintf("Azure转录任务失败，状态: %s", result.Status)
			log.Printf(errorMsg)
			updateVideoWithError(video, models.VideoStatusFailed, errorMsg)

		default:
			// 未知状态
			errorMsg := fmt.Sprintf("Azure转录任务状态异常: %s", result.Status)
			log.Printf(errorMsg)
			updateVideoWithError(video, models.VideoStatusFailed, errorMsg)
		}

	} else {
		// Azure API调用失败
		errorMsg := azure.GetAzureErrorMessage(state, response)
		if errorMsg == "" {
			errorMsg = fmt.Sprintf("Azure转录任务创建失败，HTTP状态码: %d, 响应: %s", state, response)
		}
		log.Printf("Azure转录任务创建失败: %s", errorMsg)
		updateVideoWithError(video, models.VideoStatusFailed, errorMsg)
	}
}

// updateVideoWithError 更新视频记录并记录错误信息
func updateVideoWithError(video *models.Video, status string, errorMsg string) {
	updateData := map[string]interface{}{
		"Status":    status,
		"Error":     errorMsg,
		"UpdatedAt": time.Now(),
	}

	if err := database.DB.Model(video).Updates(updateData).Error; err != nil {
		log.Printf("更新视频错误状态失败: %v", err)
	} else {
		log.Printf("视频错误状态更新成功: %s, 错误: %s", status, errorMsg)
	}
}
