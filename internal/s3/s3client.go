package s3

import (
	"context"
	"fmt"
	"io"

	"beans/admin/internal/config"
)

// var DefaultBucket = "cybertron-file-system"

type S3ClientConfig struct {
	Endpoint  string `json:"endpoint"`
	AccessKey string `json:"access_key"`
	SecretKey string `json:"secret_key"`
	Region    string `json:"region"`
	// Bucket    string `json:"bucket"`
	UseSSL bool `json:"use_ssl"`
}

type Client interface {
	GetDefaultBucket() string
	GetID() uint64

	ListBuckets(ctx context.Context) ([]string, error)
	MakeBucket(ctx context.Context, bucket string) error
	BucketExists(ctx context.Context, bucket string) (bool, error)
	RemoveBucket(ctx context.Context, bucket string) error

	PutObject(ctx context.Context, bucket string, key string, data []byte) error
	PutObjectWithReader(ctx context.Context, bucket string, key string, reader io.Reader, expectedSize int64) (string, int64, error)
	GetObject(ctx context.Context, bucket string, key string) ([]byte, error)
	GetObjectStream(ctx context.Context, bucket string, key string) (io.ReadCloser, error) // Add streaming support
	ObjectExists(ctx context.Context, bucket string, key string) (bool, error)
	DeleteObject(ctx context.Context, bucket string, key string) error
}

var clientList []Client

func Init(ctx context.Context, confs []*config.S3Config) error {
	for _, conf := range confs {
		client, err := NewClient(conf)
		if err != nil {
			return err
		}
		if client == nil {
			return fmt.Errorf("s3 client is nil")
		}
		clientList = append(clientList, client)
	}
	return nil
}

func NewClient(conf *config.S3Config) (Client, error) {
	switch conf.Type {
	case config.S3TypeMinio:
		return NewMinioS3Client(conf)
	case config.S3TypeAWS:
		return NewMinioS3Client(conf)
	case config.S3TypeSeaweedHttp:
		return NewSeaweedHttpS3Client(conf)
	case config.S3TypeDisk:
		return NewDiskS3Client(conf)
	// case config.S3TypeLocal:
	// return NewMinioS3Client(conf)
	default:
		return nil, fmt.Errorf("invalid s3 type: %s", conf.Type)
	}
}

func GetClientByID(id uint64) (Client, error) {
	for _, client := range clientList {
		if client.GetID() == id {
			return client, nil
		}
	}
	return nil, fmt.Errorf("client not found")
}

func GetWriteClient() (Client, error) {
	return GetClientByID(config.GlobalConfig.S3.ID) // write s3 backend id
}
