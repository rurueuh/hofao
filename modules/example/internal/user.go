package example

import (
	"context"
	"errors"
	"net/http"

	"github.com/hashicorp/go-hclog"
	"github.com/rurueuh/hofaoAPI/shared"
)

type Handler struct {
	Service *Service
	Logger  hclog.Logger
}

func (s *Handler) GetHandlerPattern() []*shared.HandlerDefinitionProto {
	return []*shared.HandlerDefinitionProto{
		{
			Method:     "POST",
			Path:       "/plugins/example/connect",
			TargetFunc: "connect_user",
		},
	}
}

func (s *Handler) CallFunc(ctx context.Context, funcName string, queryParams, formData map[string]any) (map[string]any, int, error) {
	s.Logger.Debug("call", "func", funcName, "query", queryParams)
	switch funcName {
	case "connect_user":
		username, ok1 := formData["username"].(string)
		password, ok2 := formData["password"].(string)
		rememberMe, ok3 := formData["remember_me"].(bool)
		lang, ok4 := queryParams["lang"].(string)
		if !ok1 || !ok2 || !ok3 || !ok4 {
			return map[string]any{"type": "Validation", "message": "invalid parameters"}, http.StatusBadRequest, nil
		}
		s.Logger.Debug("connect", "username", username, "remember_me", rememberMe, "lang", lang)
		return s.Service.ConnectUser(username, password)
	default:
		return nil, http.StatusNotFound, errors.New("function not found")
	}
}

const connectParamsSchema = `{
    "type": "object",
    "properties": {
        "query": {
            "type": "object",
            "properties": {
                "lang": { "type": "string", "default": "fr" }
            }
        },
        "form": {
            "type": "object",
            "properties": {
                "username": { "type": "string" },
                "password": { "type": "string" },
                "remember_me": { "type": "boolean", "default": false }
            },
            "required": ["username", "password"]
        }
    }
}`

func (s *Handler) GetFunctionSchemas() []*shared.FunctionSchemaDefinition {
	return []*shared.FunctionSchemaDefinition{
		{
			FuncName:         "connect_user",
			ParamsSchemaJson: connectParamsSchema,
		},
	}
}
