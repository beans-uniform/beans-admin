package s3

import (
	"context"
	"crypto/md5"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"beans/admin/internal/config"
)

// DiskS3Client implements the S3 client interface using local disk storage
type DiskS3Client struct {
	basePath string
	ID       uint64
}

// NewDiskS3Client creates a new disk-based S3 client
func NewDiskS3Client(conf *config.S3Config) (Client, error) {
	// Use the endpoint as the base path for local storage
	basePath := conf.Endpoint

	// Create base directory if it doesn't exist
	if err := os.MkdirAll(basePath, 0755); err != nil {
		return nil, fmt.Errorf("failed to create base directory: %w", err)
	}

	return &DiskS3Client{
		basePath: basePath,
		ID:       conf.ID,
	}, nil
}

func (c *DiskS3Client) GetID() uint64 {
	return c.ID
}

func (c *DiskS3Client) GetDefaultBucket() string {
	return config.GlobalConfig.S3.Bucket
}

func (c *DiskS3Client) getBucketPath(bucket string) string {
	return filepath.Join(c.basePath, bucket)
}

func (c *DiskS3Client) getObjectPath(bucket, key string) string {
	return filepath.Join(c.getBucketPath(bucket), key)
}

func (c *DiskS3Client) ListBuckets(ctx context.Context) ([]string, error) {
	entries, err := os.ReadDir(c.basePath)
	if err != nil {
		return nil, err
	}

	buckets := make([]string, 0)
	for _, entry := range entries {
		if entry.IsDir() {
			buckets = append(buckets, entry.Name())
		}
	}
	return buckets, nil
}

func (c *DiskS3Client) MakeBucket(ctx context.Context, bucket string) error {
	return os.MkdirAll(c.getBucketPath(bucket), 0755)
}

func (c *DiskS3Client) RemoveBucket(ctx context.Context, bucket string) error {
	return os.RemoveAll(c.getBucketPath(bucket))
}

func (c *DiskS3Client) BucketExists(ctx context.Context, bucket string) (bool, error) {
	info, err := os.Stat(c.getBucketPath(bucket))
	if err != nil {
		if os.IsNotExist(err) {
			return false, nil
		}
		return false, err
	}
	return info.IsDir(), nil
}

func (c *DiskS3Client) PutObject(ctx context.Context, bucket string, key string, data []byte) error {
	objectPath := c.getObjectPath(bucket, key)

	// Create parent directories if they don't exist
	if err := os.MkdirAll(filepath.Dir(objectPath), 0755); err != nil {
		return err
	}

	return os.WriteFile(objectPath, data, 0644)
}

func (c *DiskS3Client) PutObjectWithReader(ctx context.Context, bucket string, key string, reader io.Reader, expectedSize int64) (string, int64, error) {
	objectPath := c.getObjectPath(bucket, key)

	// Create parent directories if they don't exist
	if err := os.MkdirAll(filepath.Dir(objectPath), 0755); err != nil {
		return "", 0, err
	}

	// Create the file
	file, err := os.Create(objectPath)
	if err != nil {
		return "", 0, err
	}
	defer file.Close()

	// Calculate MD5 while writing
	hash := md5.New()
	teeReader := io.TeeReader(reader, hash)

	written, err := io.Copy(file, teeReader)
	if err != nil {
		return "", 0, err
	}

	return hex.EncodeToString(hash.Sum(nil)), written, nil
}

func (c *DiskS3Client) GetObject(ctx context.Context, bucket string, key string) ([]byte, error) {
	return os.ReadFile(c.getObjectPath(bucket, key))
}

func (c *DiskS3Client) GetObjectStream(ctx context.Context, bucket string, key string) (io.ReadCloser, error) {
	return os.Open(c.getObjectPath(bucket, key))
}

func (c *DiskS3Client) ObjectExists(ctx context.Context, bucket string, key string) (bool, error) {
	_, err := os.Stat(c.getObjectPath(bucket, key))
	if err != nil {
		if os.IsNotExist(err) {
			return false, nil
		}
		return false, err
	}
	return true, nil
}

func (c *DiskS3Client) DeleteObject(ctx context.Context, bucket string, key string) error {
	return os.Remove(c.getObjectPath(bucket, key))
}
