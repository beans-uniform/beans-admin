package middleware

import (
	"net/http"

	"beans/admin/internal/casbin"
	"beans/admin/internal/errcode"
	"beans/admin/internal/logger"
	"beans/admin/internal/response"

	"github.com/gin-gonic/gin"
)

var (
	casbinManager *casbin.Manager
	casbinUpdater *casbin.Updater
)

// InitCasbinManager initializes the global Casbin manager
func InitCasbinManager(manager *casbin.Manager) {
	casbinManager = manager
}

// InitCasbinUpdater initializes the global Casbin updater
func InitCasbinUpdater(updater *casbin.Updater) {
	casbinUpdater = updater
}

// GetCasbinManager returns the global Casbin manager
func GetCasbinManager() *casbin.Manager {
	return casbinManager
}

// GetCasbinUpdater returns the global Casbin updater
func GetCasbinUpdater() *casbin.Updater {
	return casbinUpdater
}

// CasbinMiddleware checks user permissions using Casbin
func CasbinMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx := c.Request.Context()
		log := logger.FromContext(ctx)

		if casbinManager == nil {
			log.Error("Casbin manager not initialized")
			response.ErrorWithStatus(c, http.StatusInternalServerError, errcode.InternalServerErr)
			c.Abort()
			return
		}

		// Get username from context (set by JWT middleware)
		username := logger.GetUserName(ctx)
		if username == "" {
			log.Error("Username not found in context")
			response.ErrorWithStatus(c, http.StatusUnauthorized, errcode.Unauthorized)
			c.Abort()
			return
		}

		// Get request path and method
		path := c.Request.URL.Path
		method := c.Request.Method

		// Check permission with debug logging
		log.Infof("Checking permission: user=%s, path=%s, method=%s", username, path, method)

		// Debug: Print user's roles
		roles := casbinManager.GetRolesForUser(username)
		log.Infof("User %s has roles: %v", username, roles)

		hasPermission, err := casbinManager.CheckPermission(username, path, method)
		if err != nil {
			log.Errorf("Failed to check permission: %v", err)
			response.ErrorWithStatus(c, http.StatusInternalServerError, errcode.InternalServerErr.WithError(err))
			c.Abort()
			return
		}

		if !hasPermission {
			log.Warnf("Permission denied: user=%s, path=%s, method=%s", username, path, method)
			// Debug: Print detailed permission info
			for _, role := range roles {
				permissions, _ := casbinManager.GetPermissionsForRole(role)
				log.Warnf("  Role %s permissions: %v", role, permissions)
			}
			response.ErrorWithStatus(c, http.StatusForbidden, errcode.Forbidden)
			c.Abort()
			return
		}

		log.Infof("Permission granted: user=%s, path=%s, method=%s", username, path, method)

		c.Next()
	}
}
