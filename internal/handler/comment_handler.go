package handler

import (
	"fmt"
	"net/http"
	"strconv"

	"pet-planet/internal/model"
	"pet-planet/internal/service"

	"pet-planet/internal/middleware"

	"github.com/gin-gonic/gin"
)

type CommentHandler struct {
	commentService      *service.CommentService
	notificationService *service.NotificationService // ⭐ 新增
	videoService        *service.VideoService        // ⭐ 新增
	imageService        *service.ImageService        // ⭐ 新增
	likeService         *service.LikeService
}

func NewCommentHandler(
	commentService *service.CommentService,
	notificationService *service.NotificationService, // ⭐ 新增
	videoService *service.VideoService, // ⭐ 新增
	imageService *service.ImageService, // ⭐ 新增
	likeService *service.LikeService,
) *CommentHandler {
	return &CommentHandler{
		commentService:      commentService,
		notificationService: notificationService, // ⭐ 新增
		videoService:        videoService,        // ⭐ 新增
		imageService:        imageService,        // ⭐ 新增
		likeService:         likeService,
	}
}

// 发布评论请求体
type CreateCommentRequest struct {
	TargetType int8    `json:"target_type" binding:"required,min=1,max=3"` // 1视频,2图像,3经验帖
	TargetID   int64   `json:"target_id" binding:"required,min=1"`
	Content    string  `json:"content" binding:"required,max=500"`
	ParentID   *uint64 `json:"parent_id"` // 可选,回复评论时使用
}

// 发布评论
func (h *CommentHandler) Create(c *gin.Context) {
	var req CreateCommentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "参数错误: " + err.Error()})
		return
	}

	// 获取当前用户ID
	userID, err := GetUserID(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}

	// 创建评论
	comment, err := h.commentService.Create(userID, req.TargetType, req.TargetID, req.Content, req.ParentID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	// ⭐⭐⭐ 新增：评论成功后发送通知 ⭐⭐⭐
	var targetUserID uint64
	var targetType string

	// 判断评论目标类型
	switch req.TargetType {
	case 1: // 视频
		video, err := h.videoService.GetByID(uint64(req.TargetID))
		if err == nil && video != nil {
			targetUserID = video.UserID
			targetType = "video"
		}
	case 2: // 图片
		image, err := h.imageService.GetByID(uint64(req.TargetID))
		if err == nil && image != nil {
			targetUserID = image.UserID
			targetType = "image"
		}
	case 3: // 经验帖（如果有的话）
		// TODO: 获取经验帖作者
		targetType = "experience"
	}

	// 如果是回复评论（有 ParentID）
	if req.ParentID != nil && *req.ParentID > 0 {
		parentComment, err := h.commentService.FindByID(*req.ParentID)
		if err == nil && parentComment != nil {
			targetUserID = parentComment.UserID
			targetType = "reply"
		}
	}

	// 发送通知（如果找到了目标用户）
	if targetUserID > 0 {
		h.notificationService.CreateCommentNotification(userID, targetUserID, comment.ID, targetType)
	}
	// ⭐⭐⭐ 通知逻辑结束 ⭐⭐⭐
	c.JSON(http.StatusOK, gin.H{
		"message": "评论成功",
		"data":    comment,
	})
}

// 删除评论
func (h *CommentHandler) Delete(c *gin.Context) {
	commentIDStr := c.Param("id")
	commentID, err := strconv.ParseUint(commentIDStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的评论ID"})
		return
	}

	userID, err := GetUserID(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}

	if err := h.commentService.Delete(commentID, userID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "删除成功"})
}

func (h *CommentHandler) ListByTarget(c *gin.Context) {
	fmt.Println("======== Context Keys Dump ========")
	for k, v := range c.Keys {
		fmt.Printf("Key: %s | Value: %v\n", k, v)
	}
	// 1. 获取当前用户 ID (由 OptionalAuth 中间件提供)
	// 如果是游客得到 0，登录用户得到真实 ID
	currentUserID := middleware.GetCurrentUserID(c)
	fmt.Printf("🔍 当前用户ID: %d\n", currentUserID)

	targetTypeStr := c.Query("target_type")
	targetIDStr := c.Query("target_id")
	targetType, _ := strconv.ParseInt(targetTypeStr, 10, 8)
	targetID, _ := strconv.ParseInt(targetIDStr, 10, 64)
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	// 2. 获取原始评论列表
	comments, total, err := h.commentService.ListByTarget(int8(targetType), targetID, page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// ⭐⭐ 核心修改开始：构建带 IsLiked 的返回结构 ⭐⭐

	// 定义一个临时的响应结构体，把 IsLiked 字段“外挂”上去
	type CommentResponse struct {
		*model.Comment
		IsLiked bool `json:"is_liked"`
	}

	// 准备点赞状态 Map
	likedMap := make(map[uint64]bool)

	// 只有登录用户才需要查点赞状态
	if currentUserID > 0 && len(comments) > 0 {
		// A. 收集 ID
		var commentIDs []uint64
		for _, comment := range comments {
			commentIDs = append(commentIDs, comment.ID)
		}

		// B. 批量查询 (建议使用 BatchCheckLiked 性能更好，或者用你代码里的循环查也行)

		likedMap, _ = h.likeService.BatchCheckLiked(uint64(currentUserID), model.LikeTargetTypeComment, commentIDs)

	}

	// C. 组装最终列表
	responseList := make([]CommentResponse, len(comments))
	for i, comment := range comments {
		isLiked := false
		if val, ok := likedMap[comment.ID]; ok {
			isLiked = val
		}

		responseList[i] = CommentResponse{
			Comment: comment,
			IsLiked: isLiked, // ✅ 终于有了！
		}

	}

	// 3. 返回 responseList 而不是 comments
	c.JSON(http.StatusOK, gin.H{
		"data": gin.H{
			"list":      responseList, // 👈 只有这里变了
			"total":     total,
			"page":      page,
			"page_size": pageSize,
		},
	})
}

// 获取评论的回复列表
func (h *CommentHandler) ListReplies(c *gin.Context) {
	parentIDStr := c.Param("id")
	parentID, err := strconv.ParseUint(parentIDStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的评论ID"})
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	replies, total, err := h.commentService.ListReplies(parentID, page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": gin.H{
			"list":      replies,
			"total":     total,
			"page":      page,
			"page_size": pageSize,
		},
	})
}

// 获取评论数
func (h *CommentHandler) GetCommentCount(c *gin.Context) {
	targetTypeStr := c.Query("target_type")
	targetIDStr := c.Query("target_id")

	targetType, err := strconv.ParseInt(targetTypeStr, 10, 8)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的目标类型"})
		return
	}

	targetID, err := strconv.ParseInt(targetIDStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的目标ID"})
		return
	}

	count, err := h.commentService.GetCommentCount(int8(targetType), targetID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"target_type":   targetType,
		"target_id":     targetID,
		"comment_count": count,
	})
}
