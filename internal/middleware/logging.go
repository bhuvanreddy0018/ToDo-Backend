package middleware

import (
	"fmt"
	"time"

	"github.com/gin-gonic/gin"
	"todo-backend/internal/logger"
)

// LoggingMiddleware logs all HTTP requests
func LoggingMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()

		// Process request
		c.Next()

		// Calculate request duration
		duration := time.Since(start)

		// Get user ID from context if available
		userID := "anonymous"
		if id, exists := c.Get("user_id"); exists {
			userID = fmt.Sprintf("%d", id.(int))
		}

		// Log request details
		logMsg := logger.GetInstance()
		if logMsg != nil {
			logMsg.Info(
				formatLogMessage(
					c.Request.Method,
					c.Request.URL.Path,
					c.Writer.Status(),
					userID,
					duration.String(),
				),
			)
		}
	}
}

func formatLogMessage(method, path string, status int, userID, duration string) string {
	return fmt.Sprintf("Method=%s Path=%s Status=%d UserID=%s Duration=%s",
		method, path, status, userID, duration)
}
