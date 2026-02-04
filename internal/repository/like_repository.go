package repository

import (
	"pet-planet/internal/model"

	"gorm.io/gorm"
)

type LikeRepository struct {
	db *gorm.DB
}

func NewLikeRepository(db *gorm.DB) *LikeRepository {
	return &LikeRepository{db: db}
}

// 点赞
func (r *LikeRepository) Create(like *model.Like) error {
	return r.db.Create(like).Error
}

// 取消点赞
func (r *LikeRepository) Delete(userID uint64, targetType int8, targetID int64) error {
	return r.db.Where("user_id = ? AND target_type = ? AND target_id = ?", userID, targetType, targetID).
		Delete(&model.Like{}).Error
}

// 是否已点赞
func (r *LikeRepository) IsLiked(userID uint64, targetType int8, targetID int64) (bool, error) {
	var count int64
	err := r.db.Model(&model.Like{}).
		Where("user_id = ? AND target_type = ? AND target_id = ?", userID, targetType, targetID).
		Count(&count).Error
	return count > 0, err
}

// 获取目标点赞数
func (r *LikeRepository) CountByTarget(targetType int8, targetID int64) (int64, error) {
	var count int64
	err := r.db.Model(&model.Like{}).
		Where("target_type = ? AND target_id = ?", targetType, targetID).
		Count(&count).Error
	return count, err
}

func (r *LikeRepository) GetLikedTargetIDs(userID uint64, targetType int8, targetIDs []uint64) ([]int64, error) {
	var likedIDs []int64

	// 使用 GORM 的 Where IN 查询
	err := r.db.Model(&model.Like{}).
		Where("user_id = ? AND target_type = ? AND target_id IN ?", userID, targetType, targetIDs).
		Pluck("target_id", &likedIDs).Error

	return likedIDs, err
}
