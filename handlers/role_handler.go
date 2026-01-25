package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"eap-simulator/service"
	"eap-simulator/utils"
)

type RoleHandler struct {
	roleService *service.RoleService
}

func NewRoleHandler(roleService *service.RoleService) *RoleHandler {
	return &RoleHandler{
		roleService: roleService,
	}
}

func (h *RoleHandler) GetAll(c *gin.Context) {
	roles, err := h.roleService.GetAll()
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Database error")
		return
	}

	utils.SuccessResponse(c, http.StatusOK, roles)
}

func (h *RoleHandler) GetAllUsers(c *gin.Context) {
	users, err := h.roleService.GetAllUsers()
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Database error")
		return
	}

	utils.SuccessResponse(c, http.StatusOK, users)
}

func (h *RoleHandler) GetUsersByRoleID(c *gin.Context) {
	users, err := h.roleService.GetUsersByRoleID(utils.ParseInt(c.Param("roleId")))
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Database error")
		return
	}

	utils.SuccessResponse(c, http.StatusOK, users)
}
