package plugin

import (
	"fmt"
	"os/exec"
	"sync"

	"github.com/hashicorp/go-plugin"
	"github.com/rurueuh/hofaoAPI/shared"
)

type RouteEntry struct {
	Module     shared.Module
	TargetFunc string
}

type PluginInstance struct {
	Client *plugin.Client
	Module shared.Module
	Routes []string
}

type Service struct {
	repo      *Repository
	mu        sync.RWMutex
	routes    map[string]RouteEntry
	instances map[string]*PluginInstance
}

func NewService(repo *Repository) *Service {
	return &Service{
		repo:      repo,
		routes:    make(map[string]RouteEntry),
		instances: make(map[string]*PluginInstance),
	}
}

func (s *Service) LoadPlugin(name string) error {
	path, err := s.repo.GetPluginPath(name)
	if err != nil {
		return err
	}

	client := plugin.NewClient(&plugin.ClientConfig{
		HandshakeConfig:  shared.HandshakeConfig,
		AllowedProtocols: []plugin.Protocol{plugin.ProtocolGRPC},
		Plugins:          map[string]plugin.Plugin{"module": &shared.ModulePlugin{}},
		Cmd:              exec.Command(path),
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

	s.mu.Lock()
	defer s.mu.Unlock()

	instance := &PluginInstance{
		Client: client,
		Module: module,
		Routes: make([]string, 0),
	}

	for _, def := range patterns {
		key := fmt.Sprintf("%s:%s", def.Method, def.Path)
		s.routes[key] = RouteEntry{
			Module:     module,
			TargetFunc: def.TargetFunc,
		}
		instance.Routes = append(instance.Routes, key)
	}

	s.instances[name] = instance

	return nil
}

func (s *Service) UnloadPlugin(name string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	instance, ok := s.instances[name]
	fmt.Printf("data: %v\n", s.instances)
	if !ok {
		return fmt.Errorf("plugin %s not found", name)
	}

	for _, routeKey := range instance.Routes {
		delete(s.routes, routeKey)
	}

	instance.Client.Kill()
	delete(s.instances, name)

	return nil
}

func (s *Service) GetRoute(method, path string) (RouteEntry, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	key := fmt.Sprintf("%s:%s", method, path)
	entry, ok := s.routes[key]
	return entry, ok
}
