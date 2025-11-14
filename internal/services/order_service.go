package services

import (
	"context"
	"fmt"
	"io"

	"github.com/Sorkai/apms/internal/models"
	"github.com/Sorkai/apms/internal/repository"
	"github.com/Sorkai/apms/pkg/utils"
)

type OrderService struct {
	orderRepo   *repository.OrderRepository
	projectRepo *repository.ProjectRepository
}

func NewOrderService(orderRepo *repository.OrderRepository, projectRepo *repository.ProjectRepository) *OrderService {
	return &OrderService{
		orderRepo:   orderRepo,
		projectRepo: projectRepo,
	}
}

func (s *OrderService) CreateOrder(ctx context.Context, requesterOrgID string, requesterOrgType models.OrganizationType, userID string, req models.OrderCreateRequest) (*models.OrderResponse, error) {
	if requesterOrgType != models.OrgTypeClient {
		return nil, ErrForbidden
	}
	project, err := s.projectRepo.GetByID(ctx, req.ProjectID)
	if err != nil {
		return nil, err
	}
	if project == nil || project.ClientOrgID != requesterOrgID {
		return nil, ErrForbidden
	}

	created, err := s.orderRepo.Create(ctx, &repository.Order{
		OrderID:       req.OrderID,
		ProjectID:     req.ProjectID,
		SupplierOrgID: req.SupplierOrgID,
		CreatedBy:     &userID,
	})
	if err != nil {
		return nil, err
	}
	return &models.OrderResponse{
		OrderID:       created.OrderID,
		ProjectID:     created.ProjectID,
		SupplierOrgID: created.SupplierOrgID,
		CreatedBy:     userID,
		Status:        created.Status,
		CreatedAt:     created.CreatedAt,
	}, nil
}

func (s *OrderService) ListClientOrders(ctx context.Context, requesterOrgID string, requesterOrgType models.OrganizationType) ([]models.OrderResponse, error) {
	if requesterOrgType != models.OrgTypeClient {
		return nil, ErrForbidden
	}
	orders, err := s.orderRepo.ListByClientOrg(ctx, requesterOrgID)
	if err != nil {
		return nil, err
	}
	return mapOrders(orders), nil
}

func (s *OrderService) ListSupplierOrders(ctx context.Context, requesterOrgID string, requesterOrgType models.OrganizationType) ([]models.OrderResponse, error) {
	if requesterOrgType != models.OrgTypeSupplier {
		return nil, ErrForbidden
	}
	orders, err := s.orderRepo.ListBySupplierOrg(ctx, requesterOrgID)
	if err != nil {
		return nil, err
	}
	return mapOrders(orders), nil
}

func (s *OrderService) UploadOrderItems(ctx context.Context, requesterOrgID string, requesterOrgType models.OrganizationType, orderID string, file io.Reader) (*models.OrderItemsUploadResponse, error) {
	if requesterOrgType != models.OrgTypeClient {
		return nil, ErrForbidden
	}
	order, err := s.orderRepo.GetByID(ctx, orderID)
	if err != nil {
		return nil, err
	}
	if order == nil {
		return nil, ErrNotFound
	}
	project, err := s.projectRepo.GetByID(ctx, order.ProjectID)
	if err != nil {
		return nil, err
	}
	if project == nil || project.ClientOrgID != requesterOrgID {
		return nil, ErrForbidden
	}

	rows, err := utils.ParseOrderItemRows(file)
	if err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, fmt.Errorf("no rows to import")
	}

	tx, err := s.orderRepo.BeginTx(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	var toInsert []repository.OrderItem
	for _, row := range rows {
		if err := s.orderRepo.UpsertPanelType(ctx, tx, row.PanelTypeID, row.PanelTypeID); err != nil {
			return nil, err
		}
		toInsert = append(toInsert, repository.OrderItem{PanelTypeID: row.PanelTypeID, Quantity: row.Quantity})
	}

	inserted, err := s.orderRepo.InsertOrderItems(ctx, tx, orderID, toInsert)
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	respItems := make([]models.OrderItemInfo, 0, len(inserted))
	for _, item := range inserted {
		respItems = append(respItems, models.OrderItemInfo{
			OrderItemID: item.OrderItemID,
			OrderID:     item.OrderID,
			PanelTypeID: item.PanelTypeID,
			Quantity:    item.Quantity,
		})
	}
	return &models.OrderItemsUploadResponse{
		Message:       fmt.Sprintf("Imported %d items", len(respItems)),
		ImportedItems: respItems,
	}, nil
}

func (s *OrderService) GetOrderStatus(ctx context.Context, requesterOrgID string, requesterOrgType models.OrganizationType, orderID string) (*models.OrderStatusResponse, error) {
	order, err := s.orderRepo.GetByID(ctx, orderID)
	if err != nil {
		return nil, err
	}
	if order == nil {
		return nil, ErrNotFound
	}
	project, err := s.projectRepo.GetByID(ctx, order.ProjectID)
	if err != nil {
		return nil, err
	}
	allowed := false
	switch requesterOrgType {
	case models.OrgTypeClient:
		allowed = project != nil && project.ClientOrgID == requesterOrgID
	case models.OrgTypeSupplier:
		allowed = order.SupplierOrgID == requesterOrgID
	default:
		allowed = false
	}
	if !allowed {
		return nil, ErrForbidden
	}

	rows, err := s.orderRepo.GetStatusSummary(ctx, orderID)
	if err != nil {
		return nil, err
	}
	shipments := make([]models.ShipmentStatusInfo, 0, len(rows))
	for _, row := range rows {
		shipments = append(shipments, models.ShipmentStatusInfo{
			ShipmentID:     row.ShipmentID,
			Status:         row.Status,
			TotalPanels:    row.TotalPanels,
			ReceivedCount:  row.ReceivedCount,
			InstalledCount: row.InstalledCount,
		})
	}
	return &models.OrderStatusResponse{
		OrderID:   order.OrderID,
		Status:    order.Status,
		Shipments: shipments,
	}, nil
}

func mapOrders(orders []repository.Order) []models.OrderResponse {
	responses := make([]models.OrderResponse, 0, len(orders))
	for _, o := range orders {
		createdBy := ""
		if o.CreatedBy != nil {
			createdBy = *o.CreatedBy
		}
		responses = append(responses, models.OrderResponse{
			OrderID:       o.OrderID,
			ProjectID:     o.ProjectID,
			SupplierOrgID: o.SupplierOrgID,
			CreatedBy:     createdBy,
			Status:        o.Status,
			CreatedAt:     o.CreatedAt,
		})
	}
	return responses
}
