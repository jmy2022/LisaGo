package database

import (
	"context"
	"github.com/redis/go-redis/v9"
	"os"
	"strconv"
	"time"
)

// RedisClient 全局Redis客户端实例
var RedisClient *redis.Client

// InitRedis 初始化Redis连接
func InitRedis() error {
	// 从环境变量获取配置，默认值为本地开发环境
	host := os.Getenv("REDIS_HOST")
	if host == "" {
		host = "localhost"
	}

	port := os.Getenv("REDIS_PORT")
	if port == "" {
		port = "6379"
	}

	password := os.Getenv("REDIS_PASSWORD") // 无密码则为空

	dbStr := os.Getenv("REDIS_DB")
	db := 0
	if dbStr != "" {
		db, _ = strconv.Atoi(dbStr)
	}

	// 创建Redis客户端
	RedisClient = redis.NewClient(&redis.Options{
		Addr:            host + ":" + port, // 地址
		Password:        password,          // 密码
		DB:              db,                // 数据库编号
		MinIdleConns:    10,                // 最小空闲连接数
		PoolSize:        10,                // 连接池大小
		ConnMaxIdleTime: 5 * time.Minute,   // Clo
		ReadTimeout:     5 * time.Second,   // 读超时
		WriteTimeout:    5 * time.Second,   // 写超时
	})

	// 测试连接
	ctx := context.Background()
	if err := RedisClient.Ping(ctx).Err(); err != nil {
		return err
	}

	return nil
}

// CloseRedis 关闭Redis连接
func CloseRedis() error {
	if RedisClient != nil {
		return RedisClient.Close()
	}
	return nil
}
