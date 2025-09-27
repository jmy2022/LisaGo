package models

import (
	"database/sql/driver"
	"encoding/json"
	"errors"
	"gorm.io/gorm"
	"time"
)

type ChannelTextSlice []ChannelText

// Scan 实现 sql.Scanner 接口，将数据库的 JSONB 字节流转换为 ChannelTextSlice
func (cts *ChannelTextSlice) Scan(value interface{}) error {
	// 数据库返回的 JSONB 类型在 Go 中会被解析为 []uint8（字节数组）
	bytes, ok := value.([]uint8)
	if !ok {
		return errors.New("invalid type for ChannelTextSlice")
	}
	// 将字节数组反序列化为 ChannelTextSlice
	return json.Unmarshal(bytes, cts)
}

// Value 实现 driver.Valuer 接口，将 ChannelTextSlice 转换为 JSON 字节流存储到数据库
func (cts ChannelTextSlice) Value() (driver.Value, error) {
	// 将结构体切片序列化为 JSON 字节数组
	return json.Marshal(cts)
}

// Video 线稿模型
type Video struct {
	ID          string `json:"id" gorm:"primaryKey;type:varchar(36)"`
	CategoryID  string `json:"category_id" gorm:"not null;type:varchar(36)"`
	Title       string `json:"title" gorm:"not null;type:varchar(255)"`
	FileSize    uint   `json:"file_size" gorm:"default:0"`
	ThumbKey    string `gorm:"type:varchar(99)" json:"thumbKey"`
	ThumbUrl    string `gorm:"-" json:"thumb_url"`
	Mp3Url      string `gorm:"-" json:"mp3_url"`
	VideoUrl    string `gorm:"-" json:"video_url"`
	AudioKey    string `gorm:"type:varchar(99)" json:"audio_key"`
	Width       int    `json:"width" gorm:"default:0"`
	Height      int    `json:"height" gorm:"default:0"`
	OriginalKey string `gorm:"size:255;not null;default:''" json:"-"`

	Channels []ChannelText `gorm:"foreignKey:VideoID" json:"channels"` // 关联多个ChannelText
	// 音频信息字段
	AudioChannels    int    `json:"audio_channels" gorm:"default:0"`     // 音频声道数量
	AudioChannelInfo string `json:"audio_channel_info" gorm:"type:text"` // 音频声道详细信息
	AudioSampleRate  int    `json:"audio_sample_rate" gorm:"default:0"`  // 音频采样率
	AudioCodec       string `json:"audio_codec" gorm:"type:varchar(50)"` // 音频编码格式

	AzureUrl string `gorm:"type:varchar(255)" json:"-"`
	AuthorID string `gorm:"type:varchar(36)" json:"-"`
	User     User   `gorm:"foreignKey:AuthorID" json:"Author,omitempty"`

	Status string `gorm:"type:varchar(25);not null" json:"status"` // 视频状态: NotStarted, Running, Succeeded, ProcessingData, Completed, Failed, Archive
	Remark string `gorm:"type:varchar(255)" json:"remark"`
	Error  string `json:"error"`

	// Azure处理时间记录
	ProcessingTimes map[string]interface{} `json:"processing_times" gorm:"type:jsonb"` // 记录处理时间信息
	// 关联关系
	Category Category `json:"category,omitempty" gorm:"foreignKey:CategoryID"`
	//Artworks []Artwork `json:"artworks,omitempty" gorm:"foreignKey:LineArtID"`
	//ChannelTexts ChannelTextSlice `json:"channel_texts,omitempty" gorm:"type:jsonb"` // 使用自定义类型
	CreatedAt time.Time `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt time.Time `json:"updated_at" gorm:"autoUpdateTime"`
}

// TableName 指定表名
func (Video) TableName() string {
	return "video"
}

// BeforeCreate GORM 钩子：创建前生成 UUID
func (l *Video) BeforeCreate(tx *gorm.DB) error {
	if l.ID == "" {
		l.ID = generateUUID()
	}
	return nil
}

// GetChannelTexts 获取指定频道的转录数据
//func (v *Video) GetChannelTexts(channel uint8) *ChannelText {
//	for _, ct := range v.ChannelTexts {
//		if ct.Channel == channel {
//			return &ct
//		}
//	}
//	return nil
//}
//
//// GetAllSentences 获取所有频道的句子数据
//func (v *Video) GetAllSentences() []MySentence {
//	var allSentences []MySentence
//	for _, ct := range v.ChannelTexts {
//		allSentences = append(allSentences, ct.Sentences...)
//	}
//	return allSentences
//}
//
//// GetSentencesByChannel 获取指定频道的句子数据
//func (v *Video) GetSentencesByChannel(channel uint8) []MySentence {
//	if ct := v.GetChannelTexts(channel); ct != nil {
//		return ct.Sentences
//	}
//	return nil
//}
//
//// HasTranscriptionData 检查是否有转录数据
//func (v *Video) HasTranscriptionData() bool {
//	return len(v.ChannelTexts) > 0
//}
//
//// GetChannelCount 获取频道数量
//func (v *Video) GetChannelCount() int {
//	return len(v.ChannelTexts)
//}

// ==================== 视频状态常量 ====================
const (
	// 视频处理状态
	VideoStatusNotStarted = "NotStarted" // 未开始
	VideoStatusRunning    = "Running"    // 运行中/转录中
	VideoStatusSucceeded  = "Succeeded"  // 转录完成
	VideoStatusFailed     = "Failed"     // 失败
	VideoStatusArchive    = "Archive"    // 已归档
)

// 视频状态描述映射
var VideoStatusDescriptions = map[string]string{
	VideoStatusNotStarted: "未开始",
	VideoStatusRunning:    "转录中",
	VideoStatusSucceeded:  "转录完成",
	VideoStatusFailed:     "失败",
	VideoStatusArchive:    "已归档",
}

// 视频状态颜色映射
var VideoStatusColors = map[string]string{
	VideoStatusNotStarted: "bg-gray-100 text-gray-800",
	VideoStatusRunning:    "bg-yellow-100 text-yellow-800",
	VideoStatusSucceeded:  "bg-blue-100 text-blue-800",
	VideoStatusFailed:     "bg-red-100 text-red-800",
	VideoStatusArchive:    "bg-purple-100 text-purple-800",
}
