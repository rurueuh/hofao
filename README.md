# Hofao API

Go API (Gin + GORM/MySQL) where features are added as plugins. Each plugin is a separate binary started with [hashicorp/go-plugin](https://github.com/hashicorp/go-plugin) and talks to the API over gRPC, so you can load / unload them while the API is running.

```mermaid
graph LR
    Client -- HTTP --> API[Hofao API]
    API -- gRPC --> ping[ping plugin]
    API -- gRPC --> user[user plugin]
```

When a request comes in, the `Dispatcher` middleware checks if a loaded plugin registered that method + path. If yes it validates the params with the plugin schema and calls the plugin, if not the request goes to the normal Gin routes.

## Requirements

- Go 1.24+
- protoc + `protoc-gen-go` and `protoc-gen-go-grpc` (only if you change `shared/module.proto`)
- MySQL

## Setup

```sh
cp .env.sample .env
```

- `PORT` port of the API (default 8080)
- `DB_DSN` MySQL connection string
- `AUTH_TOKEN` token needed to call `/api/v1/plugin/` (the API won't start without it)

Then:

```sh
make run
```

This generates the proto, builds the plugins into `addons/`, builds the API and starts it.

Other make rules:

- `make proto` regenerate code from `shared/module.proto`
- `make build-modules` build the plugins in `addons/`
- `make build-api` build the API only
- `make test` run the tests
- `make dev` start the dev CLI (see below)
- `make clean`

## Try it

```sh
TOKEN="my-super-secret-token"   # same as AUTH_TOKEN in .env

# load the ping plugin (name = binary name in addons/)
curl -X POST -H "Authorization: Bearer $TOKEN" -d module=ping http://localhost:8080/api/v1/plugin/

# call it
curl http://localhost:8080/plugins/ping

# list loaded plugins
curl -H "Authorization: Bearer $TOKEN" http://localhost:8080/api/v1/plugin/

# unload it
curl -X DELETE -H "Authorization: Bearer $TOKEN" -d module=ping http://localhost:8080/api/v1/plugin/
```

The plugin routes are not behind the token and not prefixed with `/api/v1`, they are used as the plugin declares them. The included plugins use `/plugins/...`:

- `ping` `GET /plugins/ping`
- `ping2` `GET /plugins/ping2`
- `user` `POST /plugins/user/connect` (form `username`, `password`, optional `remember_me`)
- `example` `POST /plugins/example/connect`, same as `user`, meant to be copied

Errors always come back like this:

```json
{ "type": "Validation", "message": "bad parameters", "details": ["..."] }
```

Loaded plugins are saved in the database and loaded again when the API restarts.

## Endpoints

- `GET /api/v1/ping` health check
- `POST /api/v1/plugin/` load a plugin (`module` form field, token needed)
- `DELETE /api/v1/plugin/` unload a plugin (`module` form field, token needed)
- `GET /api/v1/plugin/` list loaded plugins and their routes (token needed)
- `GET /swagger/index.html` swagger

To regenerate the swagger docs:

```sh
go run github.com/swaggo/swag/cmd/swag@v1.16.6 init -d ./cmd/api,./internal,./pkg/apperrors -g main.go -o docs
```

## Writing a plugin

Easiest is to copy `modules/example` or `modules/ping`.

A plugin implements `shared.Module`:

```go
type Module interface {
	GetHandlerPattern() []*HandlerDefinitionProto
	GetFunctionSchemas() []*FunctionSchemaDefinition
	CallFunc(ctx context.Context, funcName string, queryParams, formData map[string]any) (map[string]any, int, error)
}
```

- `GetHandlerPattern` returns the routes (method, path, function name)
- `GetFunctionSchemas` returns a JSON schema per function, used to check the params before calling the plugin
- `CallFunc` does the work and returns the JSON body + HTTP status

Example route from the ping plugin:

```go
func (s *PingService) GetHandlerPattern() []*shared.HandlerDefinitionProto {
	return []*shared.HandlerDefinitionProto{
		{
			Method:     "GET",
			Path:       "/plugins/ping",
			TargetFunc: "execute_ping",
		},
	}
}
```

And the main:

```go
func main() {
	plugin.Serve(&plugin.ServeConfig{
		HandshakeConfig: shared.HandshakeConfig,
		Plugins: map[string]plugin.Plugin{
			"module": &shared.ModulePlugin{Impl: &PingService{}},
		},
		GRPCServer: plugin.DefaultGRPCServer,
	})
}
```

Build it into `addons/` (with `.exe` on Windows), add it to `build-modules` in the Makefile if you want, and load it with the API.

## Dev CLI

`make dev` opens a small terminal UI to pick a plugin `main.go`. Press `r` and it builds it to `addons/devPlugin`, unloads the old one and loads the new one on the running API. Useful to test a plugin without restarting everything. It reads `PORT` and `AUTH_TOKEN` from `.env` like the API.
