package middleware

import (
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/hashicorp/go-hclog"
)

func StructuredLogger(logger hclog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		requestID := uuid.New().String()

		requestLogger := logger.With(
			"id", requestID,
			"method", c.Request.Method,
			"path", c.Request.URL.Path,
		)

		c.Set("logger", requestLogger)
		c.Header("X-Request-ID", requestID)

		c.Next()

		status := c.Writer.Status()
		msg := "request_processed"

		if status >= 400 {
			requestLogger.Error(msg, "status", status)
		} else {
			requestLogger.Info(msg, "status", status)
		}
	}
}
