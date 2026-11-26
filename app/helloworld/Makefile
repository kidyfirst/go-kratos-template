GOPATH := $(shell go env GOPATH)
export PATH := $(HOME)/go/bin:$(GOPATH)/bin:/opt/homebrew/bin:$(PATH)

PROTOC_BIN := $(shell command -v protoc)
PROTOC_INC := $(abspath $(dir $(PROTOC_BIN))/../include)
VERSION := $(shell git describe --tags --always 2>/dev/null || echo "v1.0.0")

.PHONY: config
config:
	protoc --proto_path=. \
	       --proto_path=$(PROTOC_INC) \
	       --go_out=paths=source_relative:. \
	       internal/conf/conf.proto

.PHONY: wire
wire:
	cd cmd/helloworld && wire

.PHONY: build
build:
	mkdir -p bin/ && go build -ldflags "-X main.Version=$(VERSION)" -o ./bin/helloworld ./cmd/helloworld

.PHONY: run
run:
	go run ./cmd/helloworld -conf ./configs/config.yaml

.PHONY: test
test:
	go test -race -v ./...
