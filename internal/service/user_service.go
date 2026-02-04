package service

import (
	"context"
	"errors"
	"pet-planet/internal/model"
	"pet-planet/internal/pkg/redis"
	"pet-planet/internal/repository"

	"fmt"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type UserService struct {
	userRepo          *repository.UserRepository
	videoRepo         *repository.VideoRepository
	imageRepo         *repository.ImageRepository
	reputationService *ReputationService
}

func NewUserService(
	userRepo *repository.UserRepository,
	videoRepo *repository.VideoRepository,
	imageRepo *repository.ImageRepository,
	reputationService *ReputationService,
) *UserService {
	return &UserService{
		userRepo:          userRepo,
		videoRepo:         videoRepo,
		imageRepo:         imageRepo,
		reputationService: reputationService,
	}
}

// 注册
func (s *UserService) Register(username, email, password, phone string) (*model.User, error) {
	// 检查用户名是否已存在
	existUser, err := s.userRepo.FindByUsername(username)
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}
	if existUser != nil {
		return nil, errors.New("用户名已存在")
	}

	// 检查邮箱是否已存在（如果提供了邮箱）
	if email != "" {
		existUser, err = s.userRepo.FindByEmail(email)
		if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, err
		}
		if existUser != nil {
			return nil, errors.New("邮箱已被使用")
		}
	}

	// 密码加密
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	// 创建用户
	user := &model.User{
		Username:     username,
		Email:        email,
		Phone:        phone,
		PasswordHash: string(hashedPassword),
		Nickname:     username, // 默认昵称等于用户名
	}

	if err := s.userRepo.Create(user); err != nil {
		return nil, err
	}
	// ===== 新增：初始化 Redis 计数 =====
	ctx := context.Background()
	followerCountKey := fmt.Sprintf("count:follower:user:%d", user.ID)
	followingCountKey := fmt.Sprintf("count:following:user:%d", user.ID)

	redis.Client.Set(ctx, followerCountKey, "0", 0)
	redis.Client.Set(ctx, followingCountKey, "0", 0)
	return user, nil
}

// 登录
func (s *UserService) Login(username, password string) (*model.User, error) {
	// 查询用户
	user, err := s.userRepo.FindByUsername(username)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("用户名或密码错误")
		}
		return nil, err
	}

	// 验证密码
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
		return nil, errors.New("用户名或密码错误")
	}

	// 检查用户状态
	if user.Status != 1 {
		return nil, errors.New("账号已被封禁")
	}

	return user, nil
}

// 根据 ID 获取用户
func (s *UserService) GetByID(id uint64) (*model.User, error) {
	return s.userRepo.FindByID(id)
}

// 获取用户主页(公开信息)
func (s *UserService) GetUserProfile(userID uint64) (*UserProfileResponse, error) {
	// 获取用户基本信息
	user, err := s.userRepo.GetByID(userID)
	if err != nil {
		return nil, fmt.Errorf("用户不存在")
	}

	// 获取统计数据
	stats, err := s.userRepo.GetUserStats(userID)
	if err != nil {
		return nil, err
	}
	videoCount, err := s.videoRepo.CountByUserID(userID)
	if err != nil {
		return nil, err
	}
	user.VideoCount = int(videoCount)
	stats.VideoCount = int(videoCount)

	// 获取最近的视频(6个)
	videos, _, _ := s.videoRepo.FindByUserID(userID, 1, 6)

	// 获取最近的图片(6个)
	images, _, _ := s.imageRepo.FindByUserID(userID, 1, 6)

	return &UserProfileResponse{
		User:         user,
		Stats:        stats,
		RecentVideos: videos,
		RecentImages: images,
		VideoCount:   videoCount,
	}, nil
}

// 获取当前用户完整信息
func (s *UserService) GetCurrentUserInfo(userID uint64) (*model.User, error) {
	user, err := s.userRepo.FindByID(userID)
	if err != nil {
		return nil, fmt.Errorf("用户不存在")
	}

	// 不返回密码
	user.PasswordHash = ""

	return user, nil
}

// 更新个人资料
func (s *UserService) UpdateProfile(userID uint64, req UpdateProfileRequest) error {
	user, err := s.userRepo.FindByID(userID)
	if err != nil {
		return fmt.Errorf("用户不存在")
	}

	// 更新字段
	if req.Nickname != "" {
		user.Nickname = req.Nickname
	}
	if req.Bio != "" {
		user.Bio = req.Bio
	}
	if req.Gender >= 0 && req.Gender <= 2 {
		user.Gender = req.Gender
	}
	if req.Avatar != nil && *req.Avatar != "" {
		user.Avatar = *req.Avatar
	}

	return s.userRepo.UpdateProfile(user)
}

// 获取用户统计数据
func (s *UserService) GetUserStats(userID uint64) (*repository.UserStats, error) {
	return s.userRepo.GetUserStats(userID)
}

// 更新用户信誉度
func (s *UserService) UpdateUserReputation(userID int64) error {
	return s.reputationService.UpdateUserReputation(userID)
}

// 获取粉丝列表
func (s *UserService) GetFollowers(userID int64, page, pageSize int) ([]model.User, int64, error) {
	return s.userRepo.GetFollowers(userID, page, pageSize)
}

// 获取关注列表
func (s *UserService) GetFollowing(userID int64, page, pageSize int) ([]model.User, int64, error) {
	return s.userRepo.GetFollowing(userID, page, pageSize)
}

// 响应结构体
type UserProfileResponse struct {
	User         *model.User           `json:"user"`
	Stats        *repository.UserStats `json:"stats"`
	VideoCount   int64                 `json:"video_count"`
	RecentVideos []*model.Video        `json:"recent_videos"`
	RecentImages []*model.Image        `json:"recent_images"`
}

type UpdateProfileRequest struct {
	Nickname string  `json:"nickname"`
	Bio      string  `json:"bio"`
	Gender   int8    `json:"gender" binding:"omitempty,min=0,max=2"`
	Avatar   *string `json:"avatar,omitempty"`
}
