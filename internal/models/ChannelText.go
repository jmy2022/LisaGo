package models

import (
	"time"

	"gorm.io/gorm"
)

// ChannelText 对应频道结构，与 sentences 是一对多关系
// ChannelText 对应频道结构，与 sentences 是一对多关系
type ChannelText struct {
	ID               string         `json:"id" gorm:"primaryKey;type:varchar(36)"` // UUID主键
	Timestamp        time.Time      `gorm:"type:timestamptz;not null;uniqueIndex:idx_video_channel_timestamp" json:"timestamp"`
	Duration         uint           `gorm:"not null" json:"duration"`
	WordCount        int            `gorm:"not null" json:"DisplayWordCount"`
	GrammarWordCount int            `gorm:"not null" json:"WordCount"`
	Channel          uint8          `gorm:"not null;uniqueIndex:idx_video_channel_timestamp" json:"channel"`
	Paragraphs       string         `gorm:"type:text" json:"paragraphs"`
	CreatedAt        time.Time      `json:"created_at"`
	UpdatedAt        time.Time      `json:"updated_at"`
	DeletedAt        gorm.DeletedAt `gorm:"index" json:"-"`
	Sentences        []MySentence   `gorm:"foreignKey:ChannelID;references:ID" json:"sentences"`                        // 关联句子列表
	VideoID          string         `gorm:"not null;type:varchar(36);uniqueIndex:idx_video_channel_timestamp" json:"-"` // 外键：关联顶层Video
}

// MySentence 对应句子结构，与 words 是一对多关系
type MySentence struct {
	ID         string         `json:"id" gorm:"primaryKey;type:varchar(36)"` // UUID主键
	ChannelID  string         `gorm:"not null;type:varchar(36)" json:"-"`    // 外键：关联ChannelText的UUID
	VideoID    string         `gorm:"not null;type:varchar(36)" json:"-"`
	Offset     uint           `gorm:"column:offset_ms;not null" json:"offset"`
	Duration   uint           `gorm:"column:duration_ms;not null" json:"duration"`
	Locale     string         `gorm:"size:20;not null" json:"locale"`
	Confidence float64        `gorm:"not null" json:"confidence"`
	Display    string         `gorm:"type:text;not null" json:"display"`
	Speaker    string         `gorm:"size:50" json:"speaker"`
	Chinese    string         `gorm:"type:varchar(128)" json:"chinese"`
	PrevID     *string        `gorm:"type:varchar(36)" json:"prev_id"` // 上一句的ID，可为空
	NextID     *string        `gorm:"type:varchar(36)" json:"next_id"` // 下一句的ID，可为空
	CreatedAt  time.Time      `json:"created_at"`
	UpdatedAt  time.Time      `json:"updated_at"`
	DeletedAt  gorm.DeletedAt `gorm:"index" json:"-"`
	MyWords    []MyWord       `gorm:"foreignKey:SentenceID;references:ID" json:"words"` // 关联单词列表
}

// MyWord 对应单词结构，与 inner_words 是一对多关系
type MyWord struct {
	ID          string         `json:"id" gorm:"primaryKey;type:varchar(36)"` // UUID主键
	SentenceID  string         `gorm:"not null;type:varchar(36)" json:"-"`    // 外键：关联MySentence的UUID
	DisplayText string         `gorm:"type:text;not null" json:"displayText"`
	VideoID     string         `gorm:"not null;type:varchar(36)" json:"-"`
	Keyword     bool           `gorm:"default:false" json:"keyword"` // 关键词标记
	Offset      uint           `gorm:"column:offset_ms;not null" json:"offset"`
	Duration    uint           `gorm:"column:duration_ms;not null" json:"duration"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`
	InnerWords  []InnerWord    `gorm:"foreignKey:WordID;references:ID" json:"InnerWords"` // 关联内部单词列表
}

// InnerWord 对应最内层单词结构
type InnerWord struct {
	ID          uint           `json:"id" gorm:"primaryKey;autoIncrement"`
	WordID      string         `gorm:"not null;type:varchar(36)" json:"-"` // 外键：关联MyWord的UUID
	Word        string         `gorm:"not null" json:"word"`               // 补充原结构体遗漏的Word字段
	Confidence  float32        `gorm:"not null" json:"confidence"`
	Counter     int            `gorm:"not null" json:"counter"`
	DictId      uint           `gorm:"null" json:"dictId,omitempty"`
	Translation string         `gorm:"type:text" json:"translation"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`
}
