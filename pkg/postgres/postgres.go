package postgres

import (
	"context"
	"fmt"
	"time"

	"github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/lib/logger"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PoolOpts struct {
	MaxConns        int32
	MinConns        int32
	MaxConnLifetime time.Duration
}

func InitPool(ctx context.Context, dsn string, o PoolOpts, logger logger.Logger) (*pgxpool.Pool, error) {
	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return nil, fmt.Errorf("parse pgxpool config: %w", err)
	}
	if o.MaxConns > 0 {
		cfg.MaxConns = o.MaxConns
	}
	cfg.MinConns = o.MinConns
	cfg.MaxConnLifetime = o.MaxConnLifetime

	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, fmt.Errorf("create pgxpool: %w", err)
	}

	const attempts = 5
	const delay    = 300 * time.Millisecond

	var pingErr error
	for i := 1; i <= attempts; i++ {
		pingErr = pool.Ping(ctx)
		if pingErr == nil {
			if i > 1 {
				logger.Info("ping db: ok", "attempt", i)
			}
			return pool, nil
		}

		if i == attempts {
			logger.Error("ping db", "error", pingErr, "attempts", attempts)
			return nil, fmt.Errorf("ping db after %d attempts: %w", attempts, pingErr)
		}

		logger.Warn("ping db: retry", "error", pingErr, "attempt", i)

		select {
		case <-ctx.Done():
			return nil, fmt.Errorf("ping db: context done: %w", ctx.Err())
		case <-time.After(delay):
		}
	}
	return nil, fmt.Errorf("ping db: unexpected state")
}

