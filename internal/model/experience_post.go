package model

import (
	"database/sql/driver"
	"encoding/json"
	"time"
)

type ExperiencePost struct {
	ID           uint64    `gorm:"primaryKey;autoIncrement" json:"id"`
	UserID       uint64    `gorm:"not null;index:idx_user_id" json:"user_id"`
	Title        string    `gorm:"type:varchar(200);not null" json:"title"`
	Content      string    `gorm:"type:text;not null" json:"content"`
	CoverImage   string    `gorm:"type:varchar(500)" json:"cover_image,omitempty"`
	Category     string    `gorm:"type:varchar(50);index:idx_category" json:"category,omitempty"`
	Tags         Tags      `gorm:"type:json" json:"tags,omitempty"`
	ViewCount    int       `gorm:"default:0" json:"view_count"`
	LikeCount    int       `gorm:"default:0" json:"like_count"`
	CommentCount int       `gorm:"default:0" json:"comment_count"`
	CollectCount int       `gorm:"default:0" json:"collect_count"`
	Status       int8      `gorm:"default:1" json:"status"` // 1:正常 2:审核中 3:已删除
	CreatedAt    time.Time `gorm:"index:idx_created_at" json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`

	// 关联查询
	User     *User               `gorm:"foreignKey:UserID" json:"user,omitempty"`
	Media    []ExperienceMedia   `gorm:"foreignKey:PostID" json:"media,omitempty"`
	Catfoods []ExperienceCatfood `gorm:"foreignKey:PostID" json:"catfoods,omitempty"`
}

func (ExperiencePost) TableName() string {
	return "experience_posts"
}

// Tags 自定义类型，用于 JSON 数组
type Tags []string

func (t Tags) Value() (driver.Value, error) {
	if len(t) == 0 {
		return nil, nil
	}
	return json.Marshal(t)
}

func (t *Tags) Scan(value interface{}) error {
	if value == nil {
		*t = []string{}
		return nil
	}

	bytes, ok := value.([]byte)
	if !ok {
		return nil
	}

	return json.Unmarshal(bytes, t)
}

// ExperienceMedia 经验帖关联媒体
type ExperienceMedia struct {
	ID        uint64    `gorm:"primaryKey;autoIncrement" json:"id"`
	PostID    uint64    `gorm:"not null;index:idx_post_id" json:"post_id"`
	MediaType int8      `gorm:"not null" json:"media_type"` // 1:图片 2:视频
	MediaID   *uint64   `json:"media_id,omitempty"`
	MediaURL  string    `gorm:"type:varchar(500)" json:"media_url,omitempty"`
	Position  int       `gorm:"default:0" json:"position"`
	CreatedAt time.Time `json:"created_at"`
}

func (ExperienceMedia) TableName() string {
	return "experience_media"
}

// ExperienceCatfood 经验帖关联猫粮
type ExperienceCatfood struct {
	ID           uint64    `gorm:"primaryKey;autoIncrement" json:"id"`
	PostID       uint64    `gorm:"not null;index:idx_post_id" json:"post_id"`
	CatfoodID    uint64    `gorm:"not null;index:idx_catfood_id" json:"catfood_id"`
	OrderImageID *uint64   `json:"order_image_id,omitempty"`
	CreatedAt    time.Time `json:"created_at"`

	// 关联查询
	Catfood *Catfood `gorm:"foreignKey:CatfoodID" json:"catfood,omitempty"`
}

func (ExperienceCatfood) TableName() string {
	return "experience_catfood"
}
