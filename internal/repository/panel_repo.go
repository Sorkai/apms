package repository

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PanelRepository struct {
	pool *pgxpool.Pool
}

func NewPanelRepository(pool *pgxpool.Pool) *PanelRepository {
	return &PanelRepository{pool: pool}
}

func (r *PanelRepository) BulkCreatePanels(ctx context.Context, shipmentID, panelTypeID string, panelIDs []string) ([]Panel, error) {
	batch := &pgx.Batch{}
	query := `INSERT INTO panels (panel_id, shipment_id, panel_type_id)
              VALUES ($1, $2, $3)
              RETURNING panel_id, shipment_id, panel_type_id, status`
	for _, id := range panelIDs {
		batch.Queue(query, id, shipmentID, panelTypeID)
	}
	br := r.pool.SendBatch(ctx, batch)
	defer br.Close()

	var panels []Panel
	for range panelIDs {
		var p Panel
		if err := br.QueryRow().Scan(&p.PanelID, &p.ShipmentID, &p.PanelTypeID, &p.Status); err != nil {
			return nil, fmt.Errorf("panel: bulk create scan: %w", err)
		}
		panels = append(panels, p)
	}
	return panels, nil
}

func (r *PanelRepository) GetByID(ctx context.Context, panelID string) (*Panel, error) {
	query := `SELECT panel_id, shipment_id, panel_type_id, status, received_at, received_by_user_id,
                     installed_at, installed_by_user_id
              FROM panels WHERE panel_id=$1`
	var p Panel
	err := r.pool.QueryRow(ctx, query, panelID).
		Scan(&p.PanelID, &p.ShipmentID, &p.PanelTypeID, &p.Status, &p.ReceivedAt, &p.ReceivedBy, &p.InstalledAt, &p.InstalledBy)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("panel: get: %w", err)
	}
	return &p, nil
}

func (r *PanelRepository) MarkReceived(ctx context.Context, panelID, userID string) (*Panel, error) {
	query := `UPDATE panels
			  SET status='Received', received_at=NOW(), received_by_user_id=$2
			  WHERE panel_id=$1 AND status IN ('Produced','Shipped')
              RETURNING panel_id, shipment_id, panel_type_id, status, received_at, received_by_user_id, installed_at, installed_by_user_id`
	var p Panel
	err := r.pool.QueryRow(ctx, query, panelID, userID).
		Scan(&p.PanelID, &p.ShipmentID, &p.PanelTypeID, &p.Status, &p.ReceivedAt, &p.ReceivedBy, &p.InstalledAt, &p.InstalledBy)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("panel: mark received: %w", err)
	}
	return &p, nil
}

func (r *PanelRepository) MarkInstalled(ctx context.Context, panelID, userID string) (*Panel, error) {
	query := `UPDATE panels
			  SET status='Installed', installed_at=NOW(), installed_by_user_id=$2
			  WHERE panel_id=$1 AND status='Received'
              RETURNING panel_id, shipment_id, panel_type_id, status, received_at, received_by_user_id, installed_at, installed_by_user_id`
	var p Panel
	err := r.pool.QueryRow(ctx, query, panelID, userID).
		Scan(&p.PanelID, &p.ShipmentID, &p.PanelTypeID, &p.Status, &p.ReceivedAt, &p.ReceivedBy, &p.InstalledAt, &p.InstalledBy)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("panel: mark installed: %w", err)
	}
	return &p, nil
}
