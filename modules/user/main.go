package main

import (
	"os"

	"github.com/hashicorp/go-hclog"
	"github.com/hashicorp/go-plugin"
	user "github.com/rurueuh/hofaoAPI/modules/user/internal"
	"github.com/rurueuh/hofaoAPI/shared"
)

func main() {
	logger := hclog.New(&hclog.LoggerOptions{
		Name:   "plugin",
		Output: os.Stderr,
		Level:  hclog.Debug,
	})
	service := &user.Handler{Service: user.NewService(user.NewRepository(), logger), Logger: logger}

	plugin.Serve(&plugin.ServeConfig{
		HandshakeConfig: shared.HandshakeConfig,
		Plugins: map[string]plugin.Plugin{
			"module": &shared.ModulePlugin{Impl: service},
		},
		GRPCServer: plugin.DefaultGRPCServer,
	})
}
