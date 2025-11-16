package config

import "beans/admin/internal/utils"

type LimiterConfig struct {
	// Rate limiting parameters for upload
	TotalMaxUploadFilePartPerSecond int

	// Rate limiting parameters for download
	TotalMaxDownloadFilePartPerSecond int

	// Concurrency control parameters for upload
	MaxConcurrentUploadRequests int
	// MaxConcurrentUploadPartSize   int64
	// MaxConcurrentUploadPartCount  int

	// Concurrency control parameters for download
	MaxConcurrentDownloadRequests int
	// MaxConcurrentDownloadPartSize int64
	// MaxConcurrentDownloadPartCount int

	MaxUserDefaultUploadConcurrency   int
	MaxUserDefaultDownloadConcurrency int

	RateLimitPerSecondForUploadFilePartUser   int // req/sec for user
	RateLimitPerSecondForDownloadFilePartUser int // req/sec for user
	BurstForUploadFilePartUser                int // burst for req/sec for user
	BurstForDownloadFilePartUser              int // burst for req/sec for user
}

func NewLimiterConfig() *LimiterConfig {
	return &LimiterConfig{
		TotalMaxUploadFilePartPerSecond:           utils.GetEnvIntOrDefault("TOTAL_MAX_UPLOAD_FILE_PART_PER_SECOND", 2000),
		TotalMaxDownloadFilePartPerSecond:         utils.GetEnvIntOrDefault("TOTAL_MAX_DOWNLOAD_FILE_PART_PER_SECOND", 2000),
		MaxConcurrentUploadRequests:               utils.GetEnvIntOrDefault("MAX_CONCURRENT_UPLOAD_REQUESTS", 30),
		MaxConcurrentDownloadRequests:             utils.GetEnvIntOrDefault("MAX_CONCURRENT_DOWNLOAD_REQUESTS", 30),
		MaxUserDefaultUploadConcurrency:           utils.GetEnvIntOrDefault("MAX_USER_DEFAULT_UPLOAD_CONCURRENCY", 30),
		MaxUserDefaultDownloadConcurrency:         utils.GetEnvIntOrDefault("MAX_USER_DEFAULT_DOWNLOAD_CONCURRENCY", 30),
		RateLimitPerSecondForUploadFilePartUser:   utils.GetEnvIntOrDefault("RATE_LIMIT_PER_SECOND_FOR_UPLOAD_FILE_PART_USER", 2000),
		RateLimitPerSecondForDownloadFilePartUser: utils.GetEnvIntOrDefault("RATE_LIMIT_PER_SECOND_FOR_DOWNLOAD_FILE_PART_USER", 2000),
		BurstForUploadFilePartUser:                utils.GetEnvIntOrDefault("BURST_FOR_UPLOAD_FILE_PART_USER", 30),
		BurstForDownloadFilePartUser:              utils.GetEnvIntOrDefault("BURST_FOR_DOWNLOAD_FILE_PART_USER", 30),
	}
}
