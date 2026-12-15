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

	"todo-service/internal/common"
	"todo-service/internal/todo"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	dsn := os.Getenv("TODO_DB_DSN")
	if dsn == "" {
		logger.Error("TODO_DB_DSN is required")
		os.Exit(1)
	}

	db, err := sql.Open("mysql", dsn)
	if err != nil {
		logger.Error("open mysql failed", "error", err)
		os.Exit(1)
	}
	defer func() {
		if closeErr := db.Close(); closeErr != nil {
			logger.Error("close mysql failed", "error", closeErr)
		}
	}()
	db.SetMaxOpenConns(todo.ParseIntEnv("TODO_DB_MAX_OPEN_CONNS", 20))
	db.SetMaxIdleConns(todo.ParseIntEnv("TODO_DB_MAX_IDLE_CONNS", 10))
	db.SetConnMaxLifetime(30 * time.Minute)
	db.SetConnMaxIdleTime(5 * time.Minute)

	pingCtx, pingCancel := context.WithTimeout(context.Background(), 3*time.Second)
	if pingErr := db.PingContext(pingCtx); pingErr != nil {
		pingCancel()
		logger.Error("ping mysql failed", "error", pingErr)
		os.Exit(1)
	}
	pingCancel()

	repo := todo.NewMySQLTodoRepository(db)
	svc := todo.NewTodoService(repo, todo.NewConfigSwitcher(os.Getenv("TODO_SWITCH_CONFIG_PATH")))
	controller := todo.NewTodoController(svc)

	mux := http.NewServeMux()
	controller.Register(mux)

	addr := os.Getenv("TODO_HTTP_ADDR")
	if addr == "" {
		addr = ":8080"
	}
	server := &http.Server{
		Addr:              addr,
		Handler:           common.AuthInterceptor(mux),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	serverErr := make(chan error, 1)
	go func() {
		if listenErr := server.ListenAndServe(); listenErr != nil && !errors.Is(listenErr, http.ErrServerClosed) {
			logger.Error("http server stopped unexpectedly", "error", listenErr)
			serverErr <- listenErr
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	select {
	case <-stop:
		logger.Info("shutdown signal received")
	case err := <-serverErr:
		logger.Error("exiting due to server error", "error", err)
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if shutdownErr := server.Shutdown(shutdownCtx); shutdownErr != nil {
		logger.Error("graceful shutdown failed", "error", shutdownErr)
	}
}
