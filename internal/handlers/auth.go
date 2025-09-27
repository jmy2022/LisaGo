package handlers

import (
	"LisaGo/internal/database"
	"LisaGo/internal/models"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/session"
	"golang.org/x/crypto/bcrypt"
	"log"
	"time"
)

// HomeHandler 首页处理器
func HomeHandler(c *fiber.Ctx) error {
	return c.Redirect("/admin", fiber.StatusFound)
}

// LoginPageHandler 登录页面处理器
func LoginPageHandler(c *fiber.Ctx) error {
	// 设置UTF-8编码的Content-Type
	c.Set("Content-Type", "text/html; charset=utf-8")
	return c.Render("login", fiber.Map{
		"title": "登录 - Lisa 管理后台",
	}, "layout_empty")
}

// LoginHandler 登录处理器
func LoginHandler(c *fiber.Ctx) error {
	email := c.FormValue("email")
	password := c.FormValue("password")

	log.Printf("LoginHandler: 尝试登录，邮箱 %s", email)

	if email == "" || password == "" {
		log.Printf("LoginHandler: 邮箱或密码为空")
		return c.Render("login", fiber.Map{
			"title": "登录 - Lisa 管理后台",
			"error": "邮箱和密码不能为空",
			"email": email,
		})
	}

	// 查找用户
	var user models.User
	result := database.DB.Where("email = ?", email).First(&user)
	if result.Error != nil {
		log.Printf("LoginHandler: 用户不存在 %v", result.Error)
		return c.Render("login", fiber.Map{
			"title": "登录 - Lisa 管理后台",
			"error": "用户不存在",
			"email": email,
		}, "layout_empty")
	}

	log.Printf("LoginHandler: 找到用户 %s", user.DisplayName)

	// 验证密码
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
		log.Printf("LoginHandler: 密码错误")
		return c.Render("login", fiber.Map{
			"title": "登录 - Lisa 管理后台",
			"error": "密码错误",
			"email": email,
		})
	}

	log.Printf("LoginHandler: 密码验证成功")

	// 检查用户状态
	if !user.IsActive() {
		log.Printf("LoginHandler: 用户账户被禁用")
		return c.Render("login", fiber.Map{
			"title": "登录 - Lisa 管理后台",
			"error": "账户已被禁用",
			"email": email,
		})
	}

	// 设置 Session
	store := c.Locals("session").(*session.Store)
	sess, err := store.Get(c)
	if err != nil {
		log.Printf("LoginHandler: 会话错误 %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"message": "会话错误",
		})
	}

	sess.Set("user_id", user.ID)
	sess.Set("user_email", user.Email)
	sess.Set("user_name", user.DisplayName)
	sess.Set("user_role", user.Role)

	if err := sess.Save(); err != nil {
		log.Printf("LoginHandler: 保存会话失败 %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"message": "保存会话失败",
		})
	}

	log.Printf("LoginHandler: 会话保存成功，用户ID %s", user.ID)

	// 更新最后登录时间
	now := time.Now()
	database.DB.Model(&user).Update("last_login_at", now)

	// 重定向到管理后台
	return c.Redirect("/admin", fiber.StatusFound)
}

// LogoutHandler 登出处理器
func LogoutHandler(c *fiber.Ctx) error {
	store := c.Locals("session").(*session.Store)
	sess, err := store.Get(c)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"message": "会话错误",
		})
	}

	sess.Destroy()

	return c.Redirect("/login", fiber.StatusFound)
}
