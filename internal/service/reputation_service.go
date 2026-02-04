// internal/service/reputation_service.go (新建)
package service

import (
	"pet-planet/internal/model"
	"pet-planet/internal/repository"
	"time"
)

type ReputationService struct {
	userRepo   *repository.UserRepository
	videoRepo  *repository.VideoRepository
	imageRepo  *repository.ImageRepository
	reviewRepo *repository.CatfoodReviewRepository
}

func NewReputationService(
	userRepo *repository.UserRepository,
	videoRepo *repository.VideoRepository,
	imageRepo *repository.ImageRepository,
	reviewRepo *repository.CatfoodReviewRepository,
) *ReputationService {
	return &ReputationService{
		userRepo:   userRepo,
		videoRepo:  videoRepo,
		imageRepo:  imageRepo,
		reviewRepo: reviewRepo,
	}
}

// 计算用户信誉度
func (s *ReputationService) CalculateUserReputation(userID int64) (int, error) {
	user, err := s.userRepo.FindByID(uint64(userID))
	if err != nil {
		return 0, err
	}

	score := 10 // 基础分

	// 1. 注册时长(最高20分)
	// 每30天 +1分，最高20分
	daysSinceRegister := int(time.Since(user.CreatedAt).Hours() / 24)
	registerScore := (daysSinceRegister / 30)
	if registerScore > 20 {
		registerScore = 20
	}
	score += registerScore

	// 2. 内容数量(最高20分)
	contentCount := user.VideoCount + user.ExperienceCount
	contentScore := contentCount / 2 // 每2个内容 +1分
	if contentScore > 20 {
		contentScore = 20
	}
	score += contentScore

	// 3. 粉丝数量(最高15分)
	followerScore := user.FollowerCount / 10 // 每10个粉丝 +1分
	if followerScore > 15 {
		followerScore = 15
	}
	score += followerScore

	// 4. 获赞数量(最高15分)
	// 需要统计所有内容的点赞总数
	totalLikes := s.getTotalLikes(userID)
	likeScore := totalLikes / 50 // 每50个赞 +1分
	if likeScore > 15 {
		likeScore = 15
	}
	score += likeScore

	// 5. 订单验证数(最高20分)
	verifiedScore := user.VerifiedOrderCount * 2 // 每个订单 +2分
	if verifiedScore > 20 {
		verifiedScore = 20
	}
	score += verifiedScore

	// 总分限制在100分
	if score > 100 {
		score = 100
	}

	return score, nil
}

// 获取用户所有内容的点赞总数
func (s *ReputationService) getTotalLikes(userID int64) int {
	// TODO: 实现统计逻辑
	// 可以从 videos, images, experience_posts 表中统计
	return 0
}

// 更新用户信誉度
func (s *ReputationService) UpdateUserReputation(userID int64) error {
	score, err := s.CalculateUserReputation(userID)
	if err != nil {
		return err
	}

	return s.userRepo.UpdateReputation(userID, score)
}

// 计算评价可信度
func (s *ReputationService) CalculateReviewTrustScore(review *model.CatfoodReview, userReputation int) int {
	score := 10 // 基础分

	// 1. 订单截图(50分)
	if review.HasVerifiedOrder && review.OrderImageURL != nil && *review.OrderImageURL != "" {
		score += 50
	}

	// 2. 用户信誉度(30分)
	// 按比例换算: 用户信誉度100分 = 可信度30分
	reputationScore := int(float64(userReputation) * 0.3)
	score += reputationScore

	// 3. 内容质量(10分)
	if review.HasImages {
		score += 3
	}
	if review.HasVideo {
		score += 5
	}
	if len(review.Content) > 50 {
		score += 2
	}

	// 总分限制在100分
	if score > 100 {
		score = 100
	}

	return score
}
