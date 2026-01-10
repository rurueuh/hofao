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

	// pingHandler := pinghdl.NewPingHandler()

	// userRepo := userrepo.NewUserRepository(db)
	// userService := usersrv.NewUserService(userRepo)
	// userHandler := userhdl.NewUserHandler(userService)

	r := NewRouter()
	NewRoute(r)
	// PluginLoader(r)

	return &App{Config: cfg, DB: db, Router: r}
}

func (a *App) Run() error {
	return a.Router.Run(":" + a.Config.Port)
}
