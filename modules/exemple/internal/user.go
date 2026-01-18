package exemple

import (
	"context"
	"errors"

	"github.com/gin-gonic/gin"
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
			Path:       "/user/connect",
			TargetFunc: "connect_user",
		},
	}
}

func (s *Handler) CallFunc(ctx context.Context, funcName string, queryParams, formData map[string]any) (map[string]any, int, error) {
	s.Logger.Debug("test", "message", funcName)
	s.Logger.Debug("test", "queryParams", queryParams)
	s.Logger.Debug("test", "formData", formData)
	switch funcName {
	case "connect_user":
		username, ok1 := formData["username"].(string)
		password, ok2 := formData["password"].(string)
		rememberMe, ok3 := formData["remember_me"].(bool)
		lang, ok4 := queryParams["lang"].(string)
		s.Logger.Debug("data enter", "rememberMe", rememberMe, "lang", lang)
		if !ok1 || !ok2 || !ok3 || !ok4 {
			return gin.H{"error": "bad enter", "ok1": ok1, "ok2": ok2, "ok3": ok3, "ok4": ok4}, 500, nil
		}
		data, code, err := s.Service.ConnectUser(username, password)
		s.Logger.Debug("test", "data resend", data)
		return data, code, err
	default:
		return nil, 500, errors.New("function not found")
	}

}

const pingParamsSchema = `{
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
                "remember_me": { "type": "boolean" }
            },
            "required": ["username", "password"]
        }
    }
}`

func (s *Handler) GetFunctionSchemas() []*shared.FunctionSchemaDefinition {
	return []*shared.FunctionSchemaDefinition{
		{
			FuncName:         "connect_user",
			ParamsSchemaJson: pingParamsSchema,
		},
	}
}
