package repository

import (
	"context"
	"fmt"
	"pet-planet/internal/model"
	"pet-planet/internal/pkg/redis"

	"gorm.io/gorm"
)

type UserRepository struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) *UserRepository {
	return &UserRepository{db: db}
}

// 根据用户名查询
func (r *UserRepository) FindByUsername(username string) (*model.User, error) {
	var user model.User
	err := r.db.Where("username = ?", username).First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// 根据邮箱查询
func (r *UserRepository) FindByEmail(email string) (*model.User, error) {
	var user model.User
	err := r.db.Where("email = ?", email).First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// 根据 ID 获取用户(公开信息)
func (r *UserRepository) GetByID(id uint64) (*model.User, error) {
	var user model.User
	err := r.db.Select("id", "username", "nickname", "avatar", "bio", "gender",
		"follower_count", "following_count", "video_count",
		"experience_count", "reputation_score", "created_at").
		First(&user, id).Error
	return &user, err
}

// 根据 ID 获取用户(完整信息,包括敏感字段)
func (r *UserRepository) FindByID(id uint64) (*model.User, error) {
	var user model.User
	err := r.db.First(&user, id).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// 更新用户资料
func (r *UserRepository) UpdateProfile(user *model.User) error {
	return r.db.Model(user).Updates(map[string]interface{}{
		"nickname": user.Nickname,
		"bio":      user.Bio,
		"gender":   user.Gender,
		"avatar":   user.Avatar,
	}).Error
}

// 创建用户
func (r *UserRepository) Create(user *model.User) error {
	return r.db.Create(user).Error
}

// 更新用户
func (r *UserRepository) Update(user *model.User) error {
	return r.db.Save(user).Error
}

// internal/repository/user_repo.go (新增方法)

// 更新用户信誉度
func (r *UserRepository) UpdateReputation(userID int64, score int) error {
	return r.db.Model(&model.User{}).
		Where("id = ?", userID).
		Update("reputation_score", score).Error
}

// 增加订单验证数
func (r *UserRepository) IncrementVerifiedOrderCount(userID int64) error {
	return r.db.Model(&model.User{}).
		Where("id = ?", userID).
		UpdateColumn("verified_order_count", gorm.Expr("verified_order_count + ?", 1)).Error
}

// 获取粉丝列表
func (r *UserRepository) GetFollowers(userID int64, page, pageSize int) ([]model.User, int64, error) {
	var users []model.User
	var total int64
	// 子查询获取粉丝ID列表
	subQuery := r.db.Model(&model.UserFollow{}).
		Select("follower_id").
		Where("followee_id = ?", userID)

	// 统计总数
	r.db.Model(&model.User{}).Where("id IN (?)", subQuery).Count(&total)

	// 分页查询
	offset := (page - 1) * pageSize
	err := r.db.Select("id", "username", "nickname", "avatar", "bio", "reputation_score").
		Where("id IN (?)", subQuery).
		Offset(offset).Limit(pageSize).
		Find(&users).Error

	return users, total, err
}

// 获取关注列表
func (r *UserRepository) GetFollowing(userID int64, page, pageSize int) ([]model.User, int64, error) {
	var users []model.User
	var total int64

	// 子查询获取关注ID列表
	subQuery := r.db.Model(&model.UserFollow{}).
		Select("followee_id").
		Where("follower_id = ?", userID)

	// 统计总数
	r.db.Model(&model.User{}).Where("id IN (?)", subQuery).Count(&total)

	// 分页查询
	offset := (page - 1) * pageSize
	err := r.db.Select("id", "username", "nickname", "avatar", "bio", "reputation_score").
		Where("id IN (?)", subQuery).
		Offset(offset).Limit(pageSize).
		Find(&users).Error

	return users, total, err
}

// 获取用户统计数据
func (r *UserRepository) GetUserStats(userID uint64) (*UserStats, error) {
	var stats UserStats

	// 获取用户基本信息
	var user model.User
	if err := r.db.First(&user, userID).Error; err != nil {
		return nil, err
	}

	stats.FollowerCount = user.FollowerCount
	stats.FollowingCount = user.FollowingCount
	// stats.VideoCount = user.VideoCount
	stats.ExperienceCount = user.ExperienceCount
	stats.ReputationScore = user.ReputationScore
	stats.VerifiedOrderCount = user.VerifiedOrderCount

	// ✅ 改为实时统计视频表
	var videoCount int64
	r.db.Model(&model.Video{}).
		Where("user_id = ? AND status = ?", userID, 1).
		Count(&videoCount)
	stats.VideoCount = int(videoCount)

	// 其他字段也改为从 Redis 或实时统计
	ctx := context.Background()

	// 粉丝数 - Redis
	followerCountKey := fmt.Sprintf("count:follower:user:%d", userID)
	followerCount, _ := redis.Client.Get(ctx, followerCountKey).Int()
	stats.FollowerCount = followerCount

	// 关注数 - Redis
	followingCountKey := fmt.Sprintf("count:following:user:%d", userID)
	followingCount, _ := redis.Client.Get(ctx, followingCountKey).Int()
	stats.FollowingCount = followingCount

	// 其他字段保持不变...
	stats.ExperienceCount = user.ExperienceCount
	stats.ReputationScore = user.ReputationScore
	stats.VerifiedOrderCount = user.VerifiedOrderCount
	// 统计总点赞数(视频 + 图片)
	var videoLikes int64
	r.db.Model(&model.Video{}).
		Where("user_id = ?", userID).
		Select("COALESCE(SUM(like_count), 0)").
		Scan(&videoLikes)

	var imageLikes int64
	r.db.Model(&model.Image{}).
		Where("user_id = ?", userID).
		Select("COALESCE(SUM(like_count), 0)").
		Scan(&imageLikes)

	stats.TotalLikes = int(videoLikes + imageLikes)

	// 统计总浏览量
	var videoViews int64
	r.db.Model(&model.Video{}).
		Where("user_id = ?", userID).
		Select("COALESCE(SUM(view_count), 0)").
		Scan(&videoViews)

	var imageViews int64
	r.db.Model(&model.Image{}).
		Where("user_id = ?", userID).
		Select("COALESCE(SUM(view_count), 0)").
		Scan(&imageViews)

	stats.TotalViews = int(videoViews + imageViews)

	return &stats, nil
}

// 增加经验帖数量
func (r *UserRepository) IncrementExperienceCount(userID uint64) error {
	return r.db.Model(&model.User{}).
		Where("id = ?", userID).
		UpdateColumn("experience_count", gorm.Expr("experience_count + ?", 1)).Error
}

// 减少经验帖数量
func (r *UserRepository) DecrementExperienceCount(userID uint64) error {
	return r.db.Model(&model.User{}).
		Where("id = ?", userID).
		UpdateColumn("experience_count", gorm.Expr("experience_count - ?", 1)).Error
}

// 根据用户ID统计视频数量
func (r *VideoRepository) CountByUserID(userID uint64) (int64, error) {
	var count int64
	err := r.db.Model(&model.Video{}).
		Where("user_id = ? AND status = ?", userID, 1).
		Count(&count).Error
	return count, err
}

type UserStats struct {
	FollowerCount      int `json:"follower_count"`
	FollowingCount     int `json:"following_count"`
	VideoCount         int `json:"video_count"`
	ExperienceCount    int `json:"experience_count"`
	ReputationScore    int `json:"reputation_score"`
	VerifiedOrderCount int `json:"verified_order_count"`
	TotalLikes         int `json:"total_likes"`
	TotalViews         int `json:"total_views"`
}
