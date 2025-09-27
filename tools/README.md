# Dictionary 表数据导出和恢复工具

这个工具集用于导出和恢复 Dictionary 表中的数据，支持多种格式和灵活的配置选项。

## 功能特性

- 支持多种导出格式：CSV、JSON、SQL
- 分批处理大量数据，避免内存溢出
- 自动生成可执行的恢复脚本
- 支持条件导出（WHERE 子句）
- 跨平台支持（Linux/macOS/Windows）

## 文件说明

- `dictionary_export.go` - 主要的导出工具
- `restore_dictionary.sh` - Linux/macOS 恢复脚本
- `restore_dictionary.bat` - Windows 恢复脚本

## 使用方法

### 1. 导出数据

#### 基本用法
```bash
# 导出为 SQL 格式（默认）
go run tools/dictionary_export.go

# 导出为 CSV 格式
go run tools/dictionary_export.go csv ./exports/dictionary.csv

# 导出为 JSON 格式
go run tools/dictionary_export.go json ./exports/dictionary.json

# 导出为 SQL 格式
go run tools/dictionary_export.go sql ./exports/dictionary_backup.sql
```

#### 高级用法
修改 `dictionary_export.go` 中的 `ExportOptions` 结构：

```go
options := ExportOptions{
    Format:     "sql",                    // 导出格式
    OutputPath: "./exports/backup.sql",   // 输出路径
    BatchSize:  1000,                     // 批处理大小
    Where:      "created_at > '2024-01-01'", // 可选的条件
}
```

### 2. 恢复数据

#### Linux/macOS
```bash
# 设置数据库环境变量
export DB_HOST=localhost
export DB_PORT=5432
export DB_USER=postgres
export DB_PASSWORD=your_password
export DB_NAME=lisago_db

# 执行恢复
chmod +x tools/restore_dictionary.sh
./tools/restore_dictionary.sh ./exports/dictionary_backup.sql
```

#### Windows
```cmd
REM 设置数据库环境变量
set DB_HOST=localhost
set DB_PORT=5432
set DB_USER=postgres
set DB_PASSWORD=your_password
set DB_NAME=lisago_db

REM 执行恢复
tools\restore_dictionary.bat .\exports\dictionary_backup.sql
```

## 环境变量配置

| 变量名 | 默认值 | 说明 |
|--------|--------|------|
| DB_HOST | localhost | 数据库主机 |
| DB_PORT | 5432 | 数据库端口 |
| DB_USER | postgres | 数据库用户名 |
| DB_PASSWORD | - | 数据库密码（必须设置） |
| DB_NAME | lisago_db | 数据库名称 |

## 导出格式说明

### SQL 格式
- 生成标准的 PostgreSQL INSERT 语句
- 包含完整的表结构和数据
- 可以直接在 psql 中执行
- 包含注释和统计信息

### CSV 格式
- 标准 CSV 格式，包含头部
- 适合在 Excel 或其他工具中查看
- 支持大数据量导出

### JSON 格式
- 每行一个 JSON 对象
- 保持原始数据类型
- 适合程序化处理

## 安全注意事项

1. **备份现有数据**：恢复脚本会自动创建备份，但建议手动备份重要数据
2. **权限控制**：确保数据库用户有适当的读写权限
3. **网络安全**：在生产环境中使用安全的数据库连接
4. **数据验证**：恢复后验证数据完整性

## 故障排除

### 常见问题

1. **连接失败**
   - 检查数据库服务是否运行
   - 验证连接参数（主机、端口、用户名、密码）
   - 确认防火墙设置

2. **权限错误**
   - 确保数据库用户有 SELECT 和 INSERT 权限
   - 检查表是否存在

3. **内存不足**
   - 减小 BatchSize 参数
   - 使用条件导出减少数据量

4. **文件路径错误**
   - 确保输出目录存在
   - 检查文件权限

### 日志和调试

导出工具会输出详细的进度信息：
```
开始导出 Dictionary 表数据，共 50000 条记录...
已导出 1000 条记录...
已导出 2000 条记录...
...
导出完成！
```

## 示例场景

### 场景1：定期备份
```bash
# 创建每日备份
go run tools/dictionary_export.go sql "./exports/dictionary_$(date +%Y%m%d).sql"
```

### 场景2：数据迁移
```bash
# 导出特定时间范围的数据
# 修改代码中的 Where 条件
Where: "created_at BETWEEN '2024-01-01' AND '2024-12-31'"
```

### 场景3：数据清理
```bash
# 导出后清空表，然后选择性恢复
# 在 SQL 文件中取消注释 TRUNCATE 语句
```

## 性能优化

- 对于大数据量，建议使用 SQL 格式
- 调整 BatchSize 以平衡内存使用和处理速度
- 使用 WHERE 条件减少不必要的数据导出
- 在数据库负载较低时执行导出操作

