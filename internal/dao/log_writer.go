package dao

import (
	"bytes"
	"context"
	"fmt"
	"runtime"
	"strconv"
	"strings"
	"time"

	internal_logger "beans/admin/internal/logger"
	"beans/admin/internal/utils"

	"gorm.io/gorm/logger"
)

type GormLogWriter struct {
	log *internal_logger.Logger
	ctx context.Context
}

func NewGormLogWriter(ctx context.Context, log *internal_logger.Logger) *GormLogWriter {
	return &GormLogWriter{
		log: log,
		ctx: ctx,
	}
}

func (w *GormLogWriter) Printf(format string, args ...interface{}) {
	// Build the message content only, let logger handle the formatting
	originalMsg := fmt.Sprintf(format, args...)

	// Add GORM-specific information to the message
	msg := w.formatGormMessage(originalMsg)

	// Extract SQL execution time if available
	duration := w.extractDuration(originalMsg)
	fields := []interface{}{
		"component", "GORM",
	}

	// Add execution time if it exists
	if duration > 0 {
		fields = append(fields, "exec_time", duration.String())
		// Add warning for slow queries
		if duration > time.Second {
			fields = append(fields, "is_slow", true)
		}
	}

	// Add context information as structured fields
	if w.ctx != nil {
		if traceID := internal_logger.GetTraceID(w.ctx); traceID != "" {
			fields = append(fields, "trace_id", traceID)
		}
		if userID := internal_logger.GetUserID(w.ctx); userID != "" {
			fields = append(fields, "user_id", userID)
		}
	}

	// Log with different levels based on the message content
	if w.isSQLError(msg) {
		w.log.Errorw(msg, fields...)
	} else if w.isSlowSQL(msg) {
		w.log.Warnw(msg, fields...)
	} else {
		w.log.Infow(msg, fields...)
	}
}

// getGID extracts goroutine ID using the same method as logger_custom_encoder.go
func (w *GormLogWriter) getGID() uint64 {
	b := make([]byte, 64)
	n := runtime.Stack(b, false)
	b = b[:n]
	b = bytes.TrimPrefix(b, []byte("goroutine "))
	b = b[:bytes.IndexByte(b, ' ')]
	id, _ := strconv.ParseUint(string(b), 10, 64)
	return id
}

// isSQLError checks if the message indicates a SQL error
func (w *GormLogWriter) isSQLError(msg string) bool {
	errorKeywords := []string{"error", "failed", "ERROR", "FAILED", "panic", "PANIC"}
	msgLower := strings.ToLower(msg)
	for _, keyword := range errorKeywords {
		if strings.Contains(msgLower, strings.ToLower(keyword)) {
			return true
		}
	}
	return false
}

// isSlowSQL checks if the query execution time exceeds the configured threshold
func (w *GormLogWriter) isSlowSQL(msg string) bool {
	duration := w.extractDuration(msg)
	slowThreshold := utils.GetEnvOrDefault("GORM_SLOW_THRESHOLD", "1s")
	threshold, err := time.ParseDuration(slowThreshold)
	if err != nil {
		threshold = time.Second // Default to 1 second
	}

	return strings.Contains(strings.ToLower(msg), "slow sql") ||
		strings.Contains(strings.ToLower(msg), "slow query") ||
		(duration > 0 && duration >= threshold)
}

// extractDuration tries to match common time formats in the message
func (w *GormLogWriter) extractDuration(msg string) time.Duration {
	// Try to match common time formats
	patterns := []struct {
		suffix string
		unit   time.Duration
	}{
		{"ms", time.Millisecond},
		{"s", time.Second},
		{"µs", time.Microsecond},
	}

	for _, pattern := range patterns {
		if idx := strings.Index(msg, pattern.suffix); idx > 0 {
			// Find the start of the number
			start := idx - 1
			for start >= 0 && (msg[start] >= '0' && msg[start] <= '9' || msg[start] == '.') {
				start--
			}
			start++

			if start < idx {
				if durStr := msg[start:idx]; durStr != "" {
					if val, err := strconv.ParseFloat(durStr, 64); err == nil {
						return time.Duration(val * float64(pattern.unit))
					}
				}
			}
		}
	}
	return 0
}

// formatGormMessage formats the log message with proper categorization and timing
func (w *GormLogWriter) formatGormMessage(msg string) string {
	// Remove line breaks for better readability
	msg = strings.ReplaceAll(msg, "\n", " ")
	msg = strings.ReplaceAll(msg, "\r", " ")

	// Format SQL statements with execution time
	if strings.Contains(msg, "SELECT") || strings.Contains(msg, "INSERT") ||
		strings.Contains(msg, "UPDATE") || strings.Contains(msg, "DELETE") {
		// Extract SQL statement and timing information
		sqlParts := strings.Split(msg, "[")
		if len(sqlParts) > 1 {
			sql := strings.TrimSpace(sqlParts[0])
			timing := strings.TrimSpace(strings.TrimRight(sqlParts[len(sqlParts)-1], "]"))
			return fmt.Sprintf("SQL: %s [%s]", sql, timing)
		}
		return fmt.Sprintf("SQL: %s", msg)
	}

	// Handle database connection messages
	if strings.Contains(strings.ToLower(msg), "connect") {
		return fmt.Sprintf("DB_CONN: %s", msg)
	}

	// Handle database migration messages
	if strings.Contains(strings.ToLower(msg), "migrat") {
		return fmt.Sprintf("DB_MIGRATE: %s", msg)
	}

	return msg
}

// getGormLogLevel returns the configured log level from environment variables
func getGormLogLevel() logger.LogLevel {
	level := utils.GetEnvOrDefault("GORM_LOG_LEVEL", "info")
	switch strings.ToLower(level) {
	case "silent":
		return logger.Silent
	case "error":
		return logger.Error
	case "warn":
		return logger.Warn
	case "info":
		return logger.Info
	default:
		return logger.Info // Default level is info
	}
}
