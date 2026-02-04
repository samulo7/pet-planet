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

type UserFollowService struct {
	followRepo *repository.UserFollowRepository
	userRepo   *repository.UserRepository
}

func NewUserFollowService(followRepo *repository.UserFollowRepository, userRepo *repository.UserRepository) *UserFollowService {
	return &UserFollowService{
		followRepo: followRepo,
		userRepo:   userRepo,
	}
}

// 关注/取消关注
func (s *UserFollowService) ToggleFollow(followerID, followeeID uint64) (bool, error) {
	// 不能关注自己
	if followerID == followeeID {
		return false, errors.New("不能关注自己")
	}

	// 检查被关注用户是否存在
	_, err := s.userRepo.FindByID(followeeID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return false, errors.New("用户不存在")
		}
		return false, err
	}

	ctx := context.Background()

	// 检查是否已关注
	isFollowing, err := s.followRepo.IsFollowing(followerID, followeeID)
	if err != nil {
		return false, err
	}

	followerCountKey := fmt.Sprintf("count:follower:user:%d", followeeID)   // 被关注者的粉丝数
	followingCountKey := fmt.Sprintf("count:following:user:%d", followerID) // 关注者的关注数
	userFollowingKey := fmt.Sprintf("user:%d:following", followerID)        // 关注者关注的用户列表

	if isFollowing {
		// 取消关注
		if err := s.followRepo.Delete(followerID, followeeID); err != nil {
			return false, err
		}

		// Redis计数-1
		redis.Client.Decr(ctx, followerCountKey)
		redis.Client.Decr(ctx, followingCountKey)
		redis.Client.SRem(ctx, userFollowingKey, followeeID)

		return false, nil
	} else {
		// 关注
		follow := &model.UserFollow{
			FollowerID: followerID,
			FolloweeID: followeeID,
		}
		if err := s.followRepo.Create(follow); err != nil {
			return false, err
		}

		// Redis计数+1
		redis.Client.Incr(ctx, followerCountKey)
		redis.Client.Incr(ctx, followingCountKey)
		redis.Client.SAdd(ctx, userFollowingKey, followeeID)

		return true, nil
	}
}

// 获取关注列表(我关注的人)
func (s *UserFollowService) GetFollowing(userID uint64, page, pageSize int) ([]*model.User, int64, error) {
	return s.followRepo.ListFollowing(userID, page, pageSize)
}

// 获取粉丝列表(关注我的人)
//
//	func (s *UserFollowService) GetFollowers(userID uint64, page, pageSize int) ([]*model.User, int64, error) {
//		return s.followRepo.ListFollowers(userID, page, pageSize)
//	}
func (s *UserFollowService) GetFollowers(userID uint64, page, pageSize int) ([]*model.User, int64, error) {
	followers, total, err := s.followRepo.ListFollowers(userID, page, pageSize)
	if err != nil {
		return nil, 0, err
	}

	ctx := context.Background()
	for _, u := range followers {
		// 粉丝数
		fc, _ := redis.Client.Get(ctx, fmt.Sprintf("count:follower:user:%d", u.ID)).Int64()
		u.FollowerCount = int(fc)

		// 关注数
		fgc, _ := redis.Client.Get(ctx, fmt.Sprintf("count:following:user:%d", u.ID)).Int64()
		u.FollowingCount = int(fgc)
	}

	return followers, total, nil
}

// 检查是否关注
func (s *UserFollowService) IsFollowing(followerID, followeeID uint64) (bool, error) {
	ctx := context.Background()
	userFollowingKey := fmt.Sprintf("user:%d:following", followerID)

	// 先从Redis查询
	exists, err := redis.Client.SIsMember(ctx, userFollowingKey, followeeID).Result()
	if err == nil {
		return exists, nil
	}

	// Redis没有,查数据库
	isFollowing, err := s.followRepo.IsFollowing(followerID, followeeID)
	if err != nil {
		return false, err
	}

	// 如果已关注,写入Redis
	if isFollowing {
		redis.Client.SAdd(ctx, userFollowingKey, followeeID)
	}

	return isFollowing, nil
}

// 获取粉丝数
func (s *UserFollowService) GetFollowerCount(userID uint64) (int64, error) {
	ctx := context.Background()
	followerCountKey := fmt.Sprintf("count:follower:user:%d", userID)

	// 先从Redis获取
	countStr, err := redis.Get(ctx, followerCountKey)
	if err == nil && countStr != "" {
		count, _ := strconv.ParseInt(countStr, 10, 64)
		return count, nil
	}

	// Redis没有,从数据库查询
	count, err := s.followRepo.CountFollowers(userID)
	if err != nil {
		return 0, err
	}

	// 写入Redis
	redis.Set(ctx, followerCountKey, fmt.Sprintf("%d", count), 0)

	return count, nil
}

// 获取关注数
func (s *UserFollowService) GetFollowingCount(userID uint64) (int64, error) {
	ctx := context.Background()
	followingCountKey := fmt.Sprintf("count:following:user:%d", userID)

	// 先从Redis获取
	countStr, err := redis.Get(ctx, followingCountKey)
	if err == nil && countStr != "" {
		count, _ := strconv.ParseInt(countStr, 10, 64)
		return count, nil
	}

	// Redis没有,从数据库查询
	count, err := s.followRepo.CountFollowing(userID)
	if err != nil {
		return 0, err
	}

	// 写入Redis
	redis.Set(ctx, followingCountKey, fmt.Sprintf("%d", count), 0)

	return count, nil
}

// 批量检查关注状态(用于用户列表页)
func (s *UserFollowService) BatchCheckFollowing(followerID uint64, followeeIDs []uint64) (map[uint64]bool, error) {
	return s.followRepo.BatchCheckFollowing(followerID, followeeIDs)
}
