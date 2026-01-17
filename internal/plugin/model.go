package plugin

import (
	"github.com/hashicorp/go-plugin"
	"github.com/rurueuh/hofaoAPI/shared"
)

type PluginMetadata struct {
	ID         string `gorm:"primaryKey;type:uuid" json:"id"`
	Name       string `gorm:"uniqueIndex;not null" json:"name"`
	BinaryPath string `gorm:"uniqueIndex;not null" json:"binary_path"`
}

type RequestType string

const (
	RequestGet  RequestType = "Get"
	RequestPost RequestType = "Post"
)

type RouteEntry struct {
	TargetFunc string `json:"target_func"`
}

type FunctionSchema struct {
	ParamsSchema string `json:"params_schema"`
}

type ActivePlugin struct {
	Metadata PluginMetadata
	Client   *plugin.Client
	Module   shared.Module
	Routes   map[string]map[RequestType]RouteEntry
	Schemas  map[string]FunctionSchema
}

type PluginDTO struct {
	Metadata PluginMetadata                        `json:"metadata"`
	Routes   map[string]map[RequestType]RouteEntry `json:"routes"`
	Schemas  map[string]FunctionSchema             `json:"schemas"`
}
