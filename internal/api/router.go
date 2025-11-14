package api

import (
	"github.com/gin-gonic/gin"

	"github.com/Sorkai/apms/internal/handlers"
)

// RouterDeps wires handlers and secrets into the Gin router.
type RouterDeps struct {
	AuthHandler     *handlers.AuthHandler
	ProjectHandler  *handlers.ProjectHandler
	OrderHandler    *handlers.OrderHandler
	ShipmentHandler *handlers.ShipmentHandler
	PanelHandler    *handlers.PanelHandler
	AdminHandler    *handlers.AdminHandler
	JWTSecret       string
}

// SetupRouter configures all API routes.
func SetupRouter(deps RouterDeps) *gin.Engine {
	router := gin.Default()
	v1 := router.Group("/api/v1")

	v1.POST("/auth/login", deps.AuthHandler.Login)

	protected := v1.Group("")
	protected.Use(AuthMiddleware(deps.JWTSecret))

	// Client routes
	protected.POST("/projects", deps.ProjectHandler.CreateProject)
	protected.GET("/projects", deps.ProjectHandler.ListProjects)
	protected.POST("/orders", deps.OrderHandler.CreateOrder)
	protected.GET("/orders/client", deps.OrderHandler.ListClientOrders)
	protected.POST("/orders/:order_id/upload-items", deps.OrderHandler.UploadOrderItems)
	protected.GET("/orders/:order_id/status", deps.OrderHandler.GetOrderStatus)

	// Supplier routes
	protected.GET("/orders/supplier", deps.OrderHandler.ListSupplierOrders)
	protected.POST("/shipments", deps.ShipmentHandler.CreateShipment)
	protected.POST("/panels/bulk", deps.ShipmentHandler.GeneratePanels)

	// Team routes
	protected.POST("/panels/receive", deps.PanelHandler.ReceivePanel)
	protected.POST("/panels/install", deps.PanelHandler.InstallPanel)

	// Admin routes
	protected.POST("/admin/organizations", deps.AdminHandler.CreateOrganization)
	protected.POST("/admin/users", deps.AdminHandler.CreateUser)

	return router
}
