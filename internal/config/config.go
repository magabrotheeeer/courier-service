package config

import (
	"fmt"
	"net"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/ilyakaznacheev/cleanenv"
)

type DBPool struct {
	MaxConns        int32         `env:"PG_MAX_CONNS"         env-default:"10"  validate:"gte=1"`
	MinConns        int32         `env:"PG_MIN_CONNS"         env-default:"1"   validate:"gte=0,ltefield=MaxConns"`
	MaxConnLifetime time.Duration `env:"PG_MAX_CONN_LIFETIME" env-default:"1h"  validate:"gte=0"`
}

type DBConfig struct {
	Host     string `env:"POSTGRES_HOST"     env-required:"true"`
	Port     int    `env:"POSTGRES_PORT"     env-default:"5432" validate:"gte=1,lte=65535"`
	User     string `env:"POSTGRES_USER"     env-required:"true"`
	Password string `env:"POSTGRES_PASSWORD" env-required:"true"`
	Name     string `env:"POSTGRES_DB"       env-required:"true"`
	SSLMode  string `env:"POSTGRES_SSLMODE"  env-default:"disable" validate:"oneof=disable require verify-ca verify-full"`
	Pool     DBPool
}

type KafkaConfig struct {
	KafkaClientPort string `env:"KAFKA_CLIENT_PORT" env-required:"true"`
	TopicName       string `env:"TOPIC_NAME"        env-required:"true"`
	GroupID         string `env:"GROUP_ID"          env-default:"my-group-id"`

	Version            string        `env:"KAFKA_VERSION" env-default:"2.1.0"`
	OffsetsInitial     string        `env:"KAFKA_OFFSETS_INITIAL" env-default:"oldest"`
	AutoCommitEnabled  bool          `env:"KAFKA_AUTOCOMMIT_ENABLED" env-default:"true"`
	AutoCommitInterval time.Duration `env:"KAFKA_AUTOCOMMIT_INTERVAL" env-default:"1s"`
}

type RateLimiterConfig struct {
	Refill   int `env:"RATE_LIMITER_REFILL" env-required:"true"`
	Capacity int `env:"RATE_LIMITER_CAPACITY" env-required:"true"`
}

type PprofConfig struct {
	Enabled   bool   `env:"PPROF_ENABLED"    env-default:"false"`
	Addr      string `env:"PPROF_ADDR"       env-default:"127.0.0.1:6060" validate:"hostport"`
	LocalOnly bool   `env:"PPROF_LOCAL_ONLY" env-default:"true"`
	User      string `env:"PPROF_USER" env-default:""`
	Pass      string `env:"PPROF_PASS" env-default:""`
}

type Config struct {
	Port                int           `env:"PORT"             env-default:"8080" validate:"gte=1,lte=65535"`
	ShutdownTimeout     time.Duration `env:"SHUTDOWN_TIMEOUT" env-default:"5s"   validate:"gte=0"`
	LogLevel            string        `env:"LOG_LEVEL"        env-default:"debug" validate:"oneof=debug info warn error"`
	DB                  DBConfig
	SchedulerInterval   time.Duration `env:"SCHEDULER_INTERVAL"`
	GRPCAddress         string        `env:"ORDER_SERVICE_HOST"`
	OrderWorkerInterval time.Duration `env:"ORDER_WORKER_INTERVAL" env-default:"5s" validate:"gte=1s"`
	Kafka               KafkaConfig
	RateLimiter         RateLimiterConfig
	Pprof               PprofConfig
}

func MustLoad() (*Config, error) {
	var cfg Config

	_ = cleanenv.ReadConfig(".env", &cfg)

	if err := cleanenv.ReadEnv(&cfg); err != nil {
		return nil, fmt.Errorf("read env: %w", err)
	}

	v := validator.New()

	_ = v.RegisterValidation("hostport", func(fl validator.FieldLevel) bool {
		s := fl.Field().String()
		if s == "" {
			return true
		}
		_, _, err := net.SplitHostPort(s)
		return err == nil
	})

	if err := v.Struct(cfg); err != nil {
		return nil, fmt.Errorf("validate env: %w", err)
	}

	if cfg.Pprof.Enabled {
		if !cfg.Pprof.LocalOnly {
			if cfg.Pprof.User == "" || cfg.Pprof.Pass == "" {
				return nil, fmt.Errorf("validate env: pprof enabled with PPROF_LOCAL_ONLY=false requires PPROF_USER and PPROF_PASS")
			}
		}
	}

	return &cfg, nil
}

func (c *Config) DSN() string {
	return fmt.Sprintf(
		"postgres://%s:%s@%s:%d/%s?sslmode=%s",
		c.DB.User, c.DB.Password, c.DB.Host, c.DB.Port, c.DB.Name, c.DB.SSLMode,
	)
}
