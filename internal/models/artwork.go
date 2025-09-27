package models

import (
	"time"

	"gorm.io/gorm"
)

// Artwork 用户作品模型
type Artwork struct {
	ID            string    `json:"id" gorm:"primaryKey;type:varchar(36)"`
	UserID        string    `json:"user_id" gorm:"not null;type:varchar(36)"`
	LineArtID     string    `json:"line_art_id" gorm:"not null;type:varchar(36)"`
	Title         string    `json:"title" gorm:"not null;type:varchar(255)"`
	ImageURL      string    `json:"image_url" gorm:"not null;type:varchar(500)"`
	Status        string    `json:"status" gorm:"type:varchar(20);default:'draft';check:status in ('draft','published','private')"`
	Likes         int       `json:"likes" gorm:"default:0"`
	Views         int       `json:"views" gorm:"default:0"`
	CommentsCount int       `json:"comments_count" gorm:"default:0"`
	CreatedAt     time.Time `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt     time.Time `json:"updated_at" gorm:"autoUpdateTime"`

	// 关联关系
	User User `json:"user,omitempty"`
}

// TableName 指定表名
func (Artwork) TableName() string {
	return "artworks"
}

// BeforeCreate GORM 钩子：创建前生成 UUID
func (a *Artwork) BeforeCreate(tx *gorm.DB) error {
	if a.ID == "" {
		a.ID = generateUUID()
	}
	return nil
}
