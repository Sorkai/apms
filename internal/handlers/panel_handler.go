package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/Sorkai/apms/internal/models"
	"github.com/Sorkai/apms/internal/services"
	"github.com/Sorkai/apms/pkg/utils"
)

type PanelHandler struct {
	scanService *services.ScanService
}

func NewPanelHandler(scanService *services.ScanService) *PanelHandler {
	return &PanelHandler{scanService: scanService}
}

func (h *PanelHandler) ReceivePanel(c *gin.Context) {
	var req models.PanelReceiveRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.JSONError(c, http.StatusBadRequest, err.Error())
		return
	}
	userID, orgID, orgType, _ := getAuthContext(c)
	resp, err := h.scanService.ReceivePanel(c.Request.Context(), orgID, userID, orgType, req)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	utils.JSONSuccess(c, http.StatusOK, resp)
}

func (h *PanelHandler) InstallPanel(c *gin.Context) {
	var req models.PanelReceiveRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.JSONError(c, http.StatusBadRequest, err.Error())
		return
	}
	userID, orgID, orgType, _ := getAuthContext(c)
	resp, err := h.scanService.InstallPanel(c.Request.Context(), orgID, userID, orgType, req)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	utils.JSONSuccess(c, http.StatusOK, resp)
}
