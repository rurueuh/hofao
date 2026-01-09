package main

import (
	"fmt"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/rurueuh/epiRoomApi/internal/handlers"
	"github.com/rurueuh/epiRoomApi/internal/middleware"
	"github.com/rurueuh/epiRoomApi/internal/repository"
	"github.com/rurueuh/epiRoomApi/internal/service"
	"github.com/rurueuh/epiRoomApi/pkg/config"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func main() {
	cfg := config.LoadConfig()

	db, err := gorm.Open(mysql.Open(cfg.DBDSN), &gorm.Config{})
	if err != nil {
		panic(fmt.Sprintf("Failed to connect to database: %v", err))
	}

	err = repository.Migrate(db)
	if err != nil {
		panic(fmt.Sprintf("Failed to migrate database: %v", err))
	}

	repo := repository.NewSQLRepository(db)
	svc := service.NewUserService(repo)

	userHandler := handlers.NewUserHandler(svc)
	pingHandler := handlers.NewPingHandler()

	r := gin.Default()

	r.Use(middleware.TimeoutMiddleware(5 * time.Second))

	v1 := r.Group("/api/v1")
	{
		r.GET("/ping", pingHandler.Ping)
		protected := v1.Group("/")
		protected.Use(middleware.AuthMiddleware(cfg.AuthToken))
		{
			protected.GET("/users/:id", userHandler.GetUser)
		}
	}

	r.Run(":" + cfg.Port)
}
