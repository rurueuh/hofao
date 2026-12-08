package main

import (
	"os"

	"github.com/hashicorp/go-hclog"
	"github.com/hashicorp/go-plugin"
	example "github.com/rurueuh/hofaoAPI/modules/example/internal"
	"github.com/rurueuh/hofaoAPI/shared"
)

func main() {
	logger := hclog.New(&hclog.LoggerOptions{
		Name:   "plugin",
		Output: os.Stderr,
		Level:  hclog.Debug,
	})
	service := &example.Handler{Service: example.NewService(example.NewRepository(), logger), Logger: logger}

	plugin.Serve(&plugin.ServeConfig{
		HandshakeConfig: shared.HandshakeConfig,
		Plugins: map[string]plugin.Plugin{
			"module": &shared.ModulePlugin{Impl: service},
		},
		GRPCServer: plugin.DefaultGRPCServer,
	})
}
