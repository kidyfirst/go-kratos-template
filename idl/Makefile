GOPATH := $(shell go env GOPATH)
export PATH := $(HOME)/go/bin:$(GOPATH)/bin:/opt/homebrew/bin:$(PATH)

PROTOC_BIN := $(shell command -v protoc)
PROTOC_INC := $(abspath $(dir $(PROTOC_BIN))/../include)
PROTO_FILES := $(shell find . -name "*.proto" -not -path "./third_party/*")

.PHONY: init
init:
	go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
	go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
	go install github.com/go-kratos/kratos/cmd/protoc-gen-go-http/v2@latest
	go install github.com/go-kratos/kratos/cmd/protoc-gen-go-errors/v2@latest
	go install github.com/envoyproxy/protoc-gen-validate@latest
	go install github.com/google/gnostic/cmd/protoc-gen-openapi@latest

.PHONY: api
api:
	protoc --proto_path=. \
	       --proto_path=./third_party \
	       --proto_path=$(PROTOC_INC) \
	       --go_out=paths=source_relative:. \
	       --go-http_out=paths=source_relative:. \
	       --go-grpc_out=paths=source_relative:. \
	       --go-errors_out=paths=source_relative:. \
	       --validate_out=paths=source_relative,lang=go:. \
	       --openapi_out=fq_schema_naming=true,default_response=false:. \
	       $(PROTO_FILES)

.PHONY: tidy
tidy:
	go mod tidy
