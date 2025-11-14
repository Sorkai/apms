package services

import (
	"context"

	"github.com/Sorkai/apms/internal/models"
	"github.com/Sorkai/apms/internal/repository"
)

type ScanService struct {
	panelRepo    *repository.PanelRepository
	shipmentRepo *repository.ShipmentRepository
}

func NewScanService(panelRepo *repository.PanelRepository, shipmentRepo *repository.ShipmentRepository) *ScanService {
	return &ScanService{panelRepo: panelRepo, shipmentRepo: shipmentRepo}
}

func (s *ScanService) ReceivePanel(ctx context.Context, requesterOrgID, requesterUserID string, orgType models.OrganizationType, req models.PanelReceiveRequest) (*models.PanelResponse, error) {
	if orgType != models.OrgTypeTeam {
		return nil, ErrForbidden
	}
	panel, err := s.panelRepo.GetByID(ctx, req.PanelID)
	if err != nil {
		return nil, err
	}
	if panel == nil {
		return nil, ErrNotFound
	}
	shipment, err := s.shipmentRepo.GetByID(ctx, panel.ShipmentID)
	if err != nil {
		return nil, err
	}
	if shipment == nil || shipment.TargetTeamID != requesterOrgID {
		return nil, ErrForbidden
	}
	if panel.Status == models.PanelStatusReceived || panel.Status == models.PanelStatusInstalled {
		return nil, ErrConflict
	}
	updated, err := s.panelRepo.MarkReceived(ctx, panel.PanelID, requesterUserID)
	if err != nil {
		return nil, err
	}
	if updated == nil {
		return nil, ErrInvalidState
	}
	return mapPanel(*updated), nil
}

func (s *ScanService) InstallPanel(ctx context.Context, requesterOrgID, requesterUserID string, orgType models.OrganizationType, req models.PanelReceiveRequest) (*models.PanelResponse, error) {
	if orgType != models.OrgTypeTeam {
		return nil, ErrForbidden
	}
	panel, err := s.panelRepo.GetByID(ctx, req.PanelID)
	if err != nil {
		return nil, err
	}
	if panel == nil {
		return nil, ErrNotFound
	}
	shipment, err := s.shipmentRepo.GetByID(ctx, panel.ShipmentID)
	if err != nil {
		return nil, err
	}
	if shipment == nil || shipment.TargetTeamID != requesterOrgID {
		return nil, ErrForbidden
	}
	if panel.Status == models.PanelStatusInstalled {
		return nil, ErrConflict
	}
	if panel.Status != models.PanelStatusReceived {
		return nil, ErrInvalidState
	}
	updated, err := s.panelRepo.MarkInstalled(ctx, panel.PanelID, requesterUserID)
	if err != nil {
		return nil, err
	}
	if updated == nil {
		return nil, ErrInvalidState
	}
	return mapPanel(*updated), nil
}

func mapPanel(p repository.Panel) *models.PanelResponse {
	return &models.PanelResponse{
		PanelID:     p.PanelID,
		ShipmentID:  p.ShipmentID,
		PanelTypeID: p.PanelTypeID,
		Status:      p.Status,
		ReceivedAt:  p.ReceivedAt,
		ReceivedBy:  p.ReceivedBy,
		InstalledAt: p.InstalledAt,
		InstalledBy: p.InstalledBy,
	}
}
