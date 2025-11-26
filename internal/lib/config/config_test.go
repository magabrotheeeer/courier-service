package config

import (
	"strings"
	"testing"
	"time"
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
	setBaseDBEnv(t)

	cfg, err := MustLoad()
	if err != nil {
		t.Fatalf("MustLoad() unexpected error: %v", err)
	}

	if cfg.Port != 9090 {
		t.Fatalf("Port = %d, want 9090", cfg.Port)
	}
	if cfg.LogLevel != "info" {
		t.Fatalf("LogLevel = %q, want %q", cfg.LogLevel, "info")
	}
	if cfg.DB.Host != "localhost" ||
		cfg.DB.Port != 5432 ||
		cfg.DB.User != "user" ||
		cfg.DB.Password != "pass" ||
		cfg.DB.Name != "db" ||
		cfg.DB.SSLMode != "disable" {
		t.Fatalf("DB config mismatch: %+v", cfg.DB)
	}

	if cfg.DB.Pool.MaxConns != 10 {
		t.Fatalf("Pool.MaxConns = %d, want 10", cfg.DB.Pool.MaxConns)
	}
	if cfg.DB.Pool.MinConns != 1 {
		t.Fatalf("Pool.MinConns = %d, want 1", cfg.DB.Pool.MinConns)
	}
	if cfg.DB.Pool.MaxConnLifetime != time.Hour {
		t.Fatalf("Pool.MaxConnLifetime = %v, want 1h", cfg.DB.Pool.MaxConnLifetime)
	}

	if cfg.SchedulerInterval != 10*time.Second {
		t.Fatalf("SchedulerInterval = %v, want 10s", cfg.SchedulerInterval)
	}
}

func TestMustLoad_ValidationError_PortOutOfRange(t *testing.T) {
	t.Setenv("PORT", "70000") // > 65535
	t.Setenv("LOG_LEVEL", "debug")
	setBaseDBEnv(t)

	_, err := MustLoad()
	if err == nil {
		t.Fatal("MustLoad() expected validation error, got nil")
	}
	if !strings.Contains(err.Error(), "validate env") {
		t.Fatalf("error = %v, want contains %q", err, "validate env")
	}
}

func TestMustLoad_ValidationError_SSLMode(t *testing.T) {
	t.Setenv("PORT", "8080")
	t.Setenv("LOG_LEVEL", "debug")
	setBaseDBEnv(t)
	t.Setenv("POSTGRES_SSLMODE", "bogus")

	_, err := MustLoad()
	if err == nil {
		t.Fatal("MustLoad() expected validation error for SSLMode, got nil")
	}
	if !strings.Contains(err.Error(), "validate env") {
		t.Fatalf("error = %v, want contains %q", err, "validate env")
	}
}

func TestMustLoad_MissingRequired(t *testing.T) {
	t.Setenv("PORT", "8080")
	t.Setenv("LOG_LEVEL", "debug")
	t.Setenv("POSTGRES_HOST", "localhost")
	t.Setenv("POSTGRES_PORT", "5432")
	t.Setenv("POSTGRES_PASSWORD", "pass")
	t.Setenv("POSTGRES_DB", "db")
	t.Setenv("POSTGRES_SSLMODE", "disable")

	_, err := MustLoad()
	if err == nil {
		t.Fatal("MustLoad() expected error for required var, got nil")
	}
	if !strings.Contains(err.Error(), "read env") {
		t.Fatalf("error = %v, want contains %q", err, "read env")
	}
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
	want := "postgres://u:p@h:5433/namedb?sslmode=disable"
	if got != want {
		t.Fatalf("DSN() = %q, want %q", got, want)
	}
}
