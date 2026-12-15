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

	"github.com/go-sql-driver/mysql"

	"todoapp/todo"
)

// HTTP 服务超时参数，避免慢连接耗尽 goroutine 与连接池。
const (
	httpReadHeaderTimeout = 5 * time.Second
	httpReadTimeout       = 10 * time.Second
	httpWriteTimeout      = 10 * time.Second
	httpIdleTimeout       = 60 * time.Second
	httpShutdownTimeout   = 10 * time.Second
)

// main 启动待办服务：注册 /api/todo/create。环境变量 TODO_DSN 指定 MySQL 连接串。
func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	dsn := os.Getenv("TODO_DSN")
	if dsn == "" {
		logger.Error("missing TODO_DSN")
		os.Exit(1)
	}
	normalizedDSN, err := ensureDSNParams(dsn)
	if err != nil {
		logger.Error("invalid TODO_DSN", "err", err)
		os.Exit(1)
	}
	db, err := sql.Open("mysql", normalizedDSN)
	if err != nil {
		logger.Error("open db failed", "err", err)
		os.Exit(1)
	}
	defer db.Close()
	db.SetConnMaxLifetime(5 * time.Minute)
	db.SetMaxOpenConns(20)
	db.SetMaxIdleConns(10)
	pingCtx, pingCancel := context.WithTimeout(context.Background(), 5*time.Second)
	err = db.PingContext(pingCtx)
	pingCancel()
	if err != nil {
		logger.Error("ping db failed", "err", err)
		os.Exit(1)
	}

	repo := todo.NewMysqlTodoRepository(db)
	service := todo.NewTodoService(repo, logger, time.Now)
	enabled := parseBoolEnv("TODO_CREATE_ENABLED", true)
	logger.Info("todo.create.enabled", "enabled", enabled)
	handler := todo.NewTodoHandler(service, logger, func() bool { return enabled }, todo.FromRequest)
	mux := http.NewServeMux()
	handler.RegisterRoutes(mux)

	gatewaySecret := os.Getenv("TODO_GATEWAY_SECRET")
	if gatewaySecret == "" {
		logger.Warn("TODO_GATEWAY_SECRET is empty: gateway request validation is disabled")
	}
	rootHandler := todo.RequireGatewaySecret(gatewaySecret, logger, mux)

	addr := os.Getenv("TODO_ADDR")
	if addr == "" {
		addr = ":8080"
	}
	server := &http.Server{
		Addr:              addr,
		Handler:           rootHandler,
		ReadHeaderTimeout: httpReadHeaderTimeout,
		ReadTimeout:       httpReadTimeout,
		WriteTimeout:      httpWriteTimeout,
		IdleTimeout:       httpIdleTimeout,
	}
	logger.Info("todo server starting", "addr", addr)
	go func() {
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("server exited", "err", err)
			os.Exit(1)
		}
	}()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	<-sigCh
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), httpShutdownTimeout)
	defer shutdownCancel()
	if err := server.Shutdown(shutdownCtx); err != nil {
		logger.Error("graceful shutdown failed", "err", err)
		os.Exit(1)
	}
	logger.Info("todo server stopped")
}

// ensureDSNParams 校验并补全 DSN 必需参数：parseTime=true、loc=UTC、连接/读写超时 1s（系分 6.1 / 6.3）。
func ensureDSNParams(dsn string) (string, error) {
	cfg, err := mysql.ParseDSN(dsn)
	if err != nil {
		return "", err
	}
	cfg.ParseTime = true
	if cfg.Loc == nil {
		cfg.Loc = time.UTC
	}
	if cfg.Timeout == 0 {
		cfg.Timeout = time.Second
	}
	if cfg.ReadTimeout == 0 {
		cfg.ReadTimeout = time.Second
	}
	if cfg.WriteTimeout == 0 {
		cfg.WriteTimeout = time.Second
	}
	return cfg.FormatDSN(), nil
}

// parseBoolEnv 解析布尔环境变量，缺失或非法时返回默认值。
func parseBoolEnv(key string, def bool) bool {
	v := os.Getenv(key)
	switch v {
	case "true", "TRUE", "1":
		return true
	case "false", "FALSE", "0":
		return false
	default:
		return def
	}
}
