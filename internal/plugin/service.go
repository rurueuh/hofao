package plugin

import (
	"os/exec"
	"sync"

	"github.com/hashicorp/go-hclog"
	"github.com/hashicorp/go-plugin"
	"github.com/rurueuh/hofaoAPI/shared"
)

type Service struct {
	repo    *Repository
	logger  hclog.Logger
	mu      sync.RWMutex
	plugins map[string]ActivePlugin
}

func NewService(repo *Repository, logger hclog.Logger) *Service {
	return &Service{
		repo:    repo,
		logger:  logger.Named("plugin_manager"),
		plugins: make(map[string]ActivePlugin),
	}
}

func (s *Service) LoadPlugin(name string) error {
	path, err := s.repo.GetPluginPath(name)
	if err != nil {
		return err
	}

	s.logger.Info("start_plugin", "name", name)

	client := plugin.NewClient(&plugin.ClientConfig{
		HandshakeConfig:  shared.HandshakeConfig,
		AllowedProtocols: []plugin.Protocol{plugin.ProtocolGRPC},
		Plugins:          map[string]plugin.Plugin{"module": &shared.ModulePlugin{}},
		Cmd:              exec.Command(path),
		Logger:           s.logger,
	})

	rpcClient, err := client.Client()
	if err != nil {
		client.Kill()
		return err
	}

	raw, err := rpcClient.Dispense("module")
	if err != nil {
		client.Kill()
		return err
	}

	module := raw.(shared.Module)
	patterns := module.GetHandlerPattern()
	schemas := module.GetFunctionSchemas()

	s.mu.Lock()
	defer s.mu.Unlock()

	metadata := PluginMetadata{
		Name:       name,
		BinaryPath: path,
	}

	instance := ActivePlugin{
		Client:   client,
		Metadata: metadata,
		Module:   module,
	}

	if instance.Routes == nil {
		instance.Routes = map[string]map[RequestType]RouteEntry{}
	}
	for _, def := range patterns {
		_, ok := instance.Routes[def.Path]
		if !ok {
			instance.Routes[def.Path] = make(map[RequestType]RouteEntry)
		}
		instance.Routes[def.Path][RequestType(def.Method)] = RouteEntry{def.TargetFunc}
	}

	if instance.Schemas == nil {
		instance.Schemas = make(map[string]FunctionSchema)
	}
	for _, def := range schemas {
		instance.Schemas[def.FuncName] = FunctionSchema{
			ParamsSchema: def.ParamsSchemaJson,
		}
	}

	s.plugins[name] = instance

	return nil
}

func (s *Service) UnloadPlugin(name string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	// if !ok {
	// 	return fmt.Errorf("plugin %s not found", name)
	// }

	// for _, routeKey := range instance.Routes {
	// 	delete(s.routes, routeKey)
	// }

	// instance.Client.Kill()
	// delete(s.instances, name)

	return nil
}

func (s *Service) GetRoute(method, path string) (*RouteEntry, *FunctionSchema, *shared.Module, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	for _, instance := range s.plugins {
		entry, ok := instance.Routes[path][RequestType(method)]
		if ok {
			schema, schemaOk := instance.Schemas[entry.TargetFunc]
			if schemaOk {
				return &entry, &schema, &instance.Module, true
			}
			// Trouvé une route mais pas de schéma, on continue quand même mais sans schéma
			return &entry, nil, &instance.Module, true
		}
	}
	return nil, nil, nil, false
}

func (s *Service) GetPlugins() map[string]PluginDTO {
	pluginObject := make(map[string]PluginDTO)

	for k, v := range s.plugins {
		pluginObject[k] = v.ToDTO()
	}

	return pluginObject
}
