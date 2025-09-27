package models

import (
	"time"

	"github.com/google/uuid"
)

// generateUUID 生成 UUID
func generateUUID() string {
	return uuid.New().String()
}

// SystemEvent 系统事件模型
type SystemEvent struct {
	ID          uint      `json:"id" gorm:"primaryKey;autoIncrement"`
	Type        string    `json:"type" gorm:"type:varchar(50);comment:事件类型"`
	Reason      string    `json:"reason" gorm:"type:varchar(100);comment:事件原因"`
	Description string    `json:"description" gorm:"type:text;comment:事件描述"`
	Status      string    `json:"status" gorm:"type:varchar(20);default:'completed';comment:事件状态"`
	CreatedAt   time.Time `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt   time.Time `json:"updated_at" gorm:"autoUpdateTime"`
}

// TableName 指定表名
func (SystemEvent) TableName() string {
	return "system_events"
}

// Pagination 分页结构
type Pagination struct {
	Page       int   `json:"page"`
	Limit      int   `json:"limit"`
	Total      int64 `json:"total"`
	TotalPages int   `json:"total_pages"`
}

// FilterOptions 筛选选项
type FilterOptions struct {
	Search     string `json:"search"`
	Status     string `json:"status"`
	CategoryID string `json:"category_id"`
	Difficulty int    `json:"difficulty"`
	StartDate  string `json:"start_date"`
	EndDate    string `json:"end_date"`
}

// SortOptions 排序选项
type SortOptions struct {
	Field     string `json:"field"`
	Direction string `json:"direction"` // asc, desc
}

// ApiResponse API 响应结构
type ApiResponse struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data,omitempty"`
	Message string      `json:"message,omitempty"`
	Error   string      `json:"error,omitempty"`
}

// PaginatedResponse 分页响应结构
type PaginatedResponse struct {
	Data       interface{} `json:"data"`
	Pagination Pagination  `json:"pagination"`
}
