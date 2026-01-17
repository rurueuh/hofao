package app

import (
	"github.com/gin-gonic/gin"
	"github.com/rurueuh/hofaoAPI/pkg/config"
	"gorm.io/gorm"
)

type App struct {
	Config *config.Config
	DB     *gorm.DB
	Router *gin.Engine
}

func New() *App {
	cfg := config.LoadConfig()
	db := NewDatabase(cfg)
	logger := NewLogger()

	r := NewRouter(logger)
	pluginRepo, pluginService := NewRoute(r, logger, db)
	BootPlugins(pluginRepo, pluginService)

	return &App{Config: cfg, DB: db, Router: r}
}

func (a *App) Run() error {
	return a.Router.Run(":" + a.Config.Port)
}
