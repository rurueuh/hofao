package app

import (
	"github.com/gin-gonic/gin"
	"github.com/hashicorp/go-hclog"
	"github.com/rurueuh/hofaoAPI/internal/middleware"
	"github.com/rurueuh/hofaoAPI/internal/ping"
	"github.com/rurueuh/hofaoAPI/internal/plugin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	"gorm.io/gorm"
)

func NewRoute(r *gin.Engine, logger hclog.Logger, db *gorm.DB, authToken [32]byte) (*plugin.Repository, *plugin.Service) {

	pingRepository := ping.NewRepository()
	pingService := ping.NewService(pingRepository)
	pingHandler := ping.NewHandler(pingService)

	pluginRepository := plugin.NewRepository(db, logger)
	pluginService := plugin.NewService(pluginRepository, logger)
	pluginHandler := plugin.NewHandler(pluginService)

	r.Use(middleware.Dispatcher(pluginService))

	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	v1 := r.Group("/api/v1")
	{
		pluginGroup := v1.Group("/plugin", middleware.AuthMiddleware(authToken))
		{
			pluginGroup.POST("/", pluginHandler.LoadPlugin)
			pluginGroup.DELETE("/", pluginHandler.UnloadPlugin)
			pluginGroup.GET("/", pluginHandler.GetPlugin)
		}
		v1.GET("/ping", pingHandler.Ping)
	}
	return pluginRepository, pluginService
}
