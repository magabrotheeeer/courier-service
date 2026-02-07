package config

import (
	"os"
	"sync"
	"testing"

	"github.com/stretchr/testify/require"
)

var processMu sync.Mutex

type envVar struct {
	key string
	val *string
}

func sptr(s string) *string { return &s }

func withProcessIsolation(t *testing.T, vars []envVar, fn func()) {
	t.Helper()

	processMu.Lock()
	defer processMu.Unlock()

	wd, err := os.Getwd()
	require.NoError(t, err)

	tmp := t.TempDir()
	require.NoError(t, os.Chdir(tmp))
	defer func() { _ = os.Chdir(wd) }()

	type prev struct {
		val string
		ok  bool
	}
	prevs := make(map[string]prev, len(vars))

	for _, v := range vars {
		old, ok := os.LookupEnv(v.key)
		prevs[v.key] = prev{val: old, ok: ok}

		if v.val == nil {
			require.NoError(t, os.Unsetenv(v.key))
			continue
		}
		require.NoError(t, os.Setenv(v.key, *v.val))
	}

	defer func() {
		for k, p := range prevs {
			if !p.ok {
				_ = os.Unsetenv(k)
				continue
			}
			_ = os.Setenv(k, p.val)
		}
	}()

	fn()
}

func TestMustLoad(t *testing.T) {
	t.Parallel()

	baseVars := []envVar{
		{"POSTGRES_HOST", sptr("localhost")},
		{"POSTGRES_USER", sptr("u")},
		{"POSTGRES_PASSWORD", sptr("p")},
		{"POSTGRES_DB", sptr("db")},
		{"KAFKA_CLIENT_PORT", sptr("kafka:9092")},
		{"TOPIC_NAME", sptr("topic")},
		{"RATE_LIMITER_REFILL", sptr("1")},
		{"RATE_LIMITER_CAPACITY", sptr("10")},
	}

	tests := []struct {
		name    string
		vars    []envVar
		withEnv bool
		check   func(t *testing.T, cfg *Config)
		wantErr string
	}{
		{
			name: "ok defaults",
			vars: baseVars,
			check: func(t *testing.T, cfg *Config) {
				require.Equal(t, 8080, cfg.Port)
				require.Equal(t, "postgres://u:p@localhost:5432/db?sslmode=disable", cfg.DSN())

				require.False(t, cfg.Pprof.Enabled)
				require.Equal(t, "127.0.0.1:6060", cfg.Pprof.Addr)
				require.True(t, cfg.Pprof.LocalOnly)
				require.Empty(t, cfg.Pprof.User)
				require.Empty(t, cfg.Pprof.Pass)
			},
		},
		{
			name: "read env error (bad port)",
			vars: append([]envVar{}, append(baseVars,
				envVar{"POSTGRES_PORT", sptr("nope")},
			)...),
			wantErr: "read env:",
		},
		{
			name: "validate error (port range)",
			vars: append([]envVar{}, append(baseVars,
				envVar{"PORT", sptr("70000")},
			)...),
			wantErr: "validate env:",
		},
		{
			name:    "dotenv explicit override",
			vars:    baseVars,
			withEnv: true,
			check: func(t *testing.T, cfg *Config) {
				require.Equal(t, 9999, cfg.Port)
			},
		},
		{
			name: "validate error (pprof bad addr)",
			vars: append([]envVar{}, append(baseVars,
				envVar{"PPROF_ADDR", sptr("bad_addr")},
			)...),
			wantErr: "validate env:",
		},
		{
			name: "validate error (pprof exposed without creds)",
			vars: append([]envVar{}, append(baseVars,
				envVar{"PPROF_ENABLED", sptr("true")},
				envVar{"PPROF_LOCAL_ONLY", sptr("false")},
				// intentionally no PPROF_USER/PPROF_PASS
			)...),
			wantErr: "validate env:",
		},
		{
			name: "ok (pprof exposed with creds)",
			vars: append([]envVar{}, append(baseVars,
				envVar{"PPROF_ENABLED", sptr("true")},
				envVar{"PPROF_LOCAL_ONLY", sptr("false")},
				envVar{"PPROF_ADDR", sptr("0.0.0.0:6060")},
				envVar{"PPROF_USER", sptr("admin")},
				envVar{"PPROF_PASS", sptr("secret")},
			)...),
			check: func(t *testing.T, cfg *Config) {
				require.True(t, cfg.Pprof.Enabled)
				require.False(t, cfg.Pprof.LocalOnly)
				require.Equal(t, "0.0.0.0:6060", cfg.Pprof.Addr)
				require.Equal(t, "admin", cfg.Pprof.User)
				require.Equal(t, "secret", cfg.Pprof.Pass)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			withProcessIsolation(t, tt.vars, func() {
				if tt.withEnv {
					_ = os.WriteFile(".env", []byte("PORT=9999\n"), 0o600)
				} else {
					_ = os.Remove(".env")
				}

				cfg, err := MustLoad()
				if tt.wantErr != "" {
					require.Error(t, err)
					require.Contains(t, err.Error(), tt.wantErr)
					require.Nil(t, cfg)
					return
				}

				require.NoError(t, err)
				require.NotNil(t, cfg)
				if tt.check != nil {
					tt.check(t, cfg)
				}
			})
		})
	}
}

func TestConfig_DSN(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		cfg  Config
		want string
	}{
		{
			name: "basic",
			cfg: Config{
				DB: DBConfig{
					Host:     "h",
					Port:     5432,
					User:     "u",
					Password: "p",
					Name:     "db",
					SSLMode:  "disable",
				},
			},
			want: "postgres://u:p@h:5432/db?sslmode=disable",
		},
		{
			name: "ssl verify-full",
			cfg: Config{
				DB: DBConfig{
					Host:     "db.local",
					Port:     5433,
					User:     "user",
					Password: "pass",
					Name:     "name",
					SSLMode:  "verify-full",
				},
			},
			want: "postgres://user:pass@db.local:5433/name?sslmode=verify-full",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			require.Equal(t, tt.want, tt.cfg.DSN())
		})
	}
}
