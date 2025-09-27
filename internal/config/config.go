package config

import (
	"log"
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

// Config 应用配置结构
type Config struct {
	DB struct {
		Host     string
		Port     string
		User     string
		Password string
		Name     string
	}
	JWT struct {
		Secret      string
		ExpireHours int
	}
	Session struct {
		Secret string
	}
	Server struct {
		Port string
		Mode string
	}
	Upload struct {
		MaxSize int64
		Path    string
	}
	Log struct {
		Level string
		File  string
	}
	QiniuConfig struct {
		AccessKey   string
		SecretKey   string
		Bucket      string
		Domain      string
		CallbackURL string
	}
	GPUAcceleration GPUAccelerationConfig
}

// GPUAccelerationConfig GPU 加速配置
type GPUAccelerationConfig struct {
	Enabled     bool   // 是否启用 GPU 加速
	Device      string // GPU 设备 (auto, cuda, opencl, none)
	MemoryLimit string // GPU 内存限制
	Threads     int    // GPU 线程数
}

var AppConfig Config

// Load 加载配置
func Load() error {
	// 从当前目录加载 .env 文件
	if err := godotenv.Load(".env"); err != nil {
		log.Println("警告: 未找到 .env 文件，使用环境变量")
	} else {
		log.Println("从 .env 文件加载配置文件")
	}

	// 数据库配置
	AppConfig.DB.Host = getEnv("DB_HOST", "localhost")
	AppConfig.DB.Port = getEnv("DB_PORT", "5432")
	AppConfig.DB.User = getEnv("DB_USER", "postgres")
	AppConfig.DB.Password = getEnv("DB_PASSWORD", "postgres")
	AppConfig.DB.Name = getEnv("DB_NAME", "lisago_db")

	// JWT配置
	AppConfig.JWT.Secret = getEnv("JWT_SECRET", "your-secret-key")

	// Session配置
	AppConfig.Session.Secret = getEnv("SESSION_SECRET", "session-secret")

	// 服务器配置
	AppConfig.Server.Port = getEnv("SERVER_PORT", "8080")
	AppConfig.Server.Mode = getEnv("SERVER_MODE", "debug")

	// 上传配置
	AppConfig.Upload.MaxSize = int64(getEnvAsInt("UPLOAD_MAX_SIZE", 2147483648))
	AppConfig.Upload.Path = getEnv("UPLOAD_PATH", "./uploads")

	// 日志配置
	AppConfig.Log.Level = getEnv("LOG_LEVEL", "debug")
	AppConfig.Log.File = getEnv("LOG_FILE", "./logs/app.log")

	// 七牛云配置
	AppConfig.QiniuConfig.AccessKey = getEnv("QINIU_ACCESS_KEY", "")
	AppConfig.QiniuConfig.SecretKey = getEnv("QINIU_SECRET_KEY", "")
	AppConfig.QiniuConfig.Bucket = getEnv("QINIU_BUCKET", "")
	AppConfig.QiniuConfig.Domain = getEnv("QINIU_DOMAIN", "")

	// GPU加速配置
	AppConfig.GPUAcceleration = GPUAccelerationConfig{
		Enabled:     getEnvBool("GPU_ENABLED", false),
		Device:      getEnv("GPU_DEVICE", "cuda:0"),
		MemoryLimit: getEnv("GPU_ACCELERATION_MEMORY_LIMIT", "2GB"),
		Threads:     getEnvInt("GPU_ACCELERATION_THREADS", 4),
	}

	// 记录 GPU 加速配置状态
	if AppConfig.GPUAcceleration.Enabled {
		log.Printf("GPU 加速已启用 - 设备: %s, 内存限制: %s, 线程数: %d",
			AppConfig.GPUAcceleration.Device,
			AppConfig.GPUAcceleration.MemoryLimit,
			AppConfig.GPUAcceleration.Threads)
	} else {
		log.Println("GPU 加速已禁用")
	}

	return nil
}

// getEnv 获取环境变量，如果不存在则返回默认值
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// getEnvBool 获取布尔类型环境变量
func getEnvBool(key string, defaultValue bool) bool {
	if value := os.Getenv(key); value != "" {
		switch strings.ToLower(value) {
		case "true", "1", "yes", "on":
			return true
		case "false", "0", "no", "off":
			return false
		}
	}
	return defaultValue
}

// getEnvInt 获取整数类型环境变量
func getEnvInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intValue, err := strconv.Atoi(value); err == nil {
			return intValue
		}
	}
	return defaultValue
}

// getEnvAsInt 获取整数类型环境变量，并尝试解析字符串
func getEnvAsInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intValue, err := strconv.Atoi(value); err == nil {
			return intValue
		}
	}
	return defaultValue
}

// GetWorkPath 获取工作路径，如果为空则panic
func GetWorkPath() string {
	workPath := os.Getenv("WORK_PATH")
	if workPath == "" {
		panic("WORK_PATH environment variable is not set! This is a critical configuration error.")
	}
	return workPath
}
