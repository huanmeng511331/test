// Command todo-server 是待办服务的 HTTP 入口。
package main

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	_ "github.com/go-sql-driver/mysql"

	"todo-service/internal/todo/controller"
	"todo-service/internal/todo/repository"
	"todo-service/internal/todo/service"
)

const (
	defaultAddr        = ":8080"
	dialTimeout        = 5 * time.Second
	pingTimeout        = 5 * time.Second
	readTimeout        = 10 * time.Second
	writeTimeout       = 10 * time.Second
	idleTimeout        = 60 * time.Second
	maxConns           = 20
	maxIdleConns       = 10
	connMaxLife        = 30 * time.Minute
	shutdownWait       = 10 * time.Second
	createEnabledEnv   = "TODO_CREATE_ENABLED"
	defaultCreateOnOff = true
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)
	if err := run(logger); err != nil {
		logger.Error("todo-server exited with error", "err", err)
		os.Exit(1)
	}
}

// run 装配依赖并托管 HTTP 服务生命周期，支持优雅停机。
func run(logger *slog.Logger) error {
	dsn := os.Getenv("DB_DSN")
	if dsn == "" {
		return errors.New("environment variable DB_DSN is required")
	}
	addr := getenv("HTTP_ADDR", defaultAddr)

	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return err
	}
	db.SetMaxOpenConns(maxConns)
	db.SetMaxIdleConns(maxIdleConns)
	db.SetConnMaxLifetime(connMaxLife)
	defer db.Close()

	pingCtx, cancelPing := context.WithTimeout(context.Background(), pingTimeout)
	err = db.PingContext(pingCtx)
	cancelPing()
	if err != nil {
		return err
	}

	repo := repository.NewMySQLTodoRepository(db)
	svc := service.NewTodoServiceImpl(repo, logger)
	ctrl := controller.NewTodoController(svc, logger)
	ctrl.SetCreateEnabled(parseBoolEnv(logger, createEnabledEnv, defaultCreateOnOff))

	mux := http.NewServeMux()
	ctrl.RegisterRoutes(mux)

	server := &http.Server{
		Addr:              addr,
		Handler:           mux,
		ReadHeaderTimeout: dialTimeout,
		ReadTimeout:       readTimeout,
		WriteTimeout:      writeTimeout,
		IdleTimeout:       idleTimeout,
	}

	serverErr := make(chan error, 1)
	go func() {
		logger.Info("todo-server starting", "addr", addr)
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			serverErr <- err
			return
		}
		serverErr <- nil
	}()

	sigCtx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	select {
	case err := <-serverErr:
		return err
	case <-sigCtx.Done():
		logger.Info("shutdown signal received, draining connections")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownWait)
		defer cancel()
		if err := server.Shutdown(shutdownCtx); err != nil {
			return err
		}
		if err := <-serverErr; err != nil {
			return err
		}
		logger.Info("todo-server stopped")
		return nil
	}
}

// getenv 读取环境变量，缺省返回默认值。
func getenv(key string, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

// parseBoolEnv 读取布尔环境变量，缺省或非法时返回默认值。
func parseBoolEnv(logger *slog.Logger, key string, fallback bool) bool {
	raw := os.Getenv(key)
	if raw == "" {
		return fallback
	}
	value, err := strconv.ParseBool(raw)
	if err != nil {
		logger.Warn("invalid boolean environment value, use default", "key", key, "value", raw, "fallback", fallback)
		return fallback
	}
	return value
}
