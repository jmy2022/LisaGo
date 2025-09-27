package models

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/google/uuid"
)

//	type T struct {
//		DurationMilliseconds int `json:"durationMilliseconds"`
//		OffsetMilliseconds   int `json:"offsetMilliseconds"`
//	}
//type ChannelText struct {
//	Timestamp        time.Time    `json:"timestamp"`
//	Duration         uint         `json:"duration"`
//	WordCount        int          `json:"DisplayWordCount"`
//	GrammarWordCount int          `json:"WordCount"`
//	Channel          uint8        `json:"channel"`
//	Paragraphs       string       `json:"paragraphs"`
//	Sentences        []MySentence `json:"sentences"` //0 为channel 0的内容，1为channel 1的内容 ,2 为 channel 2的内容
//}
//
//type MySentence struct {
//	ID         string   `json:"id"`       // UUID
//	Offset     uint     `json:"offset"`   // 毫秒
//	Duration   uint     `json:"duration"` // 毫秒
//	Locale     string   `json:"locale"`   //en-US
//	MyWords    []MyWord `json:"words"`
//	Confidence float64  `json:"confidence"`
//	Display    string   `json:"display"`
//	Speaker    string   `json:"speaker"`
//}
//type MyWord struct {
//	DisplayText string `json:"displayText"`
//	//Kind                 int8   `json:"kind"` //0 普通 1 重点词
//	KeyWord    uint        `json:"KeyWord,omitempty"`
//	Offset     uint        `json:"offset"`   // 毫秒
//	Duration   uint        `json:"duration"` // 毫秒
//	InnerWords []InnerWord `json:"InnerWords"`
//}
//
//type InnerWord struct {
//	Word        string  `json:"word"`
//	Confidence  float32 `json:"confidence"`
//	Counter     int     `json:"counter"` // repeat counter
//	DictId      uint    `json:"dictId,omitempty"`
//	Translation string  `json:"translation"`
//}

// 忽略表，定义需要截取的后缀
var ignoreSuffixes = []string{} // 暂时不忽略任何后缀，让's也被统计

// cleanWordForComparison 清理单词用于比较，移除忽略表中的后缀
func cleanWordForComparison(word string) string {
	cleaned := word
	for _, suffix := range ignoreSuffixes {
		cleaned = strings.TrimSuffix(cleaned, suffix)
	}
	return cleaned
}

// calculateInnerWordCounter 计算指定InnerWord在当前ChannelText中出现的次数
func calculateInnerWordCounter(word string, channelText *ChannelText) int {
	if channelText == nil {
		return 1
	}

	// 清理单词，移除忽略表中的后缀
	cleanWord := cleanWordForComparison(word)
	if cleanWord == "" {
		return 1
	}

	var count int = 0

	// 遍历所有句子中的所有InnerWord，统计相同单词的总数
	for _, sentence := range channelText.Sentences {
		for _, myWord := range sentence.MyWords {
			for _, innerWord := range myWord.InnerWords {
				// 清理InnerWord的Word，移除忽略表中的后缀
				cleanInnerWord := cleanWordForComparison(innerWord.Word)
				if cleanInnerWord == cleanWord {
					count++
				}
			}
		}
	}

	return count
}

// ParseAzureJSON 解析Azure生成的JSON文件，返回ChannelText数组
func ParseAzureJSON(jsonData []byte) ([]ChannelText, error) {
	var azureResponse SpeechTxt
	if err := json.Unmarshal(jsonData, &azureResponse); err != nil {
		return nil, fmt.Errorf("解析JSON失败: %v", err)
	}

	// 按频道分组处理数据
	channelMap := make(map[int]*ChannelText)

	// 首先处理 CombinedRecognizedPhrases，获取每个频道的基本信息
	for _, combinedPhrase := range azureResponse.CombinedRecognizedPhrases {
		channel := combinedPhrase.Channel
		channelMap[channel] = &ChannelText{
			ID:               uuid.New().String(), // 生成UUID
			Timestamp:        azureResponse.Timestamp,
			Duration:         uint(azureResponse.DurationMilliseconds),
			WordCount:        0, // 稍后计算
			GrammarWordCount: 0, // 稍后计算
			Channel:          uint8(channel),
			Paragraphs:       combinedPhrase.Display,
			Sentences:        []MySentence{},
		}
	}

	// 处理 RecognizedPhrases，获取详细的句子信息
	for _, phrase := range azureResponse.RecognizedPhrases {
		channel := phrase.Channel
		channelText, exists := channelMap[channel]
		if !exists {
			// 如果没有找到对应的频道，创建一个新的
			channelText = &ChannelText{
				Timestamp:        azureResponse.Timestamp,
				Duration:         uint(azureResponse.DurationMilliseconds),
				WordCount:        0,
				GrammarWordCount: 0,
				Channel:          uint8(channel),
				Paragraphs:       "",
				Sentences:        []MySentence{},
			}
			channelMap[channel] = channelText
		}

		// 处理 NBest 中的最佳结果
		if len(phrase.NBest) > 0 {
			// 筛选 Confidence 值最高的那个
			best := phrase.NBest[0]
			if len(phrase.NBest) > 1 {
				bestIndex := 0
				for i := 1; i < len(phrase.NBest); i++ {
					if phrase.NBest[i].Confidence > phrase.NBest[bestIndex].Confidence {
						bestIndex = i
					}
				}
				best = phrase.NBest[bestIndex]
			}

			// 创建 MyWord 数组
			var words []MyWord
			var sentenceGrammarWords int

			// 处理 DisplayWords 和 Words 的匹配
			if len(best.DisplayWords) > 0 && len(best.Words) > 0 {
				displayWordIndex := 0
				wordIndex := 0

				for displayWordIndex < len(best.DisplayWords) {
					displayWord := best.DisplayWords[displayWordIndex]
					displayWordStart := displayWord.OffsetMilliseconds
					displayWordEnd := displayWord.OffsetMilliseconds + displayWord.DurationMilliseconds

					// 创建 MyWord
					myWordID := uuid.New().String() // 生成UUID
					myWord := MyWord{
						ID:          myWordID,
						DisplayText: displayWord.DisplayText,
						Offset:      uint(displayWord.OffsetMilliseconds),
						Duration:    uint(displayWord.DurationMilliseconds),
						InnerWords:  []InnerWord{},
					}

					var innerWords []InnerWord

					// 找到属于当前 DisplayWord 的所有 Words
					for wordIndex < len(best.Words) {
						word := best.Words[wordIndex]
						wordStart := word.OffsetMilliseconds
						wordEnd := word.OffsetMilliseconds + word.DurationMilliseconds

						// 检查 Word 是否属于当前 DisplayWord 的时间范围
						if wordStart >= displayWordStart && wordEnd <= displayWordEnd {
							innerWords = append(innerWords, InnerWord{
								WordID:     myWordID, // 设置外键关联
								Word:       word.Word,
								Confidence: float32(word.Confidence),
								Counter:    0, // 稍后计算
							})
							sentenceGrammarWords++
							wordIndex++
						} else {
							break
						}
					}

					myWord.InnerWords = innerWords
					words = append(words, myWord)

					displayWordIndex++
				}
			}

			// 创建 MySentence
			sentenceID := uuid.New().String() // 生成UUID
			sentence := MySentence{
				ID:         sentenceID,
				Offset:     uint(phrase.OffsetMilliseconds),
				Duration:   uint(phrase.DurationMilliseconds),
				Locale:     phrase.Locale,
				MyWords:    words,
				Confidence: best.Confidence,
				Display:    best.Display,
				Speaker:    "",
			}

			// 设置 MyWord 的 SentenceID
			for i := range sentence.MyWords {
				sentence.MyWords[i].SentenceID = sentenceID
			}

			// 设置 MySentence 的 ChannelID
			sentence.ChannelID = channelText.ID
			channelText.Sentences = append(channelText.Sentences, sentence)

			// 累加整个频道的计数
			channelText.WordCount += len(best.DisplayWords)
			channelText.GrammarWordCount += sentenceGrammarWords
		}
	}

	// 计算所有InnerWord的Counter
	for _, channelText := range channelMap {
		for i := range channelText.Sentences {
			for j := range channelText.Sentences[i].MyWords {
				for k := range channelText.Sentences[i].MyWords[j].InnerWords {
					word := channelText.Sentences[i].MyWords[j].InnerWords[k].Word
					channelText.Sentences[i].MyWords[j].InnerWords[k].Counter = calculateInnerWordCounter(word, channelText)
				}
			}
		}
	}

	// 为每个频道的句子设置上一句和下一句的ID
	for _, channelText := range channelMap {
		setSentenceNavigation(channelText)
	}

	// 将 map 转换为数组
	var channelTexts []ChannelText
	for _, channelText := range channelMap {
		channelTexts = append(channelTexts, *channelText)
	}

	return channelTexts, nil
}

// setSentenceNavigation 为频道中的句子设置上一句和下一句的ID
func setSentenceNavigation(channelText *ChannelText) {
	if len(channelText.Sentences) <= 1 {
		return // 如果句子数量少于2个，无需设置导航
	}

	// 按时间偏移量排序句子
	sentences := channelText.Sentences
	for i := 0; i < len(sentences)-1; i++ {
		for j := i + 1; j < len(sentences); j++ {
			if sentences[i].Offset > sentences[j].Offset {
				sentences[i], sentences[j] = sentences[j], sentences[i]
			}
		}
	}

	// 设置导航关系
	for i := 0; i < len(sentences); i++ {
		if i > 0 {
			// 设置上一句ID
			sentences[i].PrevID = &sentences[i-1].ID
		}
		if i < len(sentences)-1 {
			// 设置下一句ID
			sentences[i].NextID = &sentences[i+1].ID
		}
	}

	// 更新频道中的句子列表
	channelText.Sentences = sentences
}
