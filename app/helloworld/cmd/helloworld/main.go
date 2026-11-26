package main

import (
	"flag"
	"os"

	"github.com/atreus-go/app/helloworld/internal/conf"
	"github.com/atreus-go/atreus"
	"github.com/atreus-go/atreus/config"
	"github.com/atreus-go/atreus/log"
	klog "github.com/go-kratos/kratos/v2/log"
	kgrpc "github.com/go-kratos/kratos/v2/transport/grpc"
	khttp "github.com/go-kratos/kratos/v2/transport/http"
)

// go build -ldflags "-X main.Version=x.y.z"
var (
	// Name is the name of the compiled software.
	Name string = "helloworld"
	// Version is the version of the compiled software.
	Version string = "v1.0.0"
	// flagconf is the config flag.
	flagconf string

	id, _ = os.Hostname()
)

func init() {
	flag.StringVar(&flagconf, "conf", "../../configs/config.yaml", "config path, eg: -conf config.yaml")
}

func newApp(logger klog.Logger, gs *kgrpc.Server, hs *khttp.Server) *atreus.App {
	return atreus.New(
		atreus.WithID(id),
		atreus.WithName(Name),
		atreus.WithVersion(Version),
		atreus.WithMetadata(map[string]string{}),
		atreus.WithLogger(logger),
		atreus.WithServer(
			gs,
			hs,
		),
	)
}

func main() {
	flag.Parse()
	logger := log.DefaultLogger()

	c, err := config.LoadFile(flagconf)
	if err != nil {
		panic(err)
	}
	defer c.Close()

	var bc conf.Bootstrap
	if err := c.Scan(&bc); err != nil {
		panic(err)
	}

	app, cleanup, err := wireApp(bc.Server, bc.Data, logger)
	if err != nil {
		panic(err)
	}
	defer cleanup()

	// start and wait for stop signal
	if err := app.Run(); err != nil {
		panic(err)
	}
}
