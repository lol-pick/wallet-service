package config

import (
	"fmt"
	"net"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

type HTTPConfig struct {
	Host            string
	Port            int
	ReadTimeout     time.Duration
	WriteTimeout    time.Duration
	ShutdownTimeout time.Duration
}

type PostgresConfig struct {
	Host           string
	Port           int
	User           string
	Password       string
	Database       string
	SSLMode        string
	PoolMaxConns   int32
	PoolMinConns   int32
	ConnectTimeout time.Duration
	QueryTimeout   time.Duration
}

func (p PostgresConfig) DSN() string {
	return fmt.Sprintf(
		"postgres://%s:%s@%s/%s?sslmode=%s",
		p.User, p.Password,
		net.JoinHostPort(p.Host, strconv.Itoa(p.Port)),
		p.Database, p.SSLMode,
	)
}

type Config struct {
	HTTP     HTTPConfig
	Postgres PostgresConfig
	LogLevel string
}

func Load(path string) (*Config, error) {
	if path != "" {
		if _, err := os.Stat(path); err == nil {
			if err := godotenv.Load(path); err != nil {
				return nil, fmt.Errorf("load %s: %w", path, err)
			}
		}
	}

	cfg := &Config{
		HTTP: HTTPConfig{
			Host:            getEnv("HTTP_HOST", "0.0.0.0"),
			Port:            getEnvAsInt("HTTP_PORT", 8080),
			ReadTimeout:     getEnvAsDuration("HTTP_READ_TIMEOUT", 5*time.Second),
			WriteTimeout:    getEnvAsDuration("HTTP_WRITE_TIMEOUT", 10*time.Second),
			ShutdownTimeout: getEnvAsDuration("HTTP_SHUTDOWN_TIMEOUT", 10*time.Second),
		},
		Postgres: PostgresConfig{
			Host:           getEnv("POSTGRES_HOST", "localhost"),
			Port:           getEnvAsInt("POSTGRES_PORT", 5432),
			User:           getEnv("POSTGRES_USER", "wallet"),
			Password:       getEnv("POSTGRES_PASSWORD", "wallet"),
			Database:       getEnv("POSTGRES_DB", "wallet"),
			SSLMode:        getEnv("POSTGRES_SSLMODE", "disable"),
			PoolMaxConns:   int32(getEnvAsInt("POSTGRES_POOL_MAX_CONNS", 50)),
			PoolMinConns:   int32(getEnvAsInt("POSTGRES_POOL_MIN_CONNS", 5)),
			ConnectTimeout: getEnvAsDuration("POSTGRES_CONNECT_TIMEOUT", 5*time.Second),
			QueryTimeout:   getEnvAsDuration("POSTGRES_QUERY_TIMEOUT", 3*time.Second),
		},
		LogLevel: strings.ToLower(getEnv("LOG_LEVEL", "info")),
	}
	return cfg, nil
}

func getEnv(k, def string) string {
	if v, ok := os.LookupEnv(k); ok && v != "" {
		return v
	}
	return def
}
func getEnvAsInt(k string, def int) int {
	s := getEnv(k, "")
	if s == "" {
		return def
	}
	v, err := strconv.Atoi(s)
	if err != nil {
		return def
	}
	return v
}
func getEnvAsDuration(k string, def time.Duration) time.Duration {
	s := getEnv(k, "")
	if s == "" {
		return def
	}
	v, err := time.ParseDuration(s)
	if err != nil {
		return def
	}
	return v
}
