package ping

type Repository struct{}

func NewRepository() *Repository {
	return &Repository{}
}

func (r *Repository) GetPingStatus() string {
	return "pong"
}
