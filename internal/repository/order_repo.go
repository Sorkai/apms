package repository

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type OrderRepository struct {
	pool *pgxpool.Pool
}

func NewOrderRepository(pool *pgxpool.Pool) *OrderRepository {
	return &OrderRepository{pool: pool}
}

func (r *OrderRepository) BeginTx(ctx context.Context) (pgx.Tx, error) {
	return r.pool.Begin(ctx)
}

func (r *OrderRepository) Create(ctx context.Context, order *Order) (*Order, error) {
	query := `INSERT INTO orders (order_id, project_id, supplier_org_id, created_by_user_id)
              VALUES ($1, $2, $3, $4)
              RETURNING status, created_at`
	var created Order
	err := r.pool.QueryRow(ctx, query, order.OrderID, order.ProjectID, order.SupplierOrgID, order.CreatedBy).
		Scan(&created.Status, &created.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("order: create: %w", err)
	}
	created.OrderID = order.OrderID
	created.ProjectID = order.ProjectID
	created.SupplierOrgID = order.SupplierOrgID
	created.CreatedBy = order.CreatedBy
	return &created, nil
}

func (r *OrderRepository) GetByID(ctx context.Context, orderID string) (*Order, error) {
	query := `SELECT order_id, project_id, supplier_org_id, created_by_user_id, status, created_at
              FROM orders WHERE order_id=$1`
	var ord Order
	err := r.pool.QueryRow(ctx, query, orderID).
		Scan(&ord.OrderID, &ord.ProjectID, &ord.SupplierOrgID, &ord.CreatedBy, &ord.Status, &ord.CreatedAt)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("order: get by id: %w", err)
	}
	return &ord, nil
}

func (r *OrderRepository) ListByClientOrg(ctx context.Context, clientOrgID string) ([]Order, error) {
	query := `SELECT o.order_id, o.project_id, o.supplier_org_id, o.created_by_user_id, o.status, o.created_at
              FROM orders o
              JOIN projects p ON o.project_id = p.project_id
              WHERE p.client_org_id=$1
              ORDER BY o.created_at DESC`
	rows, err := r.pool.Query(ctx, query, clientOrgID)
	if err != nil {
		return nil, fmt.Errorf("order: list client: %w", err)
	}
	defer rows.Close()

	var orders []Order
	for rows.Next() {
		var o Order
		if err := rows.Scan(&o.OrderID, &o.ProjectID, &o.SupplierOrgID, &o.CreatedBy, &o.Status, &o.CreatedAt); err != nil {
			return nil, fmt.Errorf("order: scan client: %w", err)
		}
		orders = append(orders, o)
	}
	return orders, rows.Err()
}

func (r *OrderRepository) ListBySupplierOrg(ctx context.Context, supplierOrgID string) ([]Order, error) {
	query := `SELECT order_id, project_id, supplier_org_id, created_by_user_id, status, created_at
              FROM orders WHERE supplier_org_id=$1 ORDER BY created_at DESC`
	rows, err := r.pool.Query(ctx, query, supplierOrgID)
	if err != nil {
		return nil, fmt.Errorf("order: list supplier: %w", err)
	}
	defer rows.Close()

	var orders []Order
	for rows.Next() {
		var o Order
		if err := rows.Scan(&o.OrderID, &o.ProjectID, &o.SupplierOrgID, &o.CreatedBy, &o.Status, &o.CreatedAt); err != nil {
			return nil, fmt.Errorf("order: scan supplier: %w", err)
		}
		orders = append(orders, o)
	}
	return orders, rows.Err()
}

func (r *OrderRepository) UpsertPanelType(ctx context.Context, tx pgx.Tx, panelTypeID, name string) error {
	query := `INSERT INTO panel_types (panel_type_id, name)
			  VALUES ($1, $2)
			  ON CONFLICT (panel_type_id) DO NOTHING`
	if _, err := tx.Exec(ctx, query, panelTypeID, name); err != nil {
		return fmt.Errorf("order: upsert panel type: %w", err)
	}
	return nil
}

func (r *OrderRepository) InsertOrderItems(ctx context.Context, tx pgx.Tx, orderID string, items []OrderItem) ([]OrderItem, error) {
	query := `INSERT INTO order_items (order_id, panel_type_id, quantity)
              VALUES ($1, $2, $3)
              ON CONFLICT (order_id, panel_type_id) DO UPDATE SET quantity = EXCLUDED.quantity
              RETURNING order_item_id`
	var result []OrderItem
	for _, item := range items {
		var id string
		if err := tx.QueryRow(ctx, query, orderID, item.PanelTypeID, item.Quantity).Scan(&id); err != nil {
			return nil, fmt.Errorf("order: insert order item: %w", err)
		}
		result = append(result, OrderItem{
			OrderItemID: id,
			OrderID:     orderID,
			PanelTypeID: item.PanelTypeID,
			Quantity:    item.Quantity,
		})
	}
	return result, nil
}

type ShipmentStatusRow struct {
	ShipmentID     string
	Status         string
	TotalPanels    int
	ReceivedCount  int
	InstalledCount int
}

func (r *OrderRepository) GetStatusSummary(ctx context.Context, orderID string) ([]ShipmentStatusRow, error) {
	query := `SELECT s.shipment_id, s.status,
                     COALESCE(COUNT(p.panel_id), 0) AS total_panels,
                     COALESCE(COUNT(p.panel_id) FILTER (WHERE p.status = 'Received' OR p.status = 'Installed'), 0) AS received_count,
                     COALESCE(COUNT(p.panel_id) FILTER (WHERE p.status = 'Installed'), 0) AS installed_count
              FROM shipments s
              LEFT JOIN panels p ON p.shipment_id = s.shipment_id
              WHERE s.order_id=$1
              GROUP BY s.shipment_id`
	rows, err := r.pool.Query(ctx, query, orderID)
	if err != nil {
		return nil, fmt.Errorf("order: status summary: %w", err)
	}
	defer rows.Close()

	var result []ShipmentStatusRow
	for rows.Next() {
		var row ShipmentStatusRow
		if err := rows.Scan(&row.ShipmentID, &row.Status, &row.TotalPanels, &row.ReceivedCount, &row.InstalledCount); err != nil {
			return nil, fmt.Errorf("order: scan summary: %w", err)
		}
		result = append(result, row)
	}
	return result, rows.Err()
}
