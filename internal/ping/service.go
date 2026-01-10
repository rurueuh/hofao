package ping

type Service struct {
	repo *Repository
}

func NewService(r *Repository) *Service {
	return &Service{repo: r}
}

func (s *Service) ExecutePing() string {
	return s.repo.GetPingStatus()
}
