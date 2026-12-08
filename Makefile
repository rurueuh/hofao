BINARY_NAME=hofao_api
MODULES_DIR=addons
PROTO_SRC=shared/module.proto

ifeq ($(OS),Windows_NT)
    RM = del /Q
    MKDIR = if not exist $(MODULES_DIR) mkdir $(MODULES_DIR)
    BINARY_EXT = .exe
else
    RM = rm -f
    MKDIR = mkdir -p $(MODULES_DIR)
    BINARY_EXT =
endif

.PHONY: all proto build-modules build-api run clean

all: proto build-modules build-api

proto:
	protoc --go_out=. --go-grpc_out=. $(PROTO_SRC)

dev:
	go run ./cmd/cli/main.go

build-modules:
	$(MKDIR)
	go build -o $(MODULES_DIR)/ping$(BINARY_EXT) ./modules/ping
	go build -o $(MODULES_DIR)/ping2$(BINARY_EXT) ./modules/ping2
	go build -o $(MODULES_DIR)/user$(BINARY_EXT) ./modules/user
	go build -o $(MODULES_DIR)/example$(BINARY_EXT) ./modules/example

build-api:
	go build -o $(BINARY_NAME)$(BINARY_EXT) cmd/api/main.go

run: all
	./$(BINARY_NAME)$(BINARY_EXT)

test:
	go test ./...

clean:
	$(RM) $(BINARY_NAME)$(BINARY_EXT)
	$(RM) $(MODULES_DIR)\*$(BINARY_EXT) 2>nul || true