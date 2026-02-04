// internal/model/user_cat.go
package model

import "time"

type UserCat struct {
	ID                 int64     `json:"id" gorm:"primaryKey"`
	UserID             int64     `json:"user_id" gorm:"index"`
	Name               string    `json:"name" gorm:"type:varchar(50)"`
	Breed              string    `json:"breed" gorm:"type:varchar(50)"`
	Age                float64   `json:"age" gorm:"type:decimal(3,1)"`
	Weight             float64   `json:"weight" gorm:"type:decimal(4,2)"`
	Gender             int       `json:"gender"` // 1: 公, 2: 母
	HealthStatus       string    `json:"health_status" gorm:"type:text"`
	DietaryPreferences string    `json:"dietary_preferences" gorm:"type:text"`
	Avatar             string    `json:"avatar" gorm:"type:varchar(500)"`
	IsPrimary          bool      `json:"is_primary" gorm:"default:false"`
	CreatedAt          time.Time `json:"created_at"`
	UpdatedAt          time.Time `json:"updated_at"`
}

func (UserCat) TableName() string {
	return "user_cats"
}
