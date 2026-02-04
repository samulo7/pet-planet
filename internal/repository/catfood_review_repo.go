package repository

import (
	"pet-planet/internal/model"

	"gorm.io/gorm"
)

type CatfoodReviewRepository struct {
	db *gorm.DB
}

func NewCatfoodReviewRepository(db *gorm.DB) *CatfoodReviewRepository {
	return &CatfoodReviewRepository{db: db}
}

// 创建评价
func (r *CatfoodReviewRepository) Create(review *model.CatfoodReview) error {
	return r.db.Create(review).Error
}

// 获取猫粮的评价列表
func (r *CatfoodReviewRepository) GetByCatfoodID(catfoodID int64, page, pageSize int) ([]model.CatfoodReview, int64, error) {
	var reviews []model.CatfoodReview
	var total int64

	query := r.db.Model(&model.CatfoodReview{}).Where("catfood_id = ?", catfoodID)
	query.Count(&total)

	offset := (page - 1) * pageSize
	err := query.Offset(offset).Limit(pageSize).
		Preload("User", func(db *gorm.DB) *gorm.DB {
			return db.Select("id", "username", "nickname", "avatar")
		}).
		Order("trust_score DESC, like_count DESC, created_at DESC"). // 按可信度排序
		Find(&reviews).Error

	return reviews, total, err
}

// 更新评价可信度
func (r *CatfoodReviewRepository) UpdateTrustScore(reviewID int64, score int) error {
	return r.db.Model(&model.CatfoodReview{}).
		Where("id = ?", reviewID).
		Update("trust_score", score).Error
}

// 根据ID获取评价
func (r *CatfoodReviewRepository) GetByID(id int64) (*model.CatfoodReview, error) {
	var review model.CatfoodReview
	err := r.db.Preload("User").First(&review, id).Error
	return &review, err
}

// 更新评价
func (r *CatfoodReviewRepository) Update(review *model.CatfoodReview) error {
	return r.db.Save(review).Error
}

// 删除评价
func (r *CatfoodReviewRepository) Delete(id int64) error {
	return r.db.Delete(&model.CatfoodReview{}, id).Error
}

// 计算猫粮的平均评分
func (r *CatfoodReviewRepository) GetAvgRating(catfoodID int64) (float64, int, error) {
	var result struct {
		AvgRating float64
		Count     int
	}

	err := r.db.Model(&model.CatfoodReview{}).
		Select("AVG(rating) as avg_rating, COUNT(*) as count").
		Where("catfood_id = ?", catfoodID).
		Scan(&result).Error

	return result.AvgRating, result.Count, err
}

// 检查用户是否已评价
func (r *CatfoodReviewRepository) HasReviewed(userID, catfoodID int64) (bool, error) {
	var count int64
	err := r.db.Model(&model.CatfoodReview{}).
		Where("user_id = ? AND catfood_id = ?", userID, catfoodID).
		Count(&count).Error
	return count > 0, err
}
