package logger

import (
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

const RequestIDKey = "request_id"

func RequestLoggingMiddleware(l *Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()

		requestID := c.GetHeader("X-Request-ID")
		if requestID == "" {
			requestID = uuid.New().String()
		}
		c.Set(RequestIDKey, requestID)
		c.Header("X-Request-ID", requestID)

		c.Next()

		duration := time.Since(start)
		statusCode := c.Writer.Status()

		extra := map[string]interface{}{
			"request_id": requestID,
			"ip_address": c.ClientIP(),
			"user_agent": c.Request.UserAgent(),
		}

		ctx := map[string]interface{}{
			"method":       c.Request.Method,
			"path":         c.Request.URL.Path,
			"query":        c.Request.URL.RawQuery,
			"status":       statusCode,
			"duration_ms":  duration.Milliseconds(),
			"content_type": c.ContentType(),
		}

		level := LevelInfo
		if statusCode >= 500 {
			level = LevelError
		} else if statusCode >= 400 {
			level = LevelWarn
		}

		l.Log(level, "http", "HTTP Request", ctx, extra)
	}
}

func GetRequestID(c *gin.Context) string {
	if requestID, exists := c.Get(RequestIDKey); exists {
		return requestID.(string)
	}
	return ""
}
