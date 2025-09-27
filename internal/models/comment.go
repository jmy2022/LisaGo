package models

import (
	"time"

	"gorm.io/gorm"
)

// Comment 评论模型
type Comment struct {
	ID              string    `json:"id" gorm:"primaryKey;type:varchar(36)"`
	UserID          string    `json:"user_id" gorm:"not null;type:varchar(36)"`
	WorkID          string    `json:"work_id" gorm:"not null;type:varchar(36)"`
	Content         string    `json:"content" gorm:"not null;type:text"`
	Status          string    `json:"status" gorm:"default:'pending';type:varchar(20)"` // pending, approved, rejected, reported
	Likes           int       `json:"likes" gorm:"default:0"`
	IsMarkedDeleted bool      `json:"is_marked_deleted" gorm:"default:false"`
	CreatedAt       time.Time `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt       time.Time `json:"updated_at" gorm:"autoUpdateTime"`

	// 关联关系
	User    User    `json:"user,omitempty" gorm:"foreignKey:UserID"`
	Artwork Artwork `json:"artwork,omitempty" gorm:"foreignKey:WorkID"`
}

// TableName 指定表名
func (Comment) TableName() string {
	return "comments"
}

// BeforeCreate GORM 钩子：创建前生成 UUID
func (c *Comment) BeforeCreate(tx *gorm.DB) error {
	if c.ID == "" {
		c.ID = generateUUID()
	}
	return nil
}
