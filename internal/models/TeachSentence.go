package models

import (
	"gorm.io/datatypes"
	"gorm.io/gorm"
	"time"
)

type TeachSentence struct {
	ID           uint  `json:"id" gorm:"primaryKey"`
	Index        uint8 `json:"index"`
	PeriodicalID uint
	Offset       uint                                   `json:"offset"`
	Duration     uint                                   `json:"duration"`
	Channel      uint8                                  `gorm:"size:50"  json:"channel"`
	Locale       string                                 `json:"locale"`
	DisplayWords datatypes.JSONSlice[TeachSentenceWord] `json:"displayWords"`
	CreatedAt    time.Time                              `json:"-"`
	UpdatedAt    time.Time                              `json:"-"`
	DeletedAt    gorm.DeletedAt                         `json:"-" gorm:"index"`
}
type TeachSentenceWord struct {
	DisplayText string `json:"displayText"`
	Offset      uint   `json:"offset"`
	Duration    uint   `json:"duration"`
}
