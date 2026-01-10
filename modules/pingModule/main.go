package main

import (
	"errors"

	"github.com/hashicorp/go-plugin"
	"github.com/rurueuh/hofaoAPI/shared"
)

type PingRepository struct{}

func (r *PingRepository) GetData() string {
	return "pong"
}

type PingService struct {
	Repo *PingRepository
}

func (s *PingService) GetHandlerPattern() []shared.HandlerDefinition {
	return []shared.HandlerDefinition{
		{
			Method:     "GET",
			Path:       "/pingModule",
			TargetFunc: "execute_ping",
		},
	}
}

func (s *PingService) CallFunc(funcName string, params map[string]any) (map[string]any, error) {
	switch funcName {
	case "execute_ping":
		return map[string]any{"message": s.Repo.GetData()}, nil
	default:
		return nil, errors.New("function not found")
	}
}

func main() {
	service := &PingService{Repo: &PingRepository{}}
	plugin.Serve(&plugin.ServeConfig{
		HandshakeConfig: shared.HandshakeConfig,
		Plugins: map[string]plugin.Plugin{
			"module": &shared.ModulePlugin{Impl: service},
		},
	})
}
