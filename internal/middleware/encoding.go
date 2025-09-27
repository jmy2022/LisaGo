package middleware

import (
	"github.com/gofiber/fiber/v2"
)

// UTF8Middleware 确保所有HTML响应都使用UTF-8编码
func UTF8Middleware() fiber.Handler {
	return func(c *fiber.Ctx) error {
		// 对于HTML请求，设置UTF-8编码
		if c.Get("Accept") == "text/html" ||
			c.Get("Accept") == "*/*" {
			c.Set("Content-Type", "text/html; charset=utf-8")
		}

		return c.Next()
	}
}
