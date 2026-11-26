//go:build wireinject

package main

import (
	"github.com/atreus-go/app/helloworld/internal/biz"
	"github.com/atreus-go/app/helloworld/internal/conf"
	"github.com/atreus-go/app/helloworld/internal/data"
	"github.com/atreus-go/app/helloworld/internal/server"
	"github.com/atreus-go/app/helloworld/internal/service"
	"github.com/atreus-go/atreus"
	"github.com/atreus-go/atreus/log"
	"github.com/google/wire"
)

// wireApp builds the dependency graph for the helloworld microservice.
func wireApp(*conf.Server, *conf.Data, log.Logger) (*atreus.App, func(), error) {
	panic(wire.Build(server.ProviderSet, data.ProviderSet, biz.ProviderSet, service.ProviderSet, newApp))
}
