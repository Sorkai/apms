package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"github.com/Sorkai/apms/internal/api"
	"github.com/Sorkai/apms/internal/handlers"
	"github.com/Sorkai/apms/internal/repository"
	"github.com/Sorkai/apms/internal/services"
	"github.com/Sorkai/apms/pkg/config"
	"github.com/Sorkai/apms/pkg/database"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	cfg, err := config.Load("")
	if err != nil {
		log.Fatalf("加载配置失败: %v", err)
	}

	pool, err := database.NewPool(ctx, cfg)
	if err != nil {
		log.Fatalf("连接数据库失败: %v", err)
	}
	defer database.ClosePool(pool)

	// 数据仓库层
	userRepo := repository.NewUserRepository(pool)
	orgRepo := repository.NewOrganizationRepository(pool)
	projectRepo := repository.NewProjectRepository(pool)
	orderRepo := repository.NewOrderRepository(pool)
	shipmentRepo := repository.NewShipmentRepository(pool)
	panelRepo := repository.NewPanelRepository(pool)

	// 服务层
	authService := services.NewAuthService(userRepo, orgRepo, cfg.JWTSecret, cfg.TokenTTL)
	projectService := services.NewProjectService(projectRepo)
	orderService := services.NewOrderService(orderRepo, projectRepo)
	shipmentService := services.NewShipmentService(shipmentRepo, orderRepo, panelRepo)
	scanService := services.NewScanService(panelRepo, shipmentRepo)
	adminService := services.NewAdminService(orgRepo, userRepo)

	// 处理器层
	authHandler := handlers.NewAuthHandler(authService)
	projectHandler := handlers.NewProjectHandler(projectService)
	orderHandler := handlers.NewOrderHandler(orderService)
	shipmentHandler := handlers.NewShipmentHandler(shipmentService)
	panelHandler := handlers.NewPanelHandler(scanService)
	adminHandler := handlers.NewAdminHandler(adminService)

	router := api.SetupRouter(api.RouterDeps{
		AuthHandler:     authHandler,
		ProjectHandler:  projectHandler,
		OrderHandler:    orderHandler,
		ShipmentHandler: shipmentHandler,
		PanelHandler:    panelHandler,
		AdminHandler:    adminHandler,
		JWTSecret:       cfg.JWTSecret,
	})

	srv := &http.Server{
		Addr:    ":" + cfg.ServerPort,
		Handler: router,
	}

	go func() {
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("服务器错误: %v", err)
		}
	}()

	<-ctx.Done()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("优雅关闭失败: %v", err)
	}
}
