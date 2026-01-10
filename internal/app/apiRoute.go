package app

import (
	"github.com/gin-gonic/gin"
	"github.com/rurueuh/hofaoAPI/internal/middleware"
	"github.com/rurueuh/hofaoAPI/internal/ping"
	"github.com/rurueuh/hofaoAPI/internal/plugin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

func NewRoute(r *gin.Engine) {

	pingRepository := ping.NewRepository()
	pingService := ping.NewService(pingRepository)
	pingHandler := ping.NewHandler(pingService)

	pluginRepository := plugin.NewRepository()
	pluginService := plugin.NewService(pluginRepository)
	pluginHandler := plugin.NewHandler(pluginService)

	r.Use(middleware.Dispatcher(pluginService))

	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	v1 := r.Group("/api/v1")
	{
		v1.POST("/plugin", pluginHandler.LoadPlugin)
		v1.DELETE("/plugin", pluginHandler.UnloadPlugin)
		v1.GET("/ping", pingHandler.Ping)
	}
}
