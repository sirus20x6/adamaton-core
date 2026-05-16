// Package pgutil centralises Postgres connection, migration, and
// test-bootstrap helpers so individual stores can stop hand-rolling
// the same boilerplate. The shape mirrors what every store currently
// reimplements with `sql.Open("sqlite", ...)` plus PRAGMA bring-up.
package pgutil

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sirupsen/logrus"
)

const (
	defaultMinConns        = 2
	defaultMaxConns        = 16
	defaultMaxConnLifetime = 30 * time.Minute
	defaultMaxConnIdleTime = 5 * time.Minute
	defaultAcquireTimeout  = 30 * time.Second
)

// Config tunes pool behaviour. Zero values fall back to sensible defaults.
type Config struct {
	DSN            string
	MinConns       int32
	MaxConns       int32
	MaxConnLife    time.Duration
	MaxConnIdle    time.Duration
	AcquireTimeout time.Duration
	Logger         *logrus.Logger
	// AfterConnect runs against every fresh connection in the pool.
	// Used by callers that need to register custom pgx codecs
	// (contextmode registers pgvector here so vector(N) columns
	// bind cleanly via CopyFrom). Errors fail the connection.
	AfterConnect func(ctx context.Context, conn *pgx.Conn) error
}

// Open dials Postgres and returns a configured pgxpool.
// The caller owns the pool and must Close() it at shutdown.
func Open(ctx context.Context, cfg Config) (*pgxpool.Pool, error) {
	if cfg.DSN == "" {
		return nil, errors.New("pgutil.Open: DSN required")
	}
	poolCfg, err := pgxpool.ParseConfig(cfg.DSN)
	if err != nil {
		return nil, fmt.Errorf("pgutil.Open: parse DSN: %w", err)
	}

	poolCfg.MinConns = pickInt32(cfg.MinConns, defaultMinConns)
	poolCfg.MaxConns = pickInt32(cfg.MaxConns, defaultMaxConns)
	poolCfg.MaxConnLifetime = pickDuration(cfg.MaxConnLife, defaultMaxConnLifetime)
	poolCfg.MaxConnIdleTime = pickDuration(cfg.MaxConnIdle, defaultMaxConnIdleTime)
	poolCfg.HealthCheckPeriod = 30 * time.Second
	if cfg.AfterConnect != nil {
		poolCfg.AfterConnect = cfg.AfterConnect
	}

	pool, err := pgxpool.NewWithConfig(ctx, poolCfg)
	if err != nil {
		return nil, fmt.Errorf("pgutil.Open: new pool: %w", err)
	}

	acquireCtx, cancel := context.WithTimeout(ctx, pickDuration(cfg.AcquireTimeout, defaultAcquireTimeout))
	defer cancel()
	if err := pool.Ping(acquireCtx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("pgutil.Open: ping: %w", err)
	}

	if cfg.Logger != nil {
		cfg.Logger.WithFields(logrus.Fields{
			"min_conns": poolCfg.MinConns,
			"max_conns": poolCfg.MaxConns,
		}).Info("postgres pool ready")
	}
	return pool, nil
}

func pickInt32(v, def int32) int32 {
	if v <= 0 {
		return def
	}
	return v
}

func pickDuration(v, def time.Duration) time.Duration {
	if v <= 0 {
		return def
	}
	return v
}
