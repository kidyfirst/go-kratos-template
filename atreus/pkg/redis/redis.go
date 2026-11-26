// Package redis provides a pooled go-redis v9 client builder with optional startup ping.
package redis

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
)

// ErrInvalidConfig is returned when Redis configuration is nil or missing Addr.
var ErrInvalidConfig = errors.New("atreus/redis: nil config or empty address")

// Config defines connection and timeout parameters for a Redis client.
type Config struct {
	Addr         string
	Password     string
	DB           int
	PoolSize     int
	MinIdleConns int
	DialTimeout  time.Duration
	ReadTimeout  time.Duration
	WriteTimeout time.Duration
	PingOnStart  bool
}

// NewClient constructs a *redis.Client with sensible timeout defaults and a cleanup closure.
func NewClient(c *Config) (*redis.Client, func(), error) {
	if c == nil || strings.TrimSpace(c.Addr) == "" {
		return nil, nil, ErrInvalidConfig
	}

	dialTimeout := c.DialTimeout
	if dialTimeout <= 0 {
		dialTimeout = 2 * time.Second
	}
	readTimeout := c.ReadTimeout
	if readTimeout <= 0 {
		readTimeout = 500 * time.Millisecond
	}
	writeTimeout := c.WriteTimeout
	if writeTimeout <= 0 {
		writeTimeout = 500 * time.Millisecond
	}

	rdb := redis.NewClient(&redis.Options{
		Addr:         c.Addr,
		Password:     c.Password,
		DB:           c.DB,
		PoolSize:     c.PoolSize,
		MinIdleConns: c.MinIdleConns,
		DialTimeout:  dialTimeout,
		ReadTimeout:  readTimeout,
		WriteTimeout: writeTimeout,
	})

	if c.PingOnStart {
		ctx, cancel := context.WithTimeout(context.Background(), dialTimeout)
		defer cancel()
		if err := rdb.Ping(ctx).Err(); err != nil {
			_ = rdb.Close()
			return nil, nil, fmt.Errorf("atreus/redis: ping failed: %w", err)
		}
	}

	cleanup := func() {
		_ = rdb.Close()
	}
	return rdb, cleanup, nil
}
