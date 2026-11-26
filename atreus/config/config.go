package config

import (
	"github.com/go-kratos/kratos/v2/config"
	"github.com/go-kratos/kratos/v2/config/file"
)

type Config struct {
	c config.Config
}

func LoadFile(path string) (*Config, error) {
	c := config.New(
		config.WithSource(
			file.NewSource(path),
		),
	)
	if err := c.Load(); err != nil {
		return nil, err
	}
	return &Config{c: c}, nil
}

func (c *Config) Scan(v interface{}) error {
	return c.c.Scan(v)
}

func (c *Config) Value(key string) config.Value {
	return c.c.Value(key)
}

func (c *Config) Watch(key string, o config.Observer) error {
	return c.c.Watch(key, o)
}

func (c *Config) Close() error {
	return c.c.Close()
}
