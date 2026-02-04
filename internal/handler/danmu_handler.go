// internal/handler/danmu_handler.go
package handler

import (
	"net/http"
	"strconv"

	"pet-planet/internal/middleware"
	"pet-planet/internal/service"

	"github.com/gin-gonic/gin"
)

type DanmuHandler struct {
	service *service.DanmuService
}

func NewDanmuHandler(service *service.DanmuService) *DanmuHandler {
	return &DanmuHandler{service: service}
}

// 获取弹幕列表
// GET /videos/:id/danmu
func (h *DanmuHandler) GetList(c *gin.Context) {
	videoID, _ := strconv.ParseInt(c.Param("id"), 10, 64)

	danmus, err := h.service.GetDanmuList(videoID)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"code":    500,
			"message": "获取弹幕失败",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "success",
		"data": gin.H{
			"list":  danmus,
			"total": len(danmus),
		},
	})
}

// 发送弹幕
// POST /videos/:id/danmu
func (h *DanmuHandler) Send(c *gin.Context) {
	videoID, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	userID := middleware.GetCurrentUserID(c)

	var req struct {
		Content   string  `json:"content" binding:"required,max=200"`
		TimePoint float64 `json:"time_point" binding:"required,min=0"`
		Color     string  `json:"color"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, gin.H{
			"code":    400,
			"message": "参数错误",
		})
		return
	}

	danmu, err := h.service.SendDanmu(videoID, userID, req.Content, req.TimePoint, req.Color)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"code":    500,
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "success",
		"data":    danmu,
	})
}
