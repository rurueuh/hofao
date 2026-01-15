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

Example of implementation

```mermaid
graph TB
    %% Nodes
    Client((Client Requests))

    subgraph Host_Process [Hofao Host - Main Process]
        direction TB
        A[API Gateway / Gin]
        B[Plugin Manager Service]
        C[Dispatcher Middleware]
        
        A --> C
        C --> B
    end

    %% Central Communication Point
    Bridge{{"gRPC Communication Bridge"}}

    subgraph Addon_1 [Plugin Ping - Process B]
        direction TB
        P1[gRPC Server 1]
        L1[Logic: Ping/Status]
    end

    subgraph Addon_2 [Plugin Auth - Process C]
        direction TB
        P2[gRPC Server 2]
        L2[Logic: User Auth]
    end

    subgraph Addon_N [Plugin Analytics - Process D]
        direction TB
        P3[gRPC Server 3]
        L3[Logic: Statistics]
    end

    %% Connections
    Client -- "HTTP Request" --> A

    B <== "Multiplexed Connections" ==> Bridge
    
    Bridge <== "/pingModule" ==> P1
    Bridge <== "/auth" ==> P2
    Bridge <== "/stats" ==> P3

    %% Styling - Strictly separated for compatibility
    classDef host fill:#1e272e,stroke:#0984e3,stroke-width:2px,color:#fff
    classDef plugin fill:#1e272e,stroke:#00b894,stroke-width:2px,color:#fff
    classDef bridge fill:#2f3542,stroke:#f1c40f,stroke-width:2px,color:#f1c40f
    
    class A,B,C host
    class P1,L1,P2,L2,P3,L3 plugin
    class Bridge bridge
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