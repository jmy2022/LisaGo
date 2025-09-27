package main

import (
	"LisaGo/internal/database"
	"LisaGo/internal/service"
	"fmt"
	"log"
	"os"
	"os/signal"
	"runtime"
	"syscall"

	"LisaGo/internal/app"
	"LisaGo/internal/config"
)

func main() {
	// 加载配置
	if err := config.Load(); err != nil {
		log.Fatal("Failed to load config:", err)
	}
	// 将 GOMAXPROCS 设置为 CPU 核心数
	runtime.GOMAXPROCS(runtime.NumCPU())
	// 创建应用实例
	application, err := app.New()
	if err != nil {
		log.Fatal("Failed to create application:", err)
	}

	// 启动服务器
	port := os.Getenv("SERVER_PORT")
	if port == "" {
		port = "8080"
	}

	// 初始化Redis
	if err := database.InitRedis(); err != nil {
		fmt.Printf("Redis初始化失败: %v\n", err)
		return
	}
	defer database.CloseRedis() // 程序退出时关闭连接

	// 启动任务调度器 - 使用统一的初始化函数
	service.InitTaskScheduler()

	// 监听系统信号
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	// 在goroutine中启动服务器
	go func() {
		log.Printf("Server starting on port %s", port)
		if err := application.Run(":" + port); err != nil {
			log.Printf("Server error: %v", err)
		}
	}()

	// 等待信号
	select {
	case sig := <-sigChan:
		log.Printf("收到系统信号: %v，开始优雅关闭", sig)

		// 给服务器一些时间来优雅关闭
		log.Println("程序正在退出...")
	}
}
