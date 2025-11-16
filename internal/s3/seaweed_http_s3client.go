package s3

import (
	"bytes"
	"context"
	"crypto/md5"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"path"
	"strings"
	"time"

	"mime/multipart"

	"beans/admin/internal/config"
	"beans/admin/internal/logger"
)

type SeaweedHttpS3Client struct {
	endpoint   string
	httpClient *http.Client
	ID         uint64
}

// FilerEntry represents a file/directory entry in SeaweedFS
type FilerEntry struct {
	FullPath      string            `json:"FullPath"`
	Mtime         int64             `json:"Mtime"`
	Crtime        int64             `json:"Crtime"`
	Mode          uint32            `json:"Mode"`
	Uid           uint32            `json:"Uid"`
	Gid           uint32            `json:"Gid"`
	Mime          string            `json:"Mime"`
	Replication   string            `json:"Replication"`
	Collection    string            `json:"Collection"`
	TtlSec        int32             `json:"TtlSec"`
	DiskType      string            `json:"DiskType"`
	UserName      string            `json:"UserName"`
	GroupNames    []string          `json:"GroupNames"`
	SymlinkTarget string            `json:"SymlinkTarget"`
	Md5           []byte            `json:"Md5"`
	FileSize      int64             `json:"FileSize"`
	Extended      map[string][]byte `json:"Extended"`
	Chunks        []FilerChunk      `json:"chunks"`
}

type FilerChunk struct {
	FileId       string `json:"file_id"`
	Offset       int64  `json:"offset"`
	Size         int64  `json:"size"`
	Mtime        int64  `json:"mtime"`
	ETag         string `json:"e_tag"`
	SourceFileId string `json:"source_file_id"`
}

type FilerListResponse struct {
	Path                  string       `json:"Path"`
	Entries               []FilerEntry `json:"Entries"`
	Limit                 int          `json:"Limit"`
	LastFileName          string       `json:"LastFileName"`
	ShouldDisplayLoadMore bool         `json:"ShouldDisplayLoadMore"`
}

func NewSeaweedHttpS3Client(conf *config.S3Config) (Client, error) {
	return &SeaweedHttpS3Client{
		endpoint: strings.TrimSuffix(conf.Endpoint, "/"),
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
		ID: conf.ID,
	}, nil
}

func (c *SeaweedHttpS3Client) GetID() uint64 {
	return c.ID
}

func (c *SeaweedHttpS3Client) GetDefaultBucket() string {
	return config.GlobalConfig.S3.Bucket
}

func (c *SeaweedHttpS3Client) buildObjectUrl(bucket string, key string) string {
	return fmt.Sprintf("%s/%s/%s", c.endpoint, bucket, key)
}

func (c *SeaweedHttpS3Client) buildBucketUrl(bucket string) string {
	return fmt.Sprintf("%s/%s", c.endpoint, bucket)
}

func (c *SeaweedHttpS3Client) ListBuckets(ctx context.Context) ([]string, error) {
	log := logger.FromContext(ctx)

	// in SeaweedFS, bucket is the folder under the root directory
	url := fmt.Sprintf("%s/", c.endpoint)

	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("http request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("list buckets failed: %s", resp.Status)
	}

	var listResp FilerListResponse
	if err := json.NewDecoder(resp.Body).Decode(&listResp); err != nil {
		return nil, fmt.Errorf("decode response: %w", err)
	}

	var buckets []string
	for _, entry := range listResp.Entries {
		// only return directory (bucket)
		if entry.Mode&0x4000 != 0 { // directory mode
			buckets = append(buckets, path.Base(entry.FullPath))
		}
	}

	log.Infow("Listed buckets", "count", len(buckets))
	return buckets, nil
}

func (c *SeaweedHttpS3Client) MakeBucket(ctx context.Context, bucket string) error {
	log := logger.FromContext(ctx)

	// create directory in SeaweedFS
	url := c.buildBucketUrl(bucket)

	req, err := http.NewRequestWithContext(ctx, "POST", url, nil)
	if err != nil {
		return fmt.Errorf("create request: %w", err)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("http request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusOK {
		// return fmt.Errorf("make bucket failed: %s", resp.Status)
		log.Warnf("make bucket failed: %s, bucket=%s", resp.Status, bucket)
	}

	log.Infow("Bucket created", "bucket", bucket)
	return nil
}

func (c *SeaweedHttpS3Client) RemoveBucket(ctx context.Context, bucket string) error {
	log := logger.FromContext(ctx)

	url := c.buildBucketUrl(bucket)

	req, err := http.NewRequestWithContext(ctx, "DELETE", url, nil)
	if err != nil {
		return fmt.Errorf("create request: %w", err)
	}

	// add recursive delete parameter
	q := req.URL.Query()
	q.Add("recursive", "true")
	req.URL.RawQuery = q.Encode()

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("http request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusNoContent && resp.StatusCode != http.StatusOK {
		return fmt.Errorf("remove bucket failed: %s", resp.Status)
	}

	log.Infow("Bucket removed", "bucket", bucket)
	return nil
}

func (c *SeaweedHttpS3Client) BucketExists(ctx context.Context, bucket string) (bool, error) {
	// TODO alaways return true
	return true, nil
	/*
		log := logger.FromContext(ctx)

		url := c.buildBucketUrl(bucket)

		req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
		if err != nil {
			return false, fmt.Errorf("create request: %w", err)
		}

		resp, err := c.httpClient.Do(req)
		if err != nil {
			return false, fmt.Errorf("http request: %w", err)
		}
		defer resp.Body.Close()

		exists := resp.StatusCode == http.StatusOK
		log.Infow("Bucket exists check", "bucket", bucket, "exists", exists)
		return exists, nil
	*/
}

func (c *SeaweedHttpS3Client) PutObject(ctx context.Context, bucket string, key string, data []byte) error {
	_, _, err := c.PutObjectWithReader(ctx, bucket, key, bytes.NewReader(data), int64(len(data)))
	return err
}

// ByteCounter tracks the number of bytes written
type ByteCounter struct {
	count int64
}

func (bc *ByteCounter) Write(p []byte) (int, error) {
	bc.count += int64(len(p))
	return len(p), nil
}

func (bc *ByteCounter) Count() int64 {
	return bc.count
}

func (c *SeaweedHttpS3Client) PutObjectWithReader(ctx context.Context, bucket string, key string, reader io.Reader, expectedSize int64) (string, int64, error) {
	log := logger.FromContext(ctx)

	// Create a pipe for streaming multipart data
	pipeReader, pipeWriter := io.Pipe()

	// Create multipart writer
	multipartWriter := multipart.NewWriter(pipeWriter)
	contentType := multipartWriter.FormDataContentType()

	// Hash calculation and byte counting
	calcHash := md5.New()
	byteCounter := &ByteCounter{}
	hashDone := make(chan error, 1)

	// Start goroutine to build multipart data and calculate hash and size
	go func() {
		defer pipeWriter.Close()
		defer multipartWriter.Close()

		// Create form file
		part, err := multipartWriter.CreateFormFile("file", key)
		if err != nil {
			pipeWriter.CloseWithError(fmt.Errorf("create form file: %w", err))
			return
		}

		// Use MultiWriter to write to form, hash calculator, and byte counter
		multiWriter := io.MultiWriter(part, calcHash, byteCounter)

		// Copy data from reader to form, hash calculator, and byte counter
		_, err = io.Copy(multiWriter, reader)
		if err != nil {
			pipeWriter.CloseWithError(fmt.Errorf("copy data: %w", err))
			hashDone <- err
			return
		}

		hashDone <- nil
	}()

	// Create HTTP request
	url := c.buildObjectUrl(bucket, key)
	log.Infow("Uploading object", "url", url)
	req, err := http.NewRequestWithContext(ctx, "POST", url, pipeReader)
	if err != nil {
		pipeReader.Close()
		return "", 0, fmt.Errorf("create request: %w", err)
	}

	// Set headers
	req.Header.Set("Content-Type", contentType)
	// Note: We don't set Content-Length here as it's difficult to calculate
	// for multipart data. HTTP/1.1 will use chunked encoding automatically.

	// Send request
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", 0, fmt.Errorf("http request: %w", err)
	}
	defer resp.Body.Close()

	// Check response status
	if resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return "", 0, fmt.Errorf("put object failed: %s, body: %s", resp.Status, string(body))
	}

	// Wait for hash calculation to complete
	if err := <-hashDone; err != nil {
		return "", 0, fmt.Errorf("hash calculation failed: %w", err)
	}

	// Get actual uploaded size
	actualSize := byteCounter.Count()
	hash := hex.EncodeToString(calcHash.Sum(nil))

	log.Infow("Object uploaded",
		"bucket", bucket,
		"key", key,
		"expected_size", expectedSize,
		"actual_size", actualSize,
		"hash", hash,
	)

	return hash, actualSize, nil
}

func (c *SeaweedHttpS3Client) GetObject(ctx context.Context, bucket string, key string) ([]byte, error) {
	log := logger.FromContext(ctx)

	url := c.buildObjectUrl(bucket, key)

	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("http request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("get object failed: %s", resp.Status)
	}

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read response: %w", err)
	}

	log.Infow("Object downloaded",
		"bucket", bucket,
		"key", key,
		"size", len(data),
	)

	return data, nil
}

func (c *SeaweedHttpS3Client) GetObjectStream(ctx context.Context, bucket string, key string) (io.ReadCloser, error) {
	log := logger.FromContext(ctx)

	url := c.buildObjectUrl(bucket, key)

	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("http request: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		resp.Body.Close()
		return nil, fmt.Errorf("get object failed: %s", resp.Status)
	}

	log.Infow("Object stream opened",
		"bucket", bucket,
		"key", key,
	)

	return resp.Body, nil
}

func (c *SeaweedHttpS3Client) ObjectExists(ctx context.Context, bucket string, key string) (bool, error) {
	log := logger.FromContext(ctx)

	url := c.buildObjectUrl(bucket, key)

	req, err := http.NewRequestWithContext(ctx, "HEAD", url, nil)
	if err != nil {
		return false, fmt.Errorf("create request: %w", err)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return false, fmt.Errorf("http request: %w", err)
	}
	defer resp.Body.Close()

	exists := resp.StatusCode == http.StatusOK
	log.Infow("Object exists check",
		"bucket", bucket,
		"key", key,
		"exists", exists,
	)

	return exists, nil
}

func (c *SeaweedHttpS3Client) DeleteObject(ctx context.Context, bucket string, key string) error {
	log := logger.FromContext(ctx)

	url := c.buildObjectUrl(bucket, key)

	req, err := http.NewRequestWithContext(ctx, "DELETE", url, nil)
	if err != nil {
		return fmt.Errorf("create request: %w", err)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("http request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusNoContent && resp.StatusCode != http.StatusOK {
		return fmt.Errorf("delete object failed: %s", resp.Status)
	}

	log.Infow("Object deleted", "bucket", bucket, "key", key)
	return nil
}

// GetObjectInfo get object info
func (c *SeaweedHttpS3Client) GetObjectInfo(ctx context.Context, bucket string, key string) (*FilerEntry, error) {
	log := logger.FromContext(ctx)

	url := c.buildObjectUrl(bucket, key)

	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}

	// add metadata parameter
	q := req.URL.Query()
	q.Add("metadata", "true")
	req.URL.RawQuery = q.Encode()

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("http request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("get object info failed: %s", resp.Status)
	}

	var entry FilerEntry
	if err := json.NewDecoder(resp.Body).Decode(&entry); err != nil {
		return nil, fmt.Errorf("decode response: %w", err)
	}

	log.Infow("Object info retrieved",
		"bucket", bucket,
		"key", key,
		"size", entry.FileSize,
	)

	return &entry, nil
}
