package models

import (
	"time"
)

// Dictionary 词典数据模型 - 基于stardict.csv结构
type Dictionary struct {
	ID          uint      `json:"id" gorm:"primaryKey;autoIncrement"`
	Word        string    `json:"word" gorm:"type:varchar(200);comment:单词"`
	Phonetic    string    `json:"phonetic" gorm:"type:varchar(200);comment:音标"`
	Definition  string    `json:"definition" gorm:"type:text;comment:释义"`
	Translation string    `json:"translation" gorm:"type:text;comment:翻译"`
	Pos         string    `json:"pos" gorm:"type:varchar(50);comment:词性"`
	Collins     int       `json:"collins" gorm:"default:0;comment:Collins星级"`
	Oxford      int       `json:"oxford" gorm:"default:0;comment:Oxford星级"`
	Tag         string    `json:"tag" gorm:"type:varchar(100);comment:标签"`
	Bnc         int       `json:"bnc" gorm:"default:0;comment:BNC频率"`
	Frq         int       `json:"frq" gorm:"default:0;comment:频率"`
	Exchange    string    `json:"exchange" gorm:"type:text;comment:词形变化"`
	Detail      string    `json:"detail" gorm:"type:text;comment:详细信息"`
	Audio       string    `json:"audio" gorm:"type:varchar(200);comment:音频文件"`
	CreatedAt   time.Time `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt   time.Time `json:"updated_at" gorm:"autoUpdateTime"`
}

// TableName 指定表名
func (Dictionary) TableName() string {
	return "dictionaries"
}
