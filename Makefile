BINARY_NAME=hofao_api
MODULES_DIR=addons
PROTO_SRC=shared/module.proto

ifeq ($(OS),Windows_NT)
    BINARY_EXT = .exe
    CLEAN = powershell -NoProfile -Command "Remove-Item -Force -ErrorAction SilentlyContinue $(BINARY_NAME)$(BINARY_EXT), $(MODULES_DIR)/*.exe; exit 0"
else
    BINARY_EXT =
    CLEAN = rm -f $(BINARY_NAME) $(MODULES_DIR)/*
endif

.PHONY: all proto build-modules build-api run dev test clean

all: proto build-modules build-api

proto:
	protoc --go_out=. --go-grpc_out=. $(PROTO_SRC)

dev:
	go run ./cmd/cli

build-modules:
	go build -o $(MODULES_DIR)/ping$(BINARY_EXT) ./modules/ping
	go build -o $(MODULES_DIR)/ping2$(BINARY_EXT) ./modules/ping2
	go build -o $(MODULES_DIR)/user$(BINARY_EXT) ./modules/user
	go build -o $(MODULES_DIR)/example$(BINARY_EXT) ./modules/example

build-api:
	go build -o $(BINARY_NAME)$(BINARY_EXT) ./cmd/api

run: all
	./$(BINARY_NAME)$(BINARY_EXT)

test:
	go test ./...

clean:
	$(CLEAN)
