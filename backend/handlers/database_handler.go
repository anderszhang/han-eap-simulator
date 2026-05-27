package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"hh_eap_simualator/models"
	"hh_eap_simualator/service"
	"hh_eap_simualator/utils"
)

type DatabaseHandler struct {
	databaseService *service.DatabaseService
}

func NewDatabaseHandler(databaseService *service.DatabaseService) *DatabaseHandler {
	return &DatabaseHandler{databaseService: databaseService}
}

func (h *DatabaseHandler) ListTables(c *gin.Context) {
	items, err := h.databaseService.ListTables()
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}
	utils.SuccessResponse(c, http.StatusOK, items)
}

func (h *DatabaseHandler) GetTableDetail(c *gin.Context) {
	name := c.Param("name")
	limit := utils.ParseInt(c.Query("limit"))
	item, err := h.databaseService.GetTableDetail(name, limit)
	if err != nil {
		if err.Error() == "table not found" {
			utils.ErrorResponse(c, http.StatusNotFound, err.Error())
			return
		}
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}
	utils.SuccessResponse(c, http.StatusOK, item)
}

func (h *DatabaseHandler) Query(c *gin.Context) {
	var req models.DatabaseQueryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}

	result, err := h.databaseService.QuerySQL(req.SQL, req.Limit)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}
	utils.SuccessResponse(c, http.StatusOK, result)
}

func (h *DatabaseHandler) Execute(c *gin.Context) {
	var req models.DatabaseExecuteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}

	result, err := h.databaseService.ExecuteSQL(req.SQL)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}
	utils.SuccessResponse(c, http.StatusOK, result)
}
