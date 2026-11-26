// Package config wraps Kratos configuration loading with file and environment
// variable sources.
package config

import (
	"errors"
	"strings"

	kconfig "github.com/go-kratos/kratos/v2/config"
	"github.com/go-kratos/kratos/v2/config/env"
	"github.com/go-kratos/kratos/v2/config/file"
)

// ErrEmptyPath indicates that no configuration path or custom source was supplied.
var ErrEmptyPath = errors.New("atreus/config: configuration path and sources are both empty")

// Source aliases kratos config.Source so callers do not need to import kratos directly.
type Source = kconfig.Source

// Observer aliases kratos config.Observer for dynamic configuration watches.
type Observer = kconfig.Observer

// Value aliases kratos config.Value.
type Value = kconfig.Value

// Option customizes configuration loading.
type Option func(*options)

type options struct {
	envPrefixes []string
	sources     []kconfig.Source
}

// WithEnvPrefix enables environment variable overrides matching the given prefixes
// (for example, "ATREUS_" or "APP_").
func WithEnvPrefix(prefixes ...string) Option {
	return func(o *options) {
		for _, p := range prefixes {
			if trimmed := strings.TrimSpace(p); trimmed != "" {
				o.envPrefixes = append(o.envPrefixes, trimmed)
			}
		}
	}
}

// WithSources appends additional configuration sources (e.g. Apollo, Nacos, Etcd).
func WithSources(sources ...kconfig.Source) Option {
	return func(o *options) {
		for _, s := range sources {
			if s != nil {
				o.sources = append(o.sources, s)
			}
		}
	}
}

// Config wraps a loaded Kratos configuration instance.
type Config struct {
	c kconfig.Config
}

// Load initializes and loads configuration from an optional file path plus any
// configured environment prefixes and extra sources.
func Load(path string, opts ...Option) (*Config, error) {
	o := &options{}
	for _, opt := range opts {
		if opt != nil {
			opt(o)
		}
	}

	var sources []kconfig.Source
	if strings.TrimSpace(path) != "" {
		sources = append(sources, file.NewSource(path))
	}
	if len(o.envPrefixes) > 0 {
		sources = append(sources, env.NewSource(o.envPrefixes...))
	}
	sources = append(sources, o.sources...)

	if len(sources) == 0 {
		return nil, ErrEmptyPath
	}

	c := kconfig.New(kconfig.WithSource(sources...))
	if err := c.Load(); err != nil {
		_ = c.Close()
		return nil, err
	}
	return &Config{c: c}, nil
}

// LoadFile loads configuration from a local file path and applies "ATREUS_" env overrides.
func LoadFile(path string) (*Config, error) {
	return Load(path, WithEnvPrefix("ATREUS_"))
}

// Scan unmarshals the merged configuration into target struct or protobuf message v.
func (c *Config) Scan(v any) error {
	return c.c.Scan(v)
}

// Value retrieves a configuration value by dotted key path.
func (c *Config) Value(key string) Value {
	return c.c.Value(key)
}

// Watch registers an observer for dynamic changes on key.
func (c *Config) Watch(key string, o Observer) error {
	return c.c.Watch(key, o)
}

// Close releases watchers and underlying source resources safely.
func (c *Config) Close() error {
	if c == nil || c.c == nil {
		return nil
	}
	return c.c.Close()
}
