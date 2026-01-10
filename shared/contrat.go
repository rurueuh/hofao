package shared

import (
	"encoding/gob"
	"net/rpc"

	"github.com/hashicorp/go-plugin"
)

func init() {
	gob.Register(map[string]interface{}{})
}

var HandshakeConfig = plugin.HandshakeConfig{
	ProtocolVersion:  1,
	MagicCookieKey:   "CORE_PLUGIN_HANDSHAKE",
	MagicCookieValue: "Hufao",
}

type HandlerDefinition struct {
	Method     string
	Path       string
	TargetFunc string
}

type Module interface {
	GetHandlerPattern() []HandlerDefinition
	CallFunc(funcName string, params map[string]interface{}) (map[string]interface{}, error)
}

type ModuleRPCServer struct {
	Impl Module
}

func (s *ModuleRPCServer) GetHandlerPattern(args interface{}, resp *[]HandlerDefinition) error {
	*resp = s.Impl.GetHandlerPattern()
	return nil
}

func (s *ModuleRPCServer) CallFunc(args []interface{}, resp *map[string]interface{}) error {
	funcName := args[0].(string)
	params := args[1].(map[string]interface{})
	result, err := s.Impl.CallFunc(funcName, params)
	*resp = result
	return err
}

type ModuleRPCClient struct {
	client *rpc.Client
}

func (c *ModuleRPCClient) GetHandlerPattern() []HandlerDefinition {
	var resp []HandlerDefinition
	_ = c.client.Call("Plugin.GetHandlerPattern", new(interface{}), &resp)
	return resp
}

func (c *ModuleRPCClient) CallFunc(funcName string, params map[string]interface{}) (map[string]interface{}, error) {
	var resp map[string]interface{}
	err := c.client.Call("Plugin.CallFunc", []interface{}{funcName, params}, &resp)
	return resp, err
}

type ModulePlugin struct {
	Impl Module
}

func (p *ModulePlugin) Server(*plugin.MuxBroker) (interface{}, error) {
	return &ModuleRPCServer{Impl: p.Impl}, nil
}

func (p *ModulePlugin) Client(b *plugin.MuxBroker, c *rpc.Client) (interface{}, error) {
	return &ModuleRPCClient{client: c}, nil
}
