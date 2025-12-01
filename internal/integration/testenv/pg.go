//go:build integration
// +build integration

package testenv

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	_ "github.com/jackc/pgx/v5/stdlib"

	"github.com/pressly/goose/v3"
	tc "github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"
)

type PG struct {
	Pool   *pgxpool.Pool
	DSN    string
	cancel func()
	c      tc.Container
}

func StartPostgres(t *testing.T) *PG {
	t.Helper()

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)

	req := tc.ContainerRequest{
		Image:        "postgres:15",
		Env:          map[string]string{"POSTGRES_USER": "test", "POSTGRES_PASSWORD": "test", "POSTGRES_DB": "test"},
		ExposedPorts: []string{"5432/tcp"},
		WaitingFor: wait.ForAll(
			wait.ForLog("database system is ready to accept connections"),
		).WithDeadline(60 * time.Second),
	}
	c, err := tc.GenericContainer(ctx, tc.GenericContainerRequest{ContainerRequest: req, Started: true})
	if err != nil {
		cancel()
		t.Fatalf("start container: %v", err)
	}

	host, err := c.Host(ctx)
	if err != nil {
		cancel()
		_ = c.Terminate(context.Background())
		t.Fatalf("host: %v", err)
	}
	port, err := c.MappedPort(ctx, "5432/tcp")
	if err != nil {
		cancel()
		_ = c.Terminate(context.Background())
		t.Fatalf("mapped port: %v", err)
	}

	dsn := fmt.Sprintf("postgres://test:test@%s:%s/test?sslmode=disable", host, port.Port())

	// 1) миграции
	sqlDB, err := sql.Open("pgx", dsn)
	if err != nil {
		cancel()
		_ = c.Terminate(context.Background())
		t.Fatalf("sql.Open: %v", err)
	}
	defer func() {
		_ = sqlDB.Close()
	}()
	deadline := time.Now().Add(30 * time.Second)
	for {
		if err := sqlDB.PingContext(ctx); err == nil {
			break
		}
		if time.Now().After(deadline) {
			_ = c.Terminate(context.Background())
			cancel()
			t.Fatalf("db not ready for connections in time")
		}
		time.Sleep(300 * time.Millisecond)
	}

	root := findRepoRoot(t)
	migrationsDir := filepath.Join(root, "migrations")
	if err := goose.UpContext(ctx, sqlDB, migrationsDir); err != nil {
		cancel()
		_ = c.Terminate(context.Background())
		t.Fatalf("goose up: %v", err)
	}

	// 2) создаём pgxpool
	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		cancel()
		_ = c.Terminate(context.Background())
		t.Fatalf("parse config: %v", err)
	}
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		cancel()
		_ = c.Terminate(context.Background())
		t.Fatalf("new pool: %v", err)
	}

	return &PG{
		Pool:   pool,
		DSN:    dsn,
		cancel: cancel,
		c:      c,
	}
}

func (pg *PG) Close(t *testing.T) {
	t.Helper()
	pg.Pool.Close()
	pg.cancel()
	_ = pg.c.Terminate(context.Background())
}

func findRepoRoot(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for range 10 {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		dir = filepath.Dir(dir)
	}
	t.Fatal("repo root (go.mod) not found")
	return ""
}
