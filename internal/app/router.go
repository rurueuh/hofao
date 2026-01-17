package app

import (
	"time"

	"github.com/gin-gonic/gin"
	"github.com/hashicorp/go-hclog"
	"github.com/rurueuh/hofaoAPI/internal/middleware"
)

func NewRouter(logger hclog.Logger) *gin.Engine {
	r := gin.Default()

	r.Use(middleware.StructuredLogger(logger))
	r.Use(middleware.ErrorHandler(logger))
	r.Use(middleware.TimeoutMiddleware(120 * time.Second))
	return r
}
