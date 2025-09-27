package middleware

import (
	"crypto/rand"
	"encoding/base64"
	"net/http"
	"sync"
	"time"

	"github.com/labstack/echo/v4"
)

// Session 会话结构
type Session struct {
	ID        string
	Data      map[string]interface{}
	CreatedAt time.Time
	ExpiresAt time.Time
}

// SessionStore 会话存储
type SessionStore struct {
	sessions map[string]*Session
	mutex    sync.RWMutex
}

// NewSessionStore 创建新的会话存储
func NewSessionStore() *SessionStore {
	store := &SessionStore{
		sessions: make(map[string]*Session),
	}

	// 启动清理过期会话的goroutine
	go store.cleanupExpiredSessions()

	return store
}

// cleanupExpiredSessions 清理过期的会话
func (s *SessionStore) cleanupExpiredSessions() {
	ticker := time.NewTicker(1 * time.Hour)
	defer ticker.Stop()

	for range ticker.C {
		s.mutex.Lock()
		now := time.Now()
		for id, session := range s.sessions {
			if now.After(session.ExpiresAt) {
				delete(s.sessions, id)
			}
		}
		s.mutex.Unlock()
	}
}

// Get 获取会话
func (s *SessionStore) Get(id string) *Session {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	if session, exists := s.sessions[id]; exists {
		if time.Now().Before(session.ExpiresAt) {
			return session
		}
		// 会话已过期，删除它
		delete(s.sessions, id)
	}
	return nil
}

// Set 设置会话
func (s *SessionStore) Set(session *Session) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	s.sessions[session.ID] = session
}

// Delete 删除会话
func (s *SessionStore) Delete(id string) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	delete(s.sessions, id)
}

// generateSessionID 生成会话ID
func generateSessionID() string {
	b := make([]byte, 32)
	rand.Read(b)
	return base64.URLEncoding.EncodeToString(b)
}

// 全局会话存储
var globalSessionStore = NewSessionStore()

// SessionMiddleware 会话中间件
func SessionMiddleware() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			// 从cookie中获取会话ID
			cookie, err := c.Cookie("lisago")
			var sessionID string

			if err != nil || cookie.Value == "" {
				// 创建新会话
				sessionID = generateSessionID()
				session := &Session{
					ID:        sessionID,
					Data:      make(map[string]interface{}),
					CreatedAt: time.Now(),
					ExpiresAt: time.Now().Add(24 * time.Hour),
				}
				globalSessionStore.Set(session)

				// 设置cookie
				newCookie := new(http.Cookie)
				newCookie.Name = "lisago"
				newCookie.Value = sessionID
				newCookie.Expires = session.ExpiresAt
				newCookie.Path = "/"
				newCookie.HttpOnly = true
				c.SetCookie(newCookie)
			} else {
				sessionID = cookie.Value
			}

			// 获取会话
			session := globalSessionStore.Get(sessionID)
			if session == nil {
				// 会话不存在或已过期，创建新会话
				sessionID = generateSessionID()
				session = &Session{
					ID:        sessionID,
					Data:      make(map[string]interface{}),
					CreatedAt: time.Now(),
					ExpiresAt: time.Now().Add(24 * time.Hour),
				}
				globalSessionStore.Set(session)

				// 更新cookie
				newCookie := new(http.Cookie)
				newCookie.Name = "lisago"
				newCookie.Value = sessionID
				newCookie.Expires = session.ExpiresAt
				newCookie.Path = "/"
				newCookie.HttpOnly = true
				c.SetCookie(newCookie)
			}

			// 将会话数据存储到上下文中
			for key, value := range session.Data {
				c.Set(key, value)
			}

			// 添加会话操作函数到上下文
			c.Set("session_set", func(key string, value interface{}) {
				session.Data[key] = value
				globalSessionStore.Set(session)
			})

			c.Set("session_get", func(key string) interface{} {
				return session.Data[key]
			})

			c.Set("session_delete", func(key string) {
				delete(session.Data, key)
				globalSessionStore.Set(session)
			})

			c.Set("session_clear", func() {
				globalSessionStore.Delete(sessionID)
				// 删除cookie
				deleteCookie := new(http.Cookie)
				deleteCookie.Name = "lisago"
				deleteCookie.Value = ""
				deleteCookie.Expires = time.Now().Add(-1 * time.Hour)
				deleteCookie.Path = "/"
				c.SetCookie(deleteCookie)
			})

			return next(c)
		}
	}
}
