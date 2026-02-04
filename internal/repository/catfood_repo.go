package repository

import (
	"pet-planet/internal/model"

	"gorm.io/gorm"
)

type CatfoodRepository struct {
	db *gorm.DB
}

func NewCatfoodRepository(db *gorm.DB) *CatfoodRepository {
	return &CatfoodRepository{db: db}
}

// 获取猫粮列表(分页、筛选、排序)
func (r *CatfoodRepository) GetList(filter CatfoodFilter) ([]model.Catfood, int64, error) {
	var catfoods []model.Catfood
	var total int64

	query := r.db.Model(&model.Catfood{}).Where("status = ?", 1)

	// 筛选条件
	if filter.Brand != "" {
		query = query.Where("brand = ?", filter.Brand)
	}
	if filter.SuitableAge != "" {
		query = query.Where("suitable_age LIKE ?", "%"+filter.SuitableAge+"%")
	}
	if filter.MinPrice > 0 {
		query = query.Where("price >= ?", filter.MinPrice)
	}
	if filter.MaxPrice > 0 {
		query = query.Where("price <= ?", filter.MaxPrice)
	}
	if filter.MinRating > 0 {
		query = query.Where("rating >= ?", filter.MinRating)
	}

	// 搜索
	if filter.Keyword != "" {
		query = query.Where("name LIKE ? OR brand LIKE ?",
			"%"+filter.Keyword+"%", "%"+filter.Keyword+"%")
	}

	// 统计总数
	query.Count(&total)

	// 排序
	switch filter.Sort {
	case "price_asc":
		query = query.Order("price ASC")
	case "price_desc":
		query = query.Order("price DESC")
	case "rating":
		query = query.Order("rating DESC")
	case "popular":
		query = query.Order("review_count DESC")
	default:
		query = query.Order("created_at DESC")
	}

	// 分页
	offset := (filter.Page - 1) * filter.PageSize
	err := query.Offset(offset).Limit(filter.PageSize).
		Preload("Nutrients").
		Find(&catfoods).Error

	return catfoods, total, err
}

// 根据ID获取猫粮详情
func (r *CatfoodRepository) GetByID(id int64) (*model.Catfood, error) {
	var catfood model.Catfood
	err := r.db.Preload("Nutrients").First(&catfood, id).Error
	return &catfood, err
}

// 获取猫粮营养成分
func (r *CatfoodRepository) GetNutrients(catfoodID int64) (*model.CatfoodNutrient, error) {
	var nutrients model.CatfoodNutrient
	err := r.db.Where("catfood_id = ?", catfoodID).First(&nutrients).Error
	return &nutrients, err
}

// 批量获取猫粮(用于推荐)
func (r *CatfoodRepository) GetByIDs(ids []int64) ([]model.Catfood, error) {
	var catfoods []model.Catfood
	err := r.db.Where("id IN ?", ids).
		Preload("Nutrients").
		Find(&catfoods).Error
	return catfoods, err
}

// 获取所有猫粮(用于推荐算法)
func (r *CatfoodRepository) GetAll() ([]model.Catfood, error) {
	var catfoods []model.Catfood
	err := r.db.Where("status = ?", 1).
		Preload("Nutrients").
		Find(&catfoods).Error
	return catfoods, err
}

// 更新评分
func (r *CatfoodRepository) UpdateRating(catfoodID int64, avgRating float64, reviewCount int) error {
	return r.db.Model(&model.Catfood{}).
		Where("id = ?", catfoodID).
		Updates(map[string]interface{}{
			"rating":       avgRating,
			"review_count": reviewCount,
		}).Error
}

// 筛选条件
type CatfoodFilter struct {
	Keyword     string
	Brand       string
	SuitableAge string
	MinPrice    float64
	MaxPrice    float64
	MinRating   float64
	Sort        string // latest, price_asc, price_desc, rating, popular
	Page        int
	PageSize    int
}
