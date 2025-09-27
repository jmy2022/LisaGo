package models

import (
	"github.com/lib/pq"
	"gorm.io/gorm"
	"time"
)

type Paragraph struct {
	ID              uint           `json:"id" gorm:"primaryKey"`
	Content         string         `json:"content"` //译文
	Index           uint8          `json:"index"`
	Kind            uint8          `json:"kind"`                               //大标题 1｜小标题 2 ｜ 内容 3
	ImagePath       string         `gorm:"size:99" json:"imagePath,omitempty"` //译文
	PeriodicalID    uint           `json:"-"`
	OffsetInTicks   uint           `json:"-"`
	DurationInTicks uint           `json:"-"`
	OffsetInTeach   uint           `json:"offsetInTeach"`
	DurationInTeach uint           `json:"durationInTeach"`
	Sentences       []Sentence     `gorm:"-" json:"sentences"`
	SentenceIds     pq.Int64Array  `gorm:"type:integer[]" json:"-"`
	CreatedAt       time.Time      `json:"-"`
	UpdatedAt       time.Time      `json:"-"`
	DeletedAt       gorm.DeletedAt `json:"-" gorm:"index"`
}
