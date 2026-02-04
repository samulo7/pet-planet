package handler

import (
	"fmt"
	"net/http"
	"strconv"

	"pet-planet/internal/middleware"
	"pet-planet/internal/service"

	"github.com/gin-gonic/gin"
)

type VideoHandler struct {
	videoService *service.VideoService
	likeService  *service.LikeService // ✅ 新增
}

func NewVideoHandler(
	videoService *service.VideoService,
	likeService *service.LikeService, // ✅ 新增参数
) *VideoHandler {
	return &VideoHandler{
		videoService: videoService,
		likeService:  likeService,
	}

}

// 上传视频
func (h *VideoHandler) Upload(c *gin.Context) {
	userID := c.GetUint64("user_id")

	file, err := c.FormFile("video")
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"code":    400,
			"message": "请上传视频文件",
		})
		return
	}

	video, err := h.videoService.Upload(file, userID)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"code":    400,
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "上传成功",
		"data":    video,
	})
}

// 发布视频（设置标题描述）
func (h *VideoHandler) Publish(c *gin.Context) {
	userID := c.GetUint64("user_id")

	var req struct {
		ID          uint64 `json:"id" binding:"required"`
		Title       string `json:"title" binding:"required"`
		Description string `json:"description"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, gin.H{
			"code":    400,
			"message": "参数错误",
		})
		return
	}

	if err := h.videoService.Publish(req.ID, req.Title, req.Description, userID); err != nil {
		c.JSON(http.StatusOK, gin.H{
			"code":    400,
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "发布成功",
	})
}

// 获取视频列表
func (h *VideoHandler) List(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	videos, total, err := h.videoService.List(page, pageSize)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"code":    500,
			"message": "查询失败",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "success",
		"data": gin.H{
			"list":      videos,
			"total":     total,
			"page":      page,
			"page_size": pageSize,
		},
	})
}

// 获取视频详情
func (h *VideoHandler) GetDetail(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)

	video, err := h.videoService.GetByID(id)
	fmt.Printf("返回的粉丝数: %d\n", video.User.FollowerCount)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"code":    404,
			"message": err.Error(),
		})
		return
	}

	userID, err := GetUserID(c)
	if err == nil {
		video.IsLiked, _ = h.likeService.IsLiked(userID, id)
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "success",
		"data":    video,
	})
}

// 我的视频
func (h *VideoHandler) MyVideos(c *gin.Context) {
	userID := c.GetUint64("user_id")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	videos, total, err := h.videoService.MyVideos(userID, page, pageSize)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"code":    500,
			"message": "查询失败",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "success",
		"data": gin.H{
			"list":      videos,
			"total":     total,
			"page":      page,
			"page_size": pageSize,
		},
	})
}

// 删除视频
func (h *VideoHandler) Delete(c *gin.Context) {
	userID := c.GetUint64("user_id")
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)

	if err := h.videoService.Delete(id, userID); err != nil {
		c.JSON(http.StatusOK, gin.H{
			"code":    400,
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "删除成功",
	})
}

// internal/handler/video_handler.go (新增方法)

// 记录播放
// POST /videos/:id/view
func (h *VideoHandler) RecordView(c *gin.Context) {
	videoID, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	userID := middleware.GetCurrentUserID(c) // 未登录则为0

	var req struct {
		Duration  int  `json:"duration"`  // 观看时长(秒)
		Completed bool `json:"completed"` // 是否看完
	}

	c.ShouldBindJSON(&req)

	// 获取客户端信息
	ip := c.ClientIP()
	userAgent := c.GetHeader("User-Agent")
	if err := h.videoService.RecordView(videoID, userID, req.Duration, req.Completed, ip, userAgent); err != nil {
		c.JSON(http.StatusOK, gin.H{
			"code":    500,
			"message": "记录播放失败",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "播放记录成功",
	})

}

// 获取视频统计
// GET /videos/:id/stats
func (h *VideoHandler) GetStats(c *gin.Context) {
	videoID, _ := strconv.ParseInt(c.Param("id"), 10, 64)

	stats, err := h.videoService.GetStats(videoID)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"code":    500,
			"message": "获取统计数据失败",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "success",
		"data":    stats,
	})
}

// 获取用户统计信息(完整版)
// GET /users/:id/stats
func (h *UserHandler) GetUserStats(c *gin.Context) {
	userIDStr := c.Param("id")
	userID, err := strconv.ParseUint(userIDStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "无效的用户ID",
		})
		return
	}

	// 调用 userService 获取完整统计
	stats, err := h.userService.GetUserStats(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "success",
		"data":    stats,
	})
}
