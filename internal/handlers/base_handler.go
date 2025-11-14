package handlers

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/Sorkai/apms/internal/models"
	"github.com/Sorkai/apms/internal/services"
	"github.com/Sorkai/apms/pkg/utils"
)

func writeServiceError(c *gin.Context, err error) bool {
	if err == nil {
		return false
	}
	status := http.StatusInternalServerError
	msg := err.Error()

	switch {
	case errors.Is(err, services.ErrForbidden):
		status = http.StatusForbidden
		msg = "forbidden"
	case errors.Is(err, services.ErrNotFound):
		status = http.StatusNotFound
		msg = "resource not found"
	case errors.Is(err, services.ErrInvalidState):
		status = http.StatusBadRequest
	case errors.Is(err, services.ErrConflict):
		status = http.StatusConflict
	case errors.Is(err, services.ErrInvalidCredentials):
		status = http.StatusUnauthorized
		msg = "invalid credentials"
	}

	utils.JSONError(c, status, msg)
	return true
}

func getAuthContext(c *gin.Context) (userID string, orgID string, orgType models.OrganizationType, userRole models.UserRole) {
	if val, ok := c.Get("user_id"); ok {
		userID, _ = val.(string)
	}
	if val, ok := c.Get("org_id"); ok {
		orgID, _ = val.(string)
	}
	if val, ok := c.Get("role"); ok {
		if s, ok := val.(string); ok {
			orgType = models.OrganizationType(s)
		}
	}
	if val, ok := c.Get("user_role"); ok {
		if s, ok := val.(string); ok {
			userRole = models.UserRole(s)
		}
	}
	return
}
