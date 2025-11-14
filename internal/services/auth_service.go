package services

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/Sorkai/apms/internal/auth"
	"github.com/Sorkai/apms/internal/models"
	"github.com/Sorkai/apms/internal/repository"
	"github.com/Sorkai/apms/pkg/utils"
)

// ErrInvalidCredentials signals wrong username or password.
var ErrInvalidCredentials = errors.New("invalid credentials")

type AuthService struct {
	userRepo *repository.UserRepository
	orgRepo  *repository.OrganizationRepository
	secret   string
	ttl      time.Duration
}

func NewAuthService(userRepo *repository.UserRepository, orgRepo *repository.OrganizationRepository, secret string, ttl time.Duration) *AuthService {
	return &AuthService{
		userRepo: userRepo,
		orgRepo:  orgRepo,
		secret:   secret,
		ttl:      ttl,
	}
}

// Login authenticates and returns JWT + metadata.
func (s *AuthService) Login(ctx context.Context, req models.AuthLoginRequest) (*models.AuthLoginResponse, error) {
	user, err := s.userRepo.GetByUsername(ctx, req.Username)
	if err != nil {
		return nil, err
	}
	if user == nil || !utils.CheckPassword(user.PasswordHash, req.Password) {
		return nil, ErrInvalidCredentials
	}

	org, err := s.orgRepo.GetByID(ctx, user.OrgID)
	if err != nil {
		return nil, err
	}
	if org == nil {
		return nil, fmt.Errorf("auth: organization not found")
	}

	ttl := s.ttl
	if ttl == 0 {
		ttl = time.Hour
	}
	token, err := auth.GenerateToken(s.secret, ttl, user.UserID, user.OrgID, org.Type, user.Role)
	if err != nil {
		return nil, err
	}

	return &models.AuthLoginResponse{
		Token:    token,
		UserID:   user.UserID,
		OrgID:    user.OrgID,
		Role:     models.OrganizationType(org.Type),
		UserRole: models.UserRole(user.Role),
	}, nil
}
