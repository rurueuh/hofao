package main

import (
	"fmt"
	"log"
	"os/exec"

	"github.com/hashicorp/go-plugin"
	"github.com/rurueuh/hofaoAPI/shared"
)

func main() {
	client := plugin.NewClient(&plugin.ClientConfig{
		HandshakeConfig: shared.HandshakeConfig,
		Plugins:         map[string]plugin.Plugin{"user_service": &shared.ModulePlugin{}},
		Cmd:             exec.Command("./module_user.exe"),
	})
	defer client.Kill()

	rpcClient, err := client.Client()
	if err != nil {
		log.Fatal(err)
	}

	raw, err := rpcClient.Dispense("user_service")
	if err != nil {
		log.Fatal(err)
	}

	module := raw.(shared.Module)

	result := module.GetData(42)
	fmt.Println("Réponse du Core:", result)
}
