package userrepo

import (
	"context"
	"strings"

	"github.com/rurueuh/hofaoAPI/internal/models/user"
	"gorm.io/gorm"
)

type UserRepository interface {
	FindByID(ctx context.Context, id string) (*user.User, error)
}

type userRepo struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) UserRepository {
	return &userRepo{db: db}
}

func (r *userRepo) FindByID(ctx context.Context, id string) (*user.User, error) {
	var userFind user.User
	if err := r.db.WithContext(ctx).First(&userFind, "id = ?", id).Error; err != nil {
		if strings.Contains(err.Error(), "record not found") == true {
			return nil, user.ErrUserNotFound
		}
		return nil, err
	}
	return &userFind, nil
}
