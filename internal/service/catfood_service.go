// internal/service/catfood_service.go
package service

import (
	"fmt"
	"math"
	"pet-planet/internal/model"
	"pet-planet/internal/repository"
	"sort"
	"strings"
)

type CatfoodService struct {
	catfoodRepo *repository.CatfoodRepository
	recRepo     *repository.CatfoodRecommendationRepository
	catRepo     *repository.UserCatRepository
}

func NewCatfoodService(
	catfoodRepo *repository.CatfoodRepository,
	recRepo *repository.CatfoodRecommendationRepository,
	catRepo *repository.UserCatRepository,
) *CatfoodService {
	return &CatfoodService{
		catfoodRepo: catfoodRepo,
		recRepo:     recRepo,
		catRepo:     catRepo,
	}
}

// 获取猫粮列表
func (s *CatfoodService) GetList(filter repository.CatfoodFilter) ([]model.Catfood, int64, error) {
	return s.catfoodRepo.GetList(filter)
}

// 获取猫粮详情
func (s *CatfoodService) GetDetail(id int64) (*model.Catfood, error) {
	return s.catfoodRepo.GetByID(id)
}

// 获取猫粮营养成分
func (s *CatfoodService) GetNutrients(catfoodID int64) (*model.CatfoodNutrient, error) {
	return s.catfoodRepo.GetNutrients(catfoodID)
}

// 🔥 核心推荐算法
func (s *CatfoodService) Recommend(userID int64, req RecommendRequest) ([]RecommendResult, error) {
	// 1. 获取猫咪信息
	var cat *model.UserCat
	var err error
	var shouldSaveRecord bool = false

	if req.CatID > 0 {
		cat, err = s.catRepo.GetByID(req.CatID)
		if err != nil {
			return nil, fmt.Errorf("猫咪信息不存在")
		}
		// 检查权限：确保是用户自己的猫咪  
		if cat.UserID != userID {
			return nil, fmt.Errorf("无权访问该猫咪档案")
		}
		shouldSaveRecord = true // 基于已保存档案的推荐才保存记录
	} else {
		// 使用临时传入的猫咪信息
		cat = &model.UserCat{
			Age:                req.Age,
			Weight:             req.Weight,
			Breed:              req.Breed,
			HealthStatus:       req.HealthStatus,
			DietaryPreferences: req.DietaryPreferences,
		}
		// 临时推荐不保存记录
	}

	// 2. 获取所有猫粮
	allCatfoods, err := s.catfoodRepo.GetAll()
	if err != nil {
		return nil, err
	}

	// 3. 计算每个猫粮的匹配分数
	var results []RecommendResult
	for _, catfood := range allCatfoods {
		score, reasons := s.calculateScore(cat, &catfood)

		results = append(results, RecommendResult{
			Catfood: catfood,
			Score:   score,
			Reasons: reasons,
		})
	}

	// 4. 按分数排序
	sort.Slice(results, func(i, j int) bool {
		return results[i].Score > results[j].Score
	})

	// 5. 取Top 10
	if len(results) > 10 {
		results = results[:10]
	}

	// 6. 只有基于已保存档案的推荐才保存记录
	if shouldSaveRecord {
		go s.saveRecommendations(userID, req.CatID, results)
	}

	return results, nil
}

// 计算匹配分数(规则引擎)
func (s *CatfoodService) calculateScore(cat *model.UserCat, catfood *model.Catfood) (float64, []string) {
	score := 0.0
	var reasons []string

	// 规则1: 年龄匹配 (30分)
	ageScore, ageReason := s.scoreAge(cat.Age, catfood.SuitableAge)
	score += ageScore
	if ageReason != "" {
		reasons = append(reasons, ageReason)
	}

	// 规则2: 健康状况匹配 (25分)
	healthScore, healthReason := s.scoreHealth(cat.HealthStatus, catfood.HealthCondition, catfood.Nutrients)
	score += healthScore
	if healthReason != "" {
		reasons = append(reasons, healthReason)
	}

	// 规则3: 品种匹配 (15分)
	breedScore, breedReason := s.scoreBreed(cat.Breed, catfood.SuitableBreed)
	score += breedScore
	if breedReason != "" {
		reasons = append(reasons, breedReason)
	}

	// 规则4: 营养需求 (15分)
	nutrientScore, nutrientReason := s.scoreNutrients(cat, catfood.Nutrients)
	score += nutrientScore
	if nutrientReason != "" {
		reasons = append(reasons, nutrientReason)
	}

	// 规则5: 用户评分 (10分)
	ratingScore, ratingReason := s.scoreRating(catfood.Rating)
	score += ratingScore
	if ratingReason != "" {
		reasons = append(reasons, ratingReason)
	}

	// 规则6: 订单验证数 (5分)
	verifiedScore, verifiedReason := s.scoreVerified(catfood.VerifiedOrderCount)
	score += verifiedScore
	if verifiedReason != "" {
		reasons = append(reasons, verifiedReason)
	}

	return math.Round(score*100) / 100, reasons
}

// 年龄匹配评分
func (s *CatfoodService) scoreAge(catAge float64, suitableAge string) (float64, string) {
	suitableAge = strings.ToLower(suitableAge)

	if catAge < 1 && strings.Contains(suitableAge, "幼猫") {
		return 30, "适合幼猫生长发育需求"
	}
	if catAge >= 1 && catAge <= 7 && strings.Contains(suitableAge, "成猫") {
		return 30, "适合成猫日常营养"
	}
	if catAge > 7 && strings.Contains(suitableAge, "老年") {
		return 30, "适合老年猫易消化配方"
	}
	if strings.Contains(suitableAge, "全龄") || suitableAge == "" {
		return 20, "全年龄段适用"
	}

	return 10, ""
}

// 健康状况评分
func (s *CatfoodService) scoreHealth(catHealth, foodHealth string, nutrients *model.CatfoodNutrient) (float64, string) {
	if catHealth == "" {
		return 15, ""
	}

	catHealth = strings.ToLower(catHealth)
	foodHealth = strings.ToLower(foodHealth)

	// 肥胖猫需要低脂猫粮
	if strings.Contains(catHealth, "肥胖") {
		if nutrients != nil && nutrients.Fat < 12 {
			return 25, "低脂配方，有助于体重控制"
		}
		if strings.Contains(foodHealth, "减肥") || strings.Contains(foodHealth, "控重") {
			return 25, "专门的体重管理配方"
		}
		return 10, ""
	}

	// 肠胃敏感
	if strings.Contains(catHealth, "肠胃") || strings.Contains(catHealth, "消化") {
		if strings.Contains(foodHealth, "易消化") || strings.Contains(foodHealth, "肠胃") {
			return 25, "易消化配方，呵护肠胃"
		}
		if nutrients != nil && nutrients.Fiber >= 2 && nutrients.Fiber <= 4 {
			return 20, "适量纤维，促进消化"
		}
		return 10, ""
	}

	// 泌尿系统
	if strings.Contains(catHealth, "泌尿") || strings.Contains(catHealth, "结石") {
		if strings.Contains(foodHealth, "泌尿") {
			return 25, "泌尿系统护理配方"
		}
		return 10, ""
	}

	// 毛发护理
	if strings.Contains(catHealth, "毛发") || strings.Contains(catHealth, "掉毛") {
		if strings.Contains(foodHealth, "毛发") || strings.Contains(foodHealth, "美毛") {
			return 25, "美毛配方，改善毛发质量"
		}
		return 10, ""
	}

	// 健康猫咪
	if strings.Contains(catHealth, "健康") {
		return 20, ""
	}

	return 15, ""
}

// 品种匹配评分
func (s *CatfoodService) scoreBreed(catBreed, suitableBreed string) (float64, string) {
	if catBreed == "" || suitableBreed == "" {
		return 10, ""
	}

	catBreed = strings.ToLower(catBreed)
	suitableBreed = strings.ToLower(suitableBreed)

	if strings.Contains(suitableBreed, catBreed) {
		return 15, fmt.Sprintf("专为%s设计", catBreed)
	}

	if strings.Contains(suitableBreed, "全品种") {
		return 10, ""
	}

	return 5, ""
}

// 营养需求评分
func (s *CatfoodService) scoreNutrients(cat *model.UserCat, nutrients *model.CatfoodNutrient) (float64, string) {
	if nutrients == nil {
		return 5, ""
	}

	score := 0.0
	var reasons []string

	// 幼猫需要高蛋白高脂肪
	if cat.Age < 1 {
		if nutrients.Protein >= 35 {
			score += 8
			reasons = append(reasons, "高蛋白支持生长")
		}
		if nutrients.Fat >= 15 {
			score += 7
			reasons = append(reasons, "高脂肪提供能量")
		}
	}

	// 老年猫需要易消化
	if cat.Age > 7 {
		if nutrients.Protein >= 30 && nutrients.Protein <= 35 {
			score += 8
			reasons = append(reasons, "适量蛋白易吸收")
		}
		if nutrients.Fat < 15 {
			score += 7
			reasons = append(reasons, "低脂减轻负担")
		}
	}

	// 成猫均衡营养
	if cat.Age >= 1 && cat.Age <= 7 {
		if nutrients.Protein >= 30 && nutrients.Protein <= 40 {
			score += 8
		}
		if nutrients.Fat >= 12 && nutrients.Fat <= 18 {
			score += 7
		}
	}

	reason := ""
	if len(reasons) > 0 {
		reason = strings.Join(reasons, "，")
	}

	return score, reason
}

// 评分评分
func (s *CatfoodService) scoreRating(rating float64) (float64, string) {
	if rating >= 4.5 {
		return 10, "用户高度好评"
	}
	if rating >= 4.0 {
		return 8, "用户好评"
	}
	if rating >= 3.5 {
		return 6, ""
	}
	return 3, ""
}

// 订单验证评分
func (s *CatfoodService) scoreVerified(count int) (float64, string) {
	if count >= 100 {
		return 5, "已有100+真实订单验证"
	}
	if count >= 50 {
		return 4, "已有50+真实订单验证"
	}
	if count >= 10 {
		return 3, "已有真实订单验证"
	}
	return 1, ""
}

// 保存推荐记录
func (s *CatfoodService) saveRecommendations(userID, catID int64, results []RecommendResult) {
	var recs []model.CatfoodRecommendation
	// 只保存 Top 3
	maxSave := 3
	if len(results) < maxSave {
		maxSave = len(results)
	}
	for i := 0; i < maxSave; i++ {
		result := results[i]
		rec := model.CatfoodRecommendation{
			UserID:    userID,
			CatfoodID: result.Catfood.ID,
			Reason:    strings.Join(result.Reasons, ";"),
			Score:     result.Score,
		}

		if catID > 0 {
			rec.CatID = &catID
		}

		recs = append(recs, rec)
	}

	if len(recs) > 0 {
		s.recRepo.BatchCreate(recs)
	}
}

// 获取推荐历史
func (s *CatfoodService) GetRecommendations(userID int64, page, pageSize int) ([]model.CatfoodRecommendation, int64, error) {
	return s.recRepo.GetByUserID(userID, page, pageSize)
}

// 请求和响应结构
type RecommendRequest struct {
	CatID              int64   `json:"cat_id"`              // 猫咪ID(可选,优先使用)
	Age                float64 `json:"age"`                 // 年龄(岁)
	Weight             float64 `json:"weight"`              // 体重(kg)
	Breed              string  `json:"breed"`               // 品种
	HealthStatus       string  `json:"health_status"`       // 健康状况
	DietaryPreferences string  `json:"dietary_preferences"` // 饮食偏好
}

type RecommendResult struct {
	Catfood model.Catfood `json:"catfood"`
	Score   float64       `json:"score"`
	Reasons []string      `json:"reasons"`
}
