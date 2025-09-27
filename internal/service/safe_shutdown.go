package service

import (
	"LisaGo/internal/database"
	"LisaGo/internal/models"
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/gofiber/fiber/v2"
)

// SafeShutdownService 安全关机服务
type SafeShutdownService struct {
	isShuttingDown bool
	shutdownMutex  sync.RWMutex
	shutdownChan   chan struct{}
	gracefulTime   time.Duration
	// 保存数据的回调函数
	saveDataCallbacks []func() error
	// Fiber应用引用
	app *fiber.App
}

// NewSafeShutdownService 创建新的安全关机服务
func NewSafeShutdownService(app *fiber.App) *SafeShutdownService {
	return &SafeShutdownService{
		isShuttingDown:    false,
		shutdownChan:      make(chan struct{}),
		gracefulTime:      30 * time.Second, // 30秒优雅关闭时间
		saveDataCallbacks: make([]func() error, 0),
		app:               app,
	}
}

// RegisterSaveDataCallback 注册数据保存回调函数
func (s *SafeShutdownService) RegisterSaveDataCallback(callback func() error) {
	s.shutdownMutex.Lock()
	defer s.shutdownMutex.Unlock()
	s.saveDataCallbacks = append(s.saveDataCallbacks, callback)
}

// IsShuttingDown 检查是否正在关闭
func (s *SafeShutdownService) IsShuttingDown() bool {
	s.shutdownMutex.RLock()
	defer s.shutdownMutex.RUnlock()
	return s.isShuttingDown
}

// StartShutdownMonitor 启动关机监控
func (s *SafeShutdownService) StartShutdownMonitor() {
	// 监听系统信号
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGTERM, syscall.SIGINT, syscall.SIGQUIT)

	go func() {
		for {
			select {
			case sig := <-sigChan:
				log.Printf("收到系统信号: %v，开始安全关闭程序", sig)
				s.InitiateShutdown("system_signal", "系统信号触发关闭")
			case <-s.shutdownChan:
				log.Println("收到内部关闭信号")
				return
			}
		}
	}()

	log.Println("安全关机监控已启动")
}

// InitiateShutdown 启动安全关闭程序
func (s *SafeShutdownService) InitiateShutdown(reason, description string) error {
	s.shutdownMutex.Lock()
	if s.isShuttingDown {
		s.shutdownMutex.Unlock()
		return fmt.Errorf("关闭程序已在进行中")
	}
	s.isShuttingDown = true
	s.shutdownMutex.Unlock()

	log.Printf("开始安全关闭程序 - 原因: %s, 描述: %s", reason, description)

	// 记录关闭事件
	if err := s.recordShutdownEvent(reason, description); err != nil {
		log.Printf("记录关闭事件失败: %v", err)
	}

	// 执行数据保存回调
	if err := s.executeSaveDataCallbacks(); err != nil {
		log.Printf("执行数据保存回调失败: %v", err)
	}

	// 等待优雅关闭时间
	time.Sleep(s.gracefulTime)

	// 实际关闭Fiber服务器
	if s.app != nil {
		log.Println("正在关闭Fiber服务器...")
		if err := s.app.ShutdownWithContext(context.Background()); err != nil {
			log.Printf("关闭Fiber服务器失败: %v", err)
		} else {
			log.Println("Fiber服务器已成功关闭")
		}
	}

	log.Println("安全关闭程序完成")
	return nil
}

// UserInitiatedShutdown 用户主动安全关闭
func (s *SafeShutdownService) UserInitiatedShutdown(userID uint, reason string) error {
	return s.InitiateShutdown("user_initiated", fmt.Sprintf("用户主动关闭 - 用户ID: %d, 原因: %s", userID, reason))
}

// EmergencyShutdown 紧急关闭
func (s *SafeShutdownService) EmergencyShutdown(reason string) error {
	return s.InitiateShutdown("emergency", reason)
}

// executeSaveDataCallbacks 执行数据保存回调
func (s *SafeShutdownService) executeSaveDataCallbacks() error {
	s.shutdownMutex.RLock()
	callbacks := make([]func() error, len(s.saveDataCallbacks))
	copy(callbacks, s.saveDataCallbacks)
	s.shutdownMutex.RUnlock()

	var lastError error
	for i, callback := range callbacks {
		if err := callback(); err != nil {
			log.Printf("数据保存回调 %d 执行失败: %v", i+1, err)
			lastError = err
		} else {
			log.Printf("数据保存回调 %d 执行成功", i+1)
		}
	}

	return lastError
}

// recordShutdownEvent 记录关闭事件
func (s *SafeShutdownService) recordShutdownEvent(reason, description string) error {
	event := &models.SystemEvent{
		Type:        "shutdown",
		Reason:      reason,
		Description: description,
		Status:      "completed",
		CreatedAt:   time.Now(),
	}

	return database.DB.Create(event).Error
}

// GetShutdownStatus 获取关闭状态
func (s *SafeShutdownService) GetShutdownStatus() fiber.Map {
	s.shutdownMutex.RLock()
	defer s.shutdownMutex.RUnlock()

	return fiber.Map{
		"is_shutting_down": s.isShuttingDown,
		"graceful_time":    s.gracefulTime.String(),
		"callback_count":   len(s.saveDataCallbacks),
	}
}

// Stop 停止关机监控
func (s *SafeShutdownService) Stop() {
	close(s.shutdownChan)
}
