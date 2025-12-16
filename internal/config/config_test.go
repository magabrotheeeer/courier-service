package config

import (
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func setBaseDBEnv(t *testing.T) {
	t.Helper()
	t.Setenv("POSTGRES_HOST", "localhost")
	t.Setenv("POSTGRES_PORT", "5432")
	t.Setenv("POSTGRES_USER", "user")
	t.Setenv("POSTGRES_PASSWORD", "pass")
	t.Setenv("POSTGRES_DB", "db")
	t.Setenv("POSTGRES_SSLMODE", "disable")
}

func TestMustLoad_Success(t *testing.T) {
	t.Setenv("PORT", "9090")
	t.Setenv("LOG_LEVEL", "info")
	t.Setenv("SCHEDULER_INTERVAL", "10s")
	t.Setenv("ORDER_SERVICE_HOST", "service-order:50051")
	t.Setenv("ORDER_WORKER_INTERVAL", "7s")
	setBaseDBEnv(t)

	cfg, err := MustLoad()
	require.NoError(t, err, "MustLoad() unexpected error")

	assert.Equal(t, 9090, cfg.Port)
	assert.Equal(t, "info", cfg.LogLevel)

	assert.Equal(t, "localhost", cfg.DB.Host)
	assert.Equal(t, 5432, cfg.DB.Port)
	assert.Equal(t, "user", cfg.DB.User)
	assert.Equal(t, "pass", cfg.DB.Password)
	assert.Equal(t, "db", cfg.DB.Name)
	assert.Equal(t, "disable", cfg.DB.SSLMode)

	assert.Equal(t, int32(10), cfg.DB.Pool.MaxConns)
	assert.Equal(t, int32(1), cfg.DB.Pool.MinConns)
	assert.Equal(t, time.Hour, cfg.DB.Pool.MaxConnLifetime)

	assert.Equal(t, 10*time.Second, cfg.SchedulerInterval)

	assert.Equal(t, "service-order:50051", cfg.GRPCAddress)
	assert.Equal(t, 7*time.Second, cfg.OrderWorkerInterval)
}

func TestMustLoad_DefaultOrderWorkerInterval(t *testing.T) {
	t.Setenv("PORT", "8080")
	t.Setenv("LOG_LEVEL", "debug")
	t.Setenv("SCHEDULER_INTERVAL", "10s")
	setBaseDBEnv(t)

	// нет ORDER_WORKER_INTERVAL
	cfg, err := MustLoad()
	require.NoError(t, err)

	assert.Equal(t, 5*time.Second, cfg.OrderWorkerInterval)
}

func TestMustLoad_ValidationError_PortOutOfRange(t *testing.T) {
	t.Setenv("PORT", "70000") // > 65535
	t.Setenv("LOG_LEVEL", "debug")
	t.Setenv("SCHEDULER_INTERVAL", "10s")
	setBaseDBEnv(t)

	_, err := MustLoad()
	require.Error(t, err)
	assert.Contains(t, err.Error(), "validate env")
}

func TestMustLoad_ValidationError_SSLMode(t *testing.T) {
	t.Setenv("PORT", "8080")
	t.Setenv("LOG_LEVEL", "debug")
	t.Setenv("SCHEDULER_INTERVAL", "10s")
	setBaseDBEnv(t)
	t.Setenv("POSTGRES_SSLMODE", "bogus")

	_, err := MustLoad()
	require.Error(t, err)
	assert.Contains(t, err.Error(), "validate env")
}

func TestMustLoad_ValidationError_OrderWorkerIntervalTooSmall(t *testing.T) {
	t.Setenv("PORT", "8080")
	t.Setenv("LOG_LEVEL", "debug")
	t.Setenv("SCHEDULER_INTERVAL", "10s")
	t.Setenv("ORDER_WORKER_INTERVAL", "500ms")
	setBaseDBEnv(t)

	_, err := MustLoad()
	require.Error(t, err)
	assert.Contains(t, err.Error(), "validate env")
}

func TestMustLoad_MissingRequired(t *testing.T) {
	t.Setenv("PORT", "8080")
	t.Setenv("LOG_LEVEL", "debug")
	t.Setenv("SCHEDULER_INTERVAL", "10s")

	t.Setenv("POSTGRES_HOST", "localhost")
	t.Setenv("POSTGRES_PORT", "5432")
	// нет USER
	t.Setenv("POSTGRES_PASSWORD", "pass")
	t.Setenv("POSTGRES_DB", "db")
	t.Setenv("POSTGRES_SSLMODE", "disable")

	_, err := MustLoad()
	require.Error(t, err)
	assert.True(t, strings.Contains(err.Error(), "read env"))
}

func TestDSN(t *testing.T) {
	cfg := &Config{
		DB: DBConfig{
			Host:     "h",
			Port:     5433,
			User:     "u",
			Password: "p",
			Name:     "namedb",
			SSLMode:  "disable",
		},
	}

	got := cfg.DSN()
	assert.Equal(t, "postgres://u:p@h:5433/namedb?sslmode=disable", got)
}
