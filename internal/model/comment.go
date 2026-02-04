package model

import "time"

type Comment struct {
	ID         uint64    `json:"id" gorm:"primaryKey;column:id"`
	UserID     uint64    `json:"user_id" gorm:"column:user_id;not null"`
	TargetType int8      `json:"target_type" gorm:"column:target_type;not null"` // 1视频,2图像,3经验帖
	TargetID   int64     `json:"target_id" gorm:"column:target_id;not null"`
	ParentID   *uint64   `json:"parent_id" gorm:"column:parent_id"` // 父评论ID(回复时使用)
	Content    string    `json:"content" gorm:"column:content;type:text;not null"`
	LikeCount  int       `json:"like_count" gorm:"column:like_count;default:0"`
	ReplyCount int       `json:"reply_count" gorm:"column:reply_count;default:0"`
	Status     int8      `json:"status" gorm:"column:status;default:1"` // 1正常,2已删除
	CreatedAt  time.Time `json:"created_at" gorm:"column:created_at"`
	UpdatedAt  time.Time `json:"updated_at" gorm:"column:updated_at"`

	// 关联查询
	User    *User      `json:"user,omitempty" gorm:"foreignKey:UserID"`
	Replies []*Comment `json:"replies,omitempty" gorm:"foreignKey:ParentID"` // 子评论列表
}

func (Comment) TableName() string {
	return "comments"
}

// 评论目标类型常量
const (
	CommentTargetTypeVideo      int8 = 1
	CommentTargetTypeImage      int8 = 2
	CommentTargetTypeExperience int8 = 3
)

// 评论状态常量
const (
	CommentStatusNormal  int8 = 1
	CommentStatusDeleted int8 = 2
)
