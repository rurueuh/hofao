package app

import (
	"github.com/gin-gonic/gin"
	"github.com/hashicorp/go-hclog"
)

func NewLogger() hclog.Logger {
	logger := hclog.New(&hclog.LoggerOptions{
		Name:            "app",
		Level:           hclog.Debug,
		Color:           hclog.AutoColor,
		IncludeLocation: false,
		TimeFormat:      "2006-01-02 15:04:05",
	})

	gin.SetMode(gin.ReleaseMode)
	gin.DefaultWriter = logger.StandardWriter(&hclog.StandardLoggerOptions{
		InferLevels: true,
	})

	logger.Info("app_launch")

	return logger
}
