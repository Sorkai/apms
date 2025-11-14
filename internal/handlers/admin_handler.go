package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/Sorkai/apms/internal/models"
	"github.com/Sorkai/apms/internal/services"
	"github.com/Sorkai/apms/pkg/utils"
)

type AdminHandler struct {
	service *services.AdminService
}

func NewAdminHandler(service *services.AdminService) *AdminHandler {
	return &AdminHandler{service: service}
}

func (h *AdminHandler) CreateOrganization(c *gin.Context) {
	var req models.AdminCreateOrganizationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.JSONError(c, http.StatusBadRequest, err.Error())
		return
	}
	_, _, _, userRole := getAuthContext(c)
	resp, err := h.service.CreateOrganization(c.Request.Context(), userRole, req)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	utils.JSONSuccess(c, http.StatusCreated, resp)
}

func (h *AdminHandler) CreateUser(c *gin.Context) {
	var req models.AdminCreateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.JSONError(c, http.StatusBadRequest, err.Error())
		return
	}
	_, _, _, userRole := getAuthContext(c)
	resp, err := h.service.CreateUser(c.Request.Context(), userRole, req)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	utils.JSONSuccess(c, http.StatusCreated, resp)
}
