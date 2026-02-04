package repository

import (
	"pet-planet/internal/model"

	"gorm.io/gorm"
)

type ImageRepository struct {
	db *gorm.DB
}

func NewImageRepository(db *gorm.DB) *ImageRepository {
	return &ImageRepository{db: db}
}

// 创建图像
func (r *ImageRepository) Create(image *model.Image) error {
	return r.db.Create(image).Error
}

// 根据ID查询
func (r *ImageRepository) FindByID(id uint64) (*model.Image, error) {
	var image model.Image
	err := r.db.Where("id = ? AND status = ?", id, model.ImageStatusNormal).
		Preload("User").
		Preload("Tags").
		First(&image).Error
	return &image, err
}

// 图像列表(分页)
func (r *ImageRepository) List(page, pageSize int) ([]*model.Image, int64, error) {
	var images []*model.Image
	var total int64

	query := r.db.Model(&model.Image{}).Where("status = ?", model.ImageStatusNormal)

	// 统计总数
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 分页查询
	offset := (page - 1) * pageSize
	err := query.
		Preload("User").
		Preload("Tags").
		Order("created_at DESC").
		Offset(offset).
		Limit(pageSize).
		Find(&images).Error

	return images, total, err
}

// 用户的图像列表
func (r *ImageRepository) FindByUserID(userID uint64, page, pageSize int) ([]*model.Image, int64, error) {
	var images []*model.Image
	var total int64

	query := r.db.Model(&model.Image{}).
		Where("user_id = ? AND status = ?", userID, model.ImageStatusNormal)

	// 统计总数
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 分页查询
	offset := (page - 1) * pageSize
	err := query.
		Preload("User").
		Preload("Tags").
		Order("created_at DESC").
		Offset(offset).
		Limit(pageSize).
		Find(&images).Error

	return images, total, err
}

// 更新图像
func (r *ImageRepository) Update(image *model.Image) error {
	return r.db.Save(image).Error
}

// 删除图像
func (r *ImageRepository) Delete(id uint64) error {
	return r.db.Model(&model.Image{}).
		Where("id = ?", id).
		Update("status", 0).Error
}

// 增加浏览量
func (r *ImageRepository) IncrementViewCount(id uint64) error {
	return r.db.Model(&model.Image{}).
		Where("id = ?", id).
		UpdateColumn("view_count", gorm.Expr("view_count + ?", 1)).Error
}

// 添加标签
func (r *ImageRepository) AddTag(imageID uint64, tag string) error {
	imageTag := &model.ImageTag{
		ImageID: imageID,
		Tag:     tag,
	}
	return r.db.Create(imageTag).Error
}

// 删除标签
func (r *ImageRepository) DeleteTag(imageID uint64, tag string) error {
	return r.db.Where("image_id = ? AND tag = ?", imageID, tag).
		Delete(&model.ImageTag{}).Error
}

// 根据标签查询图像
func (r *ImageRepository) FindByTag(tag string, page, pageSize int) ([]*model.Image, int64, error) {
	var images []*model.Image
	var total int64

	// 子查询:获取包含该标签的图像ID
	subQuery := r.db.Model(&model.ImageTag{}).
		Select("image_id").
		Where("tag = ?", tag)

	query := r.db.Model(&model.Image{}).
		Where("id IN (?) AND status = ?", subQuery, model.ImageStatusNormal)

	// 统计总数
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 分页查询
	offset := (page - 1) * pageSize
	err := query.
		Preload("User").
		Preload("Tags").
		Order("created_at DESC").
		Offset(offset).
		Limit(pageSize).
		Find(&images).Error

	return images, total, err
}
