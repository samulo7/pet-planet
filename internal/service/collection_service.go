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

type CollectionService struct {
	collectionRepo *repository.CollectionRepository
	videoRepo      *repository.VideoRepository
}

func NewCollectionService(collectionRepo *repository.CollectionRepository, videoRepo *repository.VideoRepository) *CollectionService {
	return &CollectionService{
		collectionRepo: collectionRepo,
		videoRepo:      videoRepo,
	}
}

// 收藏/取消收藏视频
func (s *CollectionService) ToggleCollection(userID, videoID uint64) (bool, error) {
	ctx := context.Background()

	// 检查视频是否存在
	_, err := s.videoRepo.FindByID(videoID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return false, errors.New("视频不存在")
		}
		return false, err
	}

	// 检查是否已收藏 (target_type=1表示视频)
	isCollected, err := s.collectionRepo.IsCollected(userID, model.CollectionTargetTypeVideo, int64(videoID))
	if err != nil {
		return false, err
	}

	collectionCountKey := fmt.Sprintf("count:collection:video:%d", videoID)
	userCollectedKey := fmt.Sprintf("user:%d:collected:videos", userID)

	if isCollected {
		// 取消收藏
		if err := s.collectionRepo.Delete(userID, model.CollectionTargetTypeVideo, int64(videoID)); err != nil {
			return false, err
		}

		// Redis计数-1
		redis.Client.Decr(ctx, collectionCountKey)
		redis.Client.SRem(ctx, userCollectedKey, videoID)

		return false, nil
	} else {
		// 收藏
		collection := &model.Collection{
			UserID:     userID,
			TargetType: model.CollectionTargetTypeVideo,
			TargetID:   int64(videoID),
		}
		if err := s.collectionRepo.Create(collection); err != nil {
			return false, err
		}

		// Redis计数+1
		redis.Client.Incr(ctx, collectionCountKey)
		redis.Client.SAdd(ctx, userCollectedKey, videoID)

		return true, nil
	}
}

// 获取视频收藏数
func (s *CollectionService) GetCollectionCount(videoID uint64) (int64, error) {
	ctx := context.Background()
	collectionCountKey := fmt.Sprintf("count:collection:video:%d", videoID)

	// 先从Redis获取
	countStr, err := redis.Get(ctx, collectionCountKey)
	if err == nil && countStr != "" {
		count, _ := strconv.ParseInt(countStr, 10, 64)
		return count, nil
	}

	// Redis没有,从数据库查询
	count, err := s.collectionRepo.CountByTarget(model.CollectionTargetTypeVideo, int64(videoID))
	if err != nil {
		return 0, err
	}

	// 写入Redis
	redis.Set(ctx, collectionCountKey, fmt.Sprintf("%d", count), 0) // 不过期

	return count, nil
}

// 检查用户是否收藏视频
func (s *CollectionService) IsCollected(userID, videoID uint64) (bool, error) {
	ctx := context.Background()
	userCollectedKey := fmt.Sprintf("user:%d:collected:videos", userID)

	// 先从Redis查询
	exists, err := redis.Client.SIsMember(ctx, userCollectedKey, videoID).Result()
	if err == nil {
		return exists, nil
	}

	// Redis没有,查数据库
	isCollected, err := s.collectionRepo.IsCollected(userID, model.CollectionTargetTypeVideo, int64(videoID))
	if err != nil {
		return false, err
	}

	// 如果已收藏,写入Redis
	if isCollected {
		redis.Client.SAdd(ctx, userCollectedKey, videoID)
	}

	return isCollected, nil
}

// 获取用户的收藏列表(视频)
func (s *CollectionService) MyCollections(userID uint64, page, pageSize int) ([]*model.Video, int64, error) {
	return s.collectionRepo.ListUserVideos(userID, page, pageSize)
}
