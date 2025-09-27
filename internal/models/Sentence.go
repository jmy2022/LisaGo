package models

import (
	"gorm.io/datatypes"
	"gorm.io/gorm"
	"time"
)

type Sentence struct {
	ID              uint                                     `json:"id" gorm:"primaryKey"`
	Chinese         string                                   `json:"chinese"` //译文
	Index           uint8                                    `json:"index"`
	PeriodicalID    uint                                     ` json:"-"`
	Channel         uint8                                    `gorm:"size:50"  json:"-"`
	Locale          string                                   `json:"locale"`
	OffsetInTeach   uint                                     `json:"offsetInTeach"`
	DurationInTeach uint                                     `json:"durationInTeach"`
	DisplayWords    datatypes.JSONSlice[SentenceDisplayWord] `json:"displayWords"`
	KnowledgeKey    uint                                     `json:"knowledge_key"`
	CreatedAt       time.Time                                `json:"-"`
	UpdatedAt       time.Time                                `json:"-"`
	DeletedAt       gorm.DeletedAt                           `json:"-" gorm:"index"`
}

type AzureSentence struct {
	KeySentence     uint                  `json:"KeySentence,omitempty"`
	OffsetInTicks   float64               `json:"offsetInTicks"`
	DurationInTicks float64               `json:"durationInTicks"`
	Offset          string                `json:"offset"`   // ISO 8601 格式
	Duration        string                `json:"duration"` // ISO 8601 格式
	Channel         int                   `json:"channel"`
	Locale          string                `json:"locale"`
	DisplayWords    []SentenceDisplayWord `json:"displayWords"`
}
type PeriodicalInnerWord struct {
	Word       string  `json:"word"`
	Confidence float32 `json:"confidence"`
}

type SentenceDisplayWord struct {
	DisplayText string `json:"displayText"`
	//Kind                 int8   `json:"kind"` //0 普通 1 重点词
	KeyWord              uint                  `json:"KeyWord,omitempty"`
	Offset               uint                  `json:"offset"`
	Duration             uint                  `json:"duration"`
	PeriodicalInnerWords []PeriodicalInnerWord `json:"words"`
}
