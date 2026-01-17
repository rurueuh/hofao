package plugin

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"runtime"

	"github.com/google/uuid"
	"github.com/hashicorp/go-hclog"
	"github.com/hashicorp/go-plugin"
	"github.com/rurueuh/hofaoAPI/pkg/apperrors"
	"github.com/rurueuh/hofaoAPI/shared"
	"gorm.io/gorm"
)

type Repository struct {
	db     *gorm.DB
	logger hclog.Logger
}

func NewRepository(db *gorm.DB, logger hclog.Logger) *Repository {
	return &Repository{db: db, logger: logger}
}

func (p *PluginMetadata) BeforeCreate(tx *gorm.DB) (err error) {
	if p.ID == "" {
		p.ID = uuid.NewString()
	}
	return
}

func (r *Repository) AddPlugin(metadata *PluginMetadata) error {
	result := r.db.Create(metadata)
	if result.Error != nil {
		return apperrors.Wrap(result.Error, apperrors.TypeInternal, "failed to create plugin metadata")
	}
	return nil
}

func (r *Repository) RemovePlugin(metadata *PluginMetadata) error {
	result := r.db.Where("id = ?", metadata.ID).Delete(metadata)
	if result.Error != nil {
		return apperrors.Wrap(result.Error, apperrors.TypeInternal, "failed to remove plugin metadata")
	}
	return nil
}

func (r *Repository) GetPluginPath(name string) (string, error) {
	var path string
	if runtime.GOOS == "windows" {
		path = fmt.Sprintf("./addons/%s.exe", name)
	} else {
		path = fmt.Sprintf("./addons/%s", name)
	}

	info, err := os.Stat(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return "", apperrors.Newf(apperrors.TypeNotFound, "le binaire du plugin '%s' est introuvable", name)
		}
		return "", apperrors.Wrapf(err, apperrors.TypeInternal, "erreur inattendue lors de la vérification du plugin '%s'", name)
	}

	if info.IsDir() {
		return "", apperrors.Newf(apperrors.TypeInternal, "plugin path '%s' is a directory", name)
	}

	if runtime.GOOS != "windows" {
		if info.Mode()&0111 == 0 {
			return "", apperrors.Newf(apperrors.TypePermissionDenied, "permission denied: plugin '%s' is not executable", name)
		}
	}

	return path, nil
}

func (r *Repository) GetAllMetadata() ([]PluginMetadata, error) {
	var plugins []PluginMetadata
	r.db.Find(&plugins)
	return plugins, nil
}

func (r *Repository) NewPluginClient(path string) (*plugin.Client, shared.Module, error) {
	client := plugin.NewClient(&plugin.ClientConfig{
		HandshakeConfig:  shared.HandshakeConfig,
		AllowedProtocols: []plugin.Protocol{plugin.ProtocolGRPC},
		Plugins:          map[string]plugin.Plugin{"module": &shared.ModulePlugin{}},
		Cmd:              exec.Command(path),
		Logger:           r.logger,
	})

	rpcClient, err := client.Client()
	if err != nil {
		client.Kill()
		return nil, nil, apperrors.Wrap(err, apperrors.TypePluginExecution, "failed to connect to plugin rpc client")
	}

	raw, err := rpcClient.Dispense("module")
	if err != nil {
		client.Kill()
		return nil, nil, apperrors.Wrap(err, apperrors.TypePluginExecution, "failed to dispense module from plugin")
	}

	return client, raw.(shared.Module), nil
}
