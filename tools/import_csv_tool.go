package main

import (
	"LisaGo/internal/config"
	"LisaGo/internal/database"
	"LisaGo/internal/models"
	"encoding/csv"
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"gorm.io/gorm"
)

const (
	BatchSize     = 100
	WorkerCount   = 8
	BufferSize    = 1000
	MinWordLength = 2
	MaxWordLength = 50
)

var wordRegex = regexp.MustCompile(`^[a-z]+$`)

type DictionaryRecord struct {
	Word        string
	Phonetic    string
	Definition  string
	Translation string
	Pos         string
	Collins     int
	Oxford      int
	Tag         string
	Bnc         int
	Frq         int
	Exchange    string
	Detail      string
	Audio       string
}

type ImportStats struct {
	mu            sync.Mutex
	totalRecords  int64
	successCount  int64
	errorCount    int64
	filteredCount int64
	startTime     time.Time
}

func (s *ImportStats) IncrementSuccess() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.successCount++
}

func (s *ImportStats) AddTotal(count int64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.totalRecords += count
}

func (s *ImportStats) GetProgress() (int64, int64, int64, int64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.totalRecords, s.successCount, s.errorCount, s.filteredCount
}

func isValidEnglishWord(word string) bool {
	word = strings.TrimSpace(word)
	if len(word) < MinWordLength || len(word) > MaxWordLength {
		return false
	}
	if word == "" || word != strings.ToLower(word) {
		return false
	}
	return wordRegex.MatchString(word)
}

func parseCSVRecord(record []string) (DictionaryRecord, error) {
	if len(record) < 13 {
		return DictionaryRecord{}, fmt.Errorf("记录字段不足: %d", len(record))
	}

	collins, _ := strconv.Atoi(strings.TrimSpace(record[5]))
	oxford, _ := strconv.Atoi(strings.TrimSpace(record[6]))
	bnc, _ := strconv.Atoi(strings.TrimSpace(record[8]))
	frq, _ := strconv.Atoi(strings.TrimSpace(record[9]))

	return DictionaryRecord{
		Word:        record[0],
		Phonetic:    record[1],
		Definition:  record[2],
		Translation: record[3],
		Pos:         record[4],
		Collins:     collins,
		Oxford:      oxford,
		Tag:         record[7],
		Bnc:         bnc,
		Frq:         frq,
		Exchange:    record[10],
		Detail:      record[11],
		Audio:       record[12],
	}, nil
}

func processBatch(records []DictionaryRecord, db *gorm.DB, stats *ImportStats) error {
	if len(records) == 0 {
		return nil
	}

	var validRecords []DictionaryRecord
	filteredCount := 0

	for _, record := range records {
		if isValidEnglishWord(record.Word) {
			validRecords = append(validRecords, record)
		} else {
			filteredCount++
		}
	}

	if len(validRecords) == 0 {
		return nil
	}

	var dictionaries []models.Dictionary
	for _, record := range validRecords {
		dict := models.Dictionary{
			Word:        strings.TrimSpace(record.Word),
			Phonetic:    strings.TrimSpace(record.Phonetic),
			Definition:  strings.TrimSpace(record.Definition),
			Translation: strings.TrimSpace(record.Translation),
			Pos:         strings.TrimSpace(record.Pos),
			Collins:     record.Collins,
			Oxford:      record.Oxford,
			Tag:         strings.TrimSpace(record.Tag),
			Bnc:         record.Bnc,
			Frq:         record.Frq,
			Exchange:    strings.TrimSpace(record.Exchange),
			Detail:      strings.TrimSpace(record.Detail),
			Audio:       strings.TrimSpace(record.Audio),
		}
		dictionaries = append(dictionaries, dict)
	}

	result := db.CreateInBatches(dictionaries, BatchSize)
	if result.Error != nil {
		return fmt.Errorf("批量插入失败: %v", result.Error)
	}

	stats.IncrementSuccess()
	return nil
}

func importCSV(csvFile string, batchSize, workerCount, limit int) {
	if err := config.Load(); err != nil {
		log.Fatal("Failed to load config:", err)
	}

	if err := database.Init(); err != nil {
		log.Fatalf("初始化数据库失败: %v", err)
	}

	if _, err := os.Stat(csvFile); os.IsNotExist(err) {
		log.Fatalf("CSV文件不存在: %s", csvFile)
	}

	file, err := os.Open(csvFile)
	if err != nil {
		log.Fatalf("无法打开CSV文件: %v", err)
	}
	defer file.Close()

	reader := csv.NewReader(file)
	_, err = reader.Read() // 跳过标题行
	if err != nil {
		log.Fatalf("读取标题行失败: %v", err)
	}

	stats := &ImportStats{startTime: time.Now()}
	records := make(chan []DictionaryRecord, BufferSize)
	var wg sync.WaitGroup

	// 启动工作协程
	for i := 0; i < workerCount; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for batch := range records {
				if err := processBatch(batch, database.DB, stats); err != nil {
					log.Printf("处理批次失败: %v", err)
				}
			}
		}()
	}

	// 读取CSV文件
	var batch []DictionaryRecord
	totalCount := 0

	for {
		if limit > 0 && totalCount >= limit {
			break
		}

		record, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			log.Printf("读取CSV记录失败: %v", err)
			continue
		}

		dictRecord, err := parseCSVRecord(record)
		if err != nil {
			log.Printf("解析CSV记录失败: %v", err)
			continue
		}

		batch = append(batch, dictRecord)
		totalCount++

		if len(batch) >= batchSize {
			records <- batch
			stats.AddTotal(int64(len(batch)))
			batch = make([]DictionaryRecord, 0, batchSize)
		}
	}

	if len(batch) > 0 {
		records <- batch
		stats.AddTotal(int64(len(batch)))
	}

	close(records)
	wg.Wait()

	total, success, _, _ := stats.GetProgress()
	elapsed := time.Since(stats.startTime)

	log.Printf("=== 导入完成 ===")
	log.Printf("总记录数: %d", total)
	log.Printf("成功导入: %d", success)
	log.Printf("总耗时: %v", elapsed)
	log.Printf("平均速率: %.2f 记录/秒", float64(success)/elapsed.Seconds())
}

func main() {
	var (
		csvFile   = flag.String("file", "", "CSV文件路径 (必需)")
		batchSize = flag.Int("batch", 100, "批处理大小")
		workers   = flag.Int("workers", 8, "工作协程数量")
		limit     = flag.Int("limit", 0, "限制导入数量 (0表示无限制)")
		showHelp  = flag.Bool("help", false, "显示帮助信息")
	)
	flag.Parse()

	if *showHelp {
		fmt.Println("CSV数据导入工具")
		fmt.Println("用法: go run import_csv.go [选项]")
		fmt.Println()
		fmt.Println("选项:")
		flag.PrintDefaults()
		fmt.Println()
		fmt.Println("示例:")
		fmt.Println("  go run import_csv.go -file data.csv")
		fmt.Println("  go run import_csv.go -file data.csv -batch 200 -workers 16")
		fmt.Println("  go run import_csv.go -file data.csv -limit 1000")
		return
	}

	if *csvFile == "" {
		log.Fatal("错误: 必须指定CSV文件路径 (-file)")
	}

	log.SetFlags(log.LstdFlags | log.Lshortfile)
	log.Printf("=== CSV数据导入工具 ===")
	log.Printf("CSV文件: %s", *csvFile)
	log.Printf("批处理大小: %d", *batchSize)
	log.Printf("工作协程数量: %d", *workers)
	if *limit > 0 {
		log.Printf("限制导入数量: %d", *limit)
	}

	importCSV(*csvFile, *batchSize, *workers, *limit)
}
