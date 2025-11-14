package repository

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type OrganizationRepository struct {
	pool *pgxpool.Pool
}

func NewOrganizationRepository(pool *pgxpool.Pool) *OrganizationRepository {
	return &OrganizationRepository{pool: pool}
}

func (r *OrganizationRepository) Create(ctx context.Context, org *Organization) (*Organization, error) {
	query := `INSERT INTO organizations (name, type, parent_org_id)
              VALUES ($1, $2, $3)
              RETURNING org_id, created_at`
	var created Organization
	err := r.pool.QueryRow(ctx, query, org.Name, org.Type, org.ParentOrgID).
		Scan(&created.OrgID, &created.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("organization: insert: %w", err)
	}
	created.Name = org.Name
	created.Type = org.Type
	created.ParentOrgID = org.ParentOrgID
	return &created, nil
}

func (r *OrganizationRepository) GetByID(ctx context.Context, orgID string) (*Organization, error) {
	query := `SELECT org_id, name, type, parent_org_id, created_at FROM organizations WHERE org_id=$1`
	var org Organization
	err := r.pool.QueryRow(ctx, query, orgID).
		Scan(&org.OrgID, &org.Name, &org.Type, &org.ParentOrgID, &org.CreatedAt)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("organization: get by id: %w", err)
	}
	return &org, nil
}

func (r *OrganizationRepository) GetType(ctx context.Context, orgID string) (string, error) {
	var orgType string
	err := r.pool.QueryRow(ctx, `SELECT type FROM organizations WHERE org_id=$1`, orgID).Scan(&orgType)
	if err != nil {
		if err == pgx.ErrNoRows {
			return "", nil
		}
		return "", fmt.Errorf("organization: get type: %w", err)
	}
	return orgType, nil
}
