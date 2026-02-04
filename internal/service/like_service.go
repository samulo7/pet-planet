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

type LikeService struct {
	likeRepo    *repository.LikeRepository
	videoRepo   *repository.VideoRepository
	commentRepo *repository.CommentRepository
}

func NewLikeService(
	likeRepo *repository.LikeRepository,
	videoRepo *repository.VideoRepository,
	commentRepo *repository.CommentRepository,
) *LikeService {
	return &LikeService{
		likeRepo:    likeRepo,
		videoRepo:   videoRepo,
		commentRepo: commentRepo,
	}
}

// 点赞/取消点赞视频
func (s *LikeService) ToggleLike(userID, videoID uint64) (bool, error) {
	ctx := context.Background()

	// 检查视频是否存在
	_, err := s.videoRepo.FindByID(videoID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return false, errors.New("视频不存在")
		}
		return false, err
	}

	// 检查是否已点赞 (target_type=1表示视频)
	isLiked, err := s.likeRepo.IsLiked(userID, model.LikeTargetTypeVideo, int64(videoID))
	if err != nil {
		return false, err
	}

	likeCountKey := fmt.Sprintf("count:like:video:%d", videoID)
	userLikedKey := fmt.Sprintf("user:%d:liked:videos", userID)

	if isLiked {
		// 取消点赞
		if err := s.likeRepo.Delete(userID, model.LikeTargetTypeVideo, int64(videoID)); err != nil {
			return false, err
		}

		// Redis计数-1
		redis.Client.Decr(ctx, likeCountKey)
		redis.Client.SRem(ctx, userLikedKey, videoID)

		return false, nil
	} else {
		// 点赞
		like := &model.Like{
			UserID:     userID,
			TargetType: model.LikeTargetTypeVideo,
			TargetID:   int64(videoID),
		}
		if err := s.likeRepo.Create(like); err != nil {
			return false, err
		}

		// Redis计数+1
		redis.Client.Incr(ctx, likeCountKey)
		redis.Client.SAdd(ctx, userLikedKey, videoID)

		return true, nil
	}
}

// 获取视频点赞数
func (s *LikeService) GetLikeCount(videoID uint64) (int64, error) {
	ctx := context.Background()
	likeCountKey := fmt.Sprintf("count:like:video:%d", videoID)

	// 先从Redis获取
	countStr, err := redis.Get(ctx, likeCountKey)
	if err == nil && countStr != "" {
		count, _ := strconv.ParseInt(countStr, 10, 64)
		return count, nil
	}

	// Redis没有,从数据库查询
	count, err := s.likeRepo.CountByTarget(model.LikeTargetTypeVideo, int64(videoID))
	if err != nil {
		return 0, err
	}

	// 写入Redis
	redis.Set(ctx, likeCountKey, fmt.Sprintf("%d", count), 0) // 不过期

	return count, nil
}

// 检查用户是否点赞视频
func (s *LikeService) IsLiked(userID, videoID uint64) (bool, error) {
	ctx := context.Background()
	userLikedKey := fmt.Sprintf("user:%d:liked:videos", userID)

	// 先从Redis查询
	exists, err := redis.Client.SIsMember(ctx, userLikedKey, videoID).Result()
	if err == nil {
		return exists, nil
	}

	// Redis没有,查数据库
	isLiked, err := s.likeRepo.IsLiked(userID, model.LikeTargetTypeVideo, int64(videoID))
	if err != nil {
		return false, err
	}

	// 如果已点赞,写入Redis
	if isLiked {
		redis.Client.SAdd(ctx, userLikedKey, videoID)
	}

	return isLiked, nil
}

// 批量检查点赞状态(用于列表页)
func (s *LikeService) BatchCheckLiked(userID uint64, targetType int8, targetIDs []uint64) (map[uint64]bool, error) {
	// 1. 调用 Repository 的通用批量查询接口
	// 如果你的 likeRepo 还没有这个方法，请参考我下面提供的 Repo 代码去补充
	fmt.Printf("🔍 [BatchCheckLiked] 输入: userID=%d, targetType=%d, targetIDs=%v\n", userID, targetType, targetIDs)
	likedIDs, err := s.likeRepo.GetLikedTargetIDs(userID, targetType, targetIDs)
	if err != nil {
		return nil, err
	}

	// 2. 将结果转为 Map，方便查找
	fmt.Printf("🔍 [BatchCheckLiked] 数据库返回的已点赞IDs: %v\n", likedIDs)
	result := make(map[uint64]bool)

	// 初始化所有 ID 为 false (可选，不做也行，Go map 默认 false)
	for _, id := range targetIDs {
		result[id] = false
	}

	// 将查到的 ID 设为 true
	for _, id := range likedIDs {
		result[uint64(id)] = true
	}
	fmt.Printf("🔍 [BatchCheckLiked] 最终返回的Map: %+v\n", result)
	return result, nil
}

// 点赞/取消点赞图片
func (s *LikeService) ToggleImageLike(userID, imageID uint64) (bool, error) {
	ctx := context.Background()

	// 检查是否已点赞 (target_type=2表示图片)
	isLiked, err := s.likeRepo.IsLiked(userID, model.LikeTargetTypeImage, int64(imageID))
	if err != nil {
		return false, err
	}

	likeCountKey := fmt.Sprintf("count:like:image:%d", imageID)
	userLikedKey := fmt.Sprintf("user:%d:liked:images", userID)

	if isLiked {
		// 取消点赞
		if err := s.likeRepo.Delete(userID, model.LikeTargetTypeImage, int64(imageID)); err != nil {
			return false, err
		}

		// Redis计数安全处理，避免负数
		val, _ := redis.Client.Get(ctx, likeCountKey).Int64()
		if val > 0 {
			redis.Client.Decr(ctx, likeCountKey)
		} else {
			// Redis没有值或已经是0 → 用数据库真实值覆盖
			count, _ := s.likeRepo.CountByTarget(model.LikeTargetTypeImage, int64(imageID))
			redis.Client.Set(ctx, likeCountKey, fmt.Sprintf("%d", count), 0)
		}

		redis.Client.SRem(ctx, userLikedKey, imageID)
		return false, nil
	} else {
		// 点赞
		like := &model.Like{
			UserID:     userID,
			TargetType: model.LikeTargetTypeImage,
			TargetID:   int64(imageID),
		}
		if err := s.likeRepo.Create(like); err != nil {
			return false, err
		}

		// Redis计数+1（如果不存在则初始化为1）
		redis.Client.Incr(ctx, likeCountKey)
		redis.Client.SAdd(ctx, userLikedKey, imageID)

		return true, nil
	}
}

// 检查用户是否点赞图片
func (s *LikeService) IsImageLiked(userID, imageID uint64) (bool, error) {
	ctx := context.Background()
	userLikedKey := fmt.Sprintf("user:%d:liked:images", userID)

	// 先从 Redis 查询
	exists, err := redis.Client.SIsMember(ctx, userLikedKey, imageID).Result()
	if err == nil {
		return exists, nil
	}

	// Redis 没有，查数据库
	isLiked, err := s.likeRepo.IsLiked(userID, model.LikeTargetTypeImage, int64(imageID))
	if err != nil {
		return false, err
	}

	// 如果已点赞，写入 Redis
	if isLiked {
		redis.Client.SAdd(ctx, userLikedKey, imageID)
	}

	return isLiked, nil
}

// 获取图片点赞数
func (s *LikeService) GetImageLikeCount(imageID uint64) (int64, error) {
	ctx := context.Background()
	likeCountKey := fmt.Sprintf("count:like:image:%d", imageID)

	// 先从Redis获取
	countStr, err := redis.Get(ctx, likeCountKey)
	if err == nil && countStr != "" {
		count, _ := strconv.ParseInt(countStr, 10, 64)
		if count >= 0 {
			return count, nil
		}
	}

	// Redis没有或返回负数 → 从数据库查询
	count, err := s.likeRepo.CountByTarget(model.LikeTargetTypeImage, int64(imageID))
	if err != nil {
		return 0, err
	}

	// 写入Redis，保证不会是负数
	redis.Set(ctx, likeCountKey, fmt.Sprintf("%d", count), 0)

	return count, nil
}

// 评论点赞/取消点赞
// 评论点赞/取消点赞
func (s *LikeService) ToggleCommentLike(userID, commentID uint64) (bool, error) {
	ctx := context.Background()

	isLiked, err := s.likeRepo.IsLiked(userID, model.LikeTargetTypeComment, int64(commentID))
	if err != nil {
		return false, err
	}

	likeCountKey := fmt.Sprintf("count:like:comment:%d", commentID)
	userLikedKey := fmt.Sprintf("user:%d:liked:comments", userID)

	if isLiked {
		// === 取消点赞 ===
		// 1. 删 Like 记录
		if err := s.likeRepo.Delete(userID, model.LikeTargetTypeComment, int64(commentID)); err != nil {
			return false, err
		}

		// 2. ⭐⭐ 关键修正：数据库 comments 表计数 -1
		if err := s.commentRepo.DecrLikeCount(commentID); err != nil {
			// 建议加日志，但不要阻断流程
			fmt.Printf("DB Decr failed: %v\n", err)
		} else {
			fmt.Printf("✅ [DEBUG] 评论计数 -1 成功\n")
		}

		// 3. Redis 计数 -1
		redis.Client.Decr(ctx, likeCountKey)
		redis.Client.SRem(ctx, userLikedKey, commentID)

		return false, nil
	} else {
		// === 点赞 ===
		// 1. 加 Like 记录
		like := &model.Like{
			UserID:     userID,
			TargetType: model.LikeTargetTypeComment,
			TargetID:   int64(commentID),
		}
		if err := s.likeRepo.Create(like); err != nil {
			return false, err
		}

		// 2. ⭐⭐ 关键修正：数据库 comments 表计数 +1
		if err := s.commentRepo.IncrLikeCount(commentID); err != nil {
			fmt.Printf("DB Incr failed: %v\n", err)
		} else {
			fmt.Printf("✅ [DEBUG] 评论计数 +1 成功\n")
		}

		// 3. Redis 计数 +1
		redis.Client.Incr(ctx, likeCountKey)
		redis.Client.SAdd(ctx, userLikedKey, commentID)

		return true, nil
	}
}

// 检查是否点赞评论
func (s *LikeService) IsCommentLiked(userID, commentID uint64) (bool, error) {
	ctx := context.Background()
	userLikedKey := fmt.Sprintf("user:%d:liked:comments", userID)

	exists, err := redis.Client.SIsMember(ctx, userLikedKey, commentID).Result()
	if err == nil {
		return exists, nil
	}

	isLiked, err := s.likeRepo.IsLiked(userID, model.LikeTargetTypeComment, int64(commentID))
	if err != nil {
		return false, err
	}

	if isLiked {
		redis.Client.SAdd(ctx, userLikedKey, commentID)
	}

	return isLiked, nil
}

// 获取评论点赞数
func (s *LikeService) GetCommentLikeCount(commentID uint64) (int64, error) {
	ctx := context.Background()
	likeCountKey := fmt.Sprintf("count:like:comment:%d", commentID)

	countStr, err := redis.Get(ctx, likeCountKey)
	if err == nil && countStr != "" {
		count, _ := strconv.ParseInt(countStr, 10, 64)
		if count >= 0 {
			return count, nil
		}
	}

	count, err := s.likeRepo.CountByTarget(model.LikeTargetTypeComment, int64(commentID))
	if err != nil {
		return 0, err
	}

	redis.Set(ctx, likeCountKey, fmt.Sprintf("%d", count), 0)
	return count, nil
}
