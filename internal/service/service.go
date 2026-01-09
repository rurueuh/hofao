package service

import (
	"context"

	"github.com/rurueuh/epiRoomApi/internal/models"
	"github.com/rurueuh/epiRoomApi/internal/repository"
)

type UserService struct {
	repo repository.UserRepository
}

func NewUserService(repo repository.UserRepository) *UserService {
	return &UserService{repo: repo}
}

func (s *UserService) GetUserInfo(ctx context.Context, id string) (*models.User, error) {
	return s.repo.FindByID(ctx, id)
}
