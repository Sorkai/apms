package repository

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type ShipmentRepository struct {
	pool *pgxpool.Pool
}

func NewShipmentRepository(pool *pgxpool.Pool) *ShipmentRepository {
	return &ShipmentRepository{pool: pool}
}

func (r *ShipmentRepository) Create(ctx context.Context, shipment *Shipment) (*Shipment, error) {
	query := `INSERT INTO shipments (order_id, target_team_id)
              VALUES ($1, $2)
              RETURNING shipment_id, status, created_at`
	var created Shipment
	err := r.pool.QueryRow(ctx, query, shipment.OrderID, shipment.TargetTeamID).
		Scan(&created.ShipmentID, &created.Status, &created.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("shipment: create: %w", err)
	}
	created.OrderID = shipment.OrderID
	created.TargetTeamID = shipment.TargetTeamID
	return &created, nil
}

func (r *ShipmentRepository) GetByID(ctx context.Context, shipmentID string) (*Shipment, error) {
	query := `SELECT shipment_id, order_id, target_team_id, status, shipped_at, created_at
              FROM shipments WHERE shipment_id=$1`
	var s Shipment
	err := r.pool.QueryRow(ctx, query, shipmentID).
		Scan(&s.ShipmentID, &s.OrderID, &s.TargetTeamID, &s.Status, &s.ShippedAt, &s.CreatedAt)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("shipment: get: %w", err)
	}
	return &s, nil
}

func (r *ShipmentRepository) ListByOrderID(ctx context.Context, orderID string) ([]Shipment, error) {
	query := `SELECT shipment_id, order_id, target_team_id, status, shipped_at, created_at
              FROM shipments WHERE order_id=$1 ORDER BY created_at DESC`
	rows, err := r.pool.Query(ctx, query, orderID)
	if err != nil {
		return nil, fmt.Errorf("shipment: list: %w", err)
	}
	defer rows.Close()

	var shipments []Shipment
	for rows.Next() {
		var s Shipment
		if err := rows.Scan(&s.ShipmentID, &s.OrderID, &s.TargetTeamID, &s.Status, &s.ShippedAt, &s.CreatedAt); err != nil {
			return nil, fmt.Errorf("shipment: scan: %w", err)
		}
		shipments = append(shipments, s)
	}
	return shipments, rows.Err()
}
