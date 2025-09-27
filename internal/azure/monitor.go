package azure

import (
	"LisaGo/internal/database"
	"LisaGo/internal/models"
	"fmt"
	"log"
	"time"
)

// MonitorAzureTasks 监控Azure转录任务状态
func MonitorAzureTasks() {
	log.Printf("开始监控Azure转录任务...")

	// 查询所有正在处理的Azure任务
	var videos []models.Video
	if err := database.DB.Where("status IN ? AND azure_url != ''",
		[]string{models.VideoStatusNotStarted, models.VideoStatusRunning}).Find(&videos).Error; err != nil {
		log.Printf("查询Azure任务失败: %v", err)
		return
	}

	log.Printf("找到 %d 个正在处理的Azure任务", len(videos))

	for _, video := range videos {
		checkAzureTaskStatus(&video)
		// 避免请求过于频繁
		time.Sleep(100 * time.Millisecond)
	}
}

// checkAzureTaskStatus 检查单个Azure任务状态
func checkAzureTaskStatus(video *models.Video) {
	log.Printf("检查Azure任务状态: %s, URL: %s", video.ID, video.AzureUrl)

	// 调用Azure API查询任务状态
	statusCode, result := Audio2txtState(video.AzureUrl)

	if statusCode != 200 {
		errorMsg := GetAzureErrorMessage(statusCode, "")
		log.Printf("Azure状态查询失败: %s", errorMsg)

		// 更新错误状态
		updateVideoStatus(video, models.VideoStatusFailed, errorMsg)
		return
	}

	if result == nil {
		log.Printf("Azure状态查询返回空结果")
		updateVideoStatus(video, models.VideoStatusFailed, "Azure状态查询返回空结果")
		return
	}

	log.Printf("Azure任务状态: %s -> %s", video.Status, result.Status)

	// 根据Azure返回的状态更新视频记录
	switch result.Status {
	case StatusNotStarted, StatusRunning:
		// 状态正常，继续监控
		if video.Status != result.Status {
			updateVideoStatus(video, result.Status, "")
		}

	case StatusSucceeded:
		// 任务完成，获取转录结果
		log.Printf("Azure转录任务完成: %s", video.ID)
		updateVideoStatus(video, models.VideoStatusSucceeded, "")
		// TODO: 获取转录结果并保存到数据库

	case StatusFailed:
		// 任务失败
		errorMsg := "Azure转录任务失败"
		if result.Properties.Duration != "" {
			errorMsg += fmt.Sprintf(" (音频时长: %s)", result.Properties.Duration)
		}
		log.Printf("Azure转录任务失败: %s", errorMsg)
		updateVideoStatus(video, models.VideoStatusFailed, errorMsg)

	default:
		// 未知状态
		errorMsg := fmt.Sprintf("Azure转录任务状态异常: %s", result.Status)
		log.Printf(errorMsg)
		updateVideoStatus(video, models.VideoStatusFailed, errorMsg)
	}
}

// updateVideoStatus 更新视频状态
func updateVideoStatus(video *models.Video, status string, errorMsg string) {
	updateData := map[string]interface{}{
		"Status":    status,
		"UpdatedAt": time.Now(),
	}

	if errorMsg != "" {
		updateData["Error"] = errorMsg
	} else {
		// 清除错误信息
		updateData["Error"] = ""
	}

	// 记录处理时间
	if video.ProcessingTimes == nil {
		video.ProcessingTimes = make(map[string]interface{})
	}

	now := time.Now()

	// 根据状态变化记录时间
	switch status {
	case models.VideoStatusRunning:
		if _, exists := video.ProcessingTimes["start_time"]; !exists {
			video.ProcessingTimes["start_time"] = now.Format("2006-01-02 15:04:05")
		}
		video.ProcessingTimes["last_running_time"] = now.Format("2006-01-02 15:04:05")

	case models.VideoStatusSucceeded:
		video.ProcessingTimes["succeeded_time"] = now.Format("2006-01-02 15:04:05")
		if startTime, exists := video.ProcessingTimes["start_time"]; exists {
			if start, ok := startTime.(string); ok {
				if startTime, err := time.Parse("2006-01-02 15:04:05", start); err == nil {
					duration := now.Sub(startTime)
					video.ProcessingTimes["total_duration"] = duration.String()
				}
			}
		}

	case models.VideoStatusFailed:
		video.ProcessingTimes["failed_time"] = now.Format("2006-01-02 15:04:05")
		if startTime, exists := video.ProcessingTimes["start_time"]; exists {
			if start, ok := startTime.(string); ok {
				if startTime, err := time.Parse("2006-01-02 15:04:05", start); err == nil {
					duration := now.Sub(startTime)
					video.ProcessingTimes["total_duration"] = duration.String()
				}
			}
		}
	}

	updateData["ProcessingTimes"] = video.ProcessingTimes

	if err := database.DB.Model(video).Updates(updateData).Error; err != nil {
		log.Printf("更新视频状态失败: %v", err)
	} else {
		log.Printf("视频状态更新成功: %s -> %s", video.ID, status)
	}
}

// StartAzureMonitor 启动Azure监控服务
func StartAzureMonitor(interval time.Duration) {
	log.Printf("启动Azure监控服务，检查间隔: %v", interval)

	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			MonitorAzureTasks()
		}
	}
}
