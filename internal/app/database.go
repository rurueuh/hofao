package app

import (
	"log"
	"os"
	"time"

	"github.com/rurueuh/hofaoAPI/internal/plugin"
	"github.com/rurueuh/hofaoAPI/pkg/config"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func Migrate(db *gorm.DB) error {
	return db.AutoMigrate(
		&plugin.PluginMetadata{},
	)
}

func NewDatabase(cfg *config.Config) *gorm.DB {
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
	Migrate(db)

	return db
}
