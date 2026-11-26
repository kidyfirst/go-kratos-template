package atreus

import (
	"os"

	"github.com/go-kratos/kratos/v2"
	"github.com/go-kratos/kratos/v2/log"
	"github.com/go-kratos/kratos/v2/registry"
	"github.com/go-kratos/kratos/v2/transport"
)

type Option func(*options)

type options struct {
	id        string
	name      string
	version   string
	metadata  map[string]string
	logger    log.Logger
	servers   []transport.Server
	registrar registry.Registrar
	signals   []os.Signal
}

func WithID(id string) Option {
	return func(o *options) { o.id = id }
}

func WithName(name string) Option {
	return func(o *options) { o.name = name }
}

func WithVersion(version string) Option {
	return func(o *options) { o.version = version }
}

func WithMetadata(md map[string]string) Option {
	return func(o *options) { o.metadata = md }
}

func WithLogger(logger log.Logger) Option {
	return func(o *options) { o.logger = logger }
}

func WithServer(srv ...transport.Server) Option {
	return func(o *options) { o.servers = srv }
}

func WithRegistrar(r registry.Registrar) Option {
	return func(o *options) { o.registrar = r }
}

func WithSignal(sigs ...os.Signal) Option {
	return func(o *options) { o.signals = sigs }
}

type App struct {
	kapp *kratos.App
}

func New(opts ...Option) *App {
	o := &options{}
	for _, opt := range opts {
		opt(o)
	}

	var kopts []kratos.Option
	if o.id != "" {
		kopts = append(kopts, kratos.ID(o.id))
	}
	if o.name != "" {
		kopts = append(kopts, kratos.Name(o.name))
	}
	if o.version != "" {
		kopts = append(kopts, kratos.Version(o.version))
	}
	if o.metadata != nil {
		kopts = append(kopts, kratos.Metadata(o.metadata))
	}
	if o.logger != nil {
		kopts = append(kopts, kratos.Logger(o.logger))
	}
	if len(o.servers) > 0 {
		kopts = append(kopts, kratos.Server(o.servers...))
	}
	if o.registrar != nil {
		kopts = append(kopts, kratos.Registrar(o.registrar))
	}
	if len(o.signals) > 0 {
		kopts = append(kopts, kratos.Signal(o.signals...))
	}

	return &App{
		kapp: kratos.New(kopts...),
	}
}

func (a *App) Run() error {
	return a.kapp.Run()
}

func (a *App) Stop() error {
	return a.kapp.Stop()
}

func (a *App) Endpoint() []string {
	return a.kapp.Endpoint()
}
