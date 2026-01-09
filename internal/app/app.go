package app

import (
	"time"

	"github.com/gin-gonic/gin"
	"github.com/rurueuh/hofaoAPI/internal/handlers/pinghdl"
	"github.com/rurueuh/hofaoAPI/internal/handlers/userhdl"
	"github.com/rurueuh/hofaoAPI/internal/middleware"
	"github.com/rurueuh/hofaoAPI/internal/repository/userrepo"
	"github.com/rurueuh/hofaoAPI/internal/service/usersrv"
	"github.com/rurueuh/hofaoAPI/pkg/config"
	"gorm.io/gorm"
)

type App struct {
	Config *config.Config
	DB     *gorm.DB
	Router *gin.Engine
}

func New(cfg *config.Config, db *gorm.DB) *App {

	pingHandler := pinghdl.NewPingHandler()

	userRepo := userrepo.NewUserRepository(db)
	userService := usersrv.NewUserService(userRepo)
	userHandler := userhdl.NewUserHandler(userService)

	r := gin.Default()

	r.Use(middleware.TimeoutMiddleware(120 * time.Second))

	v1 := r.Group("/api/v1")
	{
		v1.GET("/ping", pingHandler.Ping)
		protected := v1.Group("/")
		protected.Use(middleware.AuthMiddleware(cfg.AuthToken))
		{
			protected.GET("/users/:id", userHandler.GetUser)
		}
	}

	return &App{Config: cfg, DB: db, Router: r}
}

func (a *App) Run() error {
	return a.Router.Run(":" + a.Config.Port)
}
