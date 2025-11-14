package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/Sorkai/apms/internal/models"
	"github.com/Sorkai/apms/internal/services"
	"github.com/Sorkai/apms/pkg/utils"
)

type OrderHandler struct {
	service *services.OrderService
}

func NewOrderHandler(service *services.OrderService) *OrderHandler {
	return &OrderHandler{service: service}
}

func (h *OrderHandler) CreateOrder(c *gin.Context) {
	var req models.OrderCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.JSONError(c, http.StatusBadRequest, err.Error())
		return
	}
	userID, orgID, orgType, _ := getAuthContext(c)
	resp, err := h.service.CreateOrder(c.Request.Context(), orgID, orgType, userID, req)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	utils.JSONSuccess(c, http.StatusCreated, resp)
}

func (h *OrderHandler) ListClientOrders(c *gin.Context) {
	_, orgID, orgType, _ := getAuthContext(c)
	resp, err := h.service.ListClientOrders(c.Request.Context(), orgID, orgType)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	utils.JSONSuccess(c, http.StatusOK, resp)
}

func (h *OrderHandler) ListSupplierOrders(c *gin.Context) {
	_, orgID, orgType, _ := getAuthContext(c)
	resp, err := h.service.ListSupplierOrders(c.Request.Context(), orgID, orgType)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	utils.JSONSuccess(c, http.StatusOK, resp)
}

func (h *OrderHandler) UploadOrderItems(c *gin.Context) {
	orderID := c.Param("order_id")
	file, err := c.FormFile("file")
	if err != nil {
		utils.JSONError(c, http.StatusBadRequest, "missing file")
		return
	}
	opened, err := file.Open()
	if err != nil {
		utils.JSONError(c, http.StatusInternalServerError, "failed to open file")
		return
	}
	defer opened.Close()

	_, orgID, orgType, _ := getAuthContext(c)
	resp, err := h.service.UploadOrderItems(c.Request.Context(), orgID, orgType, orderID, opened)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	utils.JSONSuccess(c, http.StatusCreated, resp)
}

func (h *OrderHandler) GetOrderStatus(c *gin.Context) {
	orderID := c.Param("order_id")
	_, orgID, orgType, _ := getAuthContext(c)
	resp, err := h.service.GetOrderStatus(c.Request.Context(), orgID, orgType, orderID)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	utils.JSONSuccess(c, http.StatusOK, resp)
}
