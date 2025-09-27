package models

import (
	"gorm.io/gorm"
	"time"
)

// 资源
type AudioInfo struct {
	ID               uint   `json:"id" gorm:"primaryKey"`
	OriginalPath     string `gorm:"size:550" json:"originalPath"` //本地存储
	OriginalType     string `gorm:"size:50" json:"type"`
	OriginalName     string `gorm:"size:150" json:"originalName"`
	OriginalSize     uint64 `json:"originalSize"`
	OriginalDuration uint   `json:"originalDuration"`

	Path     string `gorm:"size:550" json:"path"` //本地存储
	Size     uint64 `json:"size"`
	Duration uint   `json:"duration"`
	RawText  string `json:"rawText"` //本地存储
	Kind     uint8  `json:"kind"`    // 0  unknown， 1 Teach audio，2 teach audio

	WordCount        uint32         `json:"wordCount"`
	GrammarWordCount uint32         `json:"grammarWordCount"`
	SpeechTxtState   string         `gorm:"size:10" json:"speech_txt_state,omitempty"`
	AzureUrl         string         `gorm:"size:150" json:"-"`
	CreatedAt        time.Time      `json:"-"`
	UpdatedAt        time.Time      `json:"-"`
	DeletedAt        gorm.DeletedAt `json:"-" gorm:"index"`
	PeriodicalID     uint
}
