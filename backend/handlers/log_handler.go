package handlers

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"eap-simulator/service"
	"eap-simulator/utils"
)

type LogHandler struct {
	engineService *service.EngineService
}

func NewLogHandler(engineService *service.EngineService) *LogHandler {
	return &LogHandler{
		engineService: engineService,
	}
}

func (h *LogHandler) GetLogDates(c *gin.Context) {
	userID, _ := c.Get("userID")
	engineID := utils.ParseInt(c.Param("id"))
	engine, err := h.engineService.GetByID(engineID, userID.(int))
	if err != nil {
		utils.ErrorResponse(c, http.StatusNotFound, "Engine not found")
		return
	}

	dates, err := service.GetLogDates(engine.EngineName)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to read log files")
		return
	}

	utils.SuccessResponse(c, http.StatusOK, dates)
}

func (h *LogHandler) GetLogInfo(c *gin.Context) {
	userID, _ := c.Get("userID")
	engineID := utils.ParseInt(c.Param("id"))
	engine, err := h.engineService.GetByID(engineID, userID.(int))
	if err != nil {
		utils.ErrorResponse(c, http.StatusNotFound, "Engine not found")
		return
	}

	startDate := c.Query("startDate")
	endDate := c.Query("endDate")
	if startDate == "" || endDate == "" {
		utils.ErrorResponse(c, http.StatusBadRequest, "startDate and endDate are required")
		return
	}

	fileCount, totalSize, err := service.GetLogInfo(engine.EngineName, startDate, endDate)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusOK, gin.H{
		"fileCount": fileCount,
		"totalSize": totalSize,
		"totalSizeFormatted": service.FormatSize(totalSize),
	})
}

func (h *LogHandler) DownloadLogs(c *gin.Context) {
	userID, _ := c.Get("userID")
	engineID := utils.ParseInt(c.Param("id"))
	engine, err := h.engineService.GetByID(engineID, userID.(int))
	if err != nil {
		utils.ErrorResponse(c, http.StatusNotFound, "Engine not found")
		return
	}

	startDate := c.Query("startDate")
	endDate := c.Query("endDate")
	raw := c.Query("raw") == "true"

	if startDate == "" || endDate == "" {
		utils.ErrorResponse(c, http.StatusBadRequest, "startDate and endDate are required")
		return
	}

	if !isValidDate(startDate) || !isValidDate(endDate) {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid date format")
		return
	}

	c.Header("Content-Type", "application/octet-stream")

	filename, err := service.DownloadLogs(c.Writer, engine.EngineName, startDate, endDate, raw)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}

	c.Header("Content-Disposition", "attachment; filename=\""+filename+"\"")
}

func isValidDate(s string) bool {
	_, err := time.Parse("2006-01-02", s)
	return err == nil
}
