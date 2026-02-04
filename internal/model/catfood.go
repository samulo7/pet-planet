// internal/model/catfood.go
package model

import (
	"time"
)

type Catfood struct {
	ID                 int64     `json:"id" gorm:"primaryKey"`
	Name               string    `json:"name" gorm:"type:varchar(200)"`
	Brand              string    `json:"brand" gorm:"type:varchar(100);index"`
	Description        string    `json:"description" gorm:"type:text"`
	ImageURL           string    `json:"image_url" gorm:"type:varchar(500)"`
	Price              float64   `json:"price" gorm:"type:decimal(10,2)"`
	SuitableAge        string    `json:"suitable_age" gorm:"type:varchar(50)"`
	SuitableBreed      string    `json:"suitable_breed" gorm:"type:varchar(200)"`
	HealthCondition    string    `json:"health_condition" gorm:"type:text"`
	Ingredients        string    `json:"ingredients" gorm:"type:text"`
	Rating             float64   `json:"rating" gorm:"type:decimal(3,2);default:0;index"`
	ReviewCount        int       `json:"review_count" gorm:"default:0"`
	VerifiedOrderCount int       `json:"verified_order_count" gorm:"default:0"`
	Status             int       `json:"status" gorm:"default:1"`
	CreatedAt          time.Time `json:"created_at"`
	UpdatedAt          time.Time `json:"updated_at"`

	// 关联
	Nutrients *CatfoodNutrient `json:"nutrients,omitempty" gorm:"foreignKey:CatfoodID"`
}

func (Catfood) TableName() string {
	return "catfoods"
}

// internal/model/catfood_nutrient.go
type CatfoodNutrient struct {
	ID             int64     `json:"id" gorm:"primaryKey"`
	CatfoodID      int64     `json:"catfood_id" gorm:"index"`
	Protein        float64   `json:"protein" gorm:"type:decimal(5,2)"`
	Fat            float64   `json:"fat" gorm:"type:decimal(5,2)"`
	Fiber          float64   `json:"fiber" gorm:"type:decimal(5,2)"`
	Moisture       float64   `json:"moisture" gorm:"type:decimal(5,2)"`
	Ash            float64   `json:"ash" gorm:"type:decimal(5,2)"`
	Calcium        float64   `json:"calcium" gorm:"type:decimal(5,2)"`
	Phosphorus     float64   `json:"phosphorus" gorm:"type:decimal(5,2)"`
	OtherNutrients string    `json:"other_nutrients" gorm:"type:json"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

func (CatfoodNutrient) TableName() string {
	return "catfood_nutrients"
}

// internal/model/catfood_recommendation.go
type CatfoodRecommendation struct {
	ID        int64     `json:"id" gorm:"primaryKey"`
	UserID    int64     `json:"user_id" gorm:"index"`
	CatID     *int64    `json:"cat_id"`
	CatfoodID int64     `json:"catfood_id"`
	Reason    string    `json:"reason" gorm:"type:text"`
	Score     float64   `json:"score" gorm:"type:decimal(5,2)"`
	CreatedAt time.Time `json:"created_at"`

	// 关联
	Catfood *Catfood `json:"catfood,omitempty" gorm:"foreignKey:CatfoodID"`
	Cat     *UserCat `json:"cat,omitempty" gorm:"foreignKey:CatID"`
}

func (CatfoodRecommendation) TableName() string {
	return "catfood_recommendations"
}

// internal/model/catfood_review.go
type CatfoodReview struct {
	ID        int64  `json:"id" gorm:"primaryKey"`
	CatfoodID int64  `json:"catfood_id" gorm:"index"`
	UserID    int64  `json:"user_id" gorm:"index"`
	Rating    int    `json:"rating"` // 1-5
	Content   string `json:"content" gorm:"type:text"`
	// 验证相关
	HasVerifiedOrder bool    `json:"has_verified_order" gorm:"default:false"`
	OrderImageURL    *string `json:"order_image_url" gorm:"type:varchar(500)"`
	// 内容质量
	HasImages bool    `json:"has_images" gorm:"default:false"` // 新增
	HasVideo  bool    `json:"has_video" gorm:"default:false"`  // 新增
	Images    *string `json:"images" gorm:"type:json"`         // 新增: JSON数组
	//Images *string `json:"images" gorm:"type:json"`

	// 可信度
	TrustScore int `json:"trust_score" gorm:"default:10;index"` // 新增

	LikeCount int       `json:"like_count" gorm:"default:0"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	// 关联
	User User `json:"user,omitempty" gorm:"foreignKey:UserID"`
}

func (CatfoodReview) TableName() string {
	return "catfood_reviews"
}
