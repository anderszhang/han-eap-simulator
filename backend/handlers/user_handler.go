package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"hh_eap_simualator/models"
	"hh_eap_simualator/service"
	"hh_eap_simualator/utils"
)

type UserHandler struct {
	userService *service.UserService
}

func NewUserHandler(userService *service.UserService) *UserHandler {
	return &UserHandler{
		userService: userService,
	}
}

func (h *UserHandler) Register(c *gin.Context) {
	var req struct {
		Username string `json:"username" binding:"required,min=3,max=50"`
		Password string `json:"password" binding:"required,min=3,max=50"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}

	user, err := h.userService.Register(req.Username, req.Password)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}

	token, err := utils.GenerateToken(user.ID, user.RoleID, user.Username)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to generate token")
		return
	}

	utils.SuccessResponse(c, http.StatusOK, gin.H{
		"id":       user.ID,
		"username": user.Username,
		"roleId":   user.RoleID,
		"roleName": user.RoleName,
		"token":    token,
	})
}

func (h *UserHandler) Login(c *gin.Context) {
	var loginReq struct {
		Username string `json:"username" binding:"required"`
		Password string `json:"password" binding:"required"`
	}

	if err := c.ShouldBindJSON(&loginReq); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid request")
		return
	}

	user, err := h.userService.Login(loginReq.Username, loginReq.Password)
	if err != nil {
		utils.ErrorResponse(c, http.StatusUnauthorized, "Invalid credentials")
		return
	}

	token, err := utils.GenerateToken(user.ID, user.RoleID, user.Username)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to generate token")
		return
	}

	utils.SuccessResponse(c, http.StatusOK, gin.H{
		"id":                     user.ID,
		"username":               user.Username,
		"roleId":                 user.RoleID,
		"roleName":               user.RoleName,
		"token":                  token,
		"passwordChangeRequired": h.userService.PasswordChangeRequired(user, loginReq.Password),
	})
}

func (h *UserHandler) SetupStatus(c *gin.Context) {
	pending, err := h.userService.AdminSetupPending()
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to check setup status")
		return
	}
	utils.SuccessResponse(c, http.StatusOK, gin.H{"setupRequired": pending})
}

func (h *UserHandler) SetupAdminPassword(c *gin.Context) {
	var req struct {
		Password string `json:"password" binding:"required,min=7,max=128"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}

	user, err := h.userService.SetupInitialAdmin(req.Password)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}

	token, err := utils.GenerateToken(user.ID, user.RoleID, user.Username)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to generate token")
		return
	}

	utils.SuccessResponse(c, http.StatusOK, gin.H{
		"id":                     user.ID,
		"username":               user.Username,
		"roleId":                 user.RoleID,
		"roleName":               user.RoleName,
		"token":                  token,
		"passwordChangeRequired": false,
	})
}

func (h *UserHandler) ChangePassword(c *gin.Context) {
	var req models.ChangePasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}

	userID, exists := c.Get("userID")
	if !exists {
		utils.ErrorResponse(c, http.StatusUnauthorized, "User not authenticated")
		return
	}

	if err := h.userService.ChangePassword(userID.(int), req.OldPassword, req.NewPassword); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusOK, gin.H{"message": "Password changed successfully"})
}
