package repository

import (
	"pet-planet/internal/model"

	"gorm.io/gorm"
)

type NotificationRepository struct {
	db *gorm.DB
}

func NewNotificationRepository(db *gorm.DB) *NotificationRepository {
	return &NotificationRepository{db: db}
}

// 创建通知
func (r *NotificationRepository) Create(notification *model.Notification) error {
	return r.db.Create(notification).Error
}

// 获取通知列表
func (r *NotificationRepository) GetList(userID uint64, page, pageSize int) ([]*model.Notification, int64, error) {
	var notifications []*model.Notification
	var total int64

	offset := (page - 1) * pageSize

	// 查询总数
	if err := r.db.Model(&model.Notification{}).
		Where("user_id = ?", userID).
		Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 查询列表
	if err := r.db.Where("user_id = ?", userID).
		Order("created_at DESC").
		Offset(offset).
		Limit(pageSize).
		Find(&notifications).Error; err != nil {
		return nil, 0, err
	}

	return notifications, total, nil
}

// 标记为已读
func (r *NotificationRepository) MarkAsRead(userID uint64, notificationIDs []uint64) error {
	if len(notificationIDs) == 0 {
		// 标记所有为已读
		return r.db.Model(&model.Notification{}).
			Where("user_id = ? AND is_read = ?", userID, false).
			Update("is_read", true).Error
	}

	// 标记指定通知为已读
	return r.db.Model(&model.Notification{}).
		Where("user_id = ? AND id IN ?", userID, notificationIDs).
		Update("is_read", true).Error
}

// 获取未读数量
func (r *NotificationRepository) GetUnreadCount(userID uint64) (int64, error) {
	var count int64
	err := r.db.Model(&model.Notification{}).
		Where("user_id = ? AND is_read = ?", userID, false).
		Count(&count).Error
	return count, err
}

// 删除通知
func (r *NotificationRepository) Delete(userID, notificationID uint64) error {
	return r.db.Where("user_id = ? AND id = ?", userID, notificationID).
		Delete(&model.Notification{}).Error
}

// 批量创建通知（用于系统通知）
func (r *NotificationRepository) BatchCreate(notifications []*model.Notification) error {
	return r.db.Create(&notifications).Error
}
