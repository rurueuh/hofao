package app

import (
	"time"

	"github.com/gin-gonic/gin"
	"github.com/rurueuh/hofaoAPI/internal/middleware"
)

func NewRouter() *gin.Engine {
	r := gin.Default()

	r.Use(middleware.TimeoutMiddleware(120 * time.Second))
	return r
}
