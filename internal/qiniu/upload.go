package qiniu

import (
	"LisaGo/internal/config"
	"context"
	"fmt"
	"github.com/qiniu/go-sdk/v7/auth/qbox"
	"github.com/qiniu/go-sdk/v7/storage"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

// UploadFile 上传文件到七牛云
func UploadFile(localPath, remoteKey string) (string, error) {
	// 检查文件是否存在
	if _, err := os.Stat(localPath); os.IsNotExist(err) {
		return "", fmt.Errorf("文件不存在: %s", localPath)
	}

	// 检查配置
	if config.AppConfig.QiniuConfig.AccessKey == "" {
		return "", fmt.Errorf("七牛云 AccessKey 未配置")
	}
	if config.AppConfig.QiniuConfig.SecretKey == "" {
		return "", fmt.Errorf("七牛云 SecretKey 未配置")
	}
	if config.AppConfig.QiniuConfig.Bucket == "" {
		return "", fmt.Errorf("七牛云 Bucket 未配置")
	}

	log.Printf("开始上传文件: %s -> %s", localPath, remoteKey)
	log.Printf("七牛云配置: Bucket=%s, Domain=%s", config.AppConfig.QiniuConfig.Bucket, config.AppConfig.QiniuConfig.Domain)

	// 创建上传凭证
	mac := qbox.NewMac(config.AppConfig.QiniuConfig.AccessKey, config.AppConfig.QiniuConfig.SecretKey)
	putPolicy := storage.PutPolicy{
		Scope: config.AppConfig.QiniuConfig.Bucket,
	}
	upToken := putPolicy.UploadToken(mac)

	// 创建上传配置 - 使用北美区域
	cfg := storage.Config{
		Zone: &storage.ZoneBeimei, // 北美区域 (up-na0.qiniup.com)
	}
	formUploader := storage.NewFormUploader(&cfg)
	ret := storage.PutRet{}

	// 打开本地文件
	file, err := os.Open(localPath)
	if err != nil {
		return "", fmt.Errorf("打开文件失败: %v", err)
	}
	defer file.Close()
	stat, err := file.Stat()
	if err != nil {
		return "", fmt.Errorf("获取文件信息失败: %v", err)
	}

	log.Printf("文件大小: %d bytes", stat.Size())

	// 上传文件
	err = formUploader.Put(context.Background(), &ret, upToken, remoteKey, file, stat.Size(), nil)
	if err != nil {
		return "", fmt.Errorf("上传文件失败: %v", err)
	}

	// 返回完整的文件URL
	fileURL := fmt.Sprintf("https://%s/%s", config.AppConfig.QiniuConfig.Domain, remoteKey)
	log.Printf("文件上传成功: %s", fileURL)
	return fileURL, nil
}

// UploadPreviewImage 上传预览图到七牛云
func UploadPreviewImage(localPath, lineArtID string) (string, error) {
	// 生成远程文件名
	ext := filepath.Ext(localPath)
	remoteKey := fmt.Sprintf("previews/%s/preview%s", lineArtID, ext)

	// 上传文件
	fileURL, err := UploadFile(localPath, remoteKey)
	if err != nil {
		return "", fmt.Errorf("上传预览图失败: %v", err)
	}

	return fileURL, nil
}

// UploadSVGFile 上传 SVG 文件到七牛云
func UploadSVGFile(localPath, lineArtID string) (string, error) {
	// 生成远程文件名
	remoteKey := fmt.Sprintf("svgs/%s/original.svg", lineArtID)

	// 上传文件
	fileURL, err := UploadFile(localPath, remoteKey)
	if err != nil {
		return "", fmt.Errorf("上传 SVG 文件失败: %v", err)
	}

	return fileURL, nil
}

// DownloadAndUploadSVG 下载 SVG 并上传到七牛云
func DownloadAndUploadSVG(svgURL, lineArtID string) (string, error) {
	// 创建临时目录
	tempDir, err := os.MkdirTemp("", "svg_upload_*")
	if err != nil {
		return "", fmt.Errorf("创建临时目录失败: %v", err)
	}
	defer os.RemoveAll(tempDir)

	// 临时文件路径
	tempSVGPath := filepath.Join(tempDir, "original.svg")

	// 下载 SVG 文件
	client := &http.Client{
		Timeout: 30 * time.Second,
	}
	resp, err := client.Get(svgURL)
	if err != nil {
		return "", fmt.Errorf("下载 SVG 失败: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("下载 SVG 失败，状态码: %d", resp.StatusCode)
	}

	// 保存到临时文件
	file, err := os.Create(tempSVGPath)
	if err != nil {
		return "", fmt.Errorf("创建临时文件失败: %v", err)
	}
	defer file.Close()

	_, err = io.Copy(file, resp.Body)
	if err != nil {
		return "", fmt.Errorf("保存 SVG 文件失败: %v", err)
	}

	// 上传到七牛云
	return UploadSVGFile(tempSVGPath, lineArtID)
}

// DeleteFile 从七牛云删除文件
func DeleteFile(remoteKey string) error {
	// 检查配置
	if config.AppConfig.QiniuConfig.AccessKey == "" {
		return fmt.Errorf("七牛云 AccessKey 未配置")
	}
	if config.AppConfig.QiniuConfig.SecretKey == "" {
		return fmt.Errorf("七牛云 SecretKey 未配置")
	}
	if config.AppConfig.QiniuConfig.Bucket == "" {
		return fmt.Errorf("七牛云 Bucket 未配置")
	}

	log.Printf("开始删除七牛云文件: %s", remoteKey)

	// 创建管理凭证
	mac := qbox.NewMac(config.AppConfig.QiniuConfig.AccessKey, config.AppConfig.QiniuConfig.SecretKey)

	// 创建管理配置 - 使用北美区域
	cfg := storage.Config{
		Zone: &storage.ZoneBeimei, // 北美区域
	}
	bucketManager := storage.NewBucketManager(mac, &cfg)

	// 删除文件
	err := bucketManager.Delete(config.AppConfig.QiniuConfig.Bucket, remoteKey)
	if err != nil {
		return fmt.Errorf("删除七牛云文件失败: %v", err)
	}

	log.Printf("七牛云文件删除成功: %s", remoteKey)
	return nil
}

// DeleteMP3File 删除MP3文件
func DeleteMP3File(videoID string) error {
	// 生成远程文件名
	remoteKey := fmt.Sprintf("audio/%s.mp3", videoID)

	// 删除文件
	err := DeleteFile(remoteKey)
	if err != nil {
		return fmt.Errorf("删除MP3文件失败: %v", err)
	}

	return nil
}
