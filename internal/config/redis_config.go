package config

type RedisConfig struct {
	Addr         string   `toml:"addr"`
	UserName     string   `toml:"userName"`
	Password     string   `toml:"password"`
	DB           int      `toml:"db"`
	IsCluster    bool     `toml:"isCluster"`
	ClusterAddrs []string `toml:"clusterAddrs"`
}

// func NewRedisConfig() *RedisConfig {
// 	return &RedisConfig{
// 		Addr:         utils.GetEnvOrDefault("REDIS_ADDR", "localhost:6379"),
// 		Username:     utils.GetEnvOrDefault("REDIS_USERNAME", ""),
// 		Password:     utils.GetEnvOrDefault("REDIS_PASSWORD", ""),
// 		DB:           utils.GetEnvIntOrDefault("REDIS_DB", 0),
// 		IsCluster:    utils.GetEnvBoolOrDefault("REDIS_IS_CLUSTER", false),
// 		ClusterAddrs: utils.GetEnvListOrDefault("REDIS_CLUSTER_ADDRS", []string{}),
// 	}
// }
