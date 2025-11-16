package jwt

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"beans/admin/internal/config"
	"beans/admin/internal/local_cache"

	"github.com/golang-jwt/jwt/v5"
)

var (
	ErrInvalidToken     = errors.New("invalid token")
	ErrTokenExpired     = errors.New("token expired")
	ErrTokenBlacklisted = errors.New("token blacklisted")
	ErrInvalidTokenType = errors.New("invalid token type")
	ErrInvalidUserType  = errors.New("invalid user type")
)

// Manager handles JWT token operations
type Manager struct {
	config    *config.JWTConfig
	blacklist *local_cache.GenericLRUCache[string, time.Time] // Token blacklist cache
	mutex     sync.RWMutex
}

var (
	GlobalManager *Manager
)

func Init(config *config.JWTConfig) error {
	GlobalManager = NewManager(config)
	return nil
}

// NewManager creates a new JWT manager
func NewManager(config *config.JWTConfig) *Manager {
	// Create blacklist cache with capacity for 10000 tokens
	blacklist := local_cache.NewGenericLRUCache[string, time.Time](10000)

	return &Manager{
		config:    config,
		blacklist: blacklist,
	}
}

// GenerateAccessToken generates an access token for a user
func (m *Manager) GenerateAccessToken(userID, username string, userType UserType) (string, error) {
	claims := NewClaims(userID, username, userType, AccessToken, m.config.AccessTokenExpiry, m.config.Issuer)
	return m.generateToken(claims)
}

// GenerateRefreshToken generates a refresh token for a user
func (m *Manager) GenerateRefreshToken(userID, username string, userType UserType) (string, error) {
	claims := NewClaims(userID, username, userType, RefreshToken, m.config.RefreshTokenExpiry, m.config.Issuer)
	return m.generateToken(claims)
}

// GenerateUserToken generates a user token for a user
func (m *Manager) GenerateUserToken(userID, username string, roleIDs []int) (string, error) {
	claims := NewUserClaims(userID, username, roleIDs, m.config.AccessTokenExpiry, m.config.Issuer)
	return m.generateToken(claims)
}

// GenerateTokenPair generates both access and refresh tokens
func (m *Manager) GenerateTokenPair(userID, username string, userType UserType) (accessToken, refreshToken string, err error) {
	accessToken, err = m.GenerateAccessToken(userID, username, userType)
	if err != nil {
		return "", "", fmt.Errorf("failed to generate access token: %w", err)
	}

	refreshToken, err = m.GenerateRefreshToken(userID, username, userType)
	if err != nil {
		return "", "", fmt.Errorf("failed to generate refresh token: %w", err)
	}

	return accessToken, refreshToken, nil
}

// generateToken generates a JWT token with the given claims
func (m *Manager) generateToken(claims *CustomClaims) (string, error) {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(m.config.SecretKey))
}

// ValidateToken validates a JWT token and returns the claims
func (m *Manager) ValidateToken(tokenString string) (*CustomClaims, error) {
	// Parse the token
	token, err := jwt.ParseWithClaims(tokenString, &CustomClaims{}, func(token *jwt.Token) (interface{}, error) {
		// Verify the signing method
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return []byte(m.config.SecretKey), nil
	})

	if err != nil {
		// Handle different JWT validation errors
		switch {
		case errors.Is(err, jwt.ErrTokenExpired):
			return nil, ErrTokenExpired
		case errors.Is(err, jwt.ErrTokenNotValidYet):
			return nil, fmt.Errorf("%w: token not valid yet", ErrInvalidToken)
		default:
			return nil, fmt.Errorf("%w: %v", ErrInvalidToken, err)
		}
	}

	claims, ok := token.Claims.(*CustomClaims)
	if !ok || !token.Valid {
		return nil, ErrInvalidToken
	}

	// Additional time validation with clock skew tolerance
	now := time.Now()

	// Check ExpiresAt with clock skew
	if claims.ExpiresAt != nil {
		if now.After(claims.ExpiresAt.Time.Add(m.config.AllowedSkew)) {
			return nil, ErrTokenExpired
		}
	}

	// Check NotBefore with clock skew
	if claims.NotBefore != nil {
		if now.Before(claims.NotBefore.Time.Add(-m.config.AllowedSkew)) {
			return nil, fmt.Errorf("%w: token not valid yet", ErrInvalidToken)
		}
	}

	// Check IssuedAt with clock skew
	if claims.IssuedAt != nil {
		if claims.IssuedAt.Time.After(now.Add(m.config.AllowedSkew)) {
			return nil, fmt.Errorf("%w: token issued too far in future", ErrInvalidToken)
		}
	}

	// Check if token is blacklisted
	if m.IsTokenBlacklisted(claims.TokenID) {
		return nil, ErrTokenBlacklisted
	}

	// Validate issuer
	// if claims.Issuer != m.config.Issuer {
	// 	return nil, fmt.Errorf("%w: invalid issuer", ErrInvalidToken)
	// }

	// Validate audience
	// if len(claims.Audience) == 0 || claims.Audience[0] != "agent-storage-g" {
	// 	return nil, fmt.Errorf("%w: invalid audience", ErrInvalidToken)
	// }
	return claims, nil
}

// ValidateAccessToken validates an access token specifically
func (m *Manager) ValidateAccessToken(tokenString string) (*CustomClaims, error) {
	claims, err := m.ValidateToken(tokenString)
	if err != nil {
		return nil, err
	}

	if !claims.IsAccessToken() {
		return nil, ErrInvalidTokenType
	}

	return claims, nil
}

// ValidateUserToken validates a user token specifically
func (m *Manager) ValidateUserToken(tokenString string) (*CustomClaims, error) {
	claims, err := m.ValidateToken(tokenString)
	if err != nil {
		return nil, err
	}

	if !claims.IsRegularUser() {
		return nil, ErrInvalidTokenType
	}

	if !claims.IsAccessToken() {
		return nil, ErrInvalidTokenType
	}

	return claims, nil
}

// ValidateRefreshToken validates a refresh token specifically
func (m *Manager) ValidateRefreshToken(tokenString string) (*CustomClaims, error) {
	claims, err := m.ValidateToken(tokenString)
	if err != nil {
		return nil, err
	}

	if !claims.IsRefreshToken() {
		return nil, ErrInvalidTokenType
	}

	return claims, nil
}

// RefreshAccessToken generates a new access token using a valid refresh token
func (m *Manager) RefreshAccessToken(refreshTokenString string) (newAccessToken string, newRefreshToken string, err error) {
	claims, err := m.ValidateRefreshToken(refreshTokenString)
	if err != nil {
		return "", "", fmt.Errorf("invalid refresh token: %w", err)
	}

	// Generate new access token
	newAccessToken, err = m.GenerateAccessToken(claims.UserID, claims.Username, claims.UserType)
	if err != nil {
		return "", "", fmt.Errorf("failed to generate new access token: %w", err)
	}

	// Optionally generate new refresh token (refresh token rotation)
	if m.config.EnableRefreshRotation {
		// Blacklist the old refresh token
		m.BlacklistToken(claims.TokenID, claims.ExpiresAt.Time)

		// Generate new refresh token
		newRefreshToken, err = m.GenerateRefreshToken(claims.UserID, claims.Username, claims.UserType)
		if err != nil {
			return "", "", fmt.Errorf("failed to generate new refresh token: %w", err)
		}
	} else {
		newRefreshToken = refreshTokenString
	}

	return newAccessToken, newRefreshToken, nil
}

// BlacklistToken adds a token to the blacklist
func (m *Manager) BlacklistToken(tokenID string, expiry time.Time) {
	m.mutex.Lock()
	defer m.mutex.Unlock()
	m.blacklist.Put(tokenID, expiry)
}

// IsTokenBlacklisted checks if a token is blacklisted
func (m *Manager) IsTokenBlacklisted(tokenID string) bool {
	m.mutex.RLock()
	defer m.mutex.RUnlock()

	expiry, exists := m.blacklist.Get(tokenID)
	if !exists {
		return false
	}

	// Remove expired blacklisted tokens
	if time.Now().After(expiry) {
		go func() {
			m.mutex.Lock()
			m.blacklist.Delete(tokenID)
			m.mutex.Unlock()
		}()
		return false
	}

	return true
}

// InvalidateToken invalidates a token by adding it to blacklist
func (m *Manager) InvalidateToken(tokenString string) error {
	claims, err := m.ValidateToken(tokenString)
	if err != nil {
		// Token is already invalid, no need to blacklist
		return nil
	}

	m.BlacklistToken(claims.TokenID, claims.ExpiresAt.Time)
	return nil
}

// ExtractTokenFromHeader extracts JWT token from Authorization header
func (m *Manager) ExtractTokenFromHeader(authHeader string) (string, error) {
	if authHeader == "" {
		return "", errors.New("authorization header is empty")
	}

	// Handle "Bearer <token>" format
	parts := strings.SplitN(authHeader, " ", 2)
	if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
		return "", errors.New("invalid authorization header format")
	}

	token := strings.TrimSpace(parts[1])
	if token == "" {
		return "", errors.New("token is empty")
	}

	return token, nil
}

// GetUserIDFromContext extracts user ID from JWT claims in context
func (m *Manager) GetUserIDFromContext(ctx context.Context) (string, error) {
	claims, ok := ctx.Value("jwt_claims").(*CustomClaims)
	if !ok {
		return "", errors.New("no JWT claims found in context")
	}
	return claims.UserID, nil
}

// GetClaimsFromContext extracts JWT claims from context
func (m *Manager) GetClaimsFromContext(ctx context.Context) (*CustomClaims, error) {
	claims, ok := ctx.Value("jwt_claims").(*CustomClaims)
	if !ok {
		return nil, errors.New("no JWT claims found in context")
	}
	return claims, nil
}

// get claims from token header
func (m *Manager) GetClaimsFromTokenHeader(tokenHeader string) (*CustomClaims, error) {
	token, err := m.ExtractTokenFromHeader(tokenHeader)
	if err != nil {
		return nil, err
	}

	return m.ValidateToken(token)
}

// CleanupExpiredBlacklistedTokens removes expired tokens from blacklist
func (m *Manager) CleanupExpiredBlacklistedTokens() {
	m.mutex.Lock()
	defer m.mutex.Unlock()

	now := time.Now()
	toRemove := make([]string, 0)

	// Get all token IDs from blacklist
	tokenIDs := m.blacklist.Keys()

	// Collect expired tokens
	for _, tokenID := range tokenIDs {
		if expiry, exists := m.blacklist.Get(tokenID); exists {
			if now.After(expiry) {
				toRemove = append(toRemove, tokenID)
			}
		}
	}

	// Remove expired tokens
	for _, tokenID := range toRemove {
		m.blacklist.Delete(tokenID)
	}
}

// StartCleanupTask starts a background task to clean up expired blacklisted tokens
func (m *Manager) StartCleanupTask(ctx context.Context, interval time.Duration) {
	ticker := time.NewTicker(interval)
	go func() {
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				m.CleanupExpiredBlacklistedTokens()
			}
		}
	}()
}
