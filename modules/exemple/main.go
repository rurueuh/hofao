package main

import (
	"os"

	"github.com/hashicorp/go-hclog"
	"github.com/hashicorp/go-plugin"
	exemple "github.com/rurueuh/hofaoAPI/modules/exemple/internal"
	"github.com/rurueuh/hofaoAPI/shared"
)

func main() {
	logger := hclog.New(&hclog.LoggerOptions{
		Name:   "plugin",
		Output: os.Stderr,
		Level:  hclog.Debug,
	})
	service := &exemple.Handler{Service: &exemple.Service{}, Logger: logger}

	plugin.Serve(&plugin.ServeConfig{
		HandshakeConfig: shared.HandshakeConfig,
		Plugins: map[string]plugin.Plugin{
			"module": &shared.ModulePlugin{Impl: service},
		},
		GRPCServer: plugin.DefaultGRPCServer,
	})
}
