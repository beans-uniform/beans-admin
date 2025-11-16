package middleware

import (
	"bytes"
	"io"
	"strings"
	"time"

	"beans/admin/internal/logger"
	"beans/admin/internal/model/model_core"
	operationlogs "beans/admin/internal/operation_logs"

	"github.com/gin-gonic/gin"
)

func OperationLogsMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		startTime := time.Now()
		// Skip logging for certain paths
		if shouldSkipLogging(c.Request.URL.Path) {
			c.Next()
			return
		}

		// Capture request body before processing
		var requestBody string
		if c.Request.Body != nil && c.Request.ContentLength > 0 && c.Request.ContentLength < 1024*10 { // Max 10KB
			if body, err := c.GetRawData(); err == nil {
				requestBody = string(body)
				// Restore body for further processing
				c.Request.Body = io.NopCloser(bytes.NewBuffer(body))
			}
		}

		// Get user info from context
		userID := logger.GetUserIDUint64(c.Request.Context())
		username := logger.GetUserName(c.Request.Context())

		// Create a custom response writer to capture response
		blw := &bodyLogWriter{body: bytes.NewBufferString(""), ResponseWriter: c.Writer}
		c.Writer = blw

		// Process request
		c.Next()

		// Capture response body
		var responseBody string
		if blw.body.Len() > 0 && blw.body.Len() < 1024*10 { // Max 10KB
			responseBody = blw.body.String()
		}

		// Get status code
		status := c.Writer.Status()
		duration := time.Since(startTime)

		// Create operation log
		opLog := &model_core.CoreOperationLogs{
			UserID:   int(userID),
			Username: username,
			// Action:       c.Request.Method,
			Method:       c.Request.Method,
			Path:         c.Request.URL.Path,
			IP:           c.ClientIP(),
			UserAgent:    c.Request.UserAgent(),
			RequestBody:  requestBody,
			ResponseBody: responseBody,
			StatusCode:   status,
			ErrorMessage: c.Errors.String(),
			LatencyMs:    int(duration.Milliseconds()),
		}
		// Add log event asynchronously
		operationlogs.AddLogEvent(opLog)
	}
}

// shouldSkipLogging determines if a path should skip operation logging
func shouldSkipLogging(path string) bool {
	skipPaths := []string{
		"/health",
		"/metrics",
		"/ping",
		"/system/logs/operations",
	}

	for _, skipPath := range skipPaths {
		if strings.Contains(path, skipPath) {
			return true
		}
	}
	return false
}
