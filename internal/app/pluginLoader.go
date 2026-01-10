package app

import (
	"fmt"
	"io"
	"os/exec"
	"path/filepath"

	"github.com/gin-gonic/gin"
	"github.com/hashicorp/go-plugin"
	"github.com/rurueuh/hofaoAPI/shared"
)

func PluginLoader(r *gin.Engine) {
	pluginsDir := "./addons"
	files, err := filepath.Glob(filepath.Join(pluginsDir, "*.exe"))
	if err != nil {
		return
	}

	for _, file := range files {
		client := plugin.NewClient(&plugin.ClientConfig{
			HandshakeConfig: shared.HandshakeConfig,
			Plugins:         map[string]plugin.Plugin{"module": &shared.ModulePlugin{}},
			Cmd:             exec.Command(file),
		})

		rpcClient, err := client.Client()
		if err != nil {
			fmt.Printf("error: %v\n", err)
			continue
		}

		raw, err := rpcClient.Dispense("module")
		if err != nil {
			fmt.Printf("error: %v\n", err)
			continue
		}

		module := raw.(shared.Module)
		registerRoutes(r, module)
	}
}

func registerRoutes(r *gin.Engine, module shared.Module) {
	for _, def := range module.GetHandlerPattern() {
		d := def
		r.Handle(d.Method, d.Path, func(c *gin.Context) {
			params := make(map[string]interface{})

			for k, v := range c.Request.URL.Query() {
				params[k] = v[0]
			}

			fmt.Printf("register new routes %s", d.Path)

			if c.Request.Method == "POST" || c.Request.Method == "PUT" {
				body, _ := io.ReadAll(c.Request.Body)
				params["_body"] = body
			}

			res, err := module.CallFunc(d.TargetFunc, params)
			if err != nil {
				c.JSON(500, gin.H{"error": err.Error()})
				return
			}
			c.JSON(200, res)
		})
	}
}
