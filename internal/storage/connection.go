package storage

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"
)

func InitPool(ctx context.Context, connection string) *pgxpool.Pool {
	cfg, err := pgxpool.ParseConfig(connection)
	if err != nil {
		zap.L().Fatal(err.Error())
	}
	cfg.MaxConns = 10
	cfg.MaxConnLifetime = time.Hour
	cfg.MinConns = 5

	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		zap.L().Fatal(err.Error())
	}

	err = pool.Ping(ctx)
	if err != nil {
		zap.L().Fatal(err.Error())
	}

	return pool
}
