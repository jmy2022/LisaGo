@echo off
setlocal enabledelayedexpansion

REM Dictionary 表数据恢复脚本 (Windows 版本)
REM 使用方法: restore_dictionary.bat [SQL文件路径]

set "SQL_FILE=%~1"
if "%SQL_FILE%"=="" set "SQL_FILE=.\exports\dictionary_backup.sql"

REM 默认配置
if "%DB_HOST%"=="" set "DB_HOST=localhost"
if "%DB_PORT%"=="" set "DB_PORT=5432"
if "%DB_USER%"=="" set "DB_USER=postgres"
if "%DB_NAME%"=="" set "DB_NAME=lisago_db"

echo === Dictionary 表数据恢复工具 ===
echo.

REM 检查 SQL 文件是否存在
if not exist "%SQL_FILE%" (
    echo 错误: SQL 文件不存在: %SQL_FILE%
    echo 请先运行导出工具生成 SQL 文件
    pause
    exit /b 1
)

echo 配置信息:
echo SQL 文件: %SQL_FILE%
echo 数据库主机: %DB_HOST%
echo 数据库端口: %DB_PORT%
echo 数据库用户: %DB_USER%
echo 数据库名称: %DB_NAME%
echo.

REM 确认操作
set /p "confirm=确认要恢复数据吗？这将覆盖现有数据！(y/N): "
if /i not "%confirm%"=="y" (
    echo 操作已取消
    pause
    exit /b 0
)

REM 检查 PostgreSQL 是否可用
where psql >nul 2>nul
if errorlevel 1 (
    echo 错误: 未找到 psql 命令，请确保 PostgreSQL 客户端已安装
    pause
    exit /b 1
)

REM 测试数据库连接
echo 测试数据库连接...
psql -h %DB_HOST% -p %DB_PORT% -U %DB_USER% -d %DB_NAME% -c "SELECT 1;" >nul 2>nul
if errorlevel 1 (
    echo 错误: 无法连接到数据库
    echo 请检查数据库配置和连接信息
    pause
    exit /b 1
)

echo 数据库连接成功

REM 备份当前数据（可选）
for /f "tokens=2 delims==" %%a in ('wmic OS Get localdatetime /value') do set "dt=%%a"
set "YY=%dt:~2,2%" & set "YYYY=%dt:~0,4%" & set "MM=%dt:~4,2%" & set "DD=%dt:~6,2%"
set "HH=%dt:~8,2%" & set "Min=%dt:~10,2%" & set "Sec=%dt:~12,2%"
set "BACKUP_FILE=.\exports\dictionary_backup_%YYYY%%MM%%DD%_%HH%%Min%%Sec%.sql"

echo 创建当前数据备份: %BACKUP_FILE%
pg_dump -h %DB_HOST% -p %DB_PORT% -U %DB_USER% -d %DB_NAME% --table=dictionaries --data-only --inserts > "%BACKUP_FILE%"

if errorlevel 1 (
    echo 警告: 备份创建失败，继续执行恢复...
) else (
    echo 备份创建成功
)

REM 执行数据恢复
echo 开始恢复数据...
psql -h %DB_HOST% -p %DB_PORT% -U %DB_USER% -d %DB_NAME% -f "%SQL_FILE%"

if errorlevel 1 (
    echo 数据恢复失败！
    pause
    exit /b 1
) else (
    echo 数据恢复成功！
    
    REM 显示恢复后的记录数
    for /f %%i in ('psql -h %DB_HOST% -p %DB_PORT% -U %DB_USER% -d %DB_NAME% -t -c "SELECT COUNT(*) FROM dictionaries;"') do set "COUNT=%%i"
    echo 当前 Dictionary 表共有 !COUNT! 条记录
)

echo.
echo === 恢复完成 ===
pause

