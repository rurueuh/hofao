package repository

import (
	"github.com/rurueuh/hofaoAPI/internal/models/user"
	"gorm.io/gorm"
)

func Migrate(db *gorm.DB) error {
	return db.AutoMigrate(
		&user.User{},
	)
}
