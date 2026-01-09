package usersrv

import (
	"context"

	"github.com/rurueuh/hofaoAPI/internal/models/user"
	"github.com/rurueuh/hofaoAPI/internal/repository/userrepo"
)

type UserService struct {
	repo userrepo.UserRepository
}

func NewUserService(repo userrepo.UserRepository) *UserService {
	return &UserService{repo: repo}
}

func (s *UserService) GetUserInfo(ctx context.Context, id string) (*user.User, error) {
	return s.repo.FindByID(ctx, id)
}
