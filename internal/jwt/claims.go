package jwt

import (
	"time"

	"beans/admin/internal/utils"

	"github.com/golang-jwt/jwt/v5"
)

// TokenType represents the type of JWT token
type TokenType string

const (
	AccessToken  TokenType = "access"
	RefreshToken TokenType = "refresh"
	RobotToken   TokenType = "robot"
)

// UserType represents the type of user
type UserType string

const (
	UserTypeRegular UserType = "regular" // Regular user
	UserTypeAdmin   UserType = "admin"   // Admin user
	UserTypeRobot   UserType = "robot"   // Robot/API user
)

// CustomClaims represents the JWT claims structure
type CustomClaims struct {
	UserID    string    `json:"user_id"`
	Username  string    `json:"username,omitempty"`
	UserType  UserType  `json:"user_type"`
	RoleIDs   []int     `json:"role_ids,omitempty"`
	TokenType TokenType `json:"token_type"`
	TokenID   string    `json:"jti"`             // JWT ID for blacklist management
	Scope     []string  `json:"scope,omitempty"` // Token permissions/scopes
	UUID      string    `json:"uuid"`            // UUID for user
	jwt.RegisteredClaims
}

// IsAccessToken checks if the token is an access token
func (c *CustomClaims) IsAccessToken() bool {
	return c.TokenType == AccessToken
}

// IsRefreshToken checks if the token is a refresh token
func (c *CustomClaims) IsRefreshToken() bool {
	return c.TokenType == RefreshToken
}

// IsRobotToken checks if the token is a robot token
func (c *CustomClaims) IsRobotToken() bool {
	return c.TokenType == RobotToken
}

// IsAdmin checks if the user is an admin
func (c *CustomClaims) IsAdmin() bool {
	return c.UserType == UserTypeAdmin
}

// IsRegularUser checks if the user is a regular user
func (c *CustomClaims) IsRegularUser() bool {
	return c.UserType == UserTypeRegular
}

// IsRobotUser checks if the user is a robot
func (c *CustomClaims) IsRobotUser() bool {
	return c.UserType == UserTypeRobot
}

// HasScope checks if the token has a specific scope
func (c *CustomClaims) HasScope(scope string) bool {
	for _, s := range c.Scope {
		if s == scope {
			return true
		}
	}
	return false
}

// NewClaims creates new JWT claims
func NewClaims(userID, username string, userType UserType, tokenType TokenType, duration time.Duration, issuer string) *CustomClaims {
	now := time.Now()
	return &CustomClaims{
		UserID:    userID,
		Username:  username,
		UserType:  userType,
		TokenType: tokenType,
		TokenID:   GenerateTokenID(),
		Scope:     getDefaultScope(userType, tokenType),
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    issuer,
			Subject:   userID,
			Audience:  []string{"agent-storage-g"},
			ExpiresAt: jwt.NewNumericDate(now.Add(duration)),
			NotBefore: jwt.NewNumericDate(now),
			IssuedAt:  jwt.NewNumericDate(now),
		},
	}
}

func NewUserClaims(userID, username string, roleIDs []int, duration time.Duration, issuer string) *CustomClaims {
	now := time.Now()
	return &CustomClaims{
		UserID:    userID,
		Username:  username,
		UserType:  UserTypeRegular,
		TokenType: AccessToken,
		TokenID:   GenerateTokenID(),
		RoleIDs:   roleIDs,
		UUID:      utils.GenerateUUID(),
		Scope:     []string{"file:read", "file:write", "file:delete"},
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    issuer,
			Subject:   userID,
			Audience:  []string{"agent-storage-g"},
			ExpiresAt: jwt.NewNumericDate(now.Add(duration)),
			NotBefore: jwt.NewNumericDate(now),
			IssuedAt:  jwt.NewNumericDate(now),
		},
	}
}

// getDefaultScope returns default scopes based on user type and token type
func getDefaultScope(userType UserType, tokenType TokenType) []string {
	switch userType {
	case UserTypeAdmin:
		if tokenType == AccessToken {
			return []string{"admin:*", "file:*", "user:*"}
		}
		return []string{"auth:refresh"}
	case UserTypeRegular:
		if tokenType == AccessToken {
			return []string{"file:read", "file:write", "file:delete"}
		}
		return []string{"auth:refresh"}
	case UserTypeRobot:
		return []string{"file:read", "file:write", "file:delete"}
	default:
		return []string{}
	}
}
