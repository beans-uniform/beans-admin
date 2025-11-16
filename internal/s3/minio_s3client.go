package s3

import (
	"bytes"
	"context"
	"crypto/md5"
	"encoding/hex"
	"io"

	"beans/admin/internal/config"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

type MinioS3Client struct {
	minioClient *minio.Client
	ID          uint64
}

func NewMinioS3Client(conf *config.S3Config) (Client, error) {
	options := &minio.Options{
		Creds:  credentials.NewStaticV4(conf.AccessKey, conf.SecretKey, ""),
		Secure: conf.UseSSL,

		TrailingHeaders: true,
	}

	if conf.Region != "" {
		options.Region = conf.Region
	}

	minioClient, err := minio.New(conf.Endpoint, options)
	if err != nil {
		return nil, err
	}

	return &MinioS3Client{minioClient: minioClient, ID: conf.ID}, nil
}

func (c *MinioS3Client) GetID() uint64 {
	return c.ID
}

func (c *MinioS3Client) GetDefaultBucket() string {
	return config.GlobalConfig.S3.Bucket
}

func (c *MinioS3Client) ListBuckets(ctx context.Context) ([]string, error) {
	buckets, err := c.minioClient.ListBuckets(ctx)
	if err != nil {
		return nil, err
	}
	bucketNames := make([]string, len(buckets))
	for i, bucket := range buckets {
		bucketNames[i] = bucket.Name
	}
	return bucketNames, nil
}

func (c *MinioS3Client) MakeBucket(ctx context.Context, bucket string) error {
	return c.minioClient.MakeBucket(ctx, bucket, minio.MakeBucketOptions{})
}

func (c *MinioS3Client) RemoveBucket(ctx context.Context, bucket string) error {
	return c.minioClient.RemoveBucket(ctx, bucket)
}

func (c *MinioS3Client) BucketExists(ctx context.Context, bucket string) (bool, error) {
	return c.minioClient.BucketExists(ctx, bucket)
}

func (c *MinioS3Client) PutObject(ctx context.Context, bucket string, key string, data []byte) error {
	_, err := c.minioClient.PutObject(ctx, bucket, key, bytes.NewReader(data), int64(len(data)), minio.PutObjectOptions{})
	return err
}

func (c *MinioS3Client) PutObjectWithReader(ctx context.Context, bucket string, key string, reader io.Reader, expectedSize int64) (string, int64, error) {
	// calcHash := sha256.New()
	calcHash := md5.New()
	teeReader := io.TeeReader(reader, calcHash)
	info, err := c.minioClient.PutObject(ctx, bucket, key, teeReader, expectedSize, minio.PutObjectOptions{
		Checksum: minio.ChecksumSHA256,
	})
	if err != nil {
		return "", 0, err
	}
	return hex.EncodeToString(calcHash.Sum(nil)), info.Size, nil
}

func (c *MinioS3Client) GetObject(ctx context.Context, bucket string, key string) ([]byte, error) {
	object, err := c.minioClient.GetObject(ctx, bucket, key, minio.GetObjectOptions{})
	if err != nil {
		return nil, err
	}
	defer object.Close()
	return io.ReadAll(object)
}

func (c *MinioS3Client) GetObjectStream(ctx context.Context, bucket string, key string) (io.ReadCloser, error) {
	object, err := c.minioClient.GetObject(ctx, bucket, key, minio.GetObjectOptions{})
	if err != nil {
		return nil, err
	}
	return object, nil
}

func (c *MinioS3Client) ObjectExists(ctx context.Context, bucket string, key string) (bool, error) {
	_, err := c.minioClient.StatObject(ctx, bucket, key, minio.StatObjectOptions{})
	if err != nil {
		if minio.ToErrorResponse(err).Code == "NoSuchKey" {
			return false, nil
		}
		return false, err
	}
	return true, nil
}

func (c *MinioS3Client) DeleteObject(ctx context.Context, bucket string, key string) error {
	return c.minioClient.RemoveObject(ctx, bucket, key, minio.RemoveObjectOptions{})
}
