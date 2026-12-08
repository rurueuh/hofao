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

func New() (*App, error) {
	cfg, err := config.LoadConfig()
	if err != nil {
		return nil, err
	}
	db := NewDatabase(cfg)
	logger := NewLogger()

	r := NewRouter(logger)
	pluginRepo, pluginService := NewRoute(r, logger, db, cfg.AuthToken)
	BootPlugins(pluginRepo, pluginService)

	return &App{Config: cfg, DB: db, Router: r}, nil
}

func (a *App) Run() error {
	return a.Router.Run(":" + a.Config.Port)
}
