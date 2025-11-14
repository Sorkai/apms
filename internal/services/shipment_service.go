package services

import (
	"context"
	"fmt"
	"strconv"

	"github.com/Sorkai/apms/internal/models"
	"github.com/Sorkai/apms/internal/repository"
)

type ShipmentService struct {
	shipmentRepo *repository.ShipmentRepository
	orderRepo    *repository.OrderRepository
	panelRepo    *repository.PanelRepository
}

func NewShipmentService(shipmentRepo *repository.ShipmentRepository, orderRepo *repository.OrderRepository, panelRepo *repository.PanelRepository) *ShipmentService {
	return &ShipmentService{shipmentRepo: shipmentRepo, orderRepo: orderRepo, panelRepo: panelRepo}
}

func (s *ShipmentService) CreateShipment(ctx context.Context, requesterOrgID string, requesterOrgType models.OrganizationType, req models.ShipmentCreateRequest) (*models.ShipmentResponse, error) {
	if requesterOrgType != models.OrgTypeSupplier {
		return nil, ErrForbidden
	}
	order, err := s.orderRepo.GetByID(ctx, req.OrderID)
	if err != nil {
		return nil, err
	}
	if order == nil {
		return nil, ErrNotFound
	}
	if order.SupplierOrgID != requesterOrgID {
		return nil, ErrForbidden
	}

	created, err := s.shipmentRepo.Create(ctx, &repository.Shipment{
		OrderID:      req.OrderID,
		TargetTeamID: req.TargetTeamID,
	})
	if err != nil {
		return nil, err
	}
	return &models.ShipmentResponse{
		ShipmentID:   created.ShipmentID,
		OrderID:      created.OrderID,
		TargetTeamID: created.TargetTeamID,
		Status:       created.Status,
		CreatedAt:    created.CreatedAt,
	}, nil
}

func (s *ShipmentService) GeneratePanels(ctx context.Context, requesterOrgID string, requesterOrgType models.OrganizationType, req models.PanelBulkCreateRequest) (*models.PanelBulkCreateResponse, error) {
	if requesterOrgType != models.OrgTypeSupplier {
		return nil, ErrForbidden
	}
	shipment, err := s.shipmentRepo.GetByID(ctx, req.ShipmentID)
	if err != nil {
		return nil, err
	}
	if shipment == nil {
		return nil, ErrNotFound
	}
	order, err := s.orderRepo.GetByID(ctx, shipment.OrderID)
	if err != nil {
		return nil, err
	}
	if order == nil || order.SupplierOrgID != requesterOrgID {
		return nil, ErrForbidden
	}

	panelIDs := generatePanelIDs(req.PanelIDPrefix, req.Quantity)
	if len(panelIDs) == 0 {
		return nil, fmt.Errorf("no panels generated")
	}
	if _, err := s.panelRepo.BulkCreatePanels(ctx, req.ShipmentID, req.PanelTypeID, panelIDs); err != nil {
		return nil, err
	}
	return &models.PanelBulkCreateResponse{GeneratedCount: len(panelIDs), PanelIDs: panelIDs}, nil
}

func generatePanelIDs(prefix string, quantity int) []string {
	if quantity <= 0 {
		return nil
	}
	width := len(strconv.Itoa(quantity))
	if width < 3 {
		width = 3
	}
	ids := make([]string, 0, quantity)
	for i := 1; i <= quantity; i++ {
		ids = append(ids, fmt.Sprintf("%s-%0*d", prefix, width, i))
	}
	return ids
}
