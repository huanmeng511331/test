// Command todo 启动待办事项 HTTP 服务。
package main

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	_ "github.com/go-sql-driver/mysql"

	"todoapp/internal/todo"
)

// 服务超时与关停参数。
const (
	readHeaderTimeout = 5 * time.Second
	readTimeout       = 10 * time.Second
	writeTimeout      = 10 * time.Second
	idleTimeout       = 60 * time.Second
	shutdownTimeout   = 10 * time.Second
)

func main() {
	dsn := os.Getenv("TODO_DB_DSN")
	if dsn == "" {
		slog.Error("missing TODO_DB_DSN environment variable")
		os.Exit(1)
	}

	authSecret := os.Getenv("TODO_GATEWAY_AUTH_SECRET")
	if authSecret == "" {
		slog.Error("missing TODO_GATEWAY_AUTH_SECRET environment variable")
		os.Exit(1)
	}

	featureEnabled, grayTails, err := loadFeatureConfig()
	if err != nil {
		slog.Error("invalid feature config", "error", err)
		os.Exit(1)
	}

	db, err := sql.Open("mysql", dsn)
	if err != nil {
		slog.Error("failed to open database", "error", err)
		os.Exit(1)
	}
	defer db.Close()
	db.SetMaxOpenConns(50)
	db.SetMaxIdleConns(10)
	db.SetConnMaxLifetime(30 * time.Minute)

	mux := http.NewServeMux()
	repo := todo.NewMySQLRepository(db)
	svc := todo.NewTodoServiceImpl(repo)
	gate := todo.NewFeatureGate(featureEnabled, grayTails)
	mux.Handle("/api/todo/create", todo.NewHandlerWithGate(svc, todo.NewGatewayAuthenticator(authSecret), gate))

	addr := os.Getenv("TODO_LISTEN_ADDR")
	if addr == "" {
		addr = ":8080"
	}
	server := &http.Server{
		Addr:              addr,
		Handler:           mux,
		ReadHeaderTimeout: readHeaderTimeout,
		ReadTimeout:       readTimeout,
		WriteTimeout:      writeTimeout,
		IdleTimeout:       idleTimeout,
	}

	go func() {
		slog.Info("todo service listening", "addr", addr)
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			slog.Error("todo service stopped", "error", err)
			os.Exit(1)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	ctx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()
	if err := server.Shutdown(ctx); err != nil {
		slog.Error("todo service graceful shutdown failed", "error", err)
		return
	}
	slog.Info("todo service stopped gracefully")
}

// loadFeatureConfig 读取灰度/应急开关配置：TODO_FEATURE_ENABLED 默认开启，
// TODO_GRAY_TENANT_TAILS 为逗号分隔的租户尾号列表（为空表示全量）。
func loadFeatureConfig() (bool, []int, error) {
	enabled := true
	if raw := os.Getenv("TODO_FEATURE_ENABLED"); raw != "" {
		switch raw {
		case "true", "1":
			enabled = true
		case "false", "0":
			enabled = false
		default:
			return false, nil, errors.New("invalid TODO_FEATURE_ENABLED value: " + raw)
		}
	}
	tails, err := todo.ParseTenantTails(os.Getenv("TODO_GRAY_TENANT_TAILS"))
	if err != nil {
		return false, nil, err
	}
	return enabled, tails, nil
}
