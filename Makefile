# Prevent stale shell GOROOT overrides (e.g. goenv vs Homebrew Go) from causing compiler version mismatches.
unexport GOROOT
GOPATH := $(shell go env GOPATH)
export PATH := $(HOME)/go/bin:$(GOPATH)/bin:/opt/homebrew/bin:$(PATH)

VERSION := $(shell git describe --tags --always 2>/dev/null || echo "v1.0.0")

.PHONY: init
# Install code generation CLI plugins
init:
	go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
	go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
	go install github.com/go-kratos/kratos/cmd/protoc-gen-go-http/v2@latest
	go install github.com/go-kratos/kratos/cmd/protoc-gen-go-errors/v2@latest
	go install github.com/envoyproxy/protoc-gen-validate@latest
	go install github.com/google/gnostic/cmd/protoc-gen-openapi@latest
	go install github.com/google/wire/cmd/wire@latest

.PHONY: api
# Compile IDL protobuf contracts & OpenAPI v3 specification
api:
	$(MAKE) -C idl api

.PHONY: config
# Compile internal bootstrap configuration protobufs
config:
	$(MAKE) -C app/helloworld config

.PHONY: wire
# Generate compile-time dependency injection graph via Google Wire
wire:
	$(MAKE) -C app/helloworld wire

.PHONY: tidy
# Synchronize go.mod / go.sum across all workspace modules
tidy:
	cd idl && go mod tidy
	cd atreus && go mod tidy
	cd app/helloworld && go mod tidy

.PHONY: build
# Build all microservice binaries
build:
	$(MAKE) -C app/helloworld build

.PHONY: test
# Run unit tests with race detector across all modules in workspace
test:
	go test -race ./atreus/... ./idl/... ./app/helloworld/...

.PHONY: vet
# Run static analysis across all modules
vet:
	go vet ./atreus/... ./idl/... ./app/helloworld/...

.PHONY: run
# Start the helloworld microservice locally
run:
	cd app/helloworld && go run ./cmd/helloworld -conf ./configs/config.yaml

.PHONY: all
# Regenerate contracts, configs, DI graph, build binaries, and run all checks
all: api config wire vet build test

.PHONY: help
help:
	@echo "Usage: make [target]"
	@echo ""
	@echo "Targets:"
	@echo "  init    Install protoc & wire code generation plugins"
	@echo "  api     Compile IDL protobufs & OpenAPI v3 spec"
	@echo "  config  Compile internal service config protobufs"
	@echo "  wire    Regenerate Google Wire dependency injection code"
	@echo "  tidy    Run go mod tidy across idl, atreus, and app/*"
	@echo "  vet     Run go vet across all workspace modules"
	@echo "  test    Run unit tests (-race) across all workspace modules"
	@echo "  build   Build microservice binaries into app/*/bin/"
	@echo "  run     Run helloworld service locally (HTTP :8000, gRPC :9000)"
	@echo "  all     Execute api -> config -> wire -> vet -> build -> test"

.DEFAULT_GOAL := help
