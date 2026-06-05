package config

import (
	"testing"
	"time"
)

func TestLoad_Defaults(t *testing.T) {
	for _, k := range []string{
		"HTTP_PORT", "POSTGRES_HOST", "POSTGRES_PORT", "POSTGRES_USER",
		"POSTGRES_PASSWORD", "POSTGRES_DB", "POSTGRES_SSLMODE",
		"POSTGRES_POOL_MAX_CONNS", "LOG_LEVEL",
	} {
		t.Setenv(k, "")
	}
	cfg, err := Load("")
	if err != nil {
		t.Fatal(err)
	}
	if cfg.HTTP.Port != 8080 {
		t.Errorf("HTTP.Port=%d", cfg.HTTP.Port)
	}
	if cfg.Postgres.Host != "localhost" {
		t.Errorf("Postgres.Host=%s", cfg.Postgres.Host)
	}
	if cfg.Postgres.PoolMaxConns != 50 {
		t.Errorf("PoolMaxConns=%d", cfg.Postgres.PoolMaxConns)
	}
	if cfg.LogLevel != "info" {
		t.Errorf("LogLevel=%s", cfg.LogLevel)
	}
}

func TestLoad_EnvOverrides(t *testing.T) {
	t.Setenv("HTTP_PORT", "9090")
	t.Setenv("HTTP_READ_TIMEOUT", "1s")
	t.Setenv("POSTGRES_HOST", "db.local")
	t.Setenv("POSTGRES_POOL_MAX_CONNS", "200")
	t.Setenv("LOG_LEVEL", "DEBUG")
	cfg, err := Load("")
	if err != nil {
		t.Fatal(err)
	}
	if cfg.HTTP.Port != 9090 {
		t.Errorf("HTTP.Port=%d", cfg.HTTP.Port)
	}
	if cfg.HTTP.ReadTimeout != time.Second {
		t.Errorf("ReadTimeout=%s", cfg.HTTP.ReadTimeout)
	}
	if cfg.Postgres.Host != "db.local" {
		t.Errorf("Postgres.Host=%s", cfg.Postgres.Host)
	}
	if cfg.Postgres.PoolMaxConns != 200 {
		t.Errorf("PoolMaxConns=%d", cfg.Postgres.PoolMaxConns)
	}
	if cfg.LogLevel != "debug" {
		t.Errorf("LogLevel=%s", cfg.LogLevel)
	}
}

func TestLoad_BadInt_FallsBackToDefault(t *testing.T) {
	t.Setenv("HTTP_PORT", "not-a-number")
	cfg, _ := Load("")
	if cfg.HTTP.Port != 8080 {
		t.Errorf("expected default 8080, got %d", cfg.HTTP.Port)
	}
}

func TestPostgres_DSN(t *testing.T) {
	p := PostgresConfig{Host: "h", Port: 5432, User: "u", Password: "p", Database: "db", SSLMode: "disable"}
	want := "postgres://u:p@h:5432/db?sslmode=disable"
	if got := p.DSN(); got != want {
		t.Errorf("got %s want %s", got, want)
	}
}
