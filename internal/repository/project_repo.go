package repository

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type ProjectRepository struct {
	pool *pgxpool.Pool
}

func NewProjectRepository(pool *pgxpool.Pool) *ProjectRepository {
	return &ProjectRepository{pool: pool}
}

func (r *ProjectRepository) Create(ctx context.Context, project *Project) (*Project, error) {
	query := `INSERT INTO projects (client_org_id, name, status)
              VALUES ($1, $2, COALESCE($3, 'Active'))
              RETURNING project_id, status, created_at`
	var created Project
	err := r.pool.QueryRow(ctx, query, project.ClientOrgID, project.Name, project.Status).
		Scan(&created.ProjectID, &created.Status, &created.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("project: create: %w", err)
	}
	created.ClientOrgID = project.ClientOrgID
	created.Name = project.Name
	return &created, nil
}

func (r *ProjectRepository) GetByID(ctx context.Context, projectID string) (*Project, error) {
	query := `SELECT project_id, client_org_id, name, status, created_at FROM projects WHERE project_id=$1`
	var p Project
	err := r.pool.QueryRow(ctx, query, projectID).
		Scan(&p.ProjectID, &p.ClientOrgID, &p.Name, &p.Status, &p.CreatedAt)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("project: get by id: %w", err)
	}
	return &p, nil
}

func (r *ProjectRepository) ListByClientOrg(ctx context.Context, orgID string) ([]Project, error) {
	query := `SELECT project_id, client_org_id, name, status, created_at
              FROM projects WHERE client_org_id=$1 ORDER BY created_at DESC`
	rows, err := r.pool.Query(ctx, query, orgID)
	if err != nil {
		return nil, fmt.Errorf("project: list: %w", err)
	}
	defer rows.Close()

	var projects []Project
	for rows.Next() {
		var p Project
		if err := rows.Scan(&p.ProjectID, &p.ClientOrgID, &p.Name, &p.Status, &p.CreatedAt); err != nil {
			return nil, fmt.Errorf("project: scan: %w", err)
		}
		projects = append(projects, p)
	}
	return projects, rows.Err()
}
