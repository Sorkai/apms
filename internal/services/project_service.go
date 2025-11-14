package services

import (
	"context"

	"github.com/Sorkai/apms/internal/models"
	"github.com/Sorkai/apms/internal/repository"
)

type ProjectService struct {
	repo *repository.ProjectRepository
}

func NewProjectService(repo *repository.ProjectRepository) *ProjectService {
	return &ProjectService{repo: repo}
}

func (s *ProjectService) CreateProject(ctx context.Context, requesterOrgID string, requesterOrgType models.OrganizationType, req models.ProjectCreateRequest) (*models.ProjectResponse, error) {
	if requesterOrgType != models.OrgTypeClient {
		return nil, ErrForbidden
	}
	if req.ClientOrgID != requesterOrgID {
		return nil, ErrForbidden
	}

	created, err := s.repo.Create(ctx, &repository.Project{
		ClientOrgID: req.ClientOrgID,
		Name:        req.Name,
	})
	if err != nil {
		return nil, err
	}
	return &models.ProjectResponse{
		ProjectID:   created.ProjectID,
		ClientOrgID: created.ClientOrgID,
		Name:        created.Name,
		Status:      created.Status,
		CreatedAt:   created.CreatedAt,
	}, nil
}

func (s *ProjectService) ListProjects(ctx context.Context, requesterOrgID string, requesterOrgType models.OrganizationType) ([]models.ProjectResponse, error) {
	if requesterOrgType != models.OrgTypeClient {
		return nil, ErrForbidden
	}
	projects, err := s.repo.ListByClientOrg(ctx, requesterOrgID)
	if err != nil {
		return nil, err
	}
	responses := make([]models.ProjectResponse, 0, len(projects))
	for _, p := range projects {
		responses = append(responses, models.ProjectResponse{
			ProjectID:   p.ProjectID,
			ClientOrgID: p.ClientOrgID,
			Name:        p.Name,
			Status:      p.Status,
			CreatedAt:   p.CreatedAt,
		})
	}
	return responses, nil
}
