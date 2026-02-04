package model

import "time"

type Image struct {
	ID           uint64    `json:"id" gorm:"primaryKey;column:id"`
	UserID       uint64    `json:"user_id" gorm:"column:user_id;not null"`
	Title        string    `json:"title" gorm:"column:title;size:200"`
	Description  string    `json:"description" gorm:"column:description;type:text"`
	ImageURL     string    `json:"image_url" gorm:"column:image_url;size:500;not null"`
	ThumbnailURL string    `json:"thumbnail_url" gorm:"column:thumbnail_url;size:500"`
	Type         int8      `json:"type" gorm:"column:type;default:1"` // 1用户上传,2AI生成
	AIPrompt     string    `json:"ai_prompt" gorm:"column:ai_prompt;type:text"`
	Width        int       `json:"width" gorm:"column:width"`
	Height       int       `json:"height" gorm:"column:height"`
	FileSize     int64     `json:"file_size" gorm:"column:file_size"`
	ViewCount    int       `json:"view_count" gorm:"column:view_count;default:0"`
	LikeCount    int       `json:"like_count" gorm:"column:like_count;default:0"`
	CommentCount int       `json:"comment_count" gorm:"column:comment_count;default:0"`
	Status       int8      `json:"status" gorm:"column:status;default:1"`
	CreatedAt    time.Time `json:"created_at" gorm:"column:created_at"`
	UpdatedAt    time.Time `json:"updated_at" gorm:"column:updated_at"`

	// 关联查询
	User *User       `json:"user,omitempty" gorm:"foreignKey:UserID"`
	Tags []*ImageTag `json:"tags,omitempty" gorm:"foreignKey:ImageID"`
}

func (Image) TableName() string {
	return "images"
}

// 图像类型常量
const (
	ImageTypeUserUpload int8 = 1
	ImageTypeAIGenerate int8 = 2
)

// 图像状态常量
const (
	ImageStatusNormal int8 = 1
)

type ImageTag struct {
	ID        uint64    `json:"id" gorm:"primaryKey;column:id"`
	ImageID   uint64    `json:"image_id" gorm:"column:image_id;not null"`
	Tag       string    `json:"tag" gorm:"column:tag;size:50;not null"`
	CreatedAt time.Time `json:"created_at" gorm:"column:created_at"`
}

func (ImageTag) TableName() string {
	return "image_tags"
}
