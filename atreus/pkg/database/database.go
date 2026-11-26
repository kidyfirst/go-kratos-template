// Package database provides a GORM connection pool builder bridged with
// Kratos structured logging and slow-query detection.
package database

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/atreus-go/atreus/log"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"
)

// ErrInvalidConfig is returned when database configuration is nil or missing DSN.
var ErrInvalidConfig = errors.New("atreus/database: nil config or empty DSN source")

// Config defines connection pool and observability settings for GORM.
type Config struct {
	Driver          string
	Source          string
	MaxIdleConns    int
	MaxOpenConns    int
	ConnMaxLifetime time.Duration
	ConnMaxIdleTime time.Duration
	SlowThreshold   time.Duration
	PingTimeout     time.Duration
	Logger          log.Logger
}

// NewGORM opens a pooled GORM database handle and returns a deterministic cleanup closure.
func NewGORM(c *Config) (*gorm.DB, func(), error) {
	if c == nil || strings.TrimSpace(c.Source) == "" {
		return nil, nil, ErrInvalidConfig
	}

	slowThreshold := c.SlowThreshold
	if slowThreshold <= 0 {
		slowThreshold = 200 * time.Millisecond
	}
	l := c.Logger
	if l == nil {
		l = log.DefaultLogger()
	}

	db, err := gorm.Open(mysql.Open(c.Source), &gorm.Config{
		Logger: &kratosGormLogger{
			helper:        log.NewHelper(log.With(l, "module", "atreus/database/gorm")),
			slowThreshold: slowThreshold,
			level:         gormlogger.Warn,
		},
	})
	if err != nil {
		return nil, nil, err
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, nil, err
	}

	maxIdle := c.MaxIdleConns
	if maxIdle <= 0 {
		maxIdle = 10
	}
	maxOpen := c.MaxOpenConns
	if maxOpen <= 0 {
		maxOpen = 100
	}
	sqlDB.SetMaxIdleConns(maxIdle)
	sqlDB.SetMaxOpenConns(maxOpen)
	if c.ConnMaxLifetime > 0 {
		sqlDB.SetConnMaxLifetime(c.ConnMaxLifetime)
	}
	if c.ConnMaxIdleTime > 0 {
		sqlDB.SetConnMaxIdleTime(c.ConnMaxIdleTime)
	}

	if c.PingTimeout > 0 {
		ctx, cancel := context.WithTimeout(context.Background(), c.PingTimeout)
		defer cancel()
		if err := sqlDB.PingContext(ctx); err != nil {
			_ = sqlDB.Close()
			return nil, nil, fmt.Errorf("atreus/database: ping failed: %w", err)
		}
	}

	cleanup := func() {
		_ = sqlDB.Close()
	}
	return db, cleanup, nil
}

// kratosGormLogger bridges gorm/logger.Interface onto Kratos context-aware structured logs.
type kratosGormLogger struct {
	helper        *log.Helper
	slowThreshold time.Duration
	level         gormlogger.LogLevel
}

func (g *kratosGormLogger) LogMode(level gormlogger.LogLevel) gormlogger.Interface {
	cloned := *g
	cloned.level = level
	return &cloned
}

func (g *kratosGormLogger) Info(ctx context.Context, msg string, data ...any) {
	if g.level >= gormlogger.Info {
		g.helper.WithContext(ctx).Infof(msg, data...)
	}
}

func (g *kratosGormLogger) Warn(ctx context.Context, msg string, data ...any) {
	if g.level >= gormlogger.Warn {
		g.helper.WithContext(ctx).Warnf(msg, data...)
	}
}

func (g *kratosGormLogger) Error(ctx context.Context, msg string, data ...any) {
	if g.level >= gormlogger.Error {
		g.helper.WithContext(ctx).Errorf(msg, data...)
	}
}

func (g *kratosGormLogger) Trace(ctx context.Context, begin time.Time, fc func() (sql string, rowsAffected int64), err error) {
	if g.level <= gormlogger.Silent {
		return
	}
	elapsed := time.Since(begin)
	elapsedMs := float64(elapsed.Microseconds()) / 1000.0
	switch {
	case err != nil && g.level >= gormlogger.Error && !errors.Is(err, gorm.ErrRecordNotFound):
		sql, rows := fc()
		g.helper.WithContext(ctx).Log(log.LevelError,
			"msg", "gorm query failed",
			"sql", sql,
			"rows", rows,
			"latency_ms", elapsedMs,
			"error", err.Error(),
		)
	case elapsed > g.slowThreshold && g.slowThreshold != 0 && g.level >= gormlogger.Warn:
		sql, rows := fc()
		g.helper.WithContext(ctx).Log(log.LevelWarn,
			"msg", "gorm slow query",
			"sql", sql,
			"rows", rows,
			"latency_ms", elapsedMs,
			"threshold_ms", g.slowThreshold.Milliseconds(),
		)
	case g.level == gormlogger.Info:
		sql, rows := fc()
		g.helper.WithContext(ctx).Log(log.LevelDebug,
			"msg", "gorm query",
			"sql", sql,
			"rows", rows,
			"latency_ms", elapsedMs,
		)
	}
}
