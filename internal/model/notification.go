package model

import "time"

type Notification struct {
	ID        uint64    `gorm:"primaryKey;autoIncrement" json:"id"`
	UserID    uint64    `gorm:"not null;index:idx_user_read" json:"user_id"`
	Type      int8      `gorm:"not null" json:"type"` // 1:点赞 2:评论 3:关注 4:系统通知
	Content   string    `gorm:"type:text" json:"content"`
	RelatedID *uint64   `json:"related_id,omitempty"` // 关联内容ID（视频/图片/评论等）
	IsRead    bool      `gorm:"default:false;index:idx_user_read" json:"is_read"`
	CreatedAt time.Time `gorm:"index:idx_created" json:"created_at"`

	// 关联查询（可选，用于返回更丰富的信息）
	FromUser *User `gorm:"foreignKey:RelatedID" json:"from_user,omitempty"`
}

func (Notification) TableName() string {
	return "notifications"
}

// 通知类型常量
const (
	NotificationTypeLike    = 1 // 点赞
	NotificationTypeComment = 2 // 评论
	NotificationTypeFollow  = 3 // 关注
	NotificationTypeSystem  = 4 // 系统通知
)
