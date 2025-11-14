package services

import (
	"context"

	"github.com/Sorkai/apms/internal/models"
	"github.com/Sorkai/apms/internal/repository"
	"github.com/Sorkai/apms/pkg/utils"
)

type AdminService struct {
	orgRepo  *repository.OrganizationRepository
	userRepo *repository.UserRepository
}

func NewAdminService(orgRepo *repository.OrganizationRepository, userRepo *repository.UserRepository) *AdminService {
	return &AdminService{orgRepo: orgRepo, userRepo: userRepo}
}

func (s *AdminService) CreateOrganization(ctx context.Context, userRole models.UserRole, req models.AdminCreateOrganizationRequest) (*models.OrganizationResponse, error) {
	if userRole != models.UserRoleAdmin {
		return nil, ErrForbidden
	}
	created, err := s.orgRepo.Create(ctx, &repository.Organization{
		Name:        req.Name,
		Type:        string(req.Type),
		ParentOrgID: req.ParentOrgID,
	})
	if err != nil {
		return nil, err
	}
	return &models.OrganizationResponse{
		OrgID:       created.OrgID,
		Name:        created.Name,
		Type:        models.OrganizationType(created.Type),
		ParentOrgID: created.ParentOrgID,
		CreatedAt:   created.CreatedAt,
	}, nil
}

func (s *AdminService) CreateUser(ctx context.Context, userRole models.UserRole, req models.AdminCreateUserRequest) (*models.UserResponse, error) {
	if userRole != models.UserRoleAdmin {
		return nil, ErrForbidden
	}
	hash, err := utils.HashPassword(req.Password)
	if err != nil {
		return nil, err
	}
	created, err := s.userRepo.Create(ctx, &repository.User{
		OrgID:        req.OrgID,
		Username:     req.Username,
		PasswordHash: hash,
		Role:         string(req.Role),
	})
	if err != nil {
		return nil, err
	}
	return &models.UserResponse{
		UserID:    created.UserID,
		OrgID:     created.OrgID,
		Username:  created.Username,
		Role:      models.UserRole(created.Role),
		CreatedAt: created.CreatedAt,
	}, nil
}
