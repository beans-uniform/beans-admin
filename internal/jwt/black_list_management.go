package jwt

import (
	"context"
	"fmt"
	"time"

	"beans/admin/internal/redis_client"
)

const prefix = "jwt:blacklist:"

// BlackListManagement handles black list management
type BlackListManagement struct {
	redisManager *redis_client.Manager
	// blacklist    *local_cache.GenericLRUCache[string, time.Time]
}

var GlobalBlackListManagement *BlackListManagement

func InitJWTBlackListManagement() error {
	GlobalBlackListManagement = NewBlackListManagement()
	return nil
}

func NewBlackListManagement() *BlackListManagement {
	return &BlackListManagement{redisManager: redis_client.GetManager()}
}

func (b *BlackListManagement) AddTokenToBlackList(claims *CustomClaims) error {
	redisClient, err := b.redisManager.GetDefaultClient()
	if err != nil {
		return err
	}
	key := fmt.Sprintf("%s%s", prefix, claims.UUID)

	// Calculate remaining time until token expires
	remainingTime := time.Until(claims.RegisteredClaims.ExpiresAt.Time)

	// Add 5 minute buffer to ensure blacklist outlives the token
	ttl := remainingTime + 5*time.Minute

	// Ensure minimum TTL of 1 minute (handle expired tokens)
	if ttl < time.Minute {
		ttl = time.Minute
	}
	return redisClient.Set(context.Background(), key, "1", ttl)
}

func (b *BlackListManagement) IsTokenBlacklistedByUUID(uuid string) (bool, error) {
	redisClient, err := b.redisManager.GetDefaultClient()
	if err != nil {
		return false, err
	}
	key := fmt.Sprintf("%s%s", prefix, uuid)
	exists, err := redisClient.Exists(context.Background(), key)
	if err != nil {
		return false, err
	}
	return exists > 0, nil
}
