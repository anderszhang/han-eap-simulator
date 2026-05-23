package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"hh_eap_simualator/models"
	"hh_eap_simualator/service"
	"hh_eap_simualator/utils"
)

type AutoReplyHandler struct {
	autoReplyService *service.AutoReplyService
}

func NewAutoReplyHandler(autoReplyService *service.AutoReplyService) *AutoReplyHandler {
	return &AutoReplyHandler{autoReplyService: autoReplyService}
}

func (h *AutoReplyHandler) GetAll(c *gin.Context) {
	var query models.AutoReplyQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}
	if query.Page <= 0 {
		query.Page = 1
	}
	if query.PageSize <= 0 {
		query.PageSize = 10
	}

	items, total, err := h.autoReplyService.GetAll(query)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Database error")
		return
	}

	totalPages := (total + query.PageSize - 1) / query.PageSize
	utils.SuccessResponse(c, http.StatusOK, gin.H{
		"data":       items,
		"total":      total,
		"page":       query.Page,
		"pageSize":   query.PageSize,
		"totalPages": totalPages,
	})
}

func (h *AutoReplyHandler) GetByID(c *gin.Context) {
	id := utils.ParseInt(c.Param("id"))
	userID, _ := c.Get("userID")
	item, err := h.autoReplyService.GetByID(id, userID.(int))
	if err != nil {
		utils.ErrorResponse(c, http.StatusNotFound, err.Error())
		return
	}
	utils.SuccessResponse(c, http.StatusOK, item)
}

func (h *AutoReplyHandler) Create(c *gin.Context) {
	var req models.AutoReplyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}

	userID, exists := c.Get("userID")
	if !exists {
		utils.ErrorResponse(c, http.StatusUnauthorized, "User not authenticated")
		return
	}

	id, err := h.autoReplyService.Create(&req, userID.(int))
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusCreated, gin.H{"id": id})
}

func (h *AutoReplyHandler) Update(c *gin.Context) {
	var req models.AutoReplyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}

	id := utils.ParseInt(c.Param("id"))
	userID, _ := c.Get("userID")
	if err := h.autoReplyService.Update(id, &req, userID.(int)); err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusOK, nil)
}

func (h *AutoReplyHandler) Delete(c *gin.Context) {
	id := utils.ParseInt(c.Param("id"))
	userID, _ := c.Get("userID")
	if err := h.autoReplyService.Delete(id, userID.(int)); err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}
	utils.SuccessResponse(c, http.StatusOK, nil)
}

func (h *AutoReplyHandler) GetSmlContent(c *gin.Context) {
	smlID, err := strconv.Atoi(c.Param("smlId"))
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid SML ID")
		return
	}
	content, err := h.autoReplyService.GetSmlContent(smlID)
	if err != nil {
		utils.ErrorResponse(c, http.StatusNotFound, "SML content not found")
		return
	}
	utils.SuccessResponse(c, http.StatusOK, gin.H{"content": content})
}
