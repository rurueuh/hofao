package repository

import (
	"context"

	"github.com/rurueuh/epiRoomApi/internal/models"

	"gorm.io/gorm"
)

type UserRepository interface {
	FindByID(ctx context.Context, id string) (*models.User, error)
}

type sqlRepo struct {
	db *gorm.DB
}

func NewSQLRepository(db *gorm.DB) UserRepository {
	return &sqlRepo{db: db}
}

func (r *sqlRepo) FindByID(ctx context.Context, id string) (*models.User, error) {
	var user models.User
	if err := r.db.WithContext(ctx).First(&user, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return &user, nil
}
