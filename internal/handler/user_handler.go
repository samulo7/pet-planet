package handler

import (
	"context"
	"fmt"
	"net/http"
	"pet-planet/internal/middleware"
	"pet-planet/internal/pkg/jwt"

	"pet-planet/internal/pkg/redis"
	"pet-planet/internal/pkg/upload"
	"pet-planet/internal/service"
	"strconv"

	"github.com/gin-gonic/gin"
)

type UserHandler struct {
	userService *service.UserService
	uploader    *upload.OSSUploader
}

func NewUserHandler(userService *service.UserService, uploader *upload.OSSUploader) *UserHandler {
	return &UserHandler{
		userService: userService,
		uploader:    uploader,
	}
}

// 注册请求
type RegisterRequest struct {
	Username string `json:"username" binding:"required,min=3,max=20"`
	Email    string `json:"email" binding:"omitempty,email"`
	Password string `json:"password" binding:"required,min=6"`
	Phone    string `json:"phone,omitempty"`
}

// 登录请求
type LoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// 注册
func (h *UserHandler) Register(c *gin.Context) {
	var req RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, gin.H{
			"code":    400,
			"message": "参数错误: " + err.Error(),
		})
		return
	}

	user, err := h.userService.Register(req.Username, req.Email, req.Password, req.Phone)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"code":    400,
			"message": err.Error(),
		})
		return
	}

	// 生成 Token
	token, err := jwt.GenerateToken(user.ID, user.Username)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"code":    500,
			"message": "生成 Token 失败",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "注册成功",
		"data": gin.H{
			"user":  user,
			"token": token,
		},
	})
}

// 登录
func (h *UserHandler) Login(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, gin.H{
			"code":    400,
			"message": "参数错误: " + err.Error(),
		})
		return
	}

	user, err := h.userService.Login(req.Username, req.Password)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"code":    401,
			"message": err.Error(),
		})
		return
	}

	// 生成 Token
	token, err := jwt.GenerateToken(user.ID, user.Username)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"code":    500,
			"message": "生成 Token 失败",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "登录成功",
		"data": gin.H{
			"user":  user,
			"token": token,
		},
	})
}

// 获取当前用户信息（需要认证）
func (h *UserHandler) GetCurrentUser(c *gin.Context) {
	// 从上下文获取用户 ID（由中间件设置）
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"code":    401,
			"message": "未认证",
		})
		return
	}

	user, err := h.userService.GetByID(userID.(uint64))
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"code":    404,
			"message": "用户不存在",
		})
		return
	}
	// ===== 新增：从 Redis 获取实时的粉丝数和关注数 =====
	ctx := context.Background()

	// 粉丝数
	followerCountKey := fmt.Sprintf("count:follower:user:%d", user.ID)
	followerCount, _ := redis.Client.Get(ctx, followerCountKey).Int()
	user.FollowerCount = followerCount

	// 关注数
	followingCountKey := fmt.Sprintf("count:following:user:%d", user.ID)
	followingCount, _ := redis.Client.Get(ctx, followingCountKey).Int()
	user.FollowingCount = followingCount
	// ===== 新增：实时统计视频数 =====
	stats, err := h.userService.GetUserStats(userID.(uint64))
	if err == nil {
		user.VideoCount = stats.VideoCount // 从 stats 获取实时的视频数
	}
	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "success",
		"data":    user,
	})
}

// 获取用户主页(公开信息)
// GET /users/:id
func (h *UserHandler) GetUserProfile(c *gin.Context) {
	userID, err := strconv.ParseInt(c.Param("id"), 10, 64)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "无效的用户ID",
		})
		return
	}

	profile, err := h.userService.GetUserProfile(uint64(userID))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"code":    404,
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "success",
		"data":    profile,
	})
}

// 更新个人资料
// PUT /users/me
func (h *UserHandler) UpdateProfile(c *gin.Context) {
	userID := middleware.GetCurrentUserID(c)

	var req service.UpdateProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "参数错误: " + err.Error(),
		})
		return
	}

	if err := h.userService.UpdateProfile(uint64(userID), req); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "更新成功",
	})
}

// 上传头像
// POST /users/me/avatar
func (h *UserHandler) UploadAvatar(c *gin.Context) {
	userID := middleware.GetCurrentUserID(c)

	// 1. 获取上传的文件
	file, err := c.FormFile("avatar")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "请选择要上传的文件",
		})
		return
	}

	// 2. 验证文件大小 (例如限制为 5MB)
	const maxSize = 5 << 20 // 5MB
	if file.Size > maxSize {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "文件大小不能超过 5MB",
		})
		return
	}

	// 3. 打开文件
	f, err := file.Open()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": "文件打开失败",
		})
		return
	}
	defer f.Close()

	// 4. 获取当前用户信息（用于删除旧头像）
	user, err := h.userService.GetByID(uint64(userID))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": "获取用户信息失败",
		})
		return
	}

	// 5. 上传新头像到 OSS
	avatarURL, err := h.uploader.UploadAvatar(f, file.Filename, int64(userID))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": "上传失败: " + err.Error(),
		})
		return
	}

	// 6. 更新用户头像
	if err := h.userService.UpdateProfile(uint64(userID), service.UpdateProfileRequest{
		Avatar: &avatarURL,
	}); err != nil {
		// 如果更新失败，删除刚上传的文件
		_ = h.uploader.DeleteAvatarByURL(avatarURL)
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": "更新头像失败",
		})
		return
	}

	// 7. 删除旧头像（如果存在且不是默认头像）
	if user.Avatar != "" && user.Avatar != avatarURL {
		// 异步删除旧头像，不影响响应
		go func(oldAvatar string) {
			_ = h.uploader.DeleteAvatarByURL(oldAvatar)
		}(user.Avatar)
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "上传成功",
		"data": gin.H{
			"avatar_url": avatarURL,
		},
	})
}

// 手动触发信誉度更新(开发用,生产环境应该是定时任务)
// POST /users/me/reputation/refresh
func (h *UserHandler) RefreshReputation(c *gin.Context) {
	userID := middleware.GetCurrentUserID(c)

	if err := h.userService.UpdateUserReputation(userID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": "更新信誉度失败",
		})
		return
	}

	// 获取更新后的信誉度
	stats, _ := h.userService.GetUserStats(uint64(userID))

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "信誉度更新成功",
		"data": gin.H{
			"reputation_score": stats.ReputationScore,
		},
	})
}
