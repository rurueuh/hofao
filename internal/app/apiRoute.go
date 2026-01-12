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
		pluginGroup := v1.Group("/plugin")
		{
			pluginGroup.POST("/", pluginHandler.LoadPlugin)
			pluginGroup.DELETE("/", pluginHandler.UnloadPlugin)
			pluginGroup.GET("/", pluginHandler.GetPlugin)
		}
		v1.GET("/ping", pingHandler.Ping)
	}
}
