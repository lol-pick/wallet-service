package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/lol-pick/wallet-service/internal/adapter/httpapi"
	postgresrepo "github.com/lol-pick/wallet-service/internal/adapter/postgres"
	"github.com/lol-pick/wallet-service/internal/infra/config"
	"github.com/lol-pick/wallet-service/internal/usecase"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "fatal: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load(findConfig())
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	log := newLogger(cfg.LogLevel)
	log.Info("starting wallet-service",
		"http", net.JoinHostPort(cfg.HTTP.Host, strconv.Itoa(cfg.HTTP.Port)),
		"db", cfg.Postgres.Host+":"+strconv.Itoa(cfg.Postgres.Port),
	)

	// Pgx pool
	pool, err := newPool(cfg)
	if err != nil {
		return fmt.Errorf("pgx pool: %w", err)
	}
	defer pool.Close()

	// Миграции
	if err := postgresrepo.RunMigrations(pool); err != nil {
		return fmt.Errorf("migrations: %w", err)
	}
	log.Info("migrations applied")

	// Wiring: repo → usecase → handler → router
	repo := postgresrepo.New(pool)
	svc := usecase.New(repo)
	h := httpapi.NewHandler(svc, log)
	router := httpapi.NewRouter(h, log)

	server := &http.Server{
		Addr:         net.JoinHostPort(cfg.HTTP.Host, strconv.Itoa(cfg.HTTP.Port)),
		Handler:      router,
		ReadTimeout:  cfg.HTTP.ReadTimeout,
		WriteTimeout: cfg.HTTP.WriteTimeout,
	}

	errCh := make(chan error, 1)
	go func() {
		log.Info("http server listening", "addr", server.Addr)
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
	}()

	// Graceful shutdown
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	select {
	case <-stop:
		log.Info("shutdown signal received")
	case err := <-errCh:
		log.Error("http server error", "err", err)
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.HTTP.ShutdownTimeout)
	defer cancel()
	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Error("server shutdown", "err", err)
	}
	log.Info("server stopped gracefully")
	return nil
}

func newPool(cfg *config.Config) (*pgxpool.Pool, error) {
	poolCfg, err := pgxpool.ParseConfig(cfg.Postgres.DSN())
	if err != nil {
		return nil, err
	}
	poolCfg.MaxConns = cfg.Postgres.PoolMaxConns
	poolCfg.MinConns = cfg.Postgres.PoolMinConns
	poolCfg.ConnConfig.ConnectTimeout = cfg.Postgres.ConnectTimeout

	ctx, cancel := context.WithTimeout(context.Background(), cfg.Postgres.ConnectTimeout+5*time.Second)
	defer cancel()
	pool, err := pgxpool.NewWithConfig(ctx, poolCfg)
	if err != nil {
		return nil, err
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, err
	}
	return pool, nil
}

func newLogger(level string) *slog.Logger {
	var lvl slog.Level
	switch level {
	case "debug":
		lvl = slog.LevelDebug
	case "warn":
		lvl = slog.LevelWarn
	case "error":
		lvl = slog.LevelError
	default:
		lvl = slog.LevelInfo
	}
	return slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: lvl}))
}

// findConfig возвращает путь к config.env, проверяя несколько кандидатов.
// В Docker-контейнере он лежит /app/config.env, локально — рядом с бинарём.
func findConfig() string {
	for _, p := range []string{"config.env", "/app/config.env", "./config.env"} {
		if _, err := os.Stat(p); err == nil {
			return p
		}
	}
	return ""
}
