package config

import (
	"github.com/BurntSushi/toml"
)

type S3Type string

const (
	S3TypeMinio       S3Type = "minio"
	S3TypeAWS         S3Type = "aws"
	S3TypeSeaweedHttp S3Type = "seaweedHttp"
	S3TypeDisk        S3Type = "disk"
)

type MinioConfig struct {
	Endpoint  string `toml:"endpoint"`
	AccessKey string `toml:"accessKeyID"`
	SecretKey string `toml:"secretAccessKey"`
	UseSSL    bool   `toml:"useSSL"`
	Bucket    string `toml:"bucketName"`
}

type ServerConfig struct {
	Address string `toml:"address"`
}

// type LoggerConfig struct {
// 	Path                 string `toml:"path"`
// 	Level                string `toml:"level"`
// 	Stdout               bool   `toml:"stdout"`
// 	MaxSize              int    `toml:"maxSize"`
// 	MaxBackups           int    `toml:"maxBackups"`
// 	MaxAge               int    `toml:"maxAge"`
// 	Compress             bool   `toml:"compress"`
// 	ConsoleEncoderConfig string `toml:"consoleEncoderConfig"`
// 	CallerSkip           int    `toml:"callerSkip"`
// }

type S3Config struct {
	Type      S3Type `toml:"type"`
	Endpoint  string `toml:"endpoint"`
	AccessKey string `toml:"accessKeyID"`
	SecretKey string `toml:"secretAccessKey"`
	UseSSL    bool   `toml:"useSSL"`
	Bucket    string `toml:"bucketName"`
	ID        uint64 `toml:"id"`
	Region    string `toml:"region"`
}

type RabbitMQConfig struct {
	Host        string `toml:"host"`
	Port        int    `toml:"port"`
	UserName    string `toml:"userName"`
	Password    string `toml:"password"`
	VirtualHost string `toml:"virtualHost"`
}

type Config struct {
	Database *DatabaseConfig `toml:"database"`
	Minio    *MinioConfig    `toml:"minio"`
	Server   *ServerConfig   `toml:"server"`
	Logger   *LoggerConfig   `toml:"logger"`
	S3       *S3Config       `toml:"s3"`
	RabbitMQ *RabbitMQConfig `toml:"rabbitMQ"`
	Redis    *RedisConfig    `toml:"redis"`
	AppName  string          `toml:"appName"`
	JWT      *JWTConfig      `toml:"jwt"`
	Limiter  *LimiterConfig  `toml:"limiter"`
}

var GlobalConfig Config

// read toml config file
func Init(configPath string) error {
	_, err := toml.DecodeFile(configPath, &GlobalConfig)
	if err != nil {
		return err
	}

	return nil
}
