package repository

import (
	"pet-planet/internal/model"

	"gorm.io/gorm"
)

type DanmuRepository struct {
	db *gorm.DB
}

func NewDanmuRepository(db *gorm.DB) *DanmuRepository {
	return &DanmuRepository{db: db}
}

// 创建弹幕
func (r *DanmuRepository) Create(danmu *model.Danmu) error {
	return r.db.Create(danmu).Error
}

// 获取视频弹幕列表
func (r *DanmuRepository) GetByVideoID(videoID int64) ([]model.Danmu, error) {
	var danmus []model.Danmu
	err := r.db.Where("video_id = ?", videoID).
		Preload("User", func(db *gorm.DB) *gorm.DB {
			return db.Select("id", "username", "nickname", "avatar")
		}).
		Order("time_point ASC").
		Find(&danmus).Error
	return danmus, err
}

// 获取指定时间段的弹幕
func (r *DanmuRepository) GetByTimeRange(videoID int64, startTime, endTime float64) ([]model.Danmu, error) {
	var danmus []model.Danmu
	err := r.db.Where("video_id = ? AND time_point >= ? AND time_point <= ?",
		videoID, startTime, endTime).
		Preload("User").
		Order("time_point ASC").
		Find(&danmus).Error
	return danmus, err
}

// 统计弹幕数
func (r *DanmuRepository) CountByVideoID(videoID int64) (int64, error) {
	var count int64
	err := r.db.Model(&model.Danmu{}).Where("video_id = ?", videoID).Count(&count).Error
	return count, err
}
