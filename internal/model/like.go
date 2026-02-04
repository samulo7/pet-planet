package model

import "time"

type Like struct {
	ID         uint64    `json:"id" gorm:"primaryKey;column:id"`
	UserID     uint64    `json:"user_id" gorm:"column:user_id;not null"`
	TargetType int8      `json:"target_type" gorm:"column:target_type;not null"` // 1视频,2图像,3经验帖,4评论
	TargetID   int64     `json:"target_id" gorm:"column:target_id;not null"`
	CreatedAt  time.Time `json:"created_at" gorm:"column:created_at"`
}

func (Like) TableName() string {
	return "likes"
}

// 点赞目标类型常量
const (
	LikeTargetTypeVideo      int8 = 1
	LikeTargetTypeImage      int8 = 2
	LikeTargetTypeExperience int8 = 3
	LikeTargetTypeComment    int8 = 4
)
