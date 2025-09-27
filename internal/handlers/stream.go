package handlers

import (
	"errors"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/valyala/fasthttp"
)

// 自定义错误
var ErrInvalidRange = errors.New("invalid range")

// 替代方案：使用 fasthttp 的静态文件服务
// 这种方式更高效，原生支持 Range 请求
func fastHTTPStaticHandler(ctx *fasthttp.RequestCtx) {
	// 设置静态文件根目录
	root := "./static/audio"

	// 使用 fasthttp 的静态文件服务
	fasthttp.FSHandler(root, 0)(ctx)
}

//func main() {
//	app := fiber.New()
//	app.Use(logger.New())
//
//	// 静态文件服务（普通请求，不支持Range）
//	app.Static("/static", "./static")
//
//	// 支持Range请求的MP3播放服务
//	app.Get("/stream/:filename", streamHandler)
//
//	app.Listen(":3000")
//}

func streamHandler(c *fiber.Ctx) error {
	filename := c.Params("filename")

	// 获取工作路径
	WorkPath := os.Getenv("WORK_PATH")
	if WorkPath == "" {
		return c.Status(fiber.StatusInternalServerError).SendString("Server configuration error")
	}

	filePath := WorkPath + "/" + filename

	// 检查文件是否存在
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		return c.SendStatus(fiber.StatusNotFound)
	}

	// 打开文件
	file, err := os.Open(filePath)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).SendString("Server error")
	}
	defer file.Close()

	// 获取文件信息
	fileInfo, err := file.Stat()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).SendString("Server error")
	}

	// 获取Range头
	rangeHeader := c.Get("Range")
	if rangeHeader == "" {
		// 普通请求，返回完整文件
		c.Set("Content-Type", "audio/mpeg")
		c.Set("Content-Length", strconv.FormatInt(fileInfo.Size(), 10))
		return c.SendFile(filePath)
	}

	// 处理Range请求
	ranges, err := parseRange(rangeHeader, fileInfo.Size())
	if err != nil {
		return c.Status(fiber.StatusRequestedRangeNotSatisfiable).SendString("Invalid range")
	}

	// 目前仅处理单范围请求（主流浏览器只发送单范围）
	start, end := ranges[0].start, ranges[0].end
	contentLength := end - start + 1

	// 设置响应头
	c.Set("Content-Type", "audio/mpeg")
	c.Set("Accept-Ranges", "bytes")
	c.Set("Content-Range", strings.Join([]string{
		"bytes",
		strconv.FormatInt(start, 10),
		"-",
		strconv.FormatInt(end, 10),
		"/",
		strconv.FormatInt(fileInfo.Size(), 10),
	}, ""))
	c.Set("Content-Length", strconv.FormatInt(contentLength, 10))
	c.Status(http.StatusPartialContent)

	// 定位到文件指定位置
	if _, err := file.Seek(start, io.SeekStart); err != nil {
		return c.Status(fiber.StatusInternalServerError).SendString("Server error")
	}

	// 手动发送文件片段
	_, err = io.CopyN(c.Response().BodyWriter(), file, contentLength)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).SendString("Server error")
	}

	return nil
}

// 解析Range头
type byteRange struct {
	start int64
	end   int64
}

func parseRange(rangeHeader string, fileSize int64) ([]byteRange, error) {
	if !strings.HasPrefix(rangeHeader, "bytes=") {
		return nil, ErrInvalidRange
	}

	rangeStr := strings.TrimPrefix(rangeHeader, "bytes=")
	ranges := strings.Split(rangeStr, ",")
	result := make([]byteRange, 0, len(ranges))

	for _, r := range ranges {
		r = strings.TrimSpace(r)
		if r == "" {
			continue
		}

		var start, end int64
		switch strings.Count(r, "-") {
		case 1:
			parts := strings.Split(r, "-")
			if len(parts[0]) > 0 {
				// 格式: start-end
				start, err := strconv.ParseInt(parts[0], 10, 64)
				if err != nil || start < 0 || start >= fileSize {
					return nil, ErrInvalidRange
				}

				if len(parts[1]) > 0 {
					end, err := strconv.ParseInt(parts[1], 10, 64)
					if err != nil || end < start || end >= fileSize {
						return nil, ErrInvalidRange
					}
				} else {
					// 格式: start- （从start到文件末尾）
					end = fileSize - 1
				}
			} else {
				// 格式: -end （最后end个字节）
				endBytes, err := strconv.ParseInt(parts[1], 10, 64)
				if err != nil || endBytes <= 0 || endBytes > fileSize {
					return nil, ErrInvalidRange
				}
				start = fileSize - endBytes
				end = fileSize - 1
			}
			result = append(result, byteRange{start, end})
		default:
			return nil, ErrInvalidRange
		}
	}

	if len(result) == 0 {
		return nil, ErrInvalidRange
	}

	return result, nil
}
