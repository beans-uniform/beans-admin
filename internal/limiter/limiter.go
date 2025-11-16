package limiter

import (
	"context"
	"sync"
	"time"

	"beans/admin/internal/config"
	"beans/admin/internal/redis_client"

	redis_rate "github.com/go-redis/redis_rate/v10"
	"github.com/redis/go-redis/v9"
	"golang.org/x/time/rate"
)

// UserLimiter holds per-user limit config
type UserLimiter struct {
	Concurrency int
	RateLimit   int // req/sec
	Burst       int
}

// DynamicLimiter is a limiter that can be dynamically configured
type DynamicLimiter struct {
	// redis        *redis.Client
	redisClient  redis_client.CompatibleRedisClient
	rateLimiter  *redis_rate.Limiter
	keyPrefix    string
	localRates   sync.Map                 // map[userID]string]*rate.Limiter
	localConcMap sync.Map                 // map[userID]string]chan struct{}
	GetUserLimit func(string) UserLimiter // dynamic get user limit
}

func DefaultGetUserLimit() func(string) UserLimiter {
	return func(userID string) UserLimiter {
		return UserLimiter{
			Concurrency: int(config.GlobalConfig.Limiter.MaxUserDefaultUploadConcurrency),
			RateLimit:   config.GlobalConfig.Limiter.TotalMaxUploadFilePartPerSecond,
			Burst:       int(config.GlobalConfig.Limiter.MaxUserDefaultUploadConcurrency),
		}
	}
}

// func NewDynamicLimiter(redisClient *redis.Client, getUserLimitFn func(userID string) UserLimiter) *DynamicLimiter {
func NewDynamicLimiter(redisClient redis_client.CompatibleRedisClient, getUserLimitFn func(userID string) UserLimiter) *DynamicLimiter {

	return &DynamicLimiter{
		// redis:        redisClient,
		redisClient:  redisClient,
		rateLimiter:  redis_rate.NewLimiter(redisClient),
		keyPrefix:    "fs:limiter:user:",
		GetUserLimit: getUserLimitFn,
	}
}

func (l *DynamicLimiter) AllowRate(ctx context.Context, userID string, ul UserLimiter) (bool, error) {
	key := l.keyPrefix + "rate:" + userID
	res, err := l.rateLimiter.Allow(ctx, key, redis_rate.Limit{Rate: ul.RateLimit, Burst: ul.Burst, Period: time.Second})
	if err != nil {
		return false, err
	}
	return res.Allowed > 0, nil
}

func (l *DynamicLimiter) AllowLocalRate(userID string, ul UserLimiter) bool {
	key := userID
	val, _ := l.localRates.LoadOrStore(key, rate.NewLimiter(rate.Limit(ul.RateLimit), ul.Burst))
	lim := val.(*rate.Limiter)
	return lim.Allow()
}

func (l *DynamicLimiter) AcquireRedisConcurrency(ctx context.Context, userID string, limit int) (bool, error) {
	key := l.keyPrefix + "con:" + userID
	script := redis.NewScript(`
		local curr = redis.call("INCR", KEYS[1])
		if tonumber(curr) > tonumber(ARGV[1]) then
			redis.call("DECR", KEYS[1])
			return 0
		end
		redis.call("PEXPIRE", KEYS[1], 5000)
		return 1
	`)
	res, err := script.Run(ctx, l.redisClient, []string{key}, limit).Int()
	return res == 1, err
}

func (l *DynamicLimiter) ReleaseRedisConcurrency(userID string) {
	key := l.keyPrefix + "con:" + userID
	l.redisClient.Decr(context.Background(), key)
}

func (l *DynamicLimiter) AcquireLocalConcurrency(userID string, limit int) bool {
	val, _ := l.localConcMap.LoadOrStore(userID, make(chan struct{}, limit))
	ch := val.(chan struct{})
	select {
	case ch <- struct{}{}:
		return true
	default:
		return false
	}
}

func (l *DynamicLimiter) ReleaseLocalConcurrency(userID string) {
	val, ok := l.localConcMap.Load(userID)
	if !ok {
		return
	}
	ch := val.(chan struct{})
	select {
	case <-ch:
	default:
	}
}
