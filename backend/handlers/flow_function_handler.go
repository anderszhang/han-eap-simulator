package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"hh_eap_simualator/models"
	"hh_eap_simualator/service"
	"hh_eap_simualator/utils"
)

type FlowFunctionHandler struct {
	fnService *service.FlowFunctionService
}

func NewFlowFunctionHandler(fnService *service.FlowFunctionService) *FlowFunctionHandler {
	return &FlowFunctionHandler{fnService: fnService}
}

func (h *FlowFunctionHandler) List(c *gin.Context) {
	var flowID *int
	if fid := c.Query("flowId"); fid != "" {
		if id, err := strconv.Atoi(fid); err == nil {
			flowID = &id
		}
	}

	functions, err := h.fnService.List(flowID)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusOK, functions)
}

func (h *FlowFunctionHandler) GetByID(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid ID")
		return
	}

	fn, err := h.fnService.GetByID(id)
	if err != nil {
		utils.ErrorResponse(c, http.StatusNotFound, err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusOK, fn)
}

func (h *FlowFunctionHandler) Create(c *gin.Context) {
	var req models.FlowFunctionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}

	roleID, _ := c.Get("roleID")
	userID := roleID.(int)

	id, err := h.fnService.Create(&req, userID)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusCreated, gin.H{"id": id})
}

func (h *FlowFunctionHandler) Update(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid ID")
		return
	}

	var req models.FlowFunctionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}

	if err := h.fnService.Update(id, &req); err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusOK, gin.H{"id": id})
}

func (h *FlowFunctionHandler) Delete(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid ID")
		return
	}

	if err := h.fnService.Delete(id); err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusOK, gin.H{"id": id})
}

func (h *FlowFunctionHandler) Test(c *gin.Context) {
	var req models.FlowFunctionTestRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}

	resp, err := h.fnService.Test(&req)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusOK, resp)
}
