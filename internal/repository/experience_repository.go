// internal/repository/experience_repository.go
package repository

import (
	"fmt"
	"pet-planet/internal/model"

	"gorm.io/gorm"
)

type ExperienceRepository struct {
	db *gorm.DB
}

func NewExperienceRepository(db *gorm.DB) *ExperienceRepository {
	return &ExperienceRepository{db: db}
}

// 创建经验帖
func (r *ExperienceRepository) Create(post *model.ExperiencePost) error {
	return r.db.Create(post).Error
}

// 获取经验帖详情
func (r *ExperienceRepository) GetByID(id uint64) (*model.ExperiencePost, error) {
	var post model.ExperiencePost
	err := r.db.Preload("User").
		Preload("Media").
		Preload("Catfoods.Catfood").
		Where("id = ? AND status = 1", id).
		First(&post).Error
	if err != nil {
		return nil, err
	}
	return &post, nil
}

// 获取经验帖列表
func (r *ExperienceRepository) GetList(filters map[string]interface{}, page, pageSize int) ([]*model.ExperiencePost, int64, error) {
	var posts []*model.ExperiencePost
	var total int64

	query := r.db.Model(&model.ExperiencePost{}).Where("status = 1")

	// 筛选条件
	if userID, ok := filters["user_id"]; ok {
		query = query.Where("user_id = ?", userID)
	}
	if category, ok := filters["category"]; ok {
		query = query.Where("category = ?", category)
	}
	if tag, ok := filters["tag"]; ok {
		query = query.Where("JSON_CONTAINS(tags, ?)", `"`+tag.(string)+`"`)
	}

	// 查询总数
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 查询列表
	offset := (page - 1) * pageSize
	if err := query.Preload("User").
		Order("created_at DESC").
		Offset(offset).
		Limit(pageSize).
		Find(&posts).Error; err != nil {
		return nil, 0, err
	}

	return posts, total, nil
}

// 更新经验帖
func (r *ExperienceRepository) Update(id, userID uint64, updates map[string]interface{}) error {
	// return r.db.Model(&model.ExperiencePost{}).
	// 	Where("id = ? AND user_id = ?", id, userID).
	// 	Updates(updates).Error
	result := r.db.Model(&model.ExperiencePost{}).
		Where("id = ? AND user_id = ?", id, userID).
		Updates(updates)

	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return fmt.Errorf("记录不存在或无权限修改")
	}
	return nil
}

// 删除经验帖（软删除）
func (r *ExperienceRepository) Delete(id, userID uint64) error {
	return r.db.Model(&model.ExperiencePost{}).
		Where("id = ? AND user_id = ?", id, userID).
		Update("status", 3).Error
}

// 增加浏览量
func (r *ExperienceRepository) IncrementViewCount(id uint64) error {
	return r.db.Model(&model.ExperiencePost{}).
		Where("id = ?", id).
		UpdateColumn("view_count", gorm.Expr("view_count + ?", 1)).Error
}

// 更新点赞数
func (r *ExperienceRepository) UpdateLikeCount(id uint64, delta int) error {
	return r.db.Model(&model.ExperiencePost{}).
		Where("id = ?", id).
		UpdateColumn("like_count", gorm.Expr("like_count + ?", delta)).Error
}

// 更新评论数
func (r *ExperienceRepository) UpdateCommentCount(id uint64, delta int) error {
	return r.db.Model(&model.ExperiencePost{}).
		Where("id = ?", id).
		UpdateColumn("comment_count", gorm.Expr("comment_count + ?", delta)).Error
}

// 更新收藏数
func (r *ExperienceRepository) UpdateCollectCount(id uint64, delta int) error {
	return r.db.Model(&model.ExperiencePost{}).
		Where("id = ?", id).
		UpdateColumn("collect_count", gorm.Expr("collect_count + ?", delta)).Error
}

// 获取热门标签
func (r *ExperienceRepository) GetPopularTags(limit int) ([]string, error) {
	var tags []string
	// 这里简化处理，实际应该统计 JSON 字段中的标签频率
	// 可以用 Redis 或者定期统计
	return tags, nil
}

// 获取分类列表
func (r *ExperienceRepository) GetCategories() ([]string, error) {
	var categories []string
	err := r.db.Model(&model.ExperiencePost{}).
		Where("status = 1").
		Distinct("category").
		Pluck("category", &categories).Error
	return categories, err
}

// ==================== ExperienceMedia ====================

// 批量添加媒体
func (r *ExperienceRepository) AddMedia(media []model.ExperienceMedia) error {
	if len(media) == 0 {
		return nil
	}
	return r.db.Create(&media).Error
}

// 删除经验帖的所有媒体
func (r *ExperienceRepository) DeleteMediaByPostID(postID uint64) error {
	return r.db.Where("post_id = ?", postID).Delete(&model.ExperienceMedia{}).Error
}

// ==================== ExperienceCatfood ====================

// 批量添加猫粮关联
func (r *ExperienceRepository) AddCatfoods(catfoods []model.ExperienceCatfood) error {
	if len(catfoods) == 0 {
		return nil
	}
	return r.db.Create(&catfoods).Error
}

// 删除经验帖的所有猫粮关联
func (r *ExperienceRepository) DeleteCatfoodsByPostID(postID uint64) error {
	return r.db.Where("post_id = ?", postID).Delete(&model.ExperienceCatfood{}).Error
}
