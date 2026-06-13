package handlers

import (
	"net/http"
	"regexp"
	"strconv"

	"github.com/gin-gonic/gin"

	"hh_eap_simualator/models"
	"hh_eap_simualator/service"
	"hh_eap_simualator/smlutil"
	"hh_eap_simualator/utils"

	"github.com/arloliu/go-secs/sml"
)

const smlMaxZipSize = 50 * 1024 * 1024

var macroRe = regexp.MustCompile(`\{[^}]*\}`)

type SMLHandler struct {
	smlService *service.SMLService
}

func NewSMLHandler(smlService *service.SMLService) *SMLHandler {
	return &SMLHandler{
		smlService: smlService,
	}
}

func (h *SMLHandler) GetTree(c *gin.Context) {
	queryUserID := 0
	if qid := c.Query("userId"); qid != "" {
		if parsed, err := strconv.Atoi(qid); err == nil && parsed > 0 {
			queryUserID = parsed
		}
	}

	nodes, err := h.smlService.GetTree(queryUserID)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Database error")
		return
	}

	utils.SuccessResponse(c, http.StatusOK, nodes)
}

func (h *SMLHandler) GetByID(c *gin.Context) {
	// Allow viewing any SML node; write permission is enforced in Update/Delete
	node, err := h.smlService.GetByID(utils.ParseInt(c.Param("id")), 0)
	if err != nil {
		utils.ErrorResponse(c, http.StatusNotFound, err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusOK, node)
}

func validateSML(content string) (string, bool) {
	if macroRe.MatchString(content) {
		return "", true
	}
	msgs, errs := sml.ParseHSMSSlow(smlutil.NormalizeCompat(content))
	if len(errs) > 0 || len(msgs) == 0 {
		detail := ""
		for _, e := range errs {
			if detail != "" {
				detail += "; "
			}
			detail += e.Error()
		}
		if detail == "" {
			detail = "no valid SML message found"
		}
		return detail, false
	}
	return "", true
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

	if req.Type == "sml" && req.Content != "" {
		if detail, ok := validateSML(req.Content); !ok {
			utils.ErrorResponse(c, http.StatusBadRequest, "Invalid SML format: "+detail)
			return
		}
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

	if req.Type == "sml" && req.Content != "" {
		if detail, ok := validateSML(req.Content); !ok {
			utils.ErrorResponse(c, http.StatusBadRequest, "Invalid SML format: "+detail)
			return
		}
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

func (h *SMLHandler) DownloadFolder(c *gin.Context) {
	_, exists := c.Get("userID")
	if !exists {
		utils.ErrorResponse(c, http.StatusUnauthorized, "User not authenticated")
		return
	}

	id := utils.ParseInt(c.Param("id"))
	buf, folderName, err := h.smlService.DownloadFolder(id)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}

	if buf.Len() > smlMaxZipSize {
		utils.ErrorResponse(c, http.StatusBadRequest, "Archive too large")
		return
	}

	c.Header("Content-Type", "application/zip")
	c.Header("Content-Disposition", "attachment; filename=\""+folderName+".zip\"")
	c.Data(http.StatusOK, "application/zip", buf.Bytes())
}
