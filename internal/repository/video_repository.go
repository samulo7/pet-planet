package repository

import (
	"pet-planet/internal/model"

	"gorm.io/gorm"
)

type VideoRepository struct {
	db *gorm.DB
}

func NewVideoRepository(db *gorm.DB) *VideoRepository {
	return &VideoRepository{db: db}
}

// 创建视频
func (r *VideoRepository) Create(video *model.Video) error {
	return r.db.Create(video).Error
}

// 更新视频
func (r *VideoRepository) Update(video *model.Video) error {
	return r.db.Save(video).Error
}

// 根据 ID 查询
func (r *VideoRepository) FindByID(id uint64) (*model.Video, error) {
	var video model.Video
	err := r.db.Preload("User").First(&video, id).Error
	if err != nil {
		return nil, err
	}
	return &video, nil
}

// 分页查询
func (r *VideoRepository) List(page, pageSize int) ([]*model.Video, int64, error) {
	var videos []*model.Video
	var total int64

	offset := (page - 1) * pageSize

	// 查询总数
	r.db.Model(&model.Video{}).Where("status = ?", 1).Count(&total)

	// 查询列表
	err := r.db.Preload("User").
		Where("status = ?", 1).
		Order("created_at DESC").
		Offset(offset).
		Limit(pageSize).
		Find(&videos).Error

	return videos, total, err
}

// 根据用户 ID 查询
func (r *VideoRepository) FindByUserID(userID uint64, page, pageSize int) ([]*model.Video, int64, error) {
	var videos []*model.Video
	var total int64

	offset := (page - 1) * pageSize

	r.db.Model(&model.Video{}).Where("user_id = ? AND status = ?", userID, 1).Count(&total)

	err := r.db.Where("user_id = ? AND status = ?", userID, 1).
		Order("created_at DESC").
		Offset(offset).
		Limit(pageSize).
		Find(&videos).Error

	return videos, total, err
}

// 删除视频
func (r *VideoRepository) Delete(id uint64) error {
	return r.db.Model(&model.Video{}).Where("id = ?", id).Update("status", 3).Error
}

// 增加播放量
func (r *VideoRepository) IncrementViewCount(id uint64) error {
	return r.db.Model(&model.Video{}).Where("id = ?", id).UpdateColumn("view_count", gorm.Expr("view_count + 1")).Error
}

// internal/repository/video_repo.go (新增方法)

// 增加播放量
// func (r *VideoRepository) IncrementViewCount(videoID int64) error {
//     return r.db.Model(&model.Video{}).
//         Where("id = ?", videoID).
//         UpdateColumn("view_count", gorm.Expr("view_count + ?", 1)).Error
// }

// 记录播放历史(可选)
func (r *VideoRepository) CreateViewRecord(view *model.VideoView) error {
	return r.db.Create(view).Error
}

// 获取视频统计信息
func (r *VideoRepository) GetStats(videoID int64) (*VideoStats, error) {
	var video model.Video
	err := r.db.Select("view_count", "like_count", "comment_count", "collect_count").
		Where("id = ?", videoID).First(&video).Error
	if err != nil {
		return nil, err
	}

	return &VideoStats{
		ViewCount:    video.ViewCount,
		LikeCount:    video.LikeCount,
		CommentCount: video.CommentCount,
		CollectCount: video.CollectCount,
	}, nil
}

type VideoStats struct {
	ViewCount    int `json:"view_count"`
	LikeCount    int `json:"like_count"`
	CommentCount int `json:"comment_count"`
	CollectCount int `json:"collect_count"`
}

// 更新转码状态
func (r *VideoRepository) UpdateTranscodeStatus(videoID uint64, status int8) error {
	return r.db.Model(&model.Video{}).
		Where("id = ?", videoID).
		Update("transcode_status", status).Error
}

// 更新转码结果
func (r *VideoRepository) UpdateTranscodeResult(videoID uint64, transcodedURL, coverURL string,
	duration, width, height int, fileSize int64) error {
	return r.db.Model(&model.Video{}).
		Where("id = ?", videoID).
		Updates(map[string]interface{}{
			"transcoded_url":   transcodedURL,
			"cover_url":        coverURL,
			"duration":         duration,
			"width":            width,
			"height":           height,
			"file_size":        fileSize,
			"transcode_status": 2, // 已完成
		}).Error
}
