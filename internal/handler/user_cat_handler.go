// internal/handler/user_cat_handler.go
package handler

import (
	"net/http"
	"pet-planet/internal/middleware"
	"pet-planet/internal/service"
	"strconv"

	"github.com/gin-gonic/gin"
)

type UserCatHandler struct {
	service *service.UserCatService
}

func NewUserCatHandler(service *service.UserCatService) *UserCatHandler {
	return &UserCatHandler{service: service}
}

// 添加猫咪档案
func (h *UserCatHandler) Create(c *gin.Context) {
	userID := middleware.GetCurrentUserID(c)

	var req service.CreateCatRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, gin.H{
			"code":    400,
			"message": "参数错误: " + err.Error(),
		})
		return
	}

	cat, err := h.service.Create(userID, req)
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
		"data":    cat,
	})
}

// 获取我的猫咪列表
func (h *UserCatHandler) GetList(c *gin.Context) {
	userID := middleware.GetCurrentUserID(c)

	cats, err := h.service.GetList(userID)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"code":    500,
			"message": "获取猫咪列表失败",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "success",
		"data": gin.H{
			"list":  cats,
			"total": len(cats),
		},
	})
}

// 获取猫咪详情
func (h *UserCatHandler) GetDetail(c *gin.Context) {
	userID := middleware.GetCurrentUserID(c)
	catID, _ := strconv.ParseInt(c.Param("id"), 10, 64)

	cat, err := h.service.GetDetail(catID, userID)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"code":    404,
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "success",
		"data":    cat,
	})
}

// 更新猫咪档案
func (h *UserCatHandler) Update(c *gin.Context) {
	userID := middleware.GetCurrentUserID(c)
	catID, _ := strconv.ParseInt(c.Param("id"), 10, 64)

	var req service.UpdateCatRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, gin.H{
			"code":    400,
			"message": "参数错误",
		})
		return
	}

	if err := h.service.Update(catID, userID, req); err != nil {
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

// 删除猫咪档案
func (h *UserCatHandler) Delete(c *gin.Context) {
	userID := middleware.GetCurrentUserID(c)
	catID, _ := strconv.ParseInt(c.Param("id"), 10, 64)

	if err := h.service.Delete(catID, userID); err != nil {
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

// 设置主猫咪
func (h *UserCatHandler) SetPrimary(c *gin.Context) {
	userID := middleware.GetCurrentUserID(c)
	catID, _ := strconv.ParseInt(c.Param("id"), 10, 64)

	if err := h.service.SetPrimary(catID, userID); err != nil {
		c.JSON(http.StatusOK, gin.H{
			"code":    500,
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "设置成功",
	})
}
