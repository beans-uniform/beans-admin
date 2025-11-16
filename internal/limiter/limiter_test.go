package limiter

import (
	"context"
	"fmt"
	"testing"

	"beans/admin/internal/redis_client"

	"github.com/joho/godotenv"
)

func init() {
	var err error
	err = godotenv.Load("../../.env")
	if err != nil {
		fmt.Printf("Load .env file warning: %v\n", err)
	}

	// config.InitConfig()
	// logConfig := logger.DefaultConfig()
	// logConfig.FileDir = config.GlobalConfig.App.LogFileDir
	// logConfig.AppName = config.GlobalConfig.App.Name
	// logConfig.ConsoleEncoderConfig = "development"
	// if !config.GlobalConfig.App.DevMode {
	// 	logConfig.ConsoleEncoderConfig = "production"
	// }
	// err = logger.InitLogger(logConfig)
	// if err != nil {
	// 	panic(err)
	// }
	// redis_client.InitManager(context.Background(), config.GlobalConfig.Redis)

	// global.SetAppInstance(appInstance)
}
func TestLimiter(t *testing.T) {

	redisCli, err := redis_client.GetManager().GetClient("default")
	if err != nil {
		t.Fatal(err)
	}
	limiter := NewDynamicLimiter(redisCli, DefaultGetUserLimit())
	userLimit := UserLimiter{
		RateLimit: 1,
		Burst:     1,
	}
	// Test rate limit exceeded case
	userLimit.RateLimit = 10 // Set rate limit to 2 request per second
	userLimit.Burst = 8

	// Test concurrent requests
	errChan := make(chan error, 10)
	doneChan := make(chan bool, 10)

	// Launch two concurrent requests
	for i := 0; i < 10; i++ {
		go func() {
			allowed, err := limiter.AllowRate(context.Background(), "test", userLimit)
			if err != nil {
				errChan <- err
				return
			}
			fmt.Println("allowed", allowed)
			doneChan <- allowed
		}()
	}

	// Collect results
	var allowedCount int
	for i := 0; i < 10; i++ {
		select {
		case err := <-errChan:
			t.Fatal(err)
		case allowed := <-doneChan:
			if allowed {
				allowedCount++
			}
		}
	}

	// Only one request should be allowed
	if allowedCount != 1 {
		t.Fatalf("expected 1 request to be allowed, got %d", allowedCount)
	}
}
