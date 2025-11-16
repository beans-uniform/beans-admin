package jwt

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"beans/admin/internal/errcode"
	"beans/admin/internal/logger"
	"beans/admin/internal/response"

	"github.com/gin-gonic/gin"
)

// AuthMiddleware creates a JWT authentication middleware
func (m *Manager) AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		token, err := m.extractTokenFromRequest(c)
		if err != nil {
			c.Abort()
			response.ErrorWithStatus(c, http.StatusUnauthorized, errcode.Unauthorized.WithError(err))
			return
		}

		claims, err := m.ValidateAccessToken(token)
		if err != nil {
			c.Abort()
			response.ErrorWithStatus(c, http.StatusUnauthorized, errcode.Unauthorized.WithError(err))
			return
		}

		// check if token is blacklisted
		isBlacklisted, err := GlobalBlackListManagement.IsTokenBlacklistedByUUID(claims.UUID)
		if err != nil {
			c.Abort()
			response.ErrorWithStatus(c, http.StatusInternalServerError, errcode.InternalServerErr)
			return
		}
		if isBlacklisted {
			c.Abort()
			response.ErrorWithStatus(c, http.StatusUnauthorized, errcode.TokenInvalid)
			return
		}

		// Store claims in context
		ctx := context.WithValue(c.Request.Context(), "jwt_claims", claims)
		ctx = logger.WithAuthInfo(ctx, claims.UserID, claims.Username, string(claims.UserType))
		c.Request = c.Request.WithContext(ctx)

		// Store user info in gin context for backward compatibility
		// c.Set("user_id", claims.UserID)
		// c.Set("username", claims.Username)
		// c.Set("user_type", claims.UserType)
		// c.Set("jwt_claims", claims)
		c.Next()
	}
}

// AdminAuthMiddleware creates a JWT authentication middleware for admin routes
func (m *Manager) AdminAuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		token, err := m.extractTokenFromRequest(c)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
			return
		}

		claims, err := m.ValidateAccessToken(token)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
			return
		}

		// Check if user is admin
		if !claims.IsAdmin() {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "admin access required"})
			return
		}

		// Store claims in context
		ctx := context.WithValue(c.Request.Context(), "jwt_claims", claims)
		c.Request = c.Request.WithContext(ctx)

		// Store user info in gin context
		c.Set("user_id", claims.UserID)
		c.Set("username", claims.Username)
		c.Set("user_type", claims.UserType)
		c.Set("jwt_claims", claims)

		c.Next()
	}
}

// OptionalAuthMiddleware creates an optional JWT authentication middleware
// Continues execution even if no token is provided, but validates if one is present
func (m *Manager) OptionalAuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		token, err := m.extractTokenFromRequest(c)
		if err != nil {
			// No token provided, continue without authentication
			c.Next()
			return
		}

		claims, err := m.ValidateAccessToken(token)
		if err != nil {
			// Invalid token, continue without authentication
			c.Next()
			return
		}

		// Store claims in context if token is valid
		ctx := context.WithValue(c.Request.Context(), "jwt_claims", claims)
		c.Request = c.Request.WithContext(ctx)

		// Store user info in gin context
		c.Set("user_id", claims.UserID)
		c.Set("username", claims.Username)
		c.Set("user_type", claims.UserType)
		c.Set("jwt_claims", claims)

		c.Next()
	}
}

// ScopeRequiredMiddleware creates a middleware that requires specific scopes
func (m *Manager) ScopeRequiredMiddleware(requiredScopes ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Get claims from context (assumes AuthMiddleware was called first)
		claimsInterface, exists := c.Get("jwt_claims")
		if !exists {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "authentication required"})
			return
		}

		claims, ok := claimsInterface.(*CustomClaims)
		if !ok {
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "invalid claims format"})
			return
		}

		// Check if user has all required scopes
		for _, scope := range requiredScopes {
			if !claims.HasScope(scope) && !claims.HasScope("admin:*") && !claims.HasScope("*") {
				c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "insufficient permissions"})
				return
			}
		}

		c.Next()
	}
}

func (m *Manager) setRelatedInfo(ctx context.Context, claims *CustomClaims) context.Context {
	if claims.UserID != "" {
		ctx = logger.WithUserID(ctx, claims.UserID)
	}
	return ctx
}

func (m *Manager) AuthWithJWT(c *gin.Context) (context.Context, error) {
	// Try JWT authentication first
	log := logger.FromContext(c.Request.Context())
	authHeader := c.GetHeader("Authorization")
	if authHeader != "" && strings.HasPrefix(strings.ToLower(authHeader), "bearer ") {
		var claims *CustomClaims
		// Use JWT authentication
		token, err := m.ExtractTokenFromHeader(authHeader)
		if err != nil {
			log.Errorf("invalid JWT token: %v", err)
			return nil, fmt.Errorf("invalid JWT token: %w", err)
		}
		claims, err = m.ValidateUserToken(token)
		if err != nil {
			log.Errorf("invalid JWT token: %v", err)
			return nil, fmt.Errorf("invalid JWT token: %w", err)
		}
		ctx := context.WithValue(c.Request.Context(), "jwt_claims", claims)
		ctx = m.setRelatedInfo(ctx, claims)
		return ctx, nil
	}
	return nil, errors.New("invalid JWT token")
}

// CombinedAuthMiddleware allows both JWT and legacy robot authentication
func (m *Manager) CombinedAuthMiddleware(legacyAuthFunc gin.HandlerFunc) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Try JWT authentication first
		authHeader := c.GetHeader("Authorization")
		if authHeader != "" && strings.HasPrefix(strings.ToLower(authHeader), "bearer ") {
			// Use JWT authentication
			token, err := m.ExtractTokenFromHeader(authHeader)
			if err != nil {
				// c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
				c.Abort()
				response.ErrorWithStatus(c, http.StatusUnauthorized, errcode.Unauthorized.WithError(fmt.Errorf("invalid JWT token: %w", err)))
				return
			}

			if claims, err := m.ValidateUserToken(token); err == nil {
				ctx := context.WithValue(c.Request.Context(), "jwt_claims", claims)
				ctx = m.setRelatedInfo(ctx, claims)
				c.Request = c.Request.WithContext(ctx)

				// c.Set("user_id", claims.UserID)
				// c.Set("username", claims.Username)
				// c.Set("user_type", claims.UserType)
				// c.Set("jwt_claims", claims)
				c.Next()
				return
			}

			// Try access token first
			// if claims, err := m.ValidateAccessToken(token); err == nil {
			// 	ctx := context.WithValue(c.Request.Context(), "jwt_claims", claims)
			// 	ctx = m.setRelatedInfo(ctx, claims)
			// 	c.Request = c.Request.WithContext(ctx)

			// 	c.Next()
			// 	return
			// }

			// Try robot token
			// if claims, err := m.ValidateRobotToken(token); err == nil {
			// 	ctx := context.WithValue(c.Request.Context(), "jwt_claims", claims)
			// 	ctx = m.setRelatedInfo(ctx, claims)
			// 	c.Request = c.Request.WithContext(ctx)

			// 	c.Next()
			// 	return
			// }

			// JWT token is present but invalid
			// c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid JWT token"})
			c.Abort()
			response.ErrorWithStatus(c, http.StatusUnauthorized, errcode.Unauthorized.WithError(errors.New("invalid JWT token")))
			return
		}

		// Fall back to legacy authentication
		legacyAuthFunc(c)
	}
}

// extractTokenFromRequest extracts JWT token from the request
func (m *Manager) extractTokenFromRequest(c *gin.Context) (string, error) {
	// Try Authorization header first
	authHeader := c.GetHeader("Authorization")
	if authHeader != "" {
		return m.ExtractTokenFromHeader(authHeader)
	}

	// Try query parameter
	token := c.Query("token")
	if token != "" {
		return token, nil
	}

	// Try form parameter
	token = c.PostForm("token")
	if token != "" {
		return token, nil
	}

	return "", errors.New("no token found in request")
}

// RequireUserType creates a middleware that requires specific user type
func RequireUserType(userTypes ...UserType) gin.HandlerFunc {
	return func(c *gin.Context) {
		claimsInterface, exists := c.Get("jwt_claims")
		if !exists {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "authentication required"})
			return
		}

		claims, ok := claimsInterface.(*CustomClaims)
		if !ok {
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "invalid claims format"})
			return
		}

		// Check if user type is allowed
		for _, userType := range userTypes {
			if claims.UserType == userType {
				c.Next()
				return
			}
		}

		c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "user type not allowed"})
	}
}
