package storage

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
	"go.uber.org/zap"
)

func InitPool(ctx context.Context) *pgxpool.Pool {
	cfg, err := pgxpool.ParseConfig(getConnectionString())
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
		zap.L().Fatal("fail to ping db")
	}

	return pool
}

func getConnectionString() string {
	err := godotenv.Load()
	if err != nil {
		zap.L().Fatal("error loading .env file")
	}

	host := os.Getenv("POSTGRES_HOST")
	port := os.Getenv("POSTGRES_PORT")
	user := os.Getenv("POSTGRES_USER")
	password := os.Getenv("POSTGRES_PASSWORD")
	dbname := os.Getenv("POSTGRES_DB")

	return fmt.Sprintf("postgres://%s:%s@%s:%s/%s", user, password, host, port, dbname)
}
