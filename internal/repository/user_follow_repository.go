package repository

import (
	"pet-planet/internal/model"

	"gorm.io/gorm"
)

type UserFollowRepository struct {
	db *gorm.DB
}

func NewUserFollowRepository(db *gorm.DB) *UserFollowRepository {
	return &UserFollowRepository{db: db}
}

// 关注
func (r *UserFollowRepository) Create(follow *model.UserFollow) error {
	return r.db.Create(follow).Error
}

// 取消关注
func (r *UserFollowRepository) Delete(followerID, followeeID uint64) error {
	return r.db.Where("follower_id = ? AND followee_id = ?", followerID, followeeID).
		Delete(&model.UserFollow{}).Error
}

// 是否已关注
func (r *UserFollowRepository) IsFollowing(followerID, followeeID uint64) (bool, error) {
	var count int64
	err := r.db.Model(&model.UserFollow{}).
		Where("follower_id = ? AND followee_id = ?", followerID, followeeID).
		Count(&count).Error
	return count > 0, err
}

// 获取关注列表(我关注的人)
func (r *UserFollowRepository) ListFollowing(userID uint64, page, pageSize int) ([]*model.User, int64, error) {
	var users []*model.User
	var total int64

	// 子查询:获取我关注的用户ID
	subQuery := r.db.Model(&model.UserFollow{}).
		Select("followee_id").
		Where("follower_id = ?", userID)

	// 统计总数
	if err := r.db.Model(&model.User{}).
		Where("id IN (?)", subQuery).
		Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 分页查询
	offset := (page - 1) * pageSize
	err := r.db.Model(&model.User{}).
		Where("id IN (?)", subQuery).
		Offset(offset).
		Limit(pageSize).
		Find(&users).Error

	return users, total, err
}

// 获取粉丝列表(关注我的人)
func (r *UserFollowRepository) ListFollowers(userID uint64, page, pageSize int) ([]*model.User, int64, error) {
	var users []*model.User
	var total int64

	// 子查询:获取关注我的用户ID
	subQuery := r.db.Model(&model.UserFollow{}).
		Select("follower_id").
		Where("followee_id = ?", userID)

	// 统计总数
	if err := r.db.Model(&model.User{}).
		Where("id IN (?)", subQuery).
		Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 分页查询
	offset := (page - 1) * pageSize
	err := r.db.Model(&model.User{}).
		Where("id IN (?)", subQuery).
		Offset(offset).
		Limit(pageSize).
		Find(&users).Error

	return users, total, err
}

// 统计关注数
func (r *UserFollowRepository) CountFollowing(userID uint64) (int64, error) {
	var count int64
	err := r.db.Model(&model.UserFollow{}).
		Where("follower_id = ?", userID).
		Count(&count).Error
	return count, err
}

// 统计粉丝数
func (r *UserFollowRepository) CountFollowers(userID uint64) (int64, error) {
	var count int64
	err := r.db.Model(&model.UserFollow{}).
		Where("followee_id = ?", userID).
		Count(&count).Error
	return count, err
}

// 批量检查关注状态(用于列表页)
func (r *UserFollowRepository) BatchCheckFollowing(followerID uint64, followeeIDs []uint64) (map[uint64]bool, error) {
	var follows []model.UserFollow
	err := r.db.Model(&model.UserFollow{}).
		Select("followee_id").
		Where("follower_id = ? AND followee_id IN ?", followerID, followeeIDs).
		Find(&follows).Error
	if err != nil {
		return nil, err
	}

	result := make(map[uint64]bool)
	for _, followeeID := range followeeIDs {
		result[followeeID] = false
	}
	for _, follow := range follows {
		result[follow.FolloweeID] = true
	}

	return result, nil
}
