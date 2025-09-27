package main

import (
	"LisaGo/internal/config"
	"LisaGo/internal/database"
	"LisaGo/internal/models"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"gorm.io/gorm"
)

// DictionaryExport 导出工具结构
type DictionaryExport struct {
	DB *gorm.DB
}

// ExportOptions 导出选项
type ExportOptions struct {
	Format     string // "csv", "json", "sql"
	OutputPath string
	BatchSize  int
	Where      string // 可选的 WHERE 条件
}

// NewDictionaryExport 创建新的导出工具实例
func NewDictionaryExport() (*DictionaryExport, error) {
	// 加载配置
	if err := config.Load(); err != nil {
		return nil, fmt.Errorf("加载配置失败: %v", err)
	}

	// 初始化数据库
	if err := database.Init(); err != nil {
		return nil, fmt.Errorf("数据库初始化失败: %v", err)
	}

	return &DictionaryExport{
		DB: database.GetDB(),
	}, nil
}

// ExportToCSV 导出为 CSV 格式
func (de *DictionaryExport) ExportToCSV(options ExportOptions) error {
	// 创建输出目录
	if err := os.MkdirAll(filepath.Dir(options.OutputPath), 0755); err != nil {
		return fmt.Errorf("创建输出目录失败: %v", err)
	}

	// 创建 CSV 文件
	file, err := os.Create(options.OutputPath)
	if err != nil {
		return fmt.Errorf("创建 CSV 文件失败: %v", err)
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	// 写入 CSV 头部
	headers := []string{
		"ID", "Word", "Phonetic", "Definition", "Translation", "Pos",
		"Collins", "Oxford", "Tag", "Bnc", "Frq", "Exchange", "Detail", "Audio",
		"CreatedAt", "UpdatedAt",
	}
	if err := writer.Write(headers); err != nil {
		return fmt.Errorf("写入 CSV 头部失败: %v", err)
	}

	// 分批导出数据
	offset := 0
	for {
		var dictionaries []models.Dictionary
		query := de.DB.Offset(offset).Limit(options.BatchSize)

		// 添加可选的 WHERE 条件
		if options.Where != "" {
			query = query.Where(options.Where)
		}

		if err := query.Find(&dictionaries).Error; err != nil {
			return fmt.Errorf("查询数据失败: %v", err)
		}

		if len(dictionaries) == 0 {
			break
		}

		// 写入数据行
		for _, dict := range dictionaries {
			record := []string{
				strconv.FormatUint(uint64(dict.ID), 10),
				dict.Word,
				dict.Phonetic,
				dict.Definition,
				dict.Translation,
				dict.Pos,
				strconv.Itoa(dict.Collins),
				strconv.Itoa(dict.Oxford),
				dict.Tag,
				strconv.Itoa(dict.Bnc),
				strconv.Itoa(dict.Frq),
				dict.Exchange,
				dict.Detail,
				dict.Audio,
				dict.CreatedAt.Format("2006-01-02 15:04:05"),
				dict.UpdatedAt.Format("2006-01-02 15:04:05"),
			}
			if err := writer.Write(record); err != nil {
				return fmt.Errorf("写入 CSV 数据失败: %v", err)
			}
		}

		offset += options.BatchSize
		fmt.Printf("已导出 %d 条记录...\n", offset)
	}

	fmt.Printf("CSV 导出完成，文件保存至: %s\n", options.OutputPath)
	return nil
}

// ExportToJSON 导出为 JSON 格式
func (de *DictionaryExport) ExportToJSON(options ExportOptions) error {
	// 创建输出目录
	if err := os.MkdirAll(filepath.Dir(options.OutputPath), 0755); err != nil {
		return fmt.Errorf("创建输出目录失败: %v", err)
	}

	// 创建 JSON 文件
	file, err := os.Create(options.OutputPath)
	if err != nil {
		return fmt.Errorf("创建 JSON 文件失败: %v", err)
	}
	defer file.Close()

	// 创建 JSON 编码器
	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")

	// 分批导出数据
	offset := 0
	totalCount := 0

	for {
		var dictionaries []models.Dictionary
		query := de.DB.Offset(offset).Limit(options.BatchSize)

		// 添加可选的 WHERE 条件
		if options.Where != "" {
			query = query.Where(options.Where)
		}

		if err := query.Find(&dictionaries).Error; err != nil {
			return fmt.Errorf("查询数据失败: %v", err)
		}

		if len(dictionaries) == 0 {
			break
		}

		// 写入数据
		for _, dict := range dictionaries {
			if err := encoder.Encode(dict); err != nil {
				return fmt.Errorf("写入 JSON 数据失败: %v", err)
			}
			totalCount++
		}

		offset += options.BatchSize
		fmt.Printf("已导出 %d 条记录...\n", offset)
	}

	fmt.Printf("JSON 导出完成，共导出 %d 条记录，文件保存至: %s\n", totalCount, options.OutputPath)
	return nil
}

// ExportToSQL 导出为 SQL 恢复脚本
func (de *DictionaryExport) ExportToSQL(options ExportOptions) error {
	// 创建输出目录
	if err := os.MkdirAll(filepath.Dir(options.OutputPath), 0755); err != nil {
		return fmt.Errorf("创建输出目录失败: %v", err)
	}

	// 创建 SQL 文件
	file, err := os.Create(options.OutputPath)
	if err != nil {
		return fmt.Errorf("创建 SQL 文件失败: %v", err)
	}
	defer file.Close()

	// 写入 SQL 头部注释
	header := fmt.Sprintf(`-- Dictionary 表数据恢复脚本
-- 生成时间: %s
-- 数据库: %s
-- 表名: dictionaries

-- 清空表数据（可选，取消注释以启用）
-- TRUNCATE TABLE dictionaries;

-- 重置自增ID（可选，取消注释以启用）
-- ALTER SEQUENCE dictionaries_id_seq RESTART WITH 1;

`, time.Now().Format("2006-01-02 15:04:05"), config.AppConfig.DB.Name)

	if _, err := file.WriteString(header); err != nil {
		return fmt.Errorf("写入 SQL 头部失败: %v", err)
	}

	// 分批导出数据
	offset := 0
	totalCount := 0

	for {
		var dictionaries []models.Dictionary
		query := de.DB.Offset(offset).Limit(options.BatchSize)

		// 添加可选的 WHERE 条件
		if options.Where != "" {
			query = query.Where(options.Where)
		}

		if err := query.Find(&dictionaries).Error; err != nil {
			return fmt.Errorf("查询数据失败: %v", err)
		}

		if len(dictionaries) == 0 {
			break
		}

		// 生成 INSERT 语句
		for _, dict := range dictionaries {
			sql := fmt.Sprintf(`INSERT INTO dictionaries (id, word, phonetic, definition, translation, pos, collins, oxford, tag, bnc, frq, exchange, detail, audio, created_at, updated_at) VALUES (%d, %s, %s, %s, %s, %s, %d, %d, %s, %d, %d, %s, %s, %s, %s, %s);`,
				dict.ID,
				de.escapeString(dict.Word),
				de.escapeString(dict.Phonetic),
				de.escapeString(dict.Definition),
				de.escapeString(dict.Translation),
				de.escapeString(dict.Pos),
				dict.Collins,
				dict.Oxford,
				de.escapeString(dict.Tag),
				dict.Bnc,
				dict.Frq,
				de.escapeString(dict.Exchange),
				de.escapeString(dict.Detail),
				de.escapeString(dict.Audio),
				de.escapeString(dict.CreatedAt.Format("2006-01-02 15:04:05")),
				de.escapeString(dict.UpdatedAt.Format("2006-01-02 15:04:05")),
			)

			if _, err := file.WriteString(sql + "\n"); err != nil {
				return fmt.Errorf("写入 SQL 数据失败: %v", err)
			}
			totalCount++
		}

		offset += options.BatchSize
		fmt.Printf("已导出 %d 条记录...\n", offset)
	}

	// 写入 SQL 尾部注释
	footer := fmt.Sprintf(`
-- 数据恢复完成
-- 共恢复 %d 条记录
-- 执行时间: %s
`, totalCount, time.Now().Format("2006-01-02 15:04:05"))

	if _, err := file.WriteString(footer); err != nil {
		return fmt.Errorf("写入 SQL 尾部失败: %v", err)
	}

	fmt.Printf("SQL 导出完成，共导出 %d 条记录，文件保存至: %s\n", totalCount, options.OutputPath)
	return nil
}

// escapeString 转义字符串用于 SQL
func (de *DictionaryExport) escapeString(s string) string {
	// 简单的字符串转义，将单引号转义为两个单引号
	escaped := ""
	for _, char := range s {
		if char == '\'' {
			escaped += "''"
		} else {
			escaped += string(char)
		}
	}
	return "'" + escaped + "'"
}

// GetTotalCount 获取总记录数
func (de *DictionaryExport) GetTotalCount(where string) (int64, error) {
	var count int64
	query := de.DB.Model(&models.Dictionary{})

	if where != "" {
		query = query.Where(where)
	}

	if err := query.Count(&count).Error; err != nil {
		return 0, fmt.Errorf("获取记录数失败: %v", err)
	}

	return count, nil
}

// Export 执行导出
func (de *DictionaryExport) Export(options ExportOptions) error {
	// 获取总记录数
	totalCount, err := de.GetTotalCount(options.Where)
	if err != nil {
		return err
	}

	fmt.Printf("开始导出 Dictionary 表数据，共 %d 条记录...\n", totalCount)

	switch options.Format {
	case "csv":
		return de.ExportToCSV(options)
	case "json":
		return de.ExportToJSON(options)
	case "sql":
		return de.ExportToSQL(options)
	default:
		return fmt.Errorf("不支持的导出格式: %s", options.Format)
	}
}

func main() {
	// 创建导出工具
	exporter, err := NewDictionaryExport()
	if err != nil {
		log.Fatalf("初始化导出工具失败: %v", err)
	}

	// 设置导出选项
	options := ExportOptions{
		Format:     "sql", // 默认导出为 SQL 格式
		OutputPath: "./exports/dictionary_backup.sql",
		BatchSize:  1000, // 每批处理 1000 条记录
		Where:      "",   // 可以添加 WHERE 条件，如 "created_at > '2024-01-01'"
	}

	// 检查命令行参数
	if len(os.Args) > 1 {
		options.Format = os.Args[1]
	}
	if len(os.Args) > 2 {
		options.OutputPath = os.Args[2]
	}

	// 执行导出
	if err := exporter.Export(options); err != nil {
		log.Fatalf("导出失败: %v", err)
	}

	fmt.Println("导出完成！")
}
