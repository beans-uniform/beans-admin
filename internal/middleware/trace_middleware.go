package middleware

import (
	"time"

	"beans/admin/internal/logger"
	"beans/admin/internal/utils"

	"github.com/gin-gonic/gin"
)

func TraceMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		traceID := c.GetHeader("X-Trace-ID")
		if traceID == "" {
			traceID = utils.GenerateUUID()
		}

		c.Writer.Header().Set("X-Trace-ID", traceID)

		ctx := logger.WithTraceID(c.Request.Context(), traceID)
		log := logger.FromContext(ctx)

		// for test request arrive time
		// requestStartTimeForClient := c.GetHeader("X-Request-Start-Time")
		// if requestStartTimeForClient != "" {
		// 	ctx = context.WithValue(ctx, "request_start_time_for_client", requestStartTimeForClient)
		// 	ctx = context.WithValue(ctx, "request_start_time_for_client_time", time.Now().UnixMilli())
		// }

		// Store the context back to gin
		c.Request = c.Request.WithContext(ctx)
		startTime := time.Now()

		// Create logger with traceID
		log.Info("Incoming request",
			"method", c.Request.Method,
			"path", c.Request.URL.Path,
			"client_ip", c.ClientIP(),
			"user_agent", c.Request.UserAgent(),
		)

		c.Next()

		// Log response status
		log.Info("Request completed",
			"status", c.Writer.Status(),
			"duration", time.Since(startTime).String(),
			"bytes", c.Writer.Size(),
		)
	}
}
