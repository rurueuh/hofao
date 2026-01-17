package main

import (
	"context"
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

func (s *PingService) GetHandlerPattern() []*shared.HandlerDefinitionProto {
	return []*shared.HandlerDefinitionProto{
		{
			Method:     "GET",
			Path:       "/pingModule",
			TargetFunc: "execute_ping",
		},
	}
}

func (s *PingService) CallFunc(ctx context.Context, funcName string, params map[string]any) (map[string]any, error) {
	switch funcName {
	case "execute_ping":
		return map[string]any{"message": s.Repo.GetData()}, nil
	default:
		return nil, errors.New("function not found")
	}
}

// Schéma pour les paramètres de execute_ping (ici, un objet vide)
const pingParamsSchema = `{
    "type": "object",
    "properties": {
        "messag": { "type": "string" }
	},
    "required": ["messag"]
}`



func (s *PingService) GetFunctionSchemas() []*shared.FunctionSchemaDefinition {
	return []*shared.FunctionSchemaDefinition{
		{
			FuncName:         "execute_ping",
			ParamsSchemaJson: pingParamsSchema,
		},
	}
}

func main() {
	service := &PingService{Repo: &PingRepository{}}

	plugin.Serve(&plugin.ServeConfig{
		HandshakeConfig: shared.HandshakeConfig,
		Plugins: map[string]plugin.Plugin{
			"module": &shared.ModulePlugin{Impl: service},
		},
		GRPCServer: plugin.DefaultGRPCServer,
	})
}
