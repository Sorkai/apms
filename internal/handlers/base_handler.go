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
		msg = "禁止访问"
	case errors.Is(err, services.ErrNotFound):
		status = http.StatusNotFound
		msg = "未找到资源"
	case errors.Is(err, services.ErrInvalidState):
		status = http.StatusBadRequest
	case errors.Is(err, services.ErrConflict):
		status = http.StatusConflict
	case errors.Is(err, services.ErrInvalidCredentials):
		status = http.StatusUnauthorized
		msg = "用户名或密码错误"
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
