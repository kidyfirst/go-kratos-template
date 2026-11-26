GOPATH:=$(shell go env GOPATH)
VERSION=$(shell git describe --tags --always 2>/dev/null || echo "v1.0.0")

.PHONY: config
config:
	protoc --proto_path=. \
	       --proto_path=/opt/homebrew/include \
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
	go test -v ./...
