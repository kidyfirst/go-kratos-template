//go:generate wire
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/atreus-go/app/helloworld/internal/conf"
	"github.com/atreus-go/atreus"
	"github.com/atreus-go/atreus/config"
	"github.com/atreus-go/atreus/log"
	agrpc "github.com/atreus-go/atreus/transport/grpc"
	ahttp "github.com/atreus-go/atreus/transport/http"
)

// Build-time injectable metadata: go build -ldflags "-X main.Version=x.y.z"
var (
	Name    = "helloworld"
	Version = "v1.0.0"

	flagConf string
)

func init() {
	flag.StringVar(&flagConf, "conf", "./configs/config.yaml", "config file or directory path, e.g. -conf ./configs/config.yaml")
}

func newApp(logger log.Logger, gs *agrpc.Server, hs *ahttp.Server) *atreus.App {
	hostname, _ := os.Hostname()
	helper := log.NewHelper(log.With(logger, "module", "helloworld/main"))

	return atreus.New(
		atreus.WithID(hostname),
		atreus.WithName(Name),
		atreus.WithVersion(Version),
		atreus.WithMetadata(map[string]string{"framework": "atreus"}),
		atreus.WithLogger(logger),
		atreus.WithStopTimeout(10*time.Second),
		atreus.WithServer(gs, hs),
		atreus.WithAfterStart(func(ctx context.Context) error {
			helper.WithContext(ctx).Infow("msg", "service started", "name", Name, "version", Version)
			return nil
		}),
	)
}

func run(confPath string) error {
	cfg, err := config.LoadFile(confPath)
	if err != nil {
		return fmt.Errorf("load config %q: %w", confPath, err)
	}
	defer cfg.Close()

	var bc conf.Bootstrap
	if err := cfg.Scan(&bc); err != nil {
		return fmt.Errorf("scan bootstrap config: %w", err)
	}

	hostname, _ := os.Hostname()
	logger := log.New(
		log.WithLevel(bc.GetLog().GetLevel()),
		log.WithFormat(bc.GetLog().GetFormat()),
		log.WithService(hostname, Name, Version),
	)
	log.SetLogger(logger)

	app, cleanup, err := wireApp(bc.Server, bc.Data, logger)
	if err != nil {
		return fmt.Errorf("wire app: %w", err)
	}
	defer cleanup()

	return app.Run()
}

func main() {
	flag.Parse()
	if err := run(flagConf); err != nil {
		_, _ = fmt.Fprintf(os.Stderr, "helloworld exited with error: %v\n", err)
		os.Exit(1)
	}
}
