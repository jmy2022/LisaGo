package utils

import (
	"fmt"
	"os"
)

// 检查目录是否存在，不存在则创建
func EnsureDirectoryExists(path string) error {
	// 检查目录是否存在
	_, err := os.Stat(path)
	if os.IsNotExist(err) {
		// 目录不存在，创建目录
		// MkdirAll会创建所有必要的父目录，权限设置为0755
		err := os.MkdirAll(path, 0755)
		if err != nil {
			return fmt.Errorf("创建目录失败: %v", err)
		}
		fmt.Printf("目录已创建: %s\n", path)
		return nil
	} else if err != nil {
		// 其他错误
		return fmt.Errorf("检查目录时发生错误: %v", err)
	}

	// 目录已存在
	fmt.Printf("目录已存在: %s\n", path)
	return nil
}

// 判断文件是否存在
func IsFileExists(path string) bool {
	_, err := os.Stat(path)
	if err == nil {
		// 没有错误，文件存在
		return true
	}
	// 判断错误是否为文件不存在
	if os.IsNotExist(err) {
		return false
	}
	// 其他错误（如权限问题等），这里简单返回false，实际应用中可能需要处理错误
	return false
}
