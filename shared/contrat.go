package shared

import (
	"context"
	"encoding/json"

	"github.com/hashicorp/go-plugin"
	"google.golang.org/grpc"
)

var HandshakeConfig = plugin.HandshakeConfig{
	ProtocolVersion:  1,
	MagicCookieKey:   "CORE_PLUGIN_HANDSHAKE",
	MagicCookieValue: "Hufao",
}

type Module interface {
	GetHandlerPattern() []*HandlerDefinitionProto
	GetFunctionSchemas() []*FunctionSchemaDefinition
	CallFunc(ctx context.Context, funcName string, params map[string]any) (map[string]any, error)
}

type ModulePlugin struct {
	plugin.Plugin
	Impl Module
}

func (p *ModulePlugin) GRPCServer(broker *plugin.GRPCBroker, s *grpc.Server) error {
	RegisterModuleServer(s, &GRPCServer{Impl: p.Impl})
	return nil
}

func (p *ModulePlugin) GRPCClient(ctx context.Context, broker *plugin.GRPCBroker, c *grpc.ClientConn) (interface{}, error) {
	return &GRPCClient{client: NewModuleClient(c)}, nil
}

type GRPCServer struct {
	UnimplementedModuleServer
	Impl Module
}

func (m *GRPCServer) GetHandlerPattern(ctx context.Context, req *Empty) (*HandlerDefinitions, error) {
	return &HandlerDefinitions{Handlers: m.Impl.GetHandlerPattern()}, nil
}

func (m *GRPCServer) GetFunctionSchemas(ctx context.Context, req *Empty) (*FunctionSchemaDefinitions, error) {
	return &FunctionSchemaDefinitions{Schemas: m.Impl.GetFunctionSchemas()}, nil
}

func (m *GRPCServer) CallFunc(ctx context.Context, req *CallRequest) (*CallResponse, error) {
	var params map[string]any
	json.Unmarshal([]byte(req.ParamsJson), &params)

	result, err := m.Impl.CallFunc(ctx, req.FuncName, params)
	if err != nil {
		return &CallResponse{Error: err.Error()}, nil
	}

	resBytes, _ := json.Marshal(result)
	return &CallResponse{ResultJson: string(resBytes)}, nil
}

type GRPCClient struct {
	client ModuleClient
}

func (m *GRPCClient) GetHandlerPattern() []*HandlerDefinitionProto {
	res, err := m.client.GetHandlerPattern(context.Background(), &Empty{})
	if err != nil {
		return nil
	}
	return res.Handlers
}

func (m *GRPCClient) GetFunctionSchemas() []*FunctionSchemaDefinition {
	res, err := m.client.GetFunctionSchemas(context.Background(), &Empty{})
	if err != nil {
		return nil
	}
	return res.Schemas
}

func (m *GRPCClient) CallFunc(ctx context.Context, funcName string, params map[string]any) (map[string]any, error) {
	paramsBytes, _ := json.Marshal(params)
	res, err := m.client.CallFunc(ctx, &CallRequest{
		FuncName:   funcName,
		ParamsJson: string(paramsBytes),
	})
	if err != nil {
		return nil, err
	}

	var result map[string]any
	json.Unmarshal([]byte(res.ResultJson), &result)
	return result, nil
}
