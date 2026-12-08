package main

import (
	"context"
	"errors"

	"github.com/hashicorp/go-plugin"
	"github.com/rurueuh/hofaoAPI/shared"
)

type PingRepository struct{}

func (r *PingRepository) GetData() string {
	return "pong number 2"
}

type PingService struct {
	Repo *PingRepository
}

func (s *PingService) GetHandlerPattern() []*shared.HandlerDefinitionProto {
	return []*shared.HandlerDefinitionProto{
		{
			Method:     "GET",
			Path:       "/plugins/ping2",
			TargetFunc: "execute_ping",
		},
	}
}

func (s *PingService) CallFunc(ctx context.Context, funcName string, queryParams, formData map[string]any) (map[string]any, int, error) {
	switch funcName {
	case "execute_ping":
		return map[string]any{"message": s.Repo.GetData()}, 200, nil
	default:
		return nil, 500, errors.New("function not found")
	}
}

const pingParamsSchema = `{
    "type": "object",
    "properties": {}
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
