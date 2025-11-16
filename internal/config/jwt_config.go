package config

import (
	"fmt"
	"time"
)

// JWTConfig holds JWT related configuration
type JWTConfig struct {
	SecretKey             string        `toml:"secretKey"`
	AccessTokenExpiry     time.Duration `toml:"accessTokenExpiry"`
	RefreshTokenExpiry    time.Duration `toml:"refreshTokenExpiry"`
	RobotTokenExpiry      time.Duration `toml:"robotTokenExpiry"`
	Issuer                string        `toml:"issuer"`
	AllowedSkew           time.Duration `toml:"allowedSkew"`
	EnableRefreshRotation bool          `toml:"enableRefreshRotation"`
}

// NewJWTConfig creates a new JWT configuration with defaults
// func NewJWTConfig() *JWTConfig {
// 	config := &JWTConfig{
// 		SecretKey:             utils.GetEnvOrDefault("JWT_SECRET_KEY", "agent-storage-g-jwt-secret-key-2025"),
// 		AccessTokenExpiry:     utils.GetEnvDurationOrDefault("JWT_ACCESS_TOKEN_EXPIRY", 24*time.Hour),    // 24 hours
// 		RefreshTokenExpiry:    utils.GetEnvDurationOrDefault("JWT_REFRESH_TOKEN_EXPIRY", 7*24*time.Hour), // 7 days
// 		RobotTokenExpiry:      utils.GetEnvDurationOrDefault("JWT_ROBOT_TOKEN_EXPIRY", 30*24*time.Hour),  // 30 days
// 		Issuer:                utils.GetEnvOrDefault("JWT_ISSUER", "agent-storage-g"),
// 		AllowedSkew:           utils.GetEnvDurationOrDefault("JWT_ALLOWED_SKEW", 5*time.Minute),
// 		EnableRefreshRotation: utils.GetEnvBoolOrDefault("JWT_ENABLE_REFRESH_ROTATION", true),
// 	}

// 	return config
// }

// Validate validates the JWT configuration
func (c *JWTConfig) Validate() error {
	if c.SecretKey == "" {
		return fmt.Errorf("JWT secret key cannot be empty")
	}
	if len(c.SecretKey) < 32 {
		return fmt.Errorf("JWT secret key must be at least 32 characters long")
	}
	if c.AccessTokenExpiry <= 0 {
		return fmt.Errorf("JWT access token expiry must be positive")
	}
	if c.RefreshTokenExpiry <= 0 {
		return fmt.Errorf("JWT refresh token expiry must be positive")
	}
	if c.RobotTokenExpiry <= 0 {
		return fmt.Errorf("JWT robot token expiry must be positive")
	}
	return nil
}
