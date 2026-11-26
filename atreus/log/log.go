// Package log provides structured, context-aware logging with OpenTelemetry
// trace correlation and configurable console/JSON output formats.
package log

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"
	"sync"
	"sync/atomic"

	klog "github.com/go-kratos/kratos/v2/log"
	"github.com/go-kratos/kratos/v2/middleware/tracing"
)

// Type aliases for ergonomic usage without importing kratos/v2/log directly.
type (
	Logger = klog.Logger
	Helper = klog.Helper
	Level  = klog.Level
	Valuer = klog.Valuer
)

const (
	FormatConsole = "console"
	FormatJSON    = "json"

	LevelDebug = klog.LevelDebug
	LevelInfo  = klog.LevelInfo
	LevelWarn  = klog.LevelWarn
	LevelError = klog.LevelError
	LevelFatal = klog.LevelFatal
)

type loggerHolder struct {
	logger klog.Logger
}

var defaultHolder atomic.Value

func init() {
	defaultHolder.Store(loggerHolder{
		logger: New(),
	})
}

// Option configures a structured Logger.
type Option func(*options)

type options struct {
	out            io.Writer
	level          string
	format         string
	serviceID      string
	serviceName    string
	serviceVersion string
}

// WithOutput sets the destination writer (defaults to os.Stdout).
func WithOutput(w io.Writer) Option {
	return func(o *options) {
		if w != nil {
			o.out = w
		}
	}
}

// WithLevel sets the minimum log level ("debug", "info", "warn", "error", "fatal").
func WithLevel(level string) Option {
	return func(o *options) { o.level = level }
}

// WithFormat selects output encoding ("console" or "json").
func WithFormat(format string) Option {
	return func(o *options) { o.format = strings.ToLower(strings.TrimSpace(format)) }
}

// WithService attaches static service identity fields to every log entry.
func WithService(id, name, version string) Option {
	return func(o *options) {
		o.serviceID = id
		o.serviceName = name
		o.serviceVersion = version
	}
}

// New builds a structured Logger enriched with timestamp, caller, service metadata,
// and automatic OpenTelemetry trace_id / span_id extraction.
func New(opts ...Option) klog.Logger {
	o := &options{
		out:    os.Stdout,
		level:  "info",
		format: FormatConsole,
	}
	for _, opt := range opts {
		if opt != nil {
			opt(o)
		}
	}

	var base klog.Logger
	if o.format == FormatJSON {
		base = NewJSONLogger(o.out)
	} else {
		base = klog.NewStdLogger(o.out)
	}

	kvs := []any{
		"ts", klog.DefaultTimestamp,
		"caller", klog.DefaultCaller,
		"trace.id", tracing.TraceID(),
		"span.id", tracing.SpanID(),
	}
	if o.serviceID != "" {
		kvs = append(kvs, "service.id", o.serviceID)
	}
	if o.serviceName != "" {
		kvs = append(kvs, "service.name", o.serviceName)
	}
	if o.serviceVersion != "" {
		kvs = append(kvs, "service.version", o.serviceVersion)
	}

	withFields := klog.With(base, kvs...)
	return klog.NewFilter(withFields, klog.FilterLevel(klog.ParseLevel(o.level)))
}

// jsonLogger writes newline-delimited JSON objects safely across concurrent goroutines.
type jsonLogger struct {
	mu  sync.Mutex
	out io.Writer
}

// NewJSONLogger returns a thread-safe NDJSON klog.Logger writing to w.
func NewJSONLogger(w io.Writer) klog.Logger {
	if w == nil {
		w = os.Stdout
	}
	return &jsonLogger{out: w}
}

func (l *jsonLogger) Log(level klog.Level, keyvals ...any) error {
	fields := make(map[string]any, len(keyvals)/2+1)
	fields[klog.LevelKey] = level.String()
	for i := 0; i < len(keyvals); i += 2 {
		key := fmt.Sprint(keyvals[i])
		var val any = "(MISSING)"
		if i+1 < len(keyvals) {
			val = normalizeJSONValue(keyvals[i+1])
		}
		// Skip empty trace/span IDs to keep logs concise when tracing is inactive.
		if (key == "trace.id" || key == "span.id") && val == "" {
			continue
		}
		fields[key] = val
	}

	data, err := json.Marshal(fields)
	if err != nil {
		return err
	}
	data = append(data, '\n')

	l.mu.Lock()
	defer l.mu.Unlock()
	_, err = l.out.Write(data)
	return err
}

func normalizeJSONValue(v any) any {
	switch val := v.(type) {
	case error:
		return val.Error()
	case fmt.Stringer:
		return val.String()
	default:
		return v
	}
}

// DefaultLogger returns the process-wide thread-safe default Logger.
func DefaultLogger() klog.Logger {
	return defaultHolder.Load().(loggerHolder).logger
}

// SetLogger atomically replaces the process-wide default Logger.
func SetLogger(l klog.Logger) {
	if l == nil {
		return
	}
	defaultHolder.Store(loggerHolder{logger: l})
}

// NewHelper creates a Kratos log.Helper around logger.
func NewHelper(logger klog.Logger) *klog.Helper {
	if logger == nil {
		logger = DefaultLogger()
	}
	return klog.NewHelper(logger)
}

// With attaches static key-value pairs onto logger.
func With(logger klog.Logger, kv ...any) klog.Logger {
	if logger == nil {
		logger = DefaultLogger()
	}
	return klog.With(logger, kv...)
}

// ContextLogger returns a context-bound Helper that automatically populates trace Valuers.
func ContextLogger(ctx context.Context, logger klog.Logger) *klog.Helper {
	return NewHelper(logger).WithContext(ctx)
}
