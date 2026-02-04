package service

import (
	"context"
	"errors"
	"fmt"
	"strconv"

	"pet-planet/internal/model"
	"pet-planet/internal/pkg/redis"
	"pet-planet/internal/repository"

	"gorm.io/gorm"
)

type CommentService struct {
	commentRepo *repository.CommentRepository
	videoRepo   *repository.VideoRepository
}

func NewCommentService(commentRepo *repository.CommentRepository, videoRepo *repository.VideoRepository) *CommentService {
	return &CommentService{
		commentRepo: commentRepo,
		videoRepo:   videoRepo,
	}
}
func (s *CommentService) FindByID(id uint64) (*model.Comment, error) {
	return s.commentRepo.FindByID(id)
}

// 发布评论
func (s *CommentService) Create(userID uint64, targetType int8, targetID int64, content string, parentID *uint64) (*model.Comment, error) {
	// 验证内容
	if content == "" || len(content) > 500 {
		return nil, errors.New("评论内容不能为空且不能超过500字")
	}

	// 如果是视频评论,检查视频是否存在
	if targetType == model.CommentTargetTypeVideo {
		_, err := s.videoRepo.FindByID(uint64(targetID))
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return nil, errors.New("视频不存在")
			}
			return nil, err
		}
	}

	// 如果是回复评论,检查父评论是否存在
	if parentID != nil {
		parent, err := s.commentRepo.FindByID(*parentID)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return nil, errors.New("父评论不存在")
			}
			return nil, err
		}

		// 只支持二级评论,不允许回复的回复
		if parent.ParentID != nil {
			return nil, errors.New("不支持三级评论")
		}
	}

	// 创建评论
	comment := &model.Comment{
		UserID:     userID,
		TargetType: targetType,
		TargetID:   targetID,
		ParentID:   parentID,
		Content:    content,
		Status:     model.CommentStatusNormal,
	}

	if err := s.commentRepo.Create(comment); err != nil {
		return nil, err
	}

	// 如果是回复,更新父评论的回复数
	if parentID != nil {
		s.commentRepo.IncrLikeCount(*parentID)
	}

	// 清除评论列表缓存
	ctx := context.Background()
	cacheKey := fmt.Sprintf("comments:target:%d:%d:*", targetType, targetID)
	redis.Client.Del(ctx, cacheKey)

	// 增加评论计数(Redis)
	countKey := fmt.Sprintf("count:comment:target:%d:%d", targetType, targetID)
	redis.Client.Incr(ctx, countKey)

	// 预加载用户信息后返回
	comment, _ = s.commentRepo.FindByID(comment.ID)
	return comment, nil
}

// 删除评论
func (s *CommentService) Delete(commentID, userID uint64) error {
	comment, err := s.commentRepo.FindByID(commentID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("评论不存在")
		}
		return err
	}

	// 检查权限
	if comment.UserID != userID {
		return errors.New("无权删除")
	}

	// 软删除
	if err := s.commentRepo.Delete(commentID); err != nil {
		return err
	}

	// 如果是回复,减少父评论的回复数
	if comment.ParentID != nil {
		s.commentRepo.DecrLikeCount(*comment.ParentID)
	}

	// 清除缓存
	ctx := context.Background()
	cacheKey := fmt.Sprintf("comments:target:%d:%d:*", comment.TargetType, comment.TargetID)
	redis.Client.Del(ctx, cacheKey)

	// 减少评论计数
	countKey := fmt.Sprintf("count:comment:target:%d:%d", comment.TargetType, comment.TargetID)
	redis.Client.Decr(ctx, countKey)

	return nil
}

// 获取目标的评论列表(带缓存)
func (s *CommentService) ListByTarget(targetType int8, targetID int64, page, pageSize int) ([]*model.Comment, int64, error) {
	ctx := context.Background()
	cacheKey := fmt.Sprintf("comments:target:%d:%d:%d:%d", targetType, targetID, page, pageSize)

	// 尝试从缓存获取
	// cached, err := redis.Get(ctx, cacheKey)
	// if err == nil && cached != "" {
	// 	var comments []*model.Comment
	// 	if err := json.Unmarshal([]byte(cached), &comments); err == nil {
	// 		// 返回缓存数据,但total需要实时查询
	// 		_, total, _ := s.commentRepo.ListByTarget(targetType, targetID, page, pageSize)
	// 		return comments, total, nil
	// 	}
	// }

	// 从数据库查询
	comments, total, err := s.commentRepo.ListByTarget(targetType, targetID, page, pageSize)
	if err != nil {
		return nil, 0, err
	}

	// 写入缓存(5分钟)
	// if data, err := json.Marshal(comments); err == nil {
	// 	redis.Set(ctx, cacheKey, string(data), 5*time.Minute)
	// }

	// 为了简化,评论列表暂不缓存(因为有嵌套结构)
	_ = ctx
	_ = cacheKey

	return comments, total, nil
}

// 获取评论的回复列表
func (s *CommentService) ListReplies(parentID uint64, page, pageSize int) ([]*model.Comment, int64, error) {
	return s.commentRepo.ListReplies(parentID, page, pageSize)
}

// 获取评论数
func (s *CommentService) GetCommentCount(targetType int8, targetID int64) (int64, error) {
	ctx := context.Background()
	countKey := fmt.Sprintf("count:comment:target:%d:%d", targetType, targetID)

	// 先从Redis获取
	countStr, err := redis.Get(ctx, countKey)
	if err == nil && countStr != "" {
		count, _ := strconv.ParseInt(countStr, 10, 64)
		return count, nil
	}

	// 从数据库查询
	count, err := s.commentRepo.CountByTarget(targetType, targetID)
	if err != nil {
		return 0, err
	}

	// 写入Redis(不过期)
	redis.Set(ctx, countKey, fmt.Sprintf("%d", count), 0)

	return count, nil
}
