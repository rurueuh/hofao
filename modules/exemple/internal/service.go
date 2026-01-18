package exemple

import (
	"github.com/hashicorp/go-hclog"
)

type Service struct {
	repo *Repository
}

func NewService(repo *Repository, logger hclog.Logger) *Service {
	return &Service{
		repo: repo,
	}
}

func (s *Service) ConnectUser(username, password string) (map[string]any, int, error) {
	return s.repo.ConnectUser(username, password)
}
