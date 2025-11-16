package jwt

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"time"
)

// GenerateTokenID generates a unique token ID for JWT
func GenerateTokenID() string {
	// Generate random bytes
	bytes := make([]byte, 16)
	if _, err := rand.Read(bytes); err != nil {
		// Fallback to timestamp-based ID if random generation fails
		return fmt.Sprintf("jti_%d", time.Now().UnixNano())
	}
	return hex.EncodeToString(bytes)
}

// GenerateSecureSecret generates a secure secret key for JWT signing
func GenerateSecureSecret() string {
	bytes := make([]byte, 32)
	if _, err := rand.Read(bytes); err != nil {
		panic("Failed to generate secure secret")
	}
	return hex.EncodeToString(bytes)
}

// IsTokenExpired checks if a time is in the past (token expired)
func IsTokenExpired(exp *time.Time) bool {
	if exp == nil {
		return true
	}
	return time.Now().After(*exp)
}

// TimeUntilExpiry returns the duration until token expiry
func TimeUntilExpiry(exp *time.Time) time.Duration {
	if exp == nil {
		return 0
	}
	return time.Until(*exp)
}

// IsWithinClockSkew checks if the time difference is within allowed skew
func IsWithinClockSkew(tokenTime, currentTime time.Time, allowedSkew time.Duration) bool {
	diff := tokenTime.Sub(currentTime)
	if diff < 0 {
		diff = -diff
	}
	return diff <= allowedSkew
}

func GetClaimsFromContext(ctx context.Context) (*CustomClaims, error) {
	claims, ok := ctx.Value("jwt_claims").(*CustomClaims)
	if !ok {
		return nil, errors.New("no JWT claims found in context")
	}
	return claims, nil
}

func GetRoleIDsFromContext(ctx context.Context) ([]int, error) {
	claims, err := GetClaimsFromContext(ctx)
	if err != nil {
		return nil, err
	}
	return claims.RoleIDs, nil
}
