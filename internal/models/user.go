package models

import (
	"time"

	"gorm.io/gorm"
)

// User 用户模型
type User struct {
	ID             string     `json:"id" gorm:"primaryKey;type:varchar(36)"`
	Email          string     `json:"email" gorm:"uniqueIndex;not null;type:varchar(255)"`
	DisplayName    string     `json:"display_name" gorm:"not null;type:varchar(255)"`
	Avatar         string     `json:"avatar" gorm:"type:varchar(500)"`
	Role           string     `json:"role" gorm:"type:varchar(20);default:'user';check:role in ('user','creator','admin')"`
	Status         string     `json:"status" gorm:"type:varchar(20);default:'active';check:status in ('active','suspended','banned')"`
	PasswordHash   string     `json:"-" gorm:"not null;type:varchar(255)"`
	WorksCount     int        `json:"works_count" gorm:"default:0"`
	FollowersCount int        `json:"followers_count" gorm:"default:0"`
	FollowingCount int        `json:"following_count" gorm:"default:0"`
	CreatedAt      time.Time  `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt      time.Time  `json:"updated_at" gorm:"autoUpdateTime"`
	LastLoginAt    *time.Time `json:"last_login_at"`

	// 关联关系
	Artworks []Artwork `json:"artworks,omitempty" gorm:"foreignKey:UserID"`
	Comments []Comment `json:"comments,omitempty" gorm:"foreignKey:UserID"`
}

// TableName 指定表名
func (User) TableName() string {
	return "users"
}

// BeforeCreate GORM 钩子：创建前生成 UUID
func (u *User) BeforeCreate(tx *gorm.DB) error {
	if u.ID == "" {
		u.ID = generateUUID()
	}
	return nil
}

// IsAdmin 检查是否为管理员
func (u *User) IsAdmin() bool {
	return u.Role == "admin"
}

// IsCreator 检查是否为创作者
func (u *User) IsCreator() bool {
	return u.Role == "creator" || u.Role == "admin"
}

// IsActive 检查用户是否激活
func (u *User) IsActive() bool {
	return u.Status == "active"
}
