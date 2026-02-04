package model

import "time"

type Collection struct {
	ID         uint64    `json:"id" gorm:"primaryKey;column:id"`
	UserID     uint64    `json:"user_id" gorm:"column:user_id;not null"`
	TargetType int8      `json:"target_type" gorm:"column:target_type;not null"` // 1视频,2图像,3经验帖
	TargetID   int64     `json:"target_id" gorm:"column:target_id;not null"`
	CreatedAt  time.Time `json:"created_at" gorm:"column:created_at"`
}

func (Collection) TableName() string {
	return "collections"
}

// 收藏目标类型常量
const (
	CollectionTargetTypeVideo      int8 = 1
	CollectionTargetTypeImage      int8 = 2
	CollectionTargetTypeExperience int8 = 3
)
