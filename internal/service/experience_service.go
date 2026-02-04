// internal/service/experience_service.go
package service

import (
	"errors"
	"pet-planet/internal/model"
	"pet-planet/internal/repository"
)

type ExperienceService struct {
	experienceRepo *repository.ExperienceRepository
	userRepo       *repository.UserRepository
}

func NewExperienceService(
	experienceRepo *repository.ExperienceRepository,
	userRepo *repository.UserRepository,
) *ExperienceService {
	return &ExperienceService{
		experienceRepo: experienceRepo,
		userRepo:       userRepo,
	}
}

// 创建经验帖请求
type CreateExperienceRequest struct {
	Title         string   `json:"title" binding:"required,max=200"`
	Content       string   `json:"content" binding:"required"`
	CoverImage    string   `json:"cover_image"`
	Category      string   `json:"category"`
	Tags          []string `json:"tags"`
	MediaIDs      []uint64 `json:"media_ids"`       // 图片/视频 ID
	MediaURLs     []string `json:"media_urls"`      // 或直接传 URL
	CatfoodIDs    []uint64 `json:"catfood_ids"`     // 关联的猫粮
	OrderImageIDs []uint64 `json:"order_image_ids"` // 对应的订单截图
}

// 创建经验帖
func (s *ExperienceService) Create(userID uint64, req CreateExperienceRequest) (*model.ExperiencePost, error) {
	// 创建经验帖
	post := &model.ExperiencePost{
		UserID:     userID,
		Title:      req.Title,
		Content:    req.Content,
		CoverImage: req.CoverImage,
		Category:   req.Category,
		Tags:       req.Tags,
		Status:     1,
	}

	if err := s.experienceRepo.Create(post); err != nil {
		return nil, err
	}

	// 添加媒体关联
	if len(req.MediaIDs) > 0 || len(req.MediaURLs) > 0 {
		media := make([]model.ExperienceMedia, 0)

		// 处理 MediaIDs
		for i, mediaID := range req.MediaIDs {
			media = append(media, model.ExperienceMedia{
				PostID:    post.ID,
				MediaType: 1, // 假设是图片，实际应该判断
				MediaID:   &mediaID,
				Position:  i,
			})
		}

		// 处理 MediaURLs
		for i, url := range req.MediaURLs {
			media = append(media, model.ExperienceMedia{
				PostID:    post.ID,
				MediaType: 1,
				MediaURL:  url,
				Position:  len(req.MediaIDs) + i,
			})
		}

		if err := s.experienceRepo.AddMedia(media); err != nil {
			return nil, err
		}
	}

	// 添加猫粮关联
	if len(req.CatfoodIDs) > 0 {
		catfoods := make([]model.ExperienceCatfood, 0)
		for i, catfoodID := range req.CatfoodIDs {
			cf := model.ExperienceCatfood{
				PostID:    post.ID,
				CatfoodID: catfoodID,
			}
			// 如果有对应的订单截图
			if i < len(req.OrderImageIDs) && req.OrderImageIDs[i] > 0 {
				cf.OrderImageID = &req.OrderImageIDs[i]
			}
			catfoods = append(catfoods, cf)
		}

		if err := s.experienceRepo.AddCatfoods(catfoods); err != nil {
			return nil, err
		}
	}

	// 更新用户的经验帖数量
	s.userRepo.IncrementExperienceCount(userID)

	return post, nil
}

// 获取经验帖详情
func (s *ExperienceService) GetByID(id uint64) (*model.ExperiencePost, error) {
	post, err := s.experienceRepo.GetByID(id)
	if err != nil {
		return nil, err
	}

	// 增加浏览量
	s.experienceRepo.IncrementViewCount(id)

	return post, nil
}

// 获取经验帖列表
func (s *ExperienceService) GetList(filters map[string]interface{}, page, pageSize int) ([]*model.ExperiencePost, int64, error) {
	return s.experienceRepo.GetList(filters, page, pageSize)
}

// 更新经验帖
type UpdateExperienceRequest struct {
	Title      string   `json:"title"`
	Content    string   `json:"content"`
	CoverImage string   `json:"cover_image"`
	Category   string   `json:"category"`
	Tags       []string `json:"tags"`
}

func (s *ExperienceService) Update(id, userID uint64, req UpdateExperienceRequest) error {
	updates := make(map[string]interface{})

	if req.Title != "" {
		updates["title"] = req.Title
	}
	if req.Content != "" {
		updates["content"] = req.Content
	}
	if req.CoverImage != "" {
		updates["cover_image"] = req.CoverImage
	}
	if req.Category != "" {
		updates["category"] = req.Category
	}
	if len(req.Tags) > 0 {
		updates["tags"] = req.Tags
	}

	if len(updates) == 0 {
		return errors.New("没有需要更新的内容")
	}

	return s.experienceRepo.Update(id, userID, updates)
}

// 删除经验帖
func (s *ExperienceService) Delete(id, userID uint64) error {
	// 删除经验帖
	if err := s.experienceRepo.Delete(id, userID); err != nil {
		return err
	}

	// 更新用户的经验帖数量
	s.userRepo.DecrementExperienceCount(userID)

	return nil
}

// 获取热门标签
func (s *ExperienceService) GetPopularTags(limit int) ([]string, error) {
	return s.experienceRepo.GetPopularTags(limit)
}

// 获取分类列表
func (s *ExperienceService) GetCategories() ([]string, error) {
	return s.experienceRepo.GetCategories()
}
