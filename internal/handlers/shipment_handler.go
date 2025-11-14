package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/Sorkai/apms/internal/models"
	"github.com/Sorkai/apms/internal/services"
	"github.com/Sorkai/apms/pkg/utils"
)

type ShipmentHandler struct {
	service *services.ShipmentService
}

func NewShipmentHandler(service *services.ShipmentService) *ShipmentHandler {
	return &ShipmentHandler{service: service}
}

func (h *ShipmentHandler) CreateShipment(c *gin.Context) {
	var req models.ShipmentCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.JSONError(c, http.StatusBadRequest, err.Error())
		return
	}
	_, orgID, orgType, _ := getAuthContext(c)
	resp, err := h.service.CreateShipment(c.Request.Context(), orgID, orgType, req)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	utils.JSONSuccess(c, http.StatusCreated, resp)
}

func (h *ShipmentHandler) GeneratePanels(c *gin.Context) {
	var req models.PanelBulkCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.JSONError(c, http.StatusBadRequest, err.Error())
		return
	}
	_, orgID, orgType, _ := getAuthContext(c)
	resp, err := h.service.GeneratePanels(c.Request.Context(), orgID, orgType, req)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	utils.JSONSuccess(c, http.StatusCreated, resp)
}
