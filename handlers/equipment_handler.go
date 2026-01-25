package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"eap-simulator/models"
	"eap-simulator/service"
	"eap-simulator/utils"
)

type EquipmentHandler struct {
	equipmentService *service.EquipmentService
}

func NewEquipmentHandler(equipmentService *service.EquipmentService) *EquipmentHandler {
	return &EquipmentHandler{
		equipmentService: equipmentService,
	}
}

func (h *EquipmentHandler) GetAll(c *gin.Context) {
	var query models.EquipmentQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}

	roleID, exists := c.Get("roleID")
	if !exists {
		utils.ErrorResponse(c, http.StatusUnauthorized, "User role not found")
		return
	}

	userID := roleID.(int)

	if query.Page <= 0 {
		query.Page = 1
	}
	if query.PageSize <= 0 {
		query.PageSize = 10
	}

	equipments, total, err := h.equipmentService.GetAll(userID, query)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Database error")
		return
	}

	totalPages := (total + query.PageSize - 1) / query.PageSize

	response := models.EquipmentListResponse{
		Data:       equipments,
		Total:      total,
		Page:       query.Page,
		PageSize:   query.PageSize,
		TotalPages: totalPages,
	}

	utils.SuccessResponse(c, http.StatusOK, response)
}

func (h *EquipmentHandler) GetByID(c *gin.Context) {
	roleID, exists := c.Get("roleID")
	if !exists {
		utils.ErrorResponse(c, http.StatusUnauthorized, "User role not found")
		return
	}

	userID := roleID.(int)

	equipment, err := h.equipmentService.GetByID(utils.ParseInt(c.Param("id")), userID)
	if err != nil {
		utils.ErrorResponse(c, http.StatusNotFound, err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusOK, equipment)
}

func (h *EquipmentHandler) Create(c *gin.Context) {
	var req models.EquipmentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}

	userID, exists := c.Get("userID")
	if !exists {
		utils.ErrorResponse(c, http.StatusUnauthorized, "User not authenticated")
		return
	}

	id, err := h.equipmentService.Create(&req, userID.(int))
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusCreated, gin.H{"id": id})
}

func (h *EquipmentHandler) Update(c *gin.Context) {
	var req models.EquipmentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}

	roleID, exists := c.Get("roleID")
	if !exists {
		utils.ErrorResponse(c, http.StatusUnauthorized, "User role not found")
		return
	}

	userID := roleID.(int)

	err := h.equipmentService.Update(utils.ParseInt(c.Param("id")), &req, userID)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusOK, nil)
}

func (h *EquipmentHandler) Delete(c *gin.Context) {
	roleID, exists := c.Get("roleID")
	if !exists {
		utils.ErrorResponse(c, http.StatusUnauthorized, "User role not found")
		return
	}

	userID := roleID.(int)

	err := h.equipmentService.Delete(utils.ParseInt(c.Param("id")), userID)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusOK, nil)
}
