package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"eap-simulator/models"
	"eap-simulator/service"
	"eap-simulator/utils"
)

type SMLHandler struct {
	smlService *service.SMLService
}

func NewSMLHandler(smlService *service.SMLService) *SMLHandler {
	return &SMLHandler{
		smlService: smlService,
	}
}

func (h *SMLHandler) GetTree(c *gin.Context) {
	userID, exists := c.Get("userID")
	if !exists {
		utils.ErrorResponse(c, http.StatusUnauthorized, "User not authenticated")
		return
	}

	nodes, err := h.smlService.GetTree(userID.(int))
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Database error")
		return
	}

	utils.SuccessResponse(c, http.StatusOK, nodes)
}

func (h *SMLHandler) GetByID(c *gin.Context) {
	userID, exists := c.Get("userID")
	if !exists {
		utils.ErrorResponse(c, http.StatusUnauthorized, "User not authenticated")
		return
	}

	node, err := h.smlService.GetByID(utils.ParseInt(c.Param("id")), userID.(int))
	if err != nil {
		utils.ErrorResponse(c, http.StatusNotFound, err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusOK, node)
}

func (h *SMLHandler) Create(c *gin.Context) {
	var req models.SMLNodeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}

	userID, exists := c.Get("userID")
	if !exists {
		utils.ErrorResponse(c, http.StatusUnauthorized, "User not authenticated")
		return
	}

	id, err := h.smlService.Create(userID.(int), &req)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusCreated, gin.H{"id": id})
}

func (h *SMLHandler) Update(c *gin.Context) {
	var req models.SMLNodeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}

	userID, exists := c.Get("userID")
	if !exists {
		utils.ErrorResponse(c, http.StatusUnauthorized, "User not authenticated")
		return
	}

	err := h.smlService.Update(utils.ParseInt(c.Param("id")), userID.(int), &req)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusOK, nil)
}

func (h *SMLHandler) Delete(c *gin.Context) {
	userID, exists := c.Get("userID")
	if !exists {
		utils.ErrorResponse(c, http.StatusUnauthorized, "User not authenticated")
		return
	}

	err := h.smlService.Delete(utils.ParseInt(c.Param("id")), userID.(int))
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusOK, nil)
}

func (h *SMLHandler) CountChildren(c *gin.Context) {
	_, exists := c.Get("userID")
	if !exists {
		utils.ErrorResponse(c, http.StatusUnauthorized, "User not authenticated")
		return
	}

	id := utils.ParseInt(c.Param("id"))
	count, err := h.smlService.CountChildren(id)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Database error")
		return
	}

	utils.SuccessResponse(c, http.StatusOK, count)
}
