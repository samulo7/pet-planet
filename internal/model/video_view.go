package model

import "time"

type VideoView struct {
	ID        int64     `json:"id" gorm:"primaryKey"`
	VideoID   int64     `json:"video_id" gorm:"index"`
	UserID    int64     `json:"user_id" gorm:"index"` // 0表示匿名
	Duration  int       `json:"duration"`             // 观看时长(秒)
	Completed bool      `json:"completed"`            // 是否看完
	IP        string    `json:"ip"`
	UserAgent string    `json:"user_agent"`
	CreatedAt time.Time `json:"created_at" gorm:"index"`
}

func (VideoView) TableName() string {
	return "video_views"
}
