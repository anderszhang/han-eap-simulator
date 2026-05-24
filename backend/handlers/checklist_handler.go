package handlers

import (
	"fmt"
	"net/http"
	"net/url"
	"os"
	"path/filepath"

	"github.com/gin-gonic/gin"

	"hh_eap_simualator/models"
	"hh_eap_simualator/service"
	"hh_eap_simualator/utils"
)

type ChecklistHandler struct {
	checklistService       *service.ChecklistService
	smlGenerator           *service.SMLGenerator
	checklistFlowGenerator *service.ChecklistFlowGenerator
}

func NewChecklistHandler(checklistService *service.ChecklistService, smlGenerator *service.SMLGenerator, checklistFlowGenerator *service.ChecklistFlowGenerator) *ChecklistHandler {
	return &ChecklistHandler{
		checklistService:       checklistService,
		smlGenerator:           smlGenerator,
		checklistFlowGenerator: checklistFlowGenerator,
	}
}

func (h *ChecklistHandler) GetAllNames(c *gin.Context) {
	items, err := h.checklistService.GetAllNames()
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Database error")
		return
	}
	if items == nil {
		items = []models.Checklist{}
	}
	utils.SuccessResponse(c, http.StatusOK, items)
}

func (h *ChecklistHandler) GetAll(c *gin.Context) {
	var query models.ChecklistQuery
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

	checklists, total, err := h.checklistService.GetAll(query)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Database error")
		return
	}

	totalPages := (total + query.PageSize - 1) / query.PageSize
	if checklists == nil {
		checklists = []models.Checklist{}
	}

	utils.SuccessResponse(c, http.StatusOK, models.ChecklistListResponse{
		Data:       checklists,
		Total:      total,
		Page:       query.Page,
		PageSize:   query.PageSize,
		TotalPages: totalPages,
	})
}

func (h *ChecklistHandler) GetByID(c *gin.Context) {
	id := utils.ParseInt(c.Param("id"))
	checklist, err := h.checklistService.GetByID(id, 0)
	if err != nil {
		utils.ErrorResponse(c, http.StatusNotFound, err.Error())
		return
	}
	utils.SuccessResponse(c, http.StatusOK, checklist)
}

func (h *ChecklistHandler) Create(c *gin.Context) {
	var req models.ChecklistRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}

	userID, exists := c.Get("userID")
	if !exists {
		utils.ErrorResponse(c, http.StatusUnauthorized, "User not authenticated")
		return
	}

	id, err := h.checklistService.Create(&req, userID.(int))
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}
	utils.SuccessResponse(c, http.StatusCreated, gin.H{"id": id})
}

func (h *ChecklistHandler) Update(c *gin.Context) {
	id := utils.ParseInt(c.Param("id"))
	var req models.ChecklistRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}
	userID, _ := c.Get("userID")
	if err := h.checklistService.Update(id, &req, userID.(int)); err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}
	utils.SuccessResponse(c, http.StatusOK, nil)
}

func (h *ChecklistHandler) Delete(c *gin.Context) {
	id := utils.ParseInt(c.Param("id"))
	userID, _ := c.Get("userID")
	if err := h.checklistService.Delete(id, userID.(int)); err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}
	utils.SuccessResponse(c, http.StatusOK, nil)
}

func (h *ChecklistHandler) Import(c *gin.Context) {
	id := utils.ParseInt(c.Param("id"))
	file, _, err := c.Request.FormFile("file")
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "File is required")
		return
	}
	defer file.Close()

	if err := h.checklistService.ImportFromExcel(id, file); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}
	utils.SuccessResponse(c, http.StatusOK, gin.H{"message": "Import successful"})
}

func (h *ChecklistHandler) Export(c *gin.Context) {
	id := utils.ParseInt(c.Param("id"))
	templatePath := checklistTemplatePath()
	if _, err := os.Stat(templatePath); err != nil {
		utils.ErrorResponse(c, http.StatusNotFound, "Checklist template not found")
		return
	}

	buf, filename, err := h.checklistService.ExportToExcel(id, templatePath)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}

	encodedFilename := url.PathEscape(filename)
	c.Header("Content-Type", "application/vnd.ms-excel.sheet.macroEnabled.12")
	c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=%q; filename*=UTF-8''%s", filename, encodedFilename))
	c.Data(http.StatusOK, "application/vnd.ms-excel.sheet.macroEnabled.12", buf.Bytes())
}

func (h *ChecklistHandler) GetEngines(c *gin.Context) {
	id := utils.ParseInt(c.Param("id"))
	ids, err := h.checklistService.GetEngines(id)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}
	if ids == nil {
		ids = []int{}
	}
	utils.SuccessResponse(c, http.StatusOK, gin.H{"engineIds": ids})
}

func checklistTemplatePath() string {
	frontendDistDir := os.Getenv("FRONTEND_DIST_DIR")
	if frontendDistDir == "" {
		frontendDistDir = "./frontend/dist"
	}
	return filepath.Join(frontendDistDir, "checklist_template.xlsm")
}

func (h *ChecklistHandler) SetEngines(c *gin.Context) {
	id := utils.ParseInt(c.Param("id"))
	var req struct {
		EngineIDs []int `json:"engineIds"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}
	userID, _ := c.Get("userID")
	if err := h.checklistService.SetEngines(id, req.EngineIDs, userID.(int)); err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}
	utils.SuccessResponse(c, http.StatusOK, nil)
}

func (h *ChecklistHandler) GetVIDs(c *gin.Context) {
	id := utils.ParseInt(c.Param("id"))
	items, err := h.checklistService.GetVIDs(id)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}
	if items == nil {
		items = []models.ChecklistVID{}
	}
	utils.SuccessResponse(c, http.StatusOK, items)
}

func (h *ChecklistHandler) CreateVID(c *gin.Context) {
	id := utils.ParseInt(c.Param("id"))
	var req models.ChecklistVIDRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}
	vid, err := h.checklistService.CreateVID(id, &req)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}
	utils.SuccessResponse(c, http.StatusCreated, gin.H{"id": vid})
}

func (h *ChecklistHandler) BatchCreateVIDs(c *gin.Context) {
	id := utils.ParseInt(c.Param("id"))
	var reqs []models.ChecklistVIDRequest
	if err := c.ShouldBindJSON(&reqs); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}
	count, err := h.checklistService.BatchCreateVIDs(id, reqs)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}
	utils.SuccessResponse(c, http.StatusCreated, gin.H{"count": count})
}

func (h *ChecklistHandler) UpdateVID(c *gin.Context) {
	id := utils.ParseInt(c.Param("id"))
	vidID := utils.ParseInt(c.Param("vidId"))
	var req models.ChecklistVIDRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}
	if err := h.checklistService.UpdateVID(vidID, id, &req); err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}
	utils.SuccessResponse(c, http.StatusOK, nil)
}

func (h *ChecklistHandler) DeleteVID(c *gin.Context) {
	id := utils.ParseInt(c.Param("id"))
	vidID := utils.ParseInt(c.Param("vidId"))
	if err := h.checklistService.DeleteVID(vidID, id); err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}
	utils.SuccessResponse(c, http.StatusOK, nil)
}

func (h *ChecklistHandler) GetRPTIDs(c *gin.Context) {
	id := utils.ParseInt(c.Param("id"))
	items, err := h.checklistService.GetRPTIDs(id)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}
	if items == nil {
		items = []models.ChecklistRPTID{}
	}
	utils.SuccessResponse(c, http.StatusOK, items)
}

func (h *ChecklistHandler) CreateRPTID(c *gin.Context) {
	id := utils.ParseInt(c.Param("id"))
	var req models.ChecklistRPTIDRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}
	rptid, err := h.checklistService.CreateRPTID(id, &req)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}
	utils.SuccessResponse(c, http.StatusCreated, gin.H{"id": rptid})
}

func (h *ChecklistHandler) UpdateRPTID(c *gin.Context) {
	id := utils.ParseInt(c.Param("id"))
	rptidID := utils.ParseInt(c.Param("rptidId"))
	var req models.ChecklistRPTIDRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}
	if err := h.checklistService.UpdateRPTID(rptidID, id, &req); err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}
	utils.SuccessResponse(c, http.StatusOK, nil)
}

func (h *ChecklistHandler) DeleteRPTID(c *gin.Context) {
	id := utils.ParseInt(c.Param("id"))
	rptidID := utils.ParseInt(c.Param("rptidId"))
	if err := h.checklistService.DeleteRPTID(rptidID, id); err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}
	utils.SuccessResponse(c, http.StatusOK, nil)
}

func (h *ChecklistHandler) GetCEIDs(c *gin.Context) {
	id := utils.ParseInt(c.Param("id"))
	items, err := h.checklistService.GetCEIDs(id)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}
	if items == nil {
		items = []models.ChecklistCEID{}
	}
	utils.SuccessResponse(c, http.StatusOK, items)
}

func (h *ChecklistHandler) CreateCEID(c *gin.Context) {
	id := utils.ParseInt(c.Param("id"))
	var req models.ChecklistCEIDRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}
	ceid, err := h.checklistService.CreateCEID(id, &req)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}
	utils.SuccessResponse(c, http.StatusCreated, gin.H{"id": ceid})
}

func (h *ChecklistHandler) UpdateCEID(c *gin.Context) {
	id := utils.ParseInt(c.Param("id"))
	ceidID := utils.ParseInt(c.Param("ceidId"))
	var req models.ChecklistCEIDRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}
	if err := h.checklistService.UpdateCEID(ceidID, id, &req); err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}
	utils.SuccessResponse(c, http.StatusOK, nil)
}

func (h *ChecklistHandler) DeleteCEID(c *gin.Context) {
	id := utils.ParseInt(c.Param("id"))
	ceidID := utils.ParseInt(c.Param("ceidId"))
	if err := h.checklistService.DeleteCEID(ceidID, id); err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}
	utils.SuccessResponse(c, http.StatusOK, nil)
}

func (h *ChecklistHandler) GetValueMaps(c *gin.Context) {
	id := utils.ParseInt(c.Param("id"))
	items, err := h.checklistService.GetValueMaps(id)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}
	if items == nil {
		items = []models.ChecklistValueMap{}
	}
	utils.SuccessResponse(c, http.StatusOK, items)
}

func (h *ChecklistHandler) CreateValueMap(c *gin.Context) {
	id := utils.ParseInt(c.Param("id"))
	var req models.ChecklistValueMapRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}
	vmID, err := h.checklistService.CreateValueMap(id, &req)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}
	utils.SuccessResponse(c, http.StatusCreated, gin.H{"id": vmID})
}

func (h *ChecklistHandler) UpdateValueMap(c *gin.Context) {
	id := utils.ParseInt(c.Param("id"))
	vmID := utils.ParseInt(c.Param("vmId"))
	var req models.ChecklistValueMapRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}
	if err := h.checklistService.UpdateValueMap(vmID, id, &req); err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}
	utils.SuccessResponse(c, http.StatusOK, nil)
}

func (h *ChecklistHandler) DeleteValueMap(c *gin.Context) {
	id := utils.ParseInt(c.Param("id"))
	vmID := utils.ParseInt(c.Param("vmId"))
	if err := h.checklistService.DeleteValueMap(vmID, id); err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}
	utils.SuccessResponse(c, http.StatusOK, nil)
}

func (h *ChecklistHandler) GenerateSML(c *gin.Context) {
	id := utils.ParseInt(c.Param("id"))
	var req struct {
		FolderName   string `json:"folderName"`
		SourceFolder string `json:"sourceFolder"`
		Force        bool   `json:"force"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid request")
		return
	}
	if req.FolderName == "" {
		utils.ErrorResponse(c, http.StatusBadRequest, "folderName is required")
		return
	}
	if req.SourceFolder == "" {
		req.SourceFolder = "SML demo"
	}
	userID, exists := c.Get("userID")
	if !exists {
		utils.ErrorResponse(c, http.StatusUnauthorized, "User not authenticated")
		return
	}
	folderID, err := h.smlGenerator.Generate(id, req.FolderName, req.SourceFolder, req.Force, userID.(int))
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}
	utils.SuccessResponse(c, http.StatusCreated, gin.H{"id": folderID})
}

func (h *ChecklistHandler) GenerateFlow(c *gin.Context) {
	id := utils.ParseInt(c.Param("id"))
	var req models.ChecklistGenerateFlowRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}

	userID, exists := c.Get("userID")
	if !exists {
		utils.ErrorResponse(c, http.StatusUnauthorized, "User not authenticated")
		return
	}

	result, err := h.checklistFlowGenerator.Generate(id, &req, userID.(int))
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusCreated, result)
}
