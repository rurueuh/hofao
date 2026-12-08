package example

import (
	"net/http"
)

type Repository struct {
}

func NewRepository() *Repository {
	return &Repository{}
}

// Fake check, there is no user table yet.
func (r *Repository) ConnectUser(username, password string) (map[string]any, int, error) {
	if password != "password" {
		return map[string]any{"user": "not connected"}, http.StatusForbidden, nil
	}
	return map[string]any{"user": "connected"}, http.StatusOK, nil
}
