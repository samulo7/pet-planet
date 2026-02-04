package model

import "time"

type UserFollow struct {
	ID         uint64    `json:"id" gorm:"primaryKey;column:id"`
	FollowerID uint64    `json:"follower_id" gorm:"column:follower_id;not null"` // 关注者
	FolloweeID uint64    `json:"followee_id" gorm:"column:followee_id;not null"` // 被关注者
	CreatedAt  time.Time `json:"created_at" gorm:"column:created_at"`

	// 关联查询
	Follower *User `json:"follower,omitempty" gorm:"foreignKey:FollowerID"` // 关注者信息
	Followee *User `json:"followee,omitempty" gorm:"foreignKey:FolloweeID"` // 被关注者信息
}

func (UserFollow) TableName() string {
	return "user_follows"
}
