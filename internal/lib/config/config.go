package config

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
	"github.com/spf13/pflag"
)

type DBConfig struct {
	Host     string
	Port     string
	User     string
	Password string
	Name     string
}

type Config struct {
	Port string
	DB   DBConfig
}

func MustLoad() *Config {
	_ = godotenv.Load()

	cfg := &Config{}

	envPort := os.Getenv("PORT")
	port := pflag.StringP("port", "p", "", "HTTP server port")
	pflag.Parse()

	if *port == "" {
		*port = envPort
	}
	if *port == "" {
		panic("PORT must be specified either in .env or via --port")
	}
	cfg.Port = *port

	cfg.DB = DBConfig{
		Host:     os.Getenv("POSTGRES_HOST"),
		Port:     os.Getenv("POSTGRES_PORT"),
		User:     os.Getenv("POSTGRES_USER"),
		Password: os.Getenv("POSTGRES_PASSWORD"),
		Name:     os.Getenv("POSTGRES_DB"),
	}

	return cfg
}

func (c *Config) DSN() string {
	return fmt.Sprintf(
		"postgres://%s:%s@%s:%s/%s",
		c.DB.User, c.DB.Password, c.DB.Host, c.DB.Port, c.DB.Name,
	)
}
