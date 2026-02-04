package handler

import (
	"net/http"
	"strconv"

	"pet-planet/internal/service"

	"github.com/gin-gonic/gin"
)

type LikeHandler struct {
	likeService         *service.LikeService
	notificationService *service.NotificationService // 新增
	videoService        *service.VideoService        // 新增
	imageService        *service.ImageService
	commentService      *service.CommentService
}

func NewLikeHandler(
	likeService *service.LikeService,
	notificationService *service.NotificationService,
	videoService *service.VideoService,
	imageService *service.ImageService, // 新增
	commentService *service.CommentService,
) *LikeHandler {
	return &LikeHandler{
		likeService:         likeService,
		notificationService: notificationService,
		videoService:        videoService,
		imageService:        imageService, // 新增
		commentService:      commentService,
	}
}

// 点赞/取消点赞
func (h *LikeHandler) ToggleLike(c *gin.Context) {
	// 获取视频ID
	videoIDStr := c.Param("id")
	videoID, err := strconv.ParseUint(videoIDStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的视频ID"})
		return
	}

	// fmt.Println("=== Debug Context ===")
	// fmt.Printf("Keys in context: %+v\n", c.Keys)

	// userIDValue, exists := c.Get("userID")
	// fmt.Printf("userID exists: %v\n", exists)
	// fmt.Printf("userID type: %T\n", userIDValue)
	// fmt.Printf("userID value: %v\n", userIDValue)
	// fmt.Println("===================")
	// 获取当前用户ID(从JWT中间件获取)
	//userID, exists := c.Get("userID")
	userID, err := GetUserID(c)

	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}

	isLiked, err := h.likeService.ToggleLike(userID, videoID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	// ⭐ 新增：点赞成功后发送通知
	if isLiked {
		// 获取视频信息，找到作者
		video, err := h.videoService.GetByID(videoID)
		if err == nil && video != nil {
			// 发送点赞通知
			h.notificationService.CreateLikeNotification(userID, video.UserID, videoID, "video")
		}
	}
	message := "点赞成功"
	if !isLiked {
		message = "取消点赞"
	}

	c.JSON(http.StatusOK, gin.H{
		"message":  message,
		"is_liked": isLiked,
	})
}

// 获取视频点赞数
func (h *LikeHandler) GetLikeCount(c *gin.Context) {
	videoIDStr := c.Param("id")
	videoID, err := strconv.ParseUint(videoIDStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的视频ID"})
		return
	}

	count, err := h.likeService.GetLikeCount(videoID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"video_id":   videoID,
		"like_count": count,
	})
}

// 检查是否点赞视频
func (h *LikeHandler) CheckLiked(c *gin.Context) {
	videoIDStr := c.Param("id")
	videoID, err := strconv.ParseUint(videoIDStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的视频ID"})
		return
	}

	userID, err := GetUserID(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}

	isLiked, err := h.likeService.IsLiked(userID, videoID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"video_id": videoID,
		"is_liked": isLiked,
	})
}

// 检查是否点赞图片
func (h *LikeHandler) CheckImageLiked(c *gin.Context) {
	imageIDStr := c.Param("id")
	imageID, err := strconv.ParseUint(imageIDStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的图片ID"})
		return
	}

	userID, err := GetUserID(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}

	isLiked, err := h.likeService.IsImageLiked(userID, imageID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"image_id": imageID,
		"is_liked": isLiked,
	})
}

// 图片点赞/取消点赞
func (h *LikeHandler) ToggleImageLike(c *gin.Context) {
	imageIDStr := c.Param("id")
	imageID, err := strconv.ParseUint(imageIDStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的图片ID"})
		return
	}

	userID, err := GetUserID(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}

	isLiked, err := h.likeService.ToggleImageLike(userID, imageID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	// ⭐ 新增：点赞成功后发送通知
	if isLiked {
		image, err := h.imageService.GetByID(imageID)
		if err == nil && image != nil {
			h.notificationService.CreateLikeNotification(userID, image.UserID, imageID, "image")
		}
	}

	message := "点赞成功"
	if !isLiked {
		message = "取消点赞"
	}

	c.JSON(http.StatusOK, gin.H{
		"message":  message,
		"is_liked": isLiked,
	})
}

// 获取视频点赞数
func (h *LikeHandler) GetImageLikeCount(c *gin.Context) {
	imageIDStr := c.Param("id")
	imageID, err := strconv.ParseUint(imageIDStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的图片ID"})
		return
	}

	count, err := h.likeService.GetImageLikeCount(imageID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"image_id":   imageID,
		"like_count": count,
	})
}

// 评论点赞/取消点赞
func (h *LikeHandler) ToggleCommentLike(c *gin.Context) {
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

	isLiked, err := h.likeService.ToggleCommentLike(userID, commentID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	// ⭐ 4. 新增：点赞成功后发送通知 (模仿你视频点赞的逻辑)
	if isLiked {
		// 需要查出这条评论属于谁
		comment, err := h.commentService.FindByID(commentID)
		if err == nil && comment != nil {
			// 防止自己给自己点赞发通知
			if comment.UserID != userID {
				h.notificationService.CreateLikeNotification(userID, comment.UserID, commentID, "comment")
			}
		}
	}
	message := "点赞成功"
	if !isLiked {
		message = "取消点赞"
	}

	c.JSON(http.StatusOK, gin.H{
		"message":  message,
		"is_liked": isLiked,
	})
}

// 获取评论点赞数
func (h *LikeHandler) GetCommentLikeCount(c *gin.Context) {
	commentIDStr := c.Param("id")
	commentID, err := strconv.ParseUint(commentIDStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的评论ID"})
		return
	}

	count, err := h.likeService.GetCommentLikeCount(commentID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"comment_id": commentID,
		"like_count": count,
	})
}
