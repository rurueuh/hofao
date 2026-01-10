package plugin

import "fmt"

type Repository struct {
}

func NewRepository() *Repository {
	return &Repository{}
}

func (r *Repository) GetPluginPath(name string) (string, error) {
	path := fmt.Sprintf("./addons/%s.exe", name)

	// TODO: check if path is valid
	return path, nil
}
