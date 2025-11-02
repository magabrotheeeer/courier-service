package storage

import (
	"context"
	"log/slog"
	"os"
	"time"

	"github.com/Avito-courses/course-go-avito-magabrotheeeer/pkg/sl"
	"github.com/jackc/pgx/v5/pgxpool"
)

func InitPool(ctx context.Context, connection string, logger *slog.Logger) *pgxpool.Pool {
	cfg, err := pgxpool.ParseConfig(connection)
	if err != nil {
		logger.Error("failed to parse config pgxpool: ", sl.Err(err))
		os.Exit(1)
	}
	cfg.MaxConns = 10
	cfg.MaxConnLifetime = time.Hour
	cfg.MinConns = 5

	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		logger.Error("failed to create pool: ", sl.Err(err))
		os.Exit(1)
	}

	err = pool.Ping(ctx)
	if err != nil {
		logger.Error("failed to ping db: ", sl.Err(err))
		os.Exit(1)
	}

	return pool
}
