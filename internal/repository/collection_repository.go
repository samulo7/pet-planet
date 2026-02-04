package repository

import (
	"pet-planet/internal/model"

	"gorm.io/gorm"
)

type CollectionRepository struct {
	db *gorm.DB
}

func NewCollectionRepository(db *gorm.DB) *CollectionRepository {
	return &CollectionRepository{db: db}
}

// 收藏
func (r *CollectionRepository) Create(collection *model.Collection) error {
	return r.db.Create(collection).Error
}

// 取消收藏
func (r *CollectionRepository) Delete(userID uint64, targetType int8, targetID int64) error {
	return r.db.Where("user_id = ? AND target_type = ? AND target_id = ?", userID, targetType, targetID).
		Delete(&model.Collection{}).Error
}

// 是否已收藏
func (r *CollectionRepository) IsCollected(userID uint64, targetType int8, targetID int64) (bool, error) {
	var count int64
	err := r.db.Model(&model.Collection{}).
		Where("user_id = ? AND target_type = ? AND target_id = ?", userID, targetType, targetID).
		Count(&count).Error
	return count > 0, err
}

// 获取目标收藏数
func (r *CollectionRepository) CountByTarget(targetType int8, targetID int64) (int64, error) {
	var count int64
	err := r.db.Model(&model.Collection{}).
		Where("target_type = ? AND target_id = ?", targetType, targetID).
		Count(&count).Error
	return count, err
}

// 获取用户的收藏列表(视频)
func (r *CollectionRepository) ListUserVideos(userID uint64, page, pageSize int) ([]*model.Video, int64, error) {
	var videos []*model.Video
	var total int64

	// 子查询:获取用户收藏的视频ID
	subQuery := r.db.Model(&model.Collection{}).
		Select("target_id").
		Where("user_id = ? AND target_type = ?", userID, model.CollectionTargetTypeVideo)

	// 统计总数
	if err := r.db.Model(&model.Video{}).
		Where("id IN (?)", subQuery).
		Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 分页查询
	offset := (page - 1) * pageSize
	err := r.db.Model(&model.Video{}).
		Where("id IN (?)", subQuery).
		Preload("User").
		Order("created_at DESC").
		Offset(offset).
		Limit(pageSize).
		Find(&videos).Error

	return videos, total, err
}
