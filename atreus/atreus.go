// Package atreus provides an enterprise microservice application lifecycle
// wrapper built on top of go-kratos/kratos/v2.
package atreus

import (
	"context"
	"maps"
	"os"
	"time"

	"github.com/go-kratos/kratos/v2"
	"github.com/go-kratos/kratos/v2/log"
	"github.com/go-kratos/kratos/v2/registry"
	"github.com/go-kratos/kratos/v2/transport"
)

// AppInfo exposes immutable metadata of a running application instance.
type AppInfo interface {
	ID() string
	Name() string
	Version() string
	Metadata() map[string]string
	Endpoint() []string
}

// HookFunc is a lifecycle callback executed during startup or shutdown.
type HookFunc func(context.Context) error

// Option configures an Atreus App.
type Option func(*options)

type options struct {
	id          string
	name        string
	version     string
	metadata    map[string]string
	logger      log.Logger
	servers     []transport.Server
	registrar   registry.Registrar
	signals     []os.Signal
	stopTimeout time.Duration
	beforeStart []HookFunc
	afterStart  []HookFunc
	beforeStop  []HookFunc
	afterStop   []HookFunc
}

// WithID sets the unique service instance identifier.
func WithID(id string) Option {
	return func(o *options) { o.id = id }
}

// WithName sets the logical service name.
func WithName(name string) Option {
	return func(o *options) { o.name = name }
}

// WithVersion sets the semantic or build version of the service.
func WithVersion(version string) Option {
	return func(o *options) { o.version = version }
}

// WithMetadata attaches key-value metadata cloned defensively.
func WithMetadata(md map[string]string) Option {
	return func(o *options) { o.metadata = maps.Clone(md) }
}

// WithLogger sets the root structured logger for the application.
func WithLogger(logger log.Logger) Option {
	return func(o *options) { o.logger = logger }
}

// WithServer appends one or more transport servers (HTTP, gRPC, etc.) to the application.
func WithServer(srv ...transport.Server) Option {
	return func(o *options) {
		for _, s := range srv {
			if s != nil {
				o.servers = append(o.servers, s)
			}
		}
	}
}

// WithRegistrar configures service discovery registration.
func WithRegistrar(r registry.Registrar) Option {
	return func(o *options) { o.registrar = r }
}

// WithSignal overrides OS signals trapped for graceful shutdown.
func WithSignal(sigs ...os.Signal) Option {
	return func(o *options) { o.signals = append([]os.Signal(nil), sigs...) }
}

// WithStopTimeout configures the maximum duration allowed for graceful shutdown.
func WithStopTimeout(d time.Duration) Option {
	return func(o *options) { o.stopTimeout = d }
}

// WithBeforeStart registers hooks executed before transport servers start.
func WithBeforeStart(fn ...HookFunc) Option {
	return func(o *options) { o.beforeStart = append(o.beforeStart, fn...) }
}

// WithAfterStart registers hooks executed after transport servers have started.
func WithAfterStart(fn ...HookFunc) Option {
	return func(o *options) { o.afterStart = append(o.afterStart, fn...) }
}

// WithBeforeStop registers hooks executed before transport servers stop.
func WithBeforeStop(fn ...HookFunc) Option {
	return func(o *options) { o.beforeStop = append(o.beforeStop, fn...) }
}

// WithAfterStop registers hooks executed after transport servers have stopped.
func WithAfterStop(fn ...HookFunc) Option {
	return func(o *options) { o.afterStop = append(o.afterStop, fn...) }
}

// App manages the lifecycle of transport servers, service registration, and OS signals.
type App struct {
	kapp *kratos.App
}

// New constructs a new App with the supplied options.
func New(opts ...Option) *App {
	o := &options{}
	for _, opt := range opts {
		if opt != nil {
			opt(o)
		}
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
	if o.stopTimeout > 0 {
		kopts = append(kopts, kratos.StopTimeout(o.stopTimeout))
	}
	for _, fn := range o.beforeStart {
		kopts = append(kopts, kratos.BeforeStart(fn))
	}
	for _, fn := range o.afterStart {
		kopts = append(kopts, kratos.AfterStart(fn))
	}
	for _, fn := range o.beforeStop {
		kopts = append(kopts, kratos.BeforeStop(fn))
	}
	for _, fn := range o.afterStop {
		kopts = append(kopts, kratos.AfterStop(fn))
	}

	return &App{kapp: kratos.New(kopts...)}
}

// ID returns the application instance ID.
func (a *App) ID() string { return a.kapp.ID() }

// Name returns the application service name.
func (a *App) Name() string { return a.kapp.Name() }

// Version returns the application version.
func (a *App) Version() string { return a.kapp.Version() }

// Metadata returns the application key-value metadata.
func (a *App) Metadata() map[string]string { return a.kapp.Metadata() }

// Endpoint returns the advertised transport endpoints.
func (a *App) Endpoint() []string { return a.kapp.Endpoint() }

// Run starts all registered servers and blocks until a shutdown signal is received.
func (a *App) Run() error { return a.kapp.Run() }

// Stop initiates a graceful shutdown of the application.
func (a *App) Stop() error { return a.kapp.Stop() }

// FromContext extracts AppInfo from a server request context if available.
func FromContext(ctx context.Context) (AppInfo, bool) {
	return kratos.FromContext(ctx)
}
