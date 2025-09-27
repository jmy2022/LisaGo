package service

import (
	"LisaGo/internal/config"
	"bytes"
	"context"
	"fmt"
	"github.com/qiniu/go-sdk/v7/auth/qbox"
	"github.com/qiniu/go-sdk/v7/storage"
	"io"
	"log"
	"net/http"
	"strings"
	"time"
)

// VerifyCallback 验证上传回调请求是否来自存储服务
func VerifyCallback(mac *qbox.Mac, req *http.Request) (bool, error) {
	return mac.VerifyCallback(req)
}

// GetQiniuUploadToken generates an upload token for Qiniu cloud
func GetQiniuUploadToken(userID string, categoriesID string) string {

	//"key": "raw_view/Screen_Recording_20241212_125936.mp4",
	//	"hash": "llbRVC5v2cjy5PO6EoevQr1P1ScH",
	//	"size": "12172515",
	//	"title":"null",
	//	"categoryId":"cd78bd9e-3629-4b9e-9e88-4cb5c3059c5e",
	//	"userId": "admin-001",
	//	"fname":"Screen_Recording_20241212_125936.mp4"

	callbackBody := fmt.Sprintf(`{
		"uuid": "$(uuid)",
		"key": "$(key)",
		"hash": "$(etag)",
		"size": "$(fsize)",
		"categoryId":"%s",
		"userId": "%s",
		"fname":"$(fname)",
		"remark":"$(x:remark)"
	}`, categoriesID, userID)
	//callbackFetchKey := fmt.Sprintf("x:title")    &location=$(x:location)
	// Generate token with user ID in the policy  &location=$(x:location)
	putPolicy := storage.PutPolicy{
		Scope:            config.AppConfig.QiniuConfig.Bucket,
		CallbackURL:      config.AppConfig.QiniuConfig.CallbackURL,
		CallbackBody:     callbackBody,
		CallbackBodyType: "application/json",
		//ReturnBody:       `{"key":"$(key)","hash":"$(etag)","fname":"$(fname)","ext":"$(ext)","categoryId": $(x:categoryId)}`,
		Expires:      3600, // Token valid for 1 hour
		SaveKey:      "raw_video/$(fname)",
		ForceSaveKey: true,
	}

	// Generate token
	mac := qbox.NewMac(config.AppConfig.QiniuConfig.AccessKey, config.AppConfig.QiniuConfig.SecretKey)
	token := putPolicy.UploadToken(mac)

	return token
}

// GetImageURL generates a URL for accessing an image in Qiniu cloud
func GetImageURL(key string, thumbnail bool) string {
	domain := config.AppConfig.QiniuConfig.Domain

	// Ensure domain has http/https prefix
	if !strings.HasPrefix(domain, "http") {
		domain = "http://" + domain
	}

	// Add thumbnail suffix if needed
	if thumbnail {
		return domain + "/" + key + "?imageView2/1/w/200/h/200"
	}

	return domain + "/" + key
}

// FetchFileWithQiniu downloads a file from Qiniu cloud with retries
func FetchFileWithQiniu(key string) ([]byte, error) {
	// Use private URL with authentication instead of public URL
	fileURL := PrivateUrl(key, false)

	// Log the URL we're fetching
	log.Printf("Fetching file from URL: %s", fileURL)

	// Create HTTP client with timeout
	client := &http.Client{
		Timeout: 10 * time.Second,
	}

	// Retry parameters
	maxRetries := 3
	var lastErr error

	// Retry loop
	for attempt := 0; attempt < maxRetries; attempt++ {
		if attempt > 0 {
			log.Printf("Retry attempt %d/%d for URL: %s", attempt, maxRetries, fileURL)
			// Add exponential backoff delay
			time.Sleep(time.Duration(attempt) * 500 * time.Millisecond)
		}

		// Request the file
		resp, err := client.Get(fileURL)
		if err != nil {
			log.Printf("HTTP error fetching file (attempt %d/%d): %v", attempt+1, maxRetries, err)
			lastErr = err
			continue // Try again
		}

		// Ensure we close the body even in case of errors
		defer resp.Body.Close()

		// Check response status
		if resp.StatusCode != http.StatusOK {
			lastErr = fmt.Errorf("HTTP error: %d %s", resp.StatusCode, resp.Status)
			log.Printf("HTTP error (attempt %d/%d): %d %s for URL: %s",
				attempt+1, maxRetries, resp.StatusCode, resp.Status, fileURL)

			// Only retry on specific status codes that might be temporary
			if resp.StatusCode == http.StatusTooManyRequests || // 429
				resp.StatusCode == http.StatusServiceUnavailable || // 503
				resp.StatusCode == http.StatusGatewayTimeout || // 504
				resp.StatusCode == http.StatusInternalServerError { // 500
				continue // Try again
			}

			return nil, lastErr // Don't retry for other status codes
		}

		// Validate content type（允许任意类型，仅警告）
		contentType := resp.Header.Get("Content-Type")
		if contentType == "" {
			log.Printf("Warning: Content-Type is empty for file: %s", key)
		}

		// Read the response body with a maximum size limit (e.g., 200MB)
		maxSize := int64(200 * 1024 * 1024)
		data, err := io.ReadAll(io.LimitReader(resp.Body, maxSize))
		if err != nil {
			log.Printf("Error reading file data (attempt %d/%d): %v", attempt+1, maxRetries, err)
			lastErr = err
			continue // Try again
		}

		// Check if we got any data
		if len(data) == 0 {
			lastErr = fmt.Errorf("empty file data received")
			log.Printf("Warning: Empty file data received (attempt %d/%d) for URL: %s",
				attempt+1, maxRetries, fileURL)
			continue // Try again
		}

		// Log the size of the downloaded data
		log.Printf("Successfully downloaded file: %d bytes", len(data))

		return data, nil
	}

	// If we get here, all retries failed
	log.Printf("All %d attempts failed for URL: %s, last error: %v", maxRetries, fileURL, lastErr)
	return nil, fmt.Errorf("failed to fetch file after %d attempts: %v", maxRetries, lastErr)
}

func PrivateUrl(key string, thumbnail bool) string {
	mac := qbox.NewMac(config.AppConfig.QiniuConfig.AccessKey, config.AppConfig.QiniuConfig.SecretKey)
	deadline := time.Now().Add(time.Hour * 72).Unix() //72小时有效期

	// 确保域名包含http/https前缀
	domain := config.AppConfig.QiniuConfig.Domain

	// Ensure domain has http/https prefix
	if !strings.HasPrefix(domain, "http") {
		domain = "http://" + domain
	}

	// Add thumbnail suffix if needed
	if thumbnail {
		//return domain + "/" + key + "?imageView2/1/w/200/h/200" thumbnail ?imageView2/2/h/200
		return storage.MakePrivateURL(mac, domain, key+"?imageView2/1/w/200/h/200", deadline)
	}
	privateAccessURL := storage.MakePrivateURL(mac, domain, key, deadline)
	return privateAccessURL
}

// UploadImage 上传图片到七牛云
func UploadImage(key string, data []byte) error {
	mac := qbox.NewMac(config.AppConfig.QiniuConfig.AccessKey, config.AppConfig.QiniuConfig.SecretKey)

	log.Printf("Preparing to upload image to Qiniu: %s, size: %d bytes", key, len(data))

	// 创建上传凭证
	putPolicy := storage.PutPolicy{
		Scope: config.AppConfig.QiniuConfig.Bucket + ":" + key,
	}
	upToken := putPolicy.UploadToken(mac)
	log.Printf("Generated upload token for bucket: %s", config.AppConfig.QiniuConfig.Bucket)

	// 创建上传配置
	cfg := storage.Config{
		Zone:          &storage.ZoneBeimei,
		UseCdnDomains: false,
		UseHTTPS:      false,
	}

	// 创建表单上传的对象
	formUploader := storage.NewFormUploader(&cfg)
	ret := storage.PutRet{}

	putExtra := storage.PutExtra{
		Params: map[string]string{
			"x:name": key,
		},
	}

	// 上传文件
	log.Printf("Starting upload to Qiniu...")
	err := formUploader.Put(context.Background(), &ret, upToken, key, bytes.NewReader(data), int64(len(data)), &putExtra)
	if err != nil {
		log.Printf("Failed to upload image to Qiniu: %v", err)
		return fmt.Errorf("failed to upload image: %v", err)
	}

	log.Printf("Successfully uploaded image to Qiniu: %s, hash: %s", key, ret.Hash)
	return nil
}
