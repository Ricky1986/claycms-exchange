// Package middleware 提供 JWT 鉴权与 CORS 中间件。
package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"cex-go/internal/auth"
)

// ContextKeyUserID 是写入 Gin context 的用户 ID 键。
const ContextKeyUserID = "user_id"

// Auth 校验 Authorization: Bearer 头，把 user_id 写入 context。
func Auth(m *auth.Manager) gin.HandlerFunc {
	return func(c *gin.Context) {
		h := c.GetHeader("Authorization")
		if !strings.HasPrefix(h, "Bearer ") {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "缺少或无效的 Authorization 头"})
			return
		}
		uid, email, err := m.ParseToken(strings.TrimPrefix(h, "Bearer "))
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "令牌无效或已过期"})
			return
		}
		c.Set(ContextKeyUserID, uid)
		c.Set("email", email)
		c.Next()
	}
}

// CORS 允许跨域（默认 *，可通过 CEX_CORS_ORIGIN 配置）。
func CORS(origin string) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", origin)
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Authorization, Content-Type")
		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}
		c.Next()
	}
}
