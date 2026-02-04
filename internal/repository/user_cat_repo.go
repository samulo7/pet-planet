// internal/repository/user_cat_repo.go
package repository

import (
	"pet-planet/internal/model"

	"gorm.io/gorm"
)

type UserCatRepository struct {
	db *gorm.DB
}

func NewUserCatRepository(db *gorm.DB) *UserCatRepository {
	return &UserCatRepository{db: db}
}

// 创建猫咪档案
func (r *UserCatRepository) Create(cat *model.UserCat) error {
	return r.db.Create(cat).Error
}

// 获取用户的所有猫咪
func (r *UserCatRepository) GetByUserID(userID int64) ([]model.UserCat, error) {
	var cats []model.UserCat
	err := r.db.Where("user_id = ?", userID).
		Order("is_primary DESC, created_at DESC").
		Find(&cats).Error
	return cats, err
}

// 根据ID获取猫咪
func (r *UserCatRepository) GetByID(id int64) (*model.UserCat, error) {
	var cat model.UserCat
	err := r.db.First(&cat, id).Error
	return &cat, err
}

// 更新猫咪档案
func (r *UserCatRepository) Update(cat *model.UserCat) error {
	return r.db.Save(cat).Error
}

// 删除猫咪档案
func (r *UserCatRepository) Delete(id int64) error {
	return r.db.Delete(&model.UserCat{}, id).Error
}

// 检查是否是用户的猫咪
func (r *UserCatRepository) IsOwner(catID, userID int64) (bool, error) {
	var count int64
	err := r.db.Model(&model.UserCat{}).
		Where("id = ? AND user_id = ?", catID, userID).
		Count(&count).Error
	return count > 0, err
}

// 取消用户所有猫咪的主猫咪状态
func (r *UserCatRepository) ClearPrimary(userID int64) error {
	return r.db.Model(&model.UserCat{}).
		Where("user_id = ?", userID).
		Update("is_primary", false).Error
}

// 设置主猫咪
func (r *UserCatRepository) SetPrimary(catID int64) error {
	return r.db.Model(&model.UserCat{}).
		Where("id = ?", catID).
		Update("is_primary", true).Error
}

// 获取用户的主猫咪
func (r *UserCatRepository) GetPrimaryByUserID(userID int64) (*model.UserCat, error) {
	var cat model.UserCat
	err := r.db.Where("user_id = ? AND is_primary = ?", userID, true).
		First(&cat).Error
	return &cat, err
}

// 统计用户的猫咪数量
func (r *UserCatRepository) CountByUserID(userID int64) (int64, error) {
	var count int64
	err := r.db.Model(&model.UserCat{}).
		Where("user_id = ?", userID).
		Count(&count).Error
	return count, err
}
