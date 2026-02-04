package model

import "time"

type Danmu struct {
	ID        int64     `json:"id" gorm:"primaryKey"`
	VideoID   int64     `json:"video_id" gorm:"index"`
	UserID    int64     `json:"user_id" gorm:"index"`
	Content   string    `json:"content" gorm:"type:varchar(200)"`
	TimePoint float64   `json:"time_point"` // 弹幕出现时间点(秒)
	Color     string    `json:"color" gorm:"default:#FFFFFF"`
	CreatedAt time.Time `json:"created_at"`

	// 关联
	User User `json:"user,omitempty" gorm:"foreignKey:UserID"`
}

func (Danmu) TableName() string {
	return "danmu"
}
