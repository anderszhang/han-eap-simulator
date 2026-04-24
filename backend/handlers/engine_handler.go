package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"eap-simulator/models"
	"eap-simulator/secs"
	"eap-simulator/service"
	"eap-simulator/utils"
)

type EngineHandler struct {
	engineService *service.EngineService
}

func NewEngineHandler(engineService *service.EngineService) *EngineHandler {
	return &EngineHandler{
		engineService: engineService,
	}
}

func (h *EngineHandler) GetAll(c *gin.Context) {
	var query models.EngineQuery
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

	engines, total, err := h.engineService.GetAll(userID, query)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Database error")
		return
	}

	// 获取所有engine的运行状态
	secsMgr := secs.GetManager()
	allStatus := secsMgr.GetAllDetailedStatus()

	for i := range engines {
		if detail, ok := allStatus[engines[i].ID]; ok {
			engines[i].Status = detail.Status
		} else {
			engines[i].Status = "stopped"
		}
	}

	// Filter by status in-memory (status is not a DB field)
	if query.Status != "" {
		filtered := make([]models.Engine, 0, len(engines))
		for _, e := range engines {
			if e.Status == query.Status {
				filtered = append(filtered, e)
			}
		}
		engines = filtered
		total = len(engines)
	}

	totalPages := (total + query.PageSize - 1) / query.PageSize

	response := models.EngineListResponse{
		Data:       engines,
		Total:      total,
		Page:       query.Page,
		PageSize:   query.PageSize,
		TotalPages: totalPages,
	}

	utils.SuccessResponse(c, http.StatusOK, response)
}

func (h *EngineHandler) GetByID(c *gin.Context) {
	roleID, exists := c.Get("roleID")
	if !exists {
		utils.ErrorResponse(c, http.StatusUnauthorized, "User role not found")
		return
	}

	userID := roleID.(int)

	engine, err := h.engineService.GetByID(utils.ParseInt(c.Param("id")), userID)
	if err != nil {
		utils.ErrorResponse(c, http.StatusNotFound, err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusOK, engine)
}

func (h *EngineHandler) Create(c *gin.Context) {
	var req models.EngineRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}

	userID, exists := c.Get("userID")
	if !exists {
		utils.ErrorResponse(c, http.StatusUnauthorized, "User not authenticated")
		return
	}

	id, err := h.engineService.Create(&req, userID.(int))
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusCreated, gin.H{"id": id})
}

func (h *EngineHandler) Update(c *gin.Context) {
	var req models.EngineRequest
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

	err := h.engineService.Update(utils.ParseInt(c.Param("id")), &req, userID)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusOK, nil)
}

func (h *EngineHandler) Delete(c *gin.Context) {
	roleID, exists := c.Get("roleID")
	if !exists {
		utils.ErrorResponse(c, http.StatusUnauthorized, "User role not found")
		return
	}

	userID := roleID.(int)

	err := h.engineService.Delete(utils.ParseInt(c.Param("id")), userID)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusOK, nil)
}

func (h *EngineHandler) Start(c *gin.Context) {
	roleID, exists := c.Get("roleID")
	if !exists {
		utils.ErrorResponse(c, http.StatusUnauthorized, "User role not found")
		return
	}

	engine, err := h.engineService.GetByID(utils.ParseInt(c.Param("id")), roleID.(int))
	if err != nil {
		utils.ErrorResponse(c, http.StatusNotFound, err.Error())
		return
	}

	secsMgr := secs.GetManager()
	if err := secsMgr.StartEngineAsync(engine); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusOK, gin.H{"status": "starting"})
}

func (h *EngineHandler) Stop(c *gin.Context) {
	_, exists := c.Get("roleID")
	if !exists {
		utils.ErrorResponse(c, http.StatusUnauthorized, "User role not found")
		return
	}

	engineID := utils.ParseInt(c.Param("id"))

	secsMgr := secs.GetManager()
	if err := secsMgr.StopEngine(engineID); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusOK, gin.H{"status": "stopped"})
}

func (h *EngineHandler) SendSML(c *gin.Context) {
	var req struct {
		Content string `json:"content" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "content is required")
		return
	}

	engineID := utils.ParseInt(c.Param("id"))

	secsMgr := secs.GetManager()
	if err := secsMgr.SendSML(engineID, req.Content); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusOK, gin.H{"status": "sent"})
}
