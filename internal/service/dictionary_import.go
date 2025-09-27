package service

import (
	"LisaGo/internal/database"
	"LisaGo/internal/models"
	"encoding/csv"
	"fmt"
	"log"
	"os"
	"strings"
)

// DictionaryImportService 词典导入服务
type DictionaryImportService struct{}

// NewDictionaryImportService 创建词典导入服务实例
func NewDictionaryImportService() *DictionaryImportService {
	return &DictionaryImportService{}
}

// ImportDictionary 导入词典数据
func (s *DictionaryImportService) ImportDictionary(filePath string) error {
	// 读取文件
	file, err := os.Open(filePath)
	if err != nil {
		return fmt.Errorf("打开文件失败: %v", err)
	}
	defer file.Close()

	// 解析CSV文件
	reader := csv.NewReader(file)
	records, err := reader.ReadAll()
	if err != nil {
		return fmt.Errorf("解析CSV文件失败: %v", err)
	}

	if len(records) < 2 {
		return fmt.Errorf("CSV文件格式错误：至少需要标题行和一行数据")
	}

	// 处理数据
	successCount := 0
	errorCount := 0
	batchSize := 500
	var batch []models.Dictionary

	// 跳过标题行
	for i, record := range records[1:] {
		// 解析记录
		dict, err := s.parseDictionaryRecord(record)
		if err != nil {
			errorCount++
			log.Printf("解析第%d行失败: %v", i+2, err)
			continue
		}

		// 添加到批次
		batch = append(batch, *dict)

		// 批量插入
		if len(batch) >= batchSize {
			if err := s.insertBatch(batch); err != nil {
				errorCount += len(batch)
				log.Printf("批量插入失败: %v", err)
			} else {
				successCount += len(batch)
			}
			batch = batch[:0] // 清空批次
		}
	}

	// 插入剩余数据
	if len(batch) > 0 {
		if err := s.insertBatch(batch); err != nil {
			errorCount += len(batch)
			log.Printf("插入剩余数据失败: %v", err)
		} else {
			successCount += len(batch)
		}
	}

	log.Printf("导入完成：成功 %d 条，失败 %d 条", successCount, errorCount)
	return nil
}

// parseDictionaryRecord 解析词典记录
func (s *DictionaryImportService) parseDictionaryRecord(record []string) (*models.Dictionary, error) {
	if len(record) < 3 {
		return nil, fmt.Errorf("记录字段不足，至少需要3个字段")
	}

	word := strings.TrimSpace(record[0])
	if word == "" {
		return nil, fmt.Errorf("单词不能为空")
	}

	dict := &models.Dictionary{
		Word:        word,
		Phonetic:    strings.TrimSpace(record[1]),
		Definition:  strings.TrimSpace(record[2]),
		Translation: strings.TrimSpace(record[3]),
		Pos:         strings.TrimSpace(record[4]),
		Collins:     0,
		Oxford:      0,
		Tag:         strings.TrimSpace(record[7]),
		Bnc:         0,
		Frq:         0,
		Exchange:    strings.TrimSpace(record[10]),
		Detail:      strings.TrimSpace(record[11]),
		Audio:       strings.TrimSpace(record[12]),
	}

	return dict, nil
}

// insertBatch 批量插入词典数据
func (s *DictionaryImportService) insertBatch(batch []models.Dictionary) error {
	return database.DB.CreateInBatches(batch, len(batch)).Error
}
