GOPATH:=$(shell go env GOPATH)
VERSION=$(shell git describe --tags --always 2>/dev/null || echo "v1.0.0")

.PHONY: init
# init dev tools
init:
	go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
	go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
	go install github.com/go-kratos/kratos/cmd/protoc-gen-go-http/v2@latest
	go install github.com/go-kratos/kratos/cmd/protoc-gen-go-errors/v2@latest
	go install github.com/envoyproxy/protoc-gen-validate@latest
	go install github.com/google/wire/cmd/wire@latest

.PHONY: api
# generate protobuf contracts in idl module
api:
	cd idl && $(MAKE) api

.PHONY: config
# generate config proto for microservices
config:
	cd app/helloworld && $(MAKE) config

.PHONY: wire
# generate wire code
wire:
	cd app/helloworld && $(MAKE) wire

.PHONY: build
# build all services
build:
	cd app/helloworld && $(MAKE) build

.PHONY: test
# run all tests across modules
test:
	go test ./app/helloworld/... ./atreus/... ./idl/...

.PHONY: run
# run helloworld service
run:
	cd app/helloworld && go run ./cmd/helloworld -conf ./configs/config.yaml

.PHONY: all
all:
	$(MAKE) api
	$(MAKE) config
	$(MAKE) wire
	$(MAKE) build
	$(MAKE) test

help:
	@echo "Available commands:"
	@echo "  make init    - Install required code-gen tools"
	@echo "  make api     - Compile proto IDL files"
	@echo "  make config  - Compile internal config proto"
	@echo "  make wire    - Run Wire dependency injection"
	@echo "  make build   - Build helloworld microservice"
	@echo "  make test    - Run workspace unit tests"
	@echo "  make run     - Run helloworld service"
	@echo "  make all     - Generate and build everything"
