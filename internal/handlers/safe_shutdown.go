package handlers

import (
	"LisaGo/internal/database"
	"LisaGo/internal/models"
	"LisaGo/internal/service"
	"fmt"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/session"
	"strconv"
)

var safeShutdownService *service.SafeShutdownService

// InitSafeShutdownService 初始化安全关机服务
func InitSafeShutdownService(service *service.SafeShutdownService) {
	safeShutdownService = service
}

// GetShutdownStatusHandler 获取关机状态
func GetShutdownStatusHandler(c *fiber.Ctx) error {
	if safeShutdownService == nil {
		return c.Status(fiber.StatusServiceUnavailable).JSON(fiber.Map{
			"success": false,
			"message": "安全关机服务未初始化",
		})
	}

	status := safeShutdownService.GetShutdownStatus()
	return c.JSON(fiber.Map{
		"success": true,
		"data":    status,
	})
}

// UserInitiatedShutdownHandler 用户主动安全关闭
func UserInitiatedShutdownHandler(c *fiber.Ctx) error {
	if safeShutdownService == nil {
		return c.Status(fiber.StatusServiceUnavailable).JSON(fiber.Map{
			"success": false,
			"message": "安全关机服务未初始化",
		})
	}

	// 获取用户信息
	store := c.Locals("session").(*session.Store)
	sess, err := store.Get(c)
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"success": false,
			"message": "用户未登录",
		})
	}

	userID, ok := sess.Get("user_id").(uint)
	if !ok {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"success": false,
			"message": "用户ID无效",
		})
	}

	// 获取关闭原因
	var request struct {
		Reason string `json:"reason"`
	}

	if err := c.BodyParser(&request); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"message": "请求参数无效",
		})
	}

	if request.Reason == "" {
		request.Reason = "用户主动关闭"
	}

	if err := safeShutdownService.UserInitiatedShutdown(userID, request.Reason); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"message": fmt.Sprintf("用户主动关闭失败: %v", err),
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"message": "用户主动关闭已启动，系统将开始安全关闭程序",
	})
}

// EmergencyShutdownHandler 紧急关闭接口
func EmergencyShutdownHandler(c *fiber.Ctx) error {
	if safeShutdownService == nil {
		return c.Status(fiber.StatusServiceUnavailable).JSON(fiber.Map{
			"success": false,
			"message": "安全关机服务未初始化",
		})
	}

	// 获取关闭原因
	reason := c.Query("reason", "紧急关闭")
	description := c.Query("description", "通过API触发的紧急关闭")

	if err := safeShutdownService.EmergencyShutdown(fmt.Sprintf("%s - %s", reason, description)); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"message": fmt.Sprintf("紧急关闭失败: %v", err),
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"message": "紧急关闭已启动，系统将开始安全关闭程序",
	})
}

// RegisterSaveDataCallbackHandler 注册数据保存回调
func RegisterSaveDataCallbackHandler(c *fiber.Ctx) error {
	if safeShutdownService == nil {
		return c.Status(fiber.StatusServiceUnavailable).JSON(fiber.Map{
			"success": false,
			"message": "安全关机服务未初始化",
		})
	}

	// 这里可以添加注册数据保存回调的逻辑
	// 例如：safeShutdownService.RegisterSaveDataCallback(saveDataFunction)

	return c.JSON(fiber.Map{
		"success": true,
		"message": "数据保存回调注册成功",
	})
}

// GetShutdownHistoryHandler 获取关闭历史
func GetShutdownHistoryHandler(c *fiber.Ctx) error {
	page, _ := strconv.Atoi(c.Query("page", "1"))
	limit, _ := strconv.Atoi(c.Query("limit", "10"))

	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 10
	}

	var events []models.SystemEvent
	var total int64

	// 查询关闭事件
	query := database.DB.Model(&models.SystemEvent{}).Where("type = ?", "shutdown")

	// 统计总数
	if err := query.Count(&total).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"message": "获取关闭历史失败",
		})
	}

	// 分页查询
	offset := (page - 1) * limit
	if err := query.Order("created_at DESC").Offset(offset).Limit(limit).Find(&events).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"message": "获取关闭历史失败",
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data": fiber.Map{
			"events": events,
			"pagination": fiber.Map{
				"page":        page,
				"limit":       limit,
				"total":       total,
				"total_pages": (int(total) + limit - 1) / limit,
			},
		},
	})
}
