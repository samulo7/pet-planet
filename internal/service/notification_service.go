// internal/service/notification_service.go
package service

import (
	"fmt"
	"pet-planet/internal/model"
	"pet-planet/internal/repository"
)

type NotificationService struct {
	notificationRepo *repository.NotificationRepository
	userRepo         *repository.UserRepository
}

func NewNotificationService(
	notificationRepo *repository.NotificationRepository,
	userRepo *repository.UserRepository,
) *NotificationService {
	return &NotificationService{
		notificationRepo: notificationRepo,
		userRepo:         userRepo,
	}
}

// 创建点赞通知
func (s *NotificationService) CreateLikeNotification(fromUserID, toUserID, targetID uint64, targetType string) error {
	// 不给自己发通知
	if fromUserID == toUserID {
		return nil
	}

	// 获取点赞用户信息
	fromUser, err := s.userRepo.GetByID(fromUserID)
	if err != nil {
		return err
	}

	var content string
	switch targetType {
	case "video":
		content = fmt.Sprintf("%s 赞了你的视频", fromUser.Username)
	case "image":
		content = fmt.Sprintf("%s 赞了你的图片", fromUser.Username)
	case "comment":
		content = fmt.Sprintf("%s 赞了你的评论", fromUser.Username)
	default:
		content = fmt.Sprintf("%s 赞了你", fromUser.Username)
	}

	notification := &model.Notification{
		UserID:    toUserID,
		Type:      model.NotificationTypeLike,
		Content:   content,
		RelatedID: &targetID,
		IsRead:    false,
	}

	return s.notificationRepo.Create(notification)
}

// 创建评论通知
func (s *NotificationService) CreateCommentNotification(fromUserID, toUserID, commentID uint64, targetType string) error {
	// 不给自己发通知
	if fromUserID == toUserID {
		return nil
	}

	// 获取评论用户信息
	fromUser, err := s.userRepo.GetByID(fromUserID)
	if err != nil {
		return err
	}

	var content string
	switch targetType {
	case "video":
		content = fmt.Sprintf("%s 评论了你的视频", fromUser.Username)
	case "image":
		content = fmt.Sprintf("%s 评论了你的图片", fromUser.Username)
	case "reply":
		content = fmt.Sprintf("%s 回复了你的评论", fromUser.Username)
	default:
		content = fmt.Sprintf("%s 评论了你", fromUser.Username)
	}

	notification := &model.Notification{
		UserID:    toUserID,
		Type:      model.NotificationTypeComment,
		Content:   content,
		RelatedID: &commentID,
		IsRead:    false,
	}

	return s.notificationRepo.Create(notification)
}

// 创建关注通知
func (s *NotificationService) CreateFollowNotification(fromUserID, toUserID uint64) error {
	// 不给自己发通知
	if fromUserID == toUserID {
		return nil
	}

	// 获取关注用户信息
	fromUser, err := s.userRepo.GetByID(fromUserID)
	if err != nil {
		return err
	}

	content := fmt.Sprintf("%s 关注了你", fromUser.Username)

	notification := &model.Notification{
		UserID:    toUserID,
		Type:      model.NotificationTypeFollow,
		Content:   content,
		RelatedID: &fromUserID,
		IsRead:    false,
	}

	return s.notificationRepo.Create(notification)
}

// 创建系统通知
func (s *NotificationService) CreateSystemNotification(userID uint64, content string) error {
	notification := &model.Notification{
		UserID:  userID,
		Type:    model.NotificationTypeSystem,
		Content: content,
		IsRead:  false,
	}

	return s.notificationRepo.Create(notification)
}

// 获取通知列表
func (s *NotificationService) GetList(userID uint64, page, pageSize int) ([]*model.Notification, int64, error) {
	return s.notificationRepo.GetList(userID, page, pageSize)
}

// 标记为已读
func (s *NotificationService) MarkAsRead(userID uint64, notificationIDs []uint64) error {
	return s.notificationRepo.MarkAsRead(userID, notificationIDs)
}

// 获取未读数量
func (s *NotificationService) GetUnreadCount(userID uint64) (int64, error) {
	return s.notificationRepo.GetUnreadCount(userID)
}

// 删除通知
func (s *NotificationService) Delete(userID, notificationID uint64) error {
	return s.notificationRepo.Delete(userID, notificationID)
}
