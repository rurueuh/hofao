package main

import (
	"log"
	"os"
	"time"

	"github.com/rurueuh/hofaoAPI/internal/app"
	"github.com/rurueuh/hofaoAPI/internal/repository"
	"github.com/rurueuh/hofaoAPI/pkg/config"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// @title           Hofao
// @version         1.0
// @description     API du projet Hofao

// @securityDefinitions.apikey AuthToken
// @in                         header
// @name                       Authorization

// @host      localhost:8080
// @BasePath  /api/v1
func main() {
	cfg := config.LoadConfig()
	// gin.SetMode(gin.ReleaseMode)

	newLogger := logger.New(
		log.New(os.Stdout, "\r\n", log.LstdFlags),
		logger.Config{
			SlowThreshold:             time.Second,
			LogLevel:                  logger.Error,
			IgnoreRecordNotFoundError: true,
			Colorful:                  true,
		},
	)

	db, err := gorm.Open(mysql.Open(cfg.DBDSN), &gorm.Config{
		Logger: newLogger,
	})
	if err != nil {
		panic(err)
	}

	repository.Migrate(db)

	application := app.New(cfg, db)
	if err := application.Run(); err != nil {
		panic(err)
	}
}
