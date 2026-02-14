package plugin

import (
	"slices"
	"sync"

	"github.com/hashicorp/go-hclog"
	"github.com/rurueuh/hofaoAPI/pkg/apperrors"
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

func (s *Service) LoadPlugin(name string, existingMetadata *PluginMetadata) error {
	_, exist := s.plugins[name]
	if exist {
		return apperrors.Newf(apperrors.TypeConflict, "Plugin '%s' is already loaded ", name)
	}

	path, err := s.repo.GetPluginPath(name)
	if err != nil {
		return apperrors.Wrapf(err, apperrors.TypeNotFound, "not able to load plugin : '%s'", name)
	}

	s.logger.Info("start_plugin", "name", name)

	client, module, err := s.repo.NewPluginClient(path)
	if err != nil {
		return err
	}

	patterns := module.GetHandlerPattern()
	schemas := module.GetFunctionSchemas()

	var metadata PluginMetadata
	if existingMetadata != nil {
		metadata = *existingMetadata
	} else {
		metadata = PluginMetadata{
			Name:       name,
			BinaryPath: path,
		}
	}

	instance := ActivePlugin{
		Client:   client,
		Metadata: metadata,
		Module:   module,
		Routes:   make(map[string]map[RequestType]RouteEntry),
		Schemas:  make(map[string]FunctionSchema),
	}

	for _, def := range patterns {
		_, _, _, exist := s.GetRoute(def.Method, def.Path)
		if exist {
			client.Kill()
			return apperrors.Newf(apperrors.TypeConflict, "Plugin pattern conflicts: %s : %s", def.Method, def.Path)
		}
		if _, ok := instance.Routes[def.Path]; !ok {
			instance.Routes[def.Path] = make(map[RequestType]RouteEntry)
		}
		instance.Routes[def.Path][RequestType(def.Method)] = RouteEntry{def.TargetFunc}
	}

	for _, def := range schemas {
		instance.Schemas[def.FuncName] = FunctionSchema{
			ParamsSchema: def.ParamsSchemaJson,
		}
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if existingMetadata == nil {
		if err := s.repo.AddPlugin(&instance.Metadata); err != nil {
			client.Kill()
			return apperrors.Wrap(err, apperrors.TypeInternal, "failed to persist plugin metadata")
		}
	}
	s.plugins[name] = instance

	return nil
}

func (s *Service) UnloadPlugin(name string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	pluginLoaded, ok := s.plugins[name]
	if !ok {
		return apperrors.Newf(apperrors.TypeNotFound, "plugin '%s' not found or not loaded", name)
	}

	pluginLoaded.Client.Kill()
	delete(s.plugins, name)

	if err := s.repo.RemovePlugin(&pluginLoaded.Metadata); err != nil {
		return apperrors.Wrap(err, apperrors.TypeInternal, "failed to remove plugin persistence")
	}

	return nil
}

func (s *Service) UnloadMetaDataPlugin(name string) error {
	metaData, err := s.repo.GetAllMetadata()
	if err != nil {
		return apperrors.Wrap(err, apperrors.TypeInternal, "failed to metadata plugin")
	}
	idx := slices.IndexFunc(metaData, func(i PluginMetadata) bool {
		return i.Name == name
	})
	if idx == -1 {
		return apperrors.Wrap(err, apperrors.TypeInternal, "failed to find metadata plugin")
	}
	pluginMeta := metaData[idx]

	if err := s.repo.RemovePlugin(&pluginMeta); err != nil {
		return apperrors.Wrap(err, apperrors.TypeInternal, "failed to remove plugin")
	}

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
