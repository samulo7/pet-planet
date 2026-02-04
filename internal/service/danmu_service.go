package service

import (
	"context"
	"encoding/json"
	"fmt"
	"pet-planet/internal/model"
	"pet-planet/internal/repository"

	"github.com/redis/go-redis/v9"
)

type DanmuService struct {
	repo  *repository.DanmuRepository
	redis *redis.Client
}

func NewDanmuService(repo *repository.DanmuRepository, rdb *redis.Client) *DanmuService {
	return &DanmuService{
		repo:  repo,
		redis: rdb,
	}
}

// 发送弹幕
func (s *DanmuService) SendDanmu(videoID, userID int64, content string, timePoint float64, color string) (*model.Danmu, error) {
	// 参数验证
	if content == "" || len(content) > 200 {
		return nil, fmt.Errorf("弹幕内容不能为空且不超过200字")
	}

	if timePoint < 0 {
		return nil, fmt.Errorf("时间点不能为负数")
	}

	if color == "" {
		color = "#FFFFFF"
	}

	// 创建弹幕
	danmu := &model.Danmu{
		VideoID:   videoID,
		UserID:    userID,
		Content:   content,
		TimePoint: timePoint,
		Color:     color,
	}

	if err := s.repo.Create(danmu); err != nil {
		return nil, err
	}

	// 发布到 Redis Pub/Sub (实时推送给其他观看者)
	ctx := context.Background()
	channel := fmt.Sprintf("danmu:video:%d", videoID)
	data, _ := json.Marshal(danmu)
	s.redis.Publish(ctx, channel, data)

	return danmu, nil
}

// 获取弹幕列表
func (s *DanmuService) GetDanmuList(videoID int64) ([]model.Danmu, error) {
	// 先尝试从缓存读取
	ctx := context.Background()
	cacheKey := fmt.Sprintf("danmu:list:%d", videoID)

	cached, err := s.redis.Get(ctx, cacheKey).Result()
	if err == nil {
		var danmus []model.Danmu
		json.Unmarshal([]byte(cached), &danmus)
		return danmus, nil
	}

	// 缓存未命中，从数据库读取
	danmus, err := s.repo.GetByVideoID(videoID)
	if err != nil {
		return nil, err
	}

	// 写入缓存 (5分钟)
	data, _ := json.Marshal(danmus)
	s.redis.Set(ctx, cacheKey, data, 5*60)

	return danmus, nil
}
