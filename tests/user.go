package main

import (
	"fmt"

	"github.com/hashicorp/go-plugin"
	"github.com/rurueuh/hofaoAPI/shared"
)

type UserService struct{}

func (s *UserService) GetData(id int) string {
	return fmt.Sprintf("Utilisateur ID %d récupéré par le plugin", id)
}

func main() {
	userModule := &UserService{}

	var pluginMap = map[string]plugin.Plugin{
		"user_service": &shared.ModulePlugin{Impl: userModule},
	}

	plugin.Serve(&plugin.ServeConfig{
		HandshakeConfig: shared.HandshakeConfig,
		Plugins:         pluginMap,
	})
}
