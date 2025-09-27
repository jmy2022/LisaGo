package handlers

import (
	"LisaGo/internal/azure"
	"LisaGo/internal/database"
	"LisaGo/internal/models"
	"LisaGo/internal/qiniu"
	"LisaGo/internal/service"
	"LisaGo/internal/utils"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/qiniu/go-sdk/v7/auth/qbox"
	ffmpeg "github.com/u2takey/ffmpeg-go"
	"github.com/valyala/fasthttp/fasthttpadaptor"
)

// QiniuTokenResponse 上传凭证响应
type QiniuTokenResponse struct {
	UploadToken string `json:"uploadToken"`
	Domain      string `json:"domain"`
}

type QiniuCallbackRequestData struct {
	Uuid       string `json:"uuid"`
	Key        string `json:"key"`
	Hash       string `json:"hash"`
	Size       string `json:"size"`
	CategoryId string `json:"categoryId"`
	UserId     string `json:"userId"`
	Fname      string `json:"fname"`
	Remark     string `json:"remark"`
}

// HandleQiniuCallback 处理七牛云上传回调
func HandleQiniuCallback(c *fiber.Ctx) error {
	log.Printf("收到七牛回调请求: %s", c.Path())

	// 将 fasthttp.Request 转换为标准 http.Request
	req := &http.Request{}
	fasthttpadaptor.ConvertRequest(c.Context(), req, true)
	// 验证回调签名
	mac := qbox.NewMac(os.Getenv("QINIU_ACCESS_KEY"), os.Getenv("QINIU_SECRET_KEY"))
	isVerify, err := service.VerifyCallback(mac, req)
	if !isVerify || err != nil {
		log.Printf("七牛回调验证失败: %v", err)
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "回调验证失败",
		})
	}
	str := string(c.BodyRaw())
	log.Printf("七牛回调raw: %s", str)
	// 解析回调数据
	var callbackData QiniuCallbackRequestData
	if err := c.BodyParser(&callbackData); err != nil {
		log.Printf("解析回调数据失败: %v", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "回调数据格式错误: " + err.Error(),
		})
	}
	//key=raw/Screen_Recording_20241212_125936.mp4, title=, size=12172515, userId=admin-001
	log.Printf("回调数据: key=%s, title=%s, size=%s, userId=%s",
		callbackData.Key, callbackData.Fname, callbackData.Size, callbackData.UserId)

	// 验证必需字段
	if callbackData.Size == "" || callbackData.CategoryId == "" || callbackData.UserId == "" {
		log.Printf("回调数据缺少必需字段")
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "回调数据缺少必需字段",
		})
	}

	// 解析分类ID（使用默认分类）
	//categoryID, err := uuid.Parse("8ae3f200-eb7e-4133-9385-8fb11dee880b")
	//if err != nil {
	//	log.Printf("无效的分类ID: %v", err)
	//	return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
	//		"error": "无效的分类ID",
	//	})
	//}

	// 解析用户ID
	//userID, err := uuid.Parse(callbackData.UserID)
	//if err != nil {
	//	log.Printf("无效的用户ID: %v", err)
	//	return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
	//		"error": "无效的用户ID",
	//	})
	//}

	// 生成新的UUID作为线稿ID
	//lineArtID := uuid.New()

	// 开始异步处理
	//startTotal := time.Now()
	//log.Printf("开始异步处理图片: %s", callbackData.Key)
	//
	//// 下载视频到本地临时目录
	//tempDir, err := os.MkdirTemp("", "video_process_*")
	//if err != nil {
	//	log.Printf("创建临时目录失败: %v", err)
	//	return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
	//		"error": "创建临时目录失败",
	//	})
	//}
	//defer os.RemoveAll(tempDir)
	//
	//videoPath := filepath.Join(tempDir, "input_video")
	//videoURL := fmt.Sprintf("https://%s/%s", config.AppConfig.QiniuConfig.Domain, callbackData.Key)
	//resp, err := http.Get(videoURL)
	//if err != nil {
	//	log.Printf("下载视频失败: %v", err)
	//	return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
	//		"error": "下载视频失败",
	//	})
	//}
	//defer resp.Body.Close()
	//f, err := os.Create(videoPath)
	//if err != nil {
	//	log.Printf("创建本地视频文件失败: %v", err)
	//	return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
	//		"error": "创建本地视频文件失败",
	//	})
	//}
	//_, err = io.Copy(f, resp.Body)
	//f.Close()
	//if err != nil {
	//	log.Printf("保存视频文件失败: %v", err)
	//	return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
	//		"error": "保存视频文件失败",
	//	})
	//}
	//
	//// 用ffmpeg-go提取单声道mp3
	//mp3Path := filepath.Join(tempDir, "output.mp3")
	//err = ffmpeg.Input(videoPath).
	//	Output(mp3Path, ffmpeg.KwArgs{"ac": 1, "ar": 44100, "vn": nil, "f": "mp3"}).
	//	OverWriteOutput().
	//	Run()
	//if err != nil {
	//	log.Printf("ffmpeg提取mp3失败: %v", err)
	//	return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
	//		"error": "音频提取失败",
	//	})
	//}
	//log.Printf("音频提取成功: %s", mp3Path)

	// 构建完整的文件URL
	//fileURL := fmt.Sprintf("https://%s/%s", config.AppConfig.QiniuConfig.Domain, callbackData.Key)

	num, err := strconv.ParseInt(callbackData.Size, 10, 64)
	if err != nil {
		fmt.Println("转换失败:", err)
	}
	// 创建线稿记录
	lineArt := models.Video{
		ID:          callbackData.Uuid,
		Title:       callbackData.Fname,
		CategoryID:  callbackData.CategoryId,
		AuthorID:    callbackData.UserId,
		FileSize:    uint(num),
		OriginalKey: callbackData.Key, // 临时使用原文件URL
		Status:      models.VideoStatusNotStarted,
		Remark:      callbackData.Remark,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
		ProcessingTimes: map[string]interface{}{
			"created_time": time.Now().Format("2006-01-02 15:04:05"),
		},
	}

	// 保存到数据库
	if result := database.DB.Create(&lineArt); result.Error != nil {
		log.Printf("创建视频素材: %v", result.Error)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "保存线稿记录失败",
		})
	}
	go NewVideoTask(lineArt)

	// 如果是SVG文件，生成预览图
	//if isSVG {
	//	go func() {
	//		if err := generateAndUploadPreview(fileURL, lineArtID.String()); err != nil {
	//			log.Printf("生成预览图失败: %v", err)
	//			// 更新数据库记录，标记预览图生成失败
	//			database.DB.Model(&lineArt).Update("ImageURL", "")
	//		}
	//	}()
	//}

	//totalTime := time.Since(startTotal)
	//log.Printf("成功完成图片 %s 的处理 (总耗时: %v)",
	//	callbackData.Key, totalTime)

	// 返回响应
	return c.JSON(fiber.Map{
		"success": true,
		"message": "文件处理已开始",
		"id":      callbackData.Uuid,
		"title":   callbackData.Fname,
		"key":     callbackData.Key,
	})
}

// uploadThumbnailToQiniu 上传缩略图到七牛云
func uploadThumbnailToQiniu(localPath, videoID string) error {
	// 检查文件是否存在
	if _, err := os.Stat(localPath); os.IsNotExist(err) {
		return fmt.Errorf("thumbnail file not found: %s", localPath)
	}

	// 生成七牛云的文件key
	thumbnailKey := fmt.Sprintf("thumb/%s.jpg", videoID)

	// 使用现有的七牛云上传功能
	fileURL, err := qiniu.UploadFile(localPath, thumbnailKey)
	if err != nil {
		return fmt.Errorf("failed to upload thumbnail to Qiniu: %v", err)
	}

	log.Printf("Thumbnail uploaded successfully: %s -> %s", localPath, fileURL)
	return nil
}

func NewVideoTask(task models.Video) error {
	// 1. 下载原始视频文件
	videoData, err := service.FetchFileWithQiniu(task.OriginalKey)
	if err != nil {
		return fmt.Errorf("failed to download video: %v", err)
	}

	log.Printf("Processing task %s: downloaded video from Qiniu", task.ID)

	WorkPath := os.Getenv("WORK_PATH")
	if WorkPath == "" {
		panic("web_path error")
	}

	// 2. 保存视频文件
	videoPath := filepath.Join(WorkPath, fmt.Sprintf("%s_input", task.ID))
	mp3Path := filepath.Join(WorkPath, task.ID, "raw.mp3")
	thumbnailPath := filepath.Join(WorkPath, fmt.Sprintf("%s_thumb.jpg", task.ID))

	if err := os.WriteFile(videoPath, videoData, 0644); err != nil {
		return fmt.Errorf("failed to write video file: %v", err)
	}
	defer os.Remove(videoPath)
	// mp3文件和缩略图不删除，供后续使用

	// 3. 使用FFmpeg提取MP3
	log.Printf("Extracting MP3 from video: %s", task.ID)

	// 确保MP3文件目录存在
	mp3Dir := filepath.Dir(mp3Path)
	if err := os.MkdirAll(mp3Dir, 0755); err != nil {
		return fmt.Errorf("failed to create mp3 directory: %v", err)
	}

	err = ffmpeg.Input(videoPath).
		Audio().
		Output(mp3Path, ffmpeg.KwArgs{"acodec": "libmp3lame", "ac": 1}).
		OverWriteOutput().
		Run()
	if err != nil {
		return fmt.Errorf("failed to convert video to mp3: %v", err)
	}
	if _, err := os.Stat(mp3Path); os.IsNotExist(err) {
		return fmt.Errorf("mp3 file was not created: %v", err)
	}
	log.Printf("MP3 extraction completed: %s", mp3Path)

	// 生成七牛云的文件key
	//audioKey := fmt.Sprintf("audio/%s.mp3", task.ID)

	// 使用现有的七牛云上传功能
	//_, err = qiniu.UploadFile(mp3Path, audioKey)
	//if err != nil {
	//	return fmt.Errorf("failed to upload thumbnail to Qiniu: %v", err)
	//}

	if err := uploadThumbnailToQiniu(thumbnailPath, task.ID); err != nil {
		log.Printf("Warning: failed to upload thumbnail to Qiniu: %v", err)
		// 缩略图上传失败不影响主要流程
	} else {
		log.Printf("Thumbnail uploaded to Qiniu: %s", task.ID)
	}

	// 4. 使用FFmpeg生成视频预览图
	log.Printf("Generating video thumbnail: %s", task.ID)
	err = ffmpeg.Input(videoPath).
		Output(thumbnailPath, ffmpeg.KwArgs{
			"ss":      "00:00:03", // 从3秒开始截取
			"vframes": 1,          // 只取一帧
			"vf":      "scale=512:512:force_original_aspect_ratio=decrease,pad=512:512:(ow-iw)/2:(oh-ih)/2",
			"q:v":     2, // 高质量
		}).
		OverWriteOutput().
		Run()
	if err != nil {
		log.Printf("Warning: failed to generate thumbnail: %v", err)
		// 缩略图生成失败不影响主要流程
	} else {
		log.Printf("Thumbnail generated: %s", thumbnailPath)

		// 5. 上传缩略图到七牛云
		if err := uploadThumbnailToQiniu(thumbnailPath, task.ID); err != nil {
			log.Printf("Warning: failed to upload thumbnail to Qiniu: %v", err)
			// 缩略图上传失败不影响主要流程
		} else {
			log.Printf("Thumbnail uploaded to Qiniu: %s", task.ID)
		}
	}

	// 6. 获取音频信息以确定声道数量
	log.Printf("获取视频音频信息: %s", task.ID)
	audioInfo, err := utils.GetVideoAudioInfo(videoPath)
	audioChannels := 1 // 默认单声道
	if err != nil {
		log.Printf("Warning: 获取音频信息失败: %v", err)
		// 音频信息获取失败不影响主要流程
	} else {
		audioChannels = audioInfo.Channels
		log.Printf("检测到音频声道数: %d", audioChannels)

		// 更新数据库中的音频信息
		updateAudioData := map[string]interface{}{
			"AudioChannels":    audioInfo.Channels,
			"AudioChannelInfo": audioInfo.ChannelInfo,
			"AudioSampleRate":  audioInfo.SampleRate,
			"AudioCodec":       audioInfo.Codec,
			"Width":            audioInfo.Width,
			"Height":           audioInfo.Height,
		}

		if err := database.DB.Model(&task).Updates(updateAudioData).Error; err != nil {
			log.Printf("Warning: 更新音频信息到数据库失败: %v", err)
		} else {
			log.Printf("音频信息已更新到数据库: 声道数=%d, 采样率=%dHz, 编码=%s, 尺寸=%dx%d",
				audioInfo.Channels, audioInfo.SampleRate, audioInfo.Codec, audioInfo.Width, audioInfo.Height)
		}
	}

	// 7. 拼接公网URL
	mp3URL := fmt.Sprintf("http://43.163.116.196:8080/audio/%s.mp3", task.ID)
	//log.Printf("mp3 public url: %s", mp3URL)
	//audioKey
	// 8. 调用Azure Audio2txtCreate，传入声道数量

	state, s := azure.Audio2txtCreate("zh-CN", task.ID, "", mp3URL, audioChannels)
	if state == 201 {
		//if result := database.DB.Create(&lineArt); result.Error != nil {
		//	log.Printf("创建视频素材: %v", result.Error)
		//	return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
		//		"error": "保存线稿记录失败",
		//	})
		//}

		//floatValue, err := strconv.ParseFloat(payloadQN.Duration, 64)
		//if err != nil {
		//	fmt.Printf("转换错误: %v\n", err)
		//}
		//duration := floatValue * 1000
		//
		//num, err := strconv.ParseUint(payloadQN.ContentId, 10, 64)
		//if err != nil {
		//	fmt.Printf("转换出错: %v\n", err)
		//	return
		//}

		//asset := models.AudioInfo{OriginalName: payloadQN.RawName, OriginalPath: payloadQN.Key, OriginalType: payloadQN.Ext, OriginalDuration: uint(duration), Kind: kind, OriginalSize: uint64(payloadQN.Fsize), PeriodicalID: uint(num)}
		var result1 azure.Audio2txtCreateResult
		if err := json.Unmarshal([]byte(s), &result1); err != nil {
			log.Printf("解析Azure响应失败: %v", err)
			return fmt.Errorf("解析Azure响应失败: %v", err)
		}
		if result1.Status == models.VideoStatusNotStarted || result1.Status == models.VideoStatusRunning {
			updateAudio := map[string]interface{}{"AzureUrl": result1.Self, "Status": result1.Status}
			if err := database.DB.Model(&models.Video{}).Where("id = ?", task.ID).Updates(updateAudio).Error; err != nil {
				return err
			}
		} else {
			if err := database.DB.Model(&models.Video{}).Where("id = ?", task.ID).Update("Status", result1.Status).Error; err != nil {
				return err
			}
			log.Printf("Azure任务状态异常: %s, 任务ID: %s", result1.Status, task.ID)
			return fmt.Errorf("Azure任务状态异常: %s", result1.Status)
		}
		//a.db.Create(&asset)

		//TaskQueue *fifo.Queue
		//TaskSet   mapset.Set[string]
		service.TaskMutex.Lock()
		if !service.TaskSet[task.ID] {
			service.TaskSet[task.ID] = true
			select {
			case service.TaskQueue <- task.ID:
			default:
				log.Printf("任务队列已满，无法添加任务: %s", task.ID)
			}
		}
		service.TaskMutex.Unlock()

	} else {
		if err := database.DB.Model(&models.Video{}).Where("id = ?", task.ID).Update("Status", models.VideoStatusFailed).Error; err != nil {
			return err
		}
	}

	//jsonStatus, jsonStr := azure.Audio2txtResult(createResult.Links.Files)
	//if jsonStatus != 200 {
	//	return fmt.Errorf("get azure result failed: %s", jsonStr)
	//}
	//// 保存json到本地
	//jsonPath := filepath.Join(audioDir, fmt.Sprintf("%s.json", task.ID))
	//if err := os.WriteFile(jsonPath, []byte(jsonStr), 0644); err != nil {
	//	return fmt.Errorf("failed to save azure json: %v", err)
	//}
	//log.Printf("Successfully processed task %s: audio json saved to %s", task.ID, jsonPath)
	return nil
}
