package config

import "time"

type DatabaseConfig struct {
	Host              string        `toml:"host"`
	Port              int           `toml:"port"`
	UserName          string        `toml:"userName"`
	Password          string        `toml:"password"`
	Database          string        `toml:"database"`
	Charset           string        `toml:"charset"`
	Timezone          string        `toml:"timezone"`
	MaxIdle           int           `toml:"maxIdle"`
	MaxOpen           int           `toml:"maxOpen"`
	MaxLifetime       string        `toml:"maxLifetime"`
	MaxRetries        int           `toml:"maxRetries"`
	RetryInterval     time.Duration `toml:"retryInterval"`
	MaxOpenConns      int           `toml:"maxOpenConns"`
	MaxIdleConns      int           `toml:"maxIdleConns"`
	ConnMaxLifetime   time.Duration `toml:"connMaxLifetime"`
	ConnMaxIdleTime   time.Duration `toml:"connMaxIdleTime"`
	HealthCheckPeriod time.Duration `toml:"healthCheckPeriod"`
}
