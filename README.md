# Hofao API - Technical Documentation

## 1. Overview
Hofao is an extensible API built with Go and the Gin framework. It features a dynamic plugin system based on gRPC (via `hashicorp/go-plugin`), allowing you to add new features without restarting the core application.

## 2. System Architecture

The architecture follows a "Host-Plugin" model where the host manages the lifecycle of external modules.

```mermaid
graph TD
    subgraph "Hofao Host (API)"
        Main[Main /cmd/api] --> App[App Engine]
        App --> Router[Gin Router]
        Router --> Middleware[Middleware Stack]
        Middleware --> Dispatcher[Plugin Dispatcher]
        App --> DB[(MySQL / GORM)]
    end

    subgraph "External Plugins (Addons)"
        Dispatcher -- "gRPC (Unix/TCP)" --> Plugin1[Ping Module]
        Dispatcher -- "gRPC (Unix/TCP)" --> Plugin2[Other Module]
    end

    subgraph "Shared Library"
        Contract[Module Interface / Proto]
    end

    Plugin1 -.-> Contract
    Plugin2 -.-> Contract
    Dispatcher -.-> Contract
```

## 3. Request Flow

The `Dispatcher` middleware intercepts incoming requests to determine if they should be handled by a loaded plugin.

```mermaid
sequenceDiagram
    participant Client
    participant Gin as Gin Router
    participant Dispatcher as Middleware Dispatcher
    participant PluginSvc as Plugin Service
    participant Plugin as External Process (gRPC)

    Client->>Gin: GET /api/v1/some-plugin-route
    Gin->>Dispatcher: Handle Request
    Dispatcher->>PluginSvc: GetRoute(Method, Path)
    PluginSvc-->>Dispatcher: Found (TargetFunc, ModuleInstance)
    
    Dispatcher->>Plugin: CallFunc(TargetFunc, params)
    Plugin-->>Dispatcher: Return JSON Result
    
    Dispatcher->>Client: 200 OK (JSON Response)
```

## 4. Key Components

### A. Core Engine (Host)
* **Initialization**: The application is configured via `app.New()`, which sets up the GORM database, hclog logger, and Gin router.
* **Plugin Manager**: The `plugin.Service` handles loading, storing, and resolving routes for active plugins.
* **Dispatcher Middleware**: It extracts query parameters and calls the plugin's `CallFunc` if a matching route is found.

### B. Shared Contract
Communication is governed by a Protobuf file defining the `Module` interface:
* `GetHandlerPattern`: Returns the list of routes (method, path, target function) exposed by the plugin.
* `CallFunc`: Executes a specific function within the plugin using JSON-formatted parameters.

### C. Security and Configuration
* **Authentication**: A middleware validates "Bearer" tokens using a constant-time comparison of a SHA-256 hash.
* **Configuration**: Parameters (Port, DSN, Secret) are loaded from a `.env` file or environment variables.

## 5. Plugin Structure

A plugin must implement the `Module` interface and use the following handshake configuration:
* **Magic Cookie Key**: `CORE_PLUGIN_HANDSHAKE`.
* **Magic Cookie Value**: `Hufao`.

Example of route definition in a plugin:
```go
func (s *PingService) GetHandlerPattern() []*shared.HandlerDefinitionProto {
    return []*shared.HandlerDefinitionProto{
        {
            Method: "GET",
            Path: "/pingModule",
            TargetFunc: "execute_ping",
        },
    }
}
```

## 6. API Endpoints

### System
* `GET /api/v1/ping`: Check API status.
* `GET /swagger/*any`: Interactive Swagger documentation.

### Plugin Management
* `POST /api/v1/plugin/`: Load a plugin binary from the `addons/` folder.
* `GET /api/v1/plugin/`: List metadata and routes for all loaded plugins.
* `DELETE /api/v1/plugin/`: Unload a specific plugin.

## 7. Build Instructions

Use the `Makefile` to manage the project lifecycle:
* `make proto`: Generate Go code from `.proto` files.
* `make build-modules`: Compile plugins located in the `modules/` directory.
* `make build-api`: Compile the host application.
* `make run`: Build and launch the entire platform.