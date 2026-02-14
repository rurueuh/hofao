package app

import (
	"fmt"
	"log"
	"sync"

	"github.com/rurueuh/hofaoAPI/internal/plugin"
)

func BootPlugins(repo *plugin.Repository, service *plugin.Service) error {
	metadata, err := repo.GetAllMetadata()
	if err != nil {
		return err
	}

	var wg sync.WaitGroup
	errChan := make(chan error, len(metadata))

	for _, meta := range metadata {
		wg.Add(1)
		go func(m plugin.PluginMetadata) {
			defer wg.Done()
			if err := service.LoadPlugin(m.Name, &meta); err != nil {
				errChan <- fmt.Errorf("failed to load %s: %w", m.Name, err)
				service.UnloadMetaDataPlugin(m.Name)
			}
		}(meta)
	}

	wg.Wait()
	close(errChan)

	for err := range errChan {
		log.Printf("Plugin boot error: %v", err)
	}

	return nil
}
