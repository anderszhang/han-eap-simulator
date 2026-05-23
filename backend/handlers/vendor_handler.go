package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"hh_eap_simualator/models"
	"hh_eap_simualator/service"
	"hh_eap_simualator/utils"
)

type VendorHandler struct {
	vendorService *service.VendorService
}

func NewVendorHandler(vendorService *service.VendorService) *VendorHandler {
	return &VendorHandler{vendorService: vendorService}
}

func (h *VendorHandler) GetAll(c *gin.Context) {
	var query models.VendorQuery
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

	vendors, total, err := h.vendorService.GetAll(query)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Database error")
		return
	}

	totalPages := (total + query.PageSize - 1) / query.PageSize
	if vendors == nil {
		vendors = []models.Vendor{}
	}

	utils.SuccessResponse(c, http.StatusOK, models.VendorListResponse{
		Data:       vendors,
		Total:      total,
		Page:       query.Page,
		PageSize:   query.PageSize,
		TotalPages: totalPages,
	})
}

func (h *VendorHandler) GetAllSimple(c *gin.Context) {
	items, err := h.vendorService.GetAllSimple()
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Database error")
		return
	}
	if items == nil {
		items = []models.Vendor{}
	}
	utils.SuccessResponse(c, http.StatusOK, items)
}

func (h *VendorHandler) GetByID(c *gin.Context) {
	id := utils.ParseInt(c.Param("id"))
	vendor, err := h.vendorService.GetByID(id)
	if err != nil {
		utils.ErrorResponse(c, http.StatusNotFound, err.Error())
		return
	}
	utils.SuccessResponse(c, http.StatusOK, vendor)
}

func (h *VendorHandler) Create(c *gin.Context) {
	var req models.VendorRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}

	userID, exists := c.Get("userID")
	if !exists {
		utils.ErrorResponse(c, http.StatusUnauthorized, "User not authenticated")
		return
	}

	id, err := h.vendorService.Create(&req, userID.(int))
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}
	utils.SuccessResponse(c, http.StatusCreated, gin.H{"id": id})
}

func (h *VendorHandler) Update(c *gin.Context) {
	id := utils.ParseInt(c.Param("id"))
	var req models.VendorRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}
	if err := h.vendorService.Update(id, &req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}
	utils.SuccessResponse(c, http.StatusOK, nil)
}

func (h *VendorHandler) Delete(c *gin.Context) {
	id := utils.ParseInt(c.Param("id"))
	if err := h.vendorService.Delete(id); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}
	utils.SuccessResponse(c, http.StatusOK, nil)
}

func (h *VendorHandler) Merge(c *gin.Context) {
	var req models.VendorMergeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}

	result, err := h.vendorService.MergeVendors(&req)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}
	utils.SuccessResponse(c, http.StatusOK, result)
}

func (h *VendorHandler) PreviewMerge(c *gin.Context) {
	var req models.VendorMergeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}

	result, err := h.vendorService.PreviewMergeVendors(&req)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}
	utils.SuccessResponse(c, http.StatusOK, result)
}

func (h *VendorHandler) GetModels(c *gin.Context) {
	id := utils.ParseInt(c.Param("id"))
	items, err := h.vendorService.GetModelsByVendorID(id)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}
	if items == nil {
		items = []models.EquipmentModel{}
	}
	utils.SuccessResponse(c, http.StatusOK, items)
}

func (h *VendorHandler) GetAllModels(c *gin.Context) {
	var query models.EquipmentModelQuery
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

	items, total, err := h.vendorService.GetAllModels(query)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Database error")
		return
	}

	totalPages := (total + query.PageSize - 1) / query.PageSize
	if items == nil {
		items = []models.EquipmentModel{}
	}

	utils.SuccessResponse(c, http.StatusOK, models.EquipmentModelListResponse{
		Data:       items,
		Total:      total,
		Page:       query.Page,
		PageSize:   query.PageSize,
		TotalPages: totalPages,
	})
}

func (h *VendorHandler) GetAllModelsSimple(c *gin.Context) {
	items, err := h.vendorService.GetAllModelsSimple()
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Database error")
		return
	}
	if items == nil {
		items = []models.EquipmentModel{}
	}
	utils.SuccessResponse(c, http.StatusOK, items)
}

func (h *VendorHandler) GetModelByID(c *gin.Context) {
	id := utils.ParseInt(c.Param("id"))
	item, err := h.vendorService.GetModelByID(id)
	if err != nil {
		utils.ErrorResponse(c, http.StatusNotFound, err.Error())
		return
	}
	utils.SuccessResponse(c, http.StatusOK, item)
}

func (h *VendorHandler) CreateModel(c *gin.Context) {
	var req models.EquipmentModelRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}

	userID, exists := c.Get("userID")
	if !exists {
		utils.ErrorResponse(c, http.StatusUnauthorized, "User not authenticated")
		return
	}

	id, err := h.vendorService.CreateModel(&req, userID.(int))
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}
	utils.SuccessResponse(c, http.StatusCreated, gin.H{"id": id})
}

func (h *VendorHandler) UpdateModel(c *gin.Context) {
	id := utils.ParseInt(c.Param("id"))
	var req models.EquipmentModelRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}
	if err := h.vendorService.UpdateModel(id, &req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}
	utils.SuccessResponse(c, http.StatusOK, nil)
}

func (h *VendorHandler) DeleteModel(c *gin.Context) {
	id := utils.ParseInt(c.Param("id"))
	if err := h.vendorService.DeleteModel(id); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}
	utils.SuccessResponse(c, http.StatusOK, nil)
}

func (h *VendorHandler) GetCategories(c *gin.Context) {
	cats, err := h.vendorService.GetCategories()
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to load categories")
		return
	}
	utils.SuccessResponse(c, http.StatusOK, cats)
}
