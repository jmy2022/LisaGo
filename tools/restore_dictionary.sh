#!/bin/bash

# Dictionary 表数据恢复脚本
# 使用方法: ./restore_dictionary.sh [SQL文件路径] [数据库配置]

set -e

# 默认配置
SQL_FILE="${1:-./exports/dictionary_backup.sql}"
DB_HOST="${DB_HOST:-localhost}"
DB_PORT="${DB_PORT:-5432}"
DB_USER="${DB_USER:-postgres}"
DB_NAME="${DB_NAME:-lisago_db}"

# 颜色输出
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

echo -e "${GREEN}=== Dictionary 表数据恢复工具 ===${NC}"
echo ""

# 检查 SQL 文件是否存在
if [ ! -f "$SQL_FILE" ]; then
    echo -e "${RED}错误: SQL 文件不存在: $SQL_FILE${NC}"
    echo "请先运行导出工具生成 SQL 文件"
    exit 1
fi

echo -e "${YELLOW}配置信息:${NC}"
echo "SQL 文件: $SQL_FILE"
echo "数据库主机: $DB_HOST"
echo "数据库端口: $DB_PORT"
echo "数据库用户: $DB_USER"
echo "数据库名称: $DB_NAME"
echo ""

# 确认操作
read -p "确认要恢复数据吗？这将覆盖现有数据！(y/N): " -n 1 -r
echo
if [[ ! $REPLY =~ ^[Yy]$ ]]; then
    echo "操作已取消"
    exit 0
fi

# 检查 PostgreSQL 是否可用
if ! command -v psql &> /dev/null; then
    echo -e "${RED}错误: 未找到 psql 命令，请确保 PostgreSQL 客户端已安装${NC}"
    exit 1
fi

# 测试数据库连接
echo -e "${YELLOW}测试数据库连接...${NC}"
if ! PGPASSWORD="$DB_PASSWORD" psql -h "$DB_HOST" -p "$DB_PORT" -U "$DB_USER" -d "$DB_NAME" -c "SELECT 1;" > /dev/null 2>&1; then
    echo -e "${RED}错误: 无法连接到数据库${NC}"
    echo "请检查数据库配置和连接信息"
    exit 1
fi

echo -e "${GREEN}数据库连接成功${NC}"

# 备份当前数据（可选）
BACKUP_FILE="./exports/dictionary_backup_$(date +%Y%m%d_%H%M%S).sql"
echo -e "${YELLOW}创建当前数据备份: $BACKUP_FILE${NC}"
PGPASSWORD="$DB_PASSWORD" pg_dump -h "$DB_HOST" -p "$DB_PORT" -U "$DB_USER" -d "$DB_NAME" \
    --table=dictionaries --data-only --inserts > "$BACKUP_FILE"

if [ $? -eq 0 ]; then
    echo -e "${GREEN}备份创建成功${NC}"
else
    echo -e "${YELLOW}警告: 备份创建失败，继续执行恢复...${NC}"
fi

# 执行数据恢复
echo -e "${YELLOW}开始恢复数据...${NC}"
PGPASSWORD="$DB_PASSWORD" psql -h "$DB_HOST" -p "$DB_PORT" -U "$DB_USER" -d "$DB_NAME" -f "$SQL_FILE"

if [ $? -eq 0 ]; then
    echo -e "${GREEN}数据恢复成功！${NC}"
    
    # 显示恢复后的记录数
    COUNT=$(PGPASSWORD="$DB_PASSWORD" psql -h "$DB_HOST" -p "$DB_PORT" -U "$DB_USER" -d "$DB_NAME" -t -c "SELECT COUNT(*) FROM dictionaries;")
    echo -e "${GREEN}当前 Dictionary 表共有 $COUNT 条记录${NC}"
else
    echo -e "${RED}数据恢复失败！${NC}"
    exit 1
fi

echo ""
echo -e "${GREEN}=== 恢复完成 ===${NC}"

