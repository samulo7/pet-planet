package handler

import (
	"errors"

	"github.com/gin-gonic/gin"
)

// 从context获取user_id (统一封装)
func GetUserID(c *gin.Context) (uint64, error) {
	userIDValue, exists := c.Get("user_id") // 使用 user_id
	if !exists {
		return 0, errors.New("未登录")
	}

	switch v := userIDValue.(type) {
	case uint64:
		return v, nil
	case uint:
		return uint64(v), nil
	case int:
		return uint64(v), nil
	case float64:
		return uint64(v), nil
	default:
		return 0, errors.New("用户ID类型错误")
	}
}
