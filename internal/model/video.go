package model

import "time"

type Video struct {
	ID              uint64    `gorm:"primaryKey;autoIncrement" json:"id"`
	UserID          uint64    `gorm:"not null;index" json:"user_id"`
	Title           string    `gorm:"type:varchar(200);not null" json:"title"`
	Description     string    `gorm:"type:text" json:"description"`
	CoverURL        string    `gorm:"type:varchar(500)" json:"cover_url"`
	VideoURL        string    `gorm:"type:varchar(500);not null" json:"video_url"`
	TranscodedURL   string    `gorm:"type:varchar(500)" json:"transcoded_url"`
	Duration        int       `gorm:"default:0" json:"duration"`  // 秒
	FileSize        int64     `gorm:"default:0" json:"file_size"` // 字节
	Width           int       `gorm:"default:0" json:"width"`
	Height          int       `gorm:"default:0" json:"height"`
	ViewCount       int       `gorm:"default:0" json:"view_count"`
	LikeCount       int       `gorm:"default:0" json:"like_count"`
	CommentCount    int       `gorm:"default:0" json:"comment_count"`
	CollectCount    int       `gorm:"default:0" json:"collect_count"`
	TranscodeStatus int8      `gorm:"default:0" json:"transcode_status"` // 0:未转码 1:转码中 2:已完成 3:失败
	Status          int8      `gorm:"default:1" json:"status"`           // 1:正常 2:审核中 3:已删除
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
	IsLiked         bool      `json:"is_liked" gorm:"-"`
	IsCollected     bool      `json:"is_collected" gorm:"-"`

	// 关联用户
	User *User `gorm:"foreignKey:UserID" json:"user,omitempty"`
}

func (Video) TableName() string {
	return "videos"
}
