// internal/service/catfood_review_service.go
package service

import (
	"encoding/json"
	"fmt"
	"pet-planet/internal/model"
	"pet-planet/internal/repository"
)

type CatfoodReviewService struct {
	reviewRepo        *repository.CatfoodReviewRepository
	catfoodRepo       *repository.CatfoodRepository
	userRepo          *repository.UserRepository
	reputationService *ReputationService
}

func NewCatfoodReviewService(
	reviewRepo *repository.CatfoodReviewRepository,
	catfoodRepo *repository.CatfoodRepository,
	userRepo *repository.UserRepository,
	reputationService *ReputationService,
) *CatfoodReviewService {
	return &CatfoodReviewService{
		reviewRepo:        reviewRepo,
		catfoodRepo:       catfoodRepo,
		userRepo:          userRepo,
		reputationService: reputationService,
	}
}

// 发表评价
func (s *CatfoodReviewService) Create(userID, catfoodID int64, req CreateReviewRequest) (*model.CatfoodReview, error) {
	// 参数验证
	if req.Rating < 1 || req.Rating > 5 {
		return nil, fmt.Errorf("评分必须在1-5之间")
	}

	if req.Content == "" {
		return nil, fmt.Errorf("评价内容不能为空")
	}

	// 检查是否已评价
	hasReviewed, err := s.reviewRepo.HasReviewed(userID, catfoodID)
	if err != nil {
		return nil, err
	}
	if hasReviewed {
		return nil, fmt.Errorf("您已经评价过该猫粮")
	}

	// 检查猫粮是否存在
	_, err = s.catfoodRepo.GetByID(catfoodID)
	if err != nil {
		return nil, fmt.Errorf("猫粮不存在")
	}
	// 处理图片列表
	// 👇 处理图片列表 - 使用指针
	var imagesPtr *string
	if len(req.Images) > 0 {
		data, _ := json.Marshal(req.Images)
		jsonStr := string(data)
		imagesPtr = &jsonStr // 赋值指针
	}
	// 👇 处理订单截图 URL - 使用指针
	var orderImageURLPtr *string
	if req.OrderImageURL != "" {
		orderImageURLPtr = &req.OrderImageURL // 赋值指针
	}

	// 创建评价
	review := &model.CatfoodReview{
		CatfoodID:        catfoodID,
		UserID:           userID,
		Rating:           req.Rating,
		Content:          req.Content,
		HasVerifiedOrder: req.OrderImageURL != "",
		OrderImageURL:    orderImageURLPtr,
		HasImages:        len(req.Images) > 0,
		HasVideo:         req.VideoURL != "",
		Images:           imagesPtr,
	}
	userReputation, _ := s.reputationService.CalculateUserReputation(userID)
	review.TrustScore = s.reputationService.CalculateReviewTrustScore(review, userReputation)

	if err := s.reviewRepo.Create(review); err != nil {
		return nil, err
	}

	// 异步更新猫粮评分
	go s.updateCatfoodRating(review.CatfoodID)

	return review, nil
}

// 获取评价列表
func (s *CatfoodReviewService) GetList(catfoodID int64, page, pageSize int) ([]model.CatfoodReview, int64, error) {
	return s.reviewRepo.GetByCatfoodID(catfoodID, page, pageSize)
}

// 获取评价详情
func (s *CatfoodReviewService) GetDetail(reviewID int64) (*model.CatfoodReview, error) {
	return s.reviewRepo.GetByID(reviewID)
}

// 更新评价
func (s *CatfoodReviewService) Update(userID, reviewID int64, req UpdateReviewRequest) error {
	// 获取评价
	review, err := s.reviewRepo.GetByID(reviewID)
	if err != nil {
		return fmt.Errorf("评价不存在")
	}

	// 检查权限
	if review.UserID != userID {
		return fmt.Errorf("无权修改该评价")
	}

	// 更新字段
	if req.Rating > 0 && req.Rating <= 5 {
		review.Rating = req.Rating
	}
	if req.Content != "" {
		review.Content = req.Content
	}
	// 👇 更新图片列表
	if len(req.Images) > 0 {
		data, _ := json.Marshal(req.Images)
		jsonStr := string(data)
		review.Images = &jsonStr // 使用指针
		review.HasImages = true
	} else if req.Images != nil && len(req.Images) == 0 {
		// 如果传了空数组,表示要清空图片
		review.Images = nil
		review.HasImages = false
	}

	// 重新计算可信度
	userReputation, _ := s.reputationService.CalculateUserReputation(userID)
	review.TrustScore = s.reputationService.CalculateReviewTrustScore(review, userReputation)

	if err := s.reviewRepo.Update(review); err != nil {
		return err
	}

	// 异步更新猫粮评分
	go s.updateCatfoodRating(review.CatfoodID)

	return nil
}

// 删除评价
func (s *CatfoodReviewService) Delete(userID, reviewID int64) error {
	// 获取评价
	review, err := s.reviewRepo.GetByID(reviewID)
	if err != nil {
		return fmt.Errorf("评价不存在")
	}

	// 检查权限
	if review.UserID != userID {
		return fmt.Errorf("无权删除该评价")
	}

	catfoodID := review.CatfoodID

	if err := s.reviewRepo.Delete(reviewID); err != nil {
		return err
	}

	// 异步更新猫粮评分
	go s.updateCatfoodRating(catfoodID)

	return nil
}

// 更新猫粮评分
func (s *CatfoodReviewService) updateCatfoodRating(catfoodID int64) {
	avgRating, count, err := s.reviewRepo.GetAvgRating(catfoodID)
	if err != nil {
		return
	}

	s.catfoodRepo.UpdateRating(catfoodID, avgRating, count)
}

// 请求结构体
type CreateReviewRequest struct {
	Rating           int      `json:"rating" binding:"required,min=1,max=5"`
	Content          string   `json:"content" binding:"required"`
	HasVerifiedOrder bool     `json:"has_verified_order"`
	OrderImageURL    string   `json:"order_image_url"` // 新增: 订单截图(可选)
	Images           []string `json:"images"`          // 新增: 评价图片列表
	VideoURL         string   `json:"video_url"`       // 新增: 评价视频(可选)
}

type UpdateReviewRequest struct {
	Rating  int      `json:"rating" binding:"omitempty,min=1,max=5"`
	Content string   `json:"content"`
	Images  []string `json:"images"`
}
