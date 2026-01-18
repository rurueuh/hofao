package ping

type Service struct {
	repo Pinger
}

func NewService(r Pinger) *Service {
	return &Service{repo: r}
}

func (s *Service) ExecutePing() string {
	return s.repo.GetPingStatus()
}
