package repository

import (
	"pet-planet/internal/model"

	"gorm.io/gorm"
)

type CatfoodRecommendationRepository struct {
	db *gorm.DB
}

func NewCatfoodRecommendationRepository(db *gorm.DB) *CatfoodRecommendationRepository {
	return &CatfoodRecommendationRepository{db: db}
}

// 保存推荐记录
func (r *CatfoodRecommendationRepository) Create(rec *model.CatfoodRecommendation) error {
	return r.db.Create(rec).Error
}

// 批量保存推荐记录
func (r *CatfoodRecommendationRepository) BatchCreate(recs []model.CatfoodRecommendation) error {
	return r.db.Create(&recs).Error
}

// 获取用户的推荐历史
func (r *CatfoodRecommendationRepository) GetByUserID(userID int64, page, pageSize int) ([]model.CatfoodRecommendation, int64, error) {
	var recs []model.CatfoodRecommendation
	var total int64

	query := r.db.Model(&model.CatfoodRecommendation{}).Where("user_id = ?", userID)
	query.Count(&total)

	offset := (page - 1) * pageSize
	err := query.Offset(offset).Limit(pageSize).
		Preload("Catfood.Nutrients").
		Preload("Cat").
		Order("created_at DESC").
		Find(&recs).Error

	return recs, total, err
}
