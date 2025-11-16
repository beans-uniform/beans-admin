package middleware

import (
	"bytes"
	"encoding/json"
	"io"
	"strings"
	"time"

	"beans/admin/internal/logger"

	"github.com/gin-gonic/gin"
)

// DetailedRequestMiddleware provides detailed request/response logging with timing
func DetailedRequestMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		startTime := time.Now()
		ctx := c.Request.Context()
		log := logger.FromContext(ctx)

		// Capture request details
		method := c.Request.Method
		path := c.Request.URL.Path
		query := c.Request.URL.RawQuery
		clientIP := c.ClientIP()
		userAgent := c.Request.UserAgent()
		contentType := c.Request.Header.Get("Content-Type")
		contentLength := c.Request.ContentLength

		// Log request headers (excluding sensitive ones)
		headers := make(map[string]string)
		for key, values := range c.Request.Header {
			if !isSensitiveHeader(key) {
				headers[key] = strings.Join(values, ", ")
			}
		}

		// Capture request body (for non-multipart requests)
		var requestBody string
		if shouldLogBody(method, contentType) && contentLength > 0 && contentLength < 1024*10 { // Max 10KB
			if body, err := c.GetRawData(); err == nil {
				requestBody = string(body)
				// Restore body for further processing
				c.Request.Body = io.NopCloser(bytes.NewBuffer(body))
			}
		}

		// Log detailed request information
		log.Infof("=== REQUEST START === method=%s, path=%s, query=%s, client_ip=%s, user_agent=%s, content_type=%s, content_length=%d, headers=%s",
			method,
			path,
			query,
			clientIP,
			userAgent,
			contentType,
			contentLength,
			headers,
		)

		if requestBody != "" {
			if isJSONContent(contentType) {
				if prettyJSON := prettyPrintJSON(requestBody); prettyJSON != "" {
					log.Info("Request Body (JSON):", "body", prettyJSON)
				}
			} else {
				log.Info("Request Body:", "body", requestBody)
			}
		}

		// Create a custom response writer to capture response data
		blw := &bodyLogWriter{body: bytes.NewBufferString(""), ResponseWriter: c.Writer}
		c.Writer = blw

		// Process request
		c.Next()

		// Calculate timing
		duration := time.Since(startTime)
		status := c.Writer.Status()
		responseSize := c.Writer.Size()

		// Capture response body (if small enough)
		var responseBody string
		if blw.body.Len() > 0 && blw.body.Len() < 1024*10 { // Max 10KB
			responseBody = blw.body.String()
		}

		// Log response details
		log.Infof("=== RESPONSE === status=%d, duration=%s, duration_ms=%d, response_size=%d", status, duration.String(), duration.Milliseconds(), responseSize)

		if responseBody != "" {
			responseContentType := c.Writer.Header().Get("Content-Type")
			if isJSONContent(responseContentType) {
				if prettyJSON := prettyPrintJSON(responseBody); prettyJSON != "" {
					log.Info("Response Body (JSON):", "body", prettyJSON)
				}
			} else {
				log.Info("Response Body:", "body", responseBody)
			}
		}

		// Log performance metrics
		isUploadOrDownload := strings.Contains(path, "/file/part") || responseSize > 1024*1024 // 1MB
		logPerformanceMetrics(log, duration, status, method, path, isUploadOrDownload)

		log.Infof("=== REQUEST END === total_duration=%s, status=%d", duration.String(), status)
	}
}

// bodyLogWriter wraps gin.ResponseWriter to capture response body
type bodyLogWriter struct {
	gin.ResponseWriter
	body *bytes.Buffer
}

func (w *bodyLogWriter) Write(b []byte) (int, error) {
	w.body.Write(b)
	return w.ResponseWriter.Write(b)
}

func (w *bodyLogWriter) WriteString(s string) (int, error) {
	w.body.WriteString(s)
	return w.ResponseWriter.WriteString(s)
}

// Helper functions
func isSensitiveHeader(key string) bool {
	sensitiveHeaders := []string{
		"Authorization", "Cookie", "Set-Cookie", "X-Api-Key",
		"X-Auth-Token", "X-Access-Token", "X-Session-Token",
	}

	keyLower := strings.ToLower(key)
	for _, sensitive := range sensitiveHeaders {
		if strings.ToLower(sensitive) == keyLower {
			return true
		}
	}
	return false
}

func shouldLogBody(method, contentType string) bool {
	if method == "GET" || method == "HEAD" || method == "OPTIONS" {
		return false
	}

	// Skip multipart forms (usually file uploads)
	if strings.Contains(contentType, "multipart/form-data") {
		return false
	}

	// Skip binary content
	if strings.Contains(contentType, "application/octet-stream") {
		return false
	}

	return true
}

func isJSONContent(contentType string) bool {
	return strings.Contains(contentType, "application/json")
}

func prettyPrintJSON(jsonStr string) string {
	var obj interface{}
	if err := json.Unmarshal([]byte(jsonStr), &obj); err != nil {
		return jsonStr // Return original if not valid JSON
	}

	prettyJSON, err := json.MarshalIndent(obj, "", "  ")
	if err != nil {
		return jsonStr
	}

	return string(prettyJSON)
}

const (
	SlowRequestThreshold                        = 1 * time.Second
	VerySlowRequestThreshold                    = 3 * time.Second
	SlowRequestThresholdForUploadOrDownload     = 60 * time.Second
	VerySlowRequestThresholdForUploadOrDownload = 120 * time.Second
)

func logPerformanceMetrics(log *logger.Logger, duration time.Duration, status int, method, path string, isUploadOrDownload bool) {
	threshold := SlowRequestThreshold
	verySlowThreshold := VerySlowRequestThreshold
	if isUploadOrDownload {
		threshold = SlowRequestThresholdForUploadOrDownload
		verySlowThreshold = VerySlowRequestThresholdForUploadOrDownload
	}

	// Performance thresholds
	if duration > verySlowThreshold {
		log.Warnf("Very slow request detected, duration=%s, method=%s, path=%s, status=%d", duration.String(), method, path, status)
	} else if duration > threshold {
		log.Warnf("Slow request detected, duration=%s, method=%s, path=%s, status=%d", duration.String(), method, path, status)
	}

	// Log error responses
	if status >= 400 {
		logLevel := "Info"
		if status >= 500 {
			logLevel = "Error"
		}

		log.WithField("level", logLevel).Infof("HTTP error response, status=%d, method=%s, path=%s, duration=%s", status, method, path, duration.String())
	}
}
