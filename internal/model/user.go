package model

import "time"

type User struct {
	ID              uint64    `gorm:"primaryKey;autoIncrement" json:"id"`
	Username        string    `gorm:"type:varchar(50);uniqueIndex;not null" json:"username"`
	Email           string    `gorm:"type:varchar(100);uniqueIndex" json:"email,omitempty"`
	Phone           string    `gorm:"type:varchar(20);uniqueIndex" json:"phone,omitempty"`
	PasswordHash    string    `gorm:"type:varchar(255);not null" json:"-"` // 不返回密码
	Avatar          string    `gorm:"type:varchar(500)" json:"avatar"`
	Nickname        string    `gorm:"type:varchar(50)" json:"nickname"`
	Bio             string    `gorm:"type:text" json:"bio"`
	Gender          int8      `gorm:"default:0" json:"gender"` // 0:未知 1:男 2:女
	FollowerCount   int       `gorm:"default:0" json:"follower_count"`
	FollowingCount  int       `gorm:"default:0" json:"following_count"`
	VideoCount      int       `gorm:"default:0" json:"video_count"`
	ExperienceCount int       `gorm:"default:0" json:"experience_count"`
	Status          int8      `gorm:"default:1" json:"status"` // 1:正常 2:封禁
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
	// 信誉度相关 (新增)
	ReputationScore    int `json:"reputation_score" gorm:"default:10;index"` // 新增
	VerifiedOrderCount int `json:"verified_order_count" gorm:"default:0"`    // 新增
}

func (User) TableName() string {
	return "users"
}
