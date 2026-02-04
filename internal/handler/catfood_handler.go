// internal/handler/catfood_handler.go
package handler

import (
	"net/http"
	"strconv"

	"pet-planet/internal/middleware"
	"pet-planet/internal/repository"
	"pet-planet/internal/service"

	"github.com/gin-gonic/gin"
)

type CatfoodHandler struct {
	service       *service.CatfoodService
	reviewService *service.CatfoodReviewService
}

func NewCatfoodHandler(
	service *service.CatfoodService,
	reviewService *service.CatfoodReviewService,
) *CatfoodHandler {
	return &CatfoodHandler{
		service:       service,
		reviewService: reviewService,
	}
}

// 获取猫粮列表
// GET /catfoods
func (h *CatfoodHandler) GetList(c *gin.Context) {
	// 解析查询参数
	filter := repository.CatfoodFilter{
		Keyword:     c.Query("keyword"),
		Brand:       c.Query("brand"),
		SuitableAge: c.Query("suitable_age"),
		Sort:        c.DefaultQuery("sort", "latest"),
		Page:        1,
		PageSize:    20,
	}

	if page, err := strconv.Atoi(c.DefaultQuery("page", "1")); err == nil {
		filter.Page = page
	}
	if pageSize, err := strconv.Atoi(c.DefaultQuery("page_size", "20")); err == nil {
		filter.PageSize = pageSize
	}
	if minPrice, err := strconv.ParseFloat(c.Query("min_price"), 64); err == nil {
		filter.MinPrice = minPrice
	}
	if maxPrice, err := strconv.ParseFloat(c.Query("max_price"), 64); err == nil {
		filter.MaxPrice = maxPrice
	}
	if minRating, err := strconv.ParseFloat(c.Query("min_rating"), 64); err == nil {
		filter.MinRating = minRating
	}

	catfoods, total, err := h.service.GetList(filter)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"code":    500,
			"message": "获取猫粮列表失败",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "success",
		"data": gin.H{
			"list":      catfoods,
			"total":     total,
			"page":      filter.Page,
			"page_size": filter.PageSize,
		},
	})
}

// 获取猫粮详情
// GET /catfoods/:id
func (h *CatfoodHandler) GetDetail(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)

	catfood, err := h.service.GetDetail(id)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"code":    404,
			"message": "猫粮不存在",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "success",
		"data":    catfood,
	})
}

// 获取猫粮营养成分
// GET /catfoods/:id/nutrients
func (h *CatfoodHandler) GetNutrients(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)

	nutrients, err := h.service.GetNutrients(id)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"code":    404,
			"message": "营养成分信息不存在",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "success",
		"data":    nutrients,
	})
}

// 获取猫粮推荐
// POST /catfoods/recommend
func (h *CatfoodHandler) Recommend(c *gin.Context) {
	userID := middleware.GetCurrentUserID(c)

	var req service.RecommendRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, gin.H{
			"code":    400,
			"message": "参数错误: " + err.Error(),
		})
		return
	}

	results, err := h.service.Recommend(userID, req)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"code":    500,
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "success",
		"data": gin.H{
			"list":  results,
			"total": len(results),
		},
	})
}

// 获取推荐历史
// GET /users/me/recommendations
func (h *CatfoodHandler) GetRecommendations(c *gin.Context) {
	userID := middleware.GetCurrentUserID(c)
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	recs, total, err := h.service.GetRecommendations(userID, page, pageSize)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"code":    500,
			"message": "获取推荐历史失败",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "success",
		"data": gin.H{
			"list":      recs,
			"total":     total,
			"page":      page,
			"page_size": pageSize,
		},
	})
}

// 发表评价
// POST /catfoods/:id/reviews
func (h *CatfoodHandler) CreateReview(c *gin.Context) {
	userID := middleware.GetCurrentUserID(c)
	// 🔍 添加调试日志
	//log.Printf("当前用户 ID: %d", userID)

	catfoodID, _ := strconv.ParseInt(c.Param("id"), 10, 64)

	var req service.CreateReviewRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, gin.H{
			"code":    400,
			"message": "参数错误: " + err.Error(),
		})
		return
	}

	review, err := h.reviewService.Create(userID, catfoodID, req)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"code":    500,
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "success",
		"data":    review,
	})
}

// 获取评价列表
// GET /catfoods/:id/reviews
func (h *CatfoodHandler) GetReviews(c *gin.Context) {
	catfoodID, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	reviews, total, err := h.reviewService.GetList(catfoodID, page, pageSize)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"code":    500,
			"message": "获取评价列表失败",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "success",
		"data": gin.H{
			"list":      reviews,
			"total":     total,
			"page":      page,
			"page_size": pageSize,
		},
	})
}

// 更新评价
// PUT /catfoods/:id/reviews/:reviewId
func (h *CatfoodHandler) UpdateReview(c *gin.Context) {
	userID := middleware.GetCurrentUserID(c)
	reviewID, _ := strconv.ParseInt(c.Param("reviewId"), 10, 64)

	var req service.UpdateReviewRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, gin.H{
			"code":    400,
			"message": "参数错误",
		})
		return
	}

	if err := h.reviewService.Update(userID, reviewID, req); err != nil {
		c.JSON(http.StatusOK, gin.H{
			"code":    500,
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "更新成功",
	})
}

// 删除评价
// DELETE /catfoods/:id/reviews/:reviewId
func (h *CatfoodHandler) DeleteReview(c *gin.Context) {
	userID := middleware.GetCurrentUserID(c)
	reviewID, _ := strconv.ParseInt(c.Param("reviewId"), 10, 64)

	if err := h.reviewService.Delete(userID, reviewID); err != nil {
		c.JSON(http.StatusOK, gin.H{
			"code":    500,
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "删除成功",
	})
}
