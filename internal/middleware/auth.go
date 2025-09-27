package middleware

import (
	"log"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/session"
)

// AuthMiddleware 认证中间件
func AuthMiddleware() fiber.Handler {
	return func(c *fiber.Ctx) error {
		log.Printf("AuthMiddleware: 检查路径 %s", c.Path())

		store := c.Locals("session").(*session.Store)
		sess, err := store.Get(c)
		if err != nil {
			log.Printf("AuthMiddleware: 会话错误 %v", err)
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"success": false,
				"message": "会话错误",
			})
		}

		userID := sess.Get("user_id")
		log.Printf("AuthMiddleware: 用户ID %v", userID)

		if userID == nil {
			log.Printf("AuthMiddleware: 用户未登录")
			// 如果是 API 请求，返回 JSON 错误
			if c.Get("Accept") == "application/json" {
				return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
					"success": false,
					"message": "未登录",
				})
			}

			// 如果是页面请求，重定向到登录页
			return c.Redirect("/login", fiber.StatusFound)
		}

		// 将用户ID存储到上下文中
		c.Locals("user_id", userID)
		log.Printf("AuthMiddleware: 认证通过，用户ID %v", userID)
		return c.Next()
	}
}

// AdminMiddleware 管理员权限中间件
func AdminMiddleware() fiber.Handler {
	return func(c *fiber.Ctx) error {
		store := c.Locals("session").(*session.Store)
		sess, err := store.Get(c)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"success": false,
				"message": "会话错误",
			})
		}

		userRole := sess.Get("user_role")

		if userRole != "admin" {
			return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
				"success": false,
				"message": "权限不足",
			})
		}

		return c.Next()
	}
}
