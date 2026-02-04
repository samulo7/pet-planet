package middleware

import (
	"fmt"
	"net/http"
	"pet-planet/internal/pkg/jwt"
	"strings"

	"github.com/gin-gonic/gin"
)

func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{
				"code":    401,
				"message": "未提供认证令牌",
			})
			c.Abort()
			return
		}

		// Bearer token
		parts := strings.SplitN(authHeader, " ", 2)
		if !(len(parts) == 2 && parts[0] == "Bearer") {
			c.JSON(http.StatusUnauthorized, gin.H{
				"code":    401,
				"message": "认证令牌格式错误",
			})
			c.Abort()
			return
		}

		claims, err := jwt.ParseToken(parts[1])
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{
				"code":    401,
				"message": "认证令牌无效",
			})
			c.Abort()
			return
		}
		fmt.Println("Auth OK, userID:", claims.UserID)
		// 将用户信息存入上下文
		c.Set("user_id", claims.UserID)
		c.Set("username", claims.Username)
		c.Next()
	}
}

// 👇 添加这个函数
// GetCurrentUserID 获取当前用户 ID (返回 int64)
func GetCurrentUserID(c *gin.Context) int64 {
	if userID, exists := c.Get("user_id"); exists {
		fmt.Printf("🛡️ [Debug] Context里存的值: %v, 类型: %T\n", userID, userID)
		if uid, ok := userID.(uint64); ok {
			return int64(uid) // uint64 -> int64
		}
		fmt.Println("🛡️ [Debug] ❌ 类型断言失败！它不是 uint64")
	} else {
		fmt.Println("🛡️ [Debug] ❌ Context 里找不到 user_id 这个 key")
	}
	return 0
}

// GetCurrentUsername 获取当前用户名
func GetCurrentUsername(c *gin.Context) string {
	if username, exists := c.Get("username"); exists {
		if name, ok := username.(string); ok {
			return name
		}
	}
	return ""
}
func OptionalAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.Next()
			return
		}

		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || parts[0] != "Bearer" {
			c.Next()
			return
		}

		claims, err := jwt.ParseToken(parts[1])
		if err != nil {
			c.Next()
			return
		}

		// Token 有效,存储用户信息
		c.Set("user_id", claims.UserID)
		c.Set("username", claims.Username)
		c.Next()
	}
}
