// internal/service/user_cat_service.go
package service

import (
	"fmt"
	"pet-planet/internal/model"
	"pet-planet/internal/repository"
)

type UserCatService struct {
	repo *repository.UserCatRepository
}

func NewUserCatService(repo *repository.UserCatRepository) *UserCatService {
	return &UserCatService{repo: repo}
}

// 添加猫咪档案
func (s *UserCatService) Create(userID int64, req CreateCatRequest) (*model.UserCat, error) {
	// 参数验证
	if req.Name == "" {
		return nil, fmt.Errorf("猫咪名字不能为空")
	}

	if req.Age < 0 || req.Age > 30 {
		return nil, fmt.Errorf("年龄必须在0-30岁之间")
	}

	if req.Weight < 0 || req.Weight > 20 {
		return nil, fmt.Errorf("体重必须在0-20kg之间")
	}

	if req.Gender != 0 && req.Gender != 1 && req.Gender != 2 {
		return nil, fmt.Errorf("性别参数错误")
	}

	// 检查是否是第一只猫咪
	count, _ := s.repo.CountByUserID(userID)
	isPrimary := count == 0 // 第一只猫咪自动设为主猫咪

	cat := &model.UserCat{
		UserID:             userID,
		Name:               req.Name,
		Breed:              req.Breed,
		Age:                req.Age,
		Weight:             req.Weight,
		Gender:             req.Gender,
		HealthStatus:       req.HealthStatus,
		DietaryPreferences: req.DietaryPreferences,
		Avatar:             req.Avatar,
		IsPrimary:          isPrimary,
	}

	if err := s.repo.Create(cat); err != nil {
		return nil, err
	}

	return cat, nil
}

// 获取用户的猫咪列表
func (s *UserCatService) GetList(userID int64) ([]model.UserCat, error) {
	return s.repo.GetByUserID(userID)
}

// 获取猫咪详情
func (s *UserCatService) GetDetail(catID, userID int64) (*model.UserCat, error) {
	// 检查权限
	isOwner, err := s.repo.IsOwner(catID, userID)
	if err != nil {
		return nil, err
	}
	if !isOwner {
		return nil, fmt.Errorf("无权访问该猫咪档案")
	}

	return s.repo.GetByID(catID)
}

// 更新猫咪档案
func (s *UserCatService) Update(catID, userID int64, req UpdateCatRequest) error {
	// 检查权限
	isOwner, err := s.repo.IsOwner(catID, userID)
	if err != nil {
		return err
	}
	if !isOwner {
		return fmt.Errorf("无权修改该猫咪档案")
	}

	// 获取原数据
	cat, err := s.repo.GetByID(catID)
	if err != nil {
		return err
	}

	// 更新字段
	if req.Name != "" {
		cat.Name = req.Name
	}
	if req.Breed != "" {
		cat.Breed = req.Breed
	}
	if req.Age > 0 {
		cat.Age = req.Age
	}
	if req.Weight > 0 {
		cat.Weight = req.Weight
	}
	if req.Gender > 0 {
		cat.Gender = req.Gender
	}
	if req.HealthStatus != "" {
		cat.HealthStatus = req.HealthStatus
	}
	if req.DietaryPreferences != "" {
		cat.DietaryPreferences = req.DietaryPreferences
	}
	if req.Avatar != "" {
		cat.Avatar = req.Avatar
	}

	return s.repo.Update(cat)
}

// 删除猫咪档案
func (s *UserCatService) Delete(catID, userID int64) error {
	// 检查权限
	isOwner, err := s.repo.IsOwner(catID, userID)
	if err != nil {
		return err
	}
	if !isOwner {
		return fmt.Errorf("无权删除该猫咪档案")
	}

	return s.repo.Delete(catID)
}

// 设置主猫咪
func (s *UserCatService) SetPrimary(catID, userID int64) error {
	// 检查权限
	isOwner, err := s.repo.IsOwner(catID, userID)
	if err != nil {
		return err
	}
	if !isOwner {
		return fmt.Errorf("无权操作该猫咪档案")
	}

	// 先取消所有主猫咪
	if err := s.repo.ClearPrimary(userID); err != nil {
		return err
	}

	// 设置新的主猫咪
	return s.repo.SetPrimary(catID)
}

// 获取用户的主猫咪
func (s *UserCatService) GetPrimary(userID int64) (*model.UserCat, error) {
	return s.repo.GetPrimaryByUserID(userID)
}

// 请求结构体
type CreateCatRequest struct {
	Name               string  `json:"name" binding:"required"`
	Breed              string  `json:"breed"`
	Age                float64 `json:"age" binding:"required,min=0,max=30"`
	Weight             float64 `json:"weight" binding:"required,min=0,max=20"`
	Gender             int     `json:"gender" binding:"oneof=0 1 2"` // 0: 未知, 1: 公, 2: 母
	HealthStatus       string  `json:"health_status"`
	DietaryPreferences string  `json:"dietary_preferences"`
	Avatar             string  `json:"avatar"`
}

type UpdateCatRequest struct {
	Name               string  `json:"name"`
	Breed              string  `json:"breed"`
	Age                float64 `json:"age" binding:"omitempty,min=0,max=30"`
	Weight             float64 `json:"weight" binding:"omitempty,min=0,max=20"`
	Gender             int     `json:"gender" binding:"omitempty,oneof=0 1 2"`
	HealthStatus       string  `json:"health_status"`
	DietaryPreferences string  `json:"dietary_preferences"`
	Avatar             string  `json:"avatar"`
}
