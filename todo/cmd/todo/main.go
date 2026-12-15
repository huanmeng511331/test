package main

import (
	"context"
	"database/sql"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	_ "github.com/go-sql-driver/mysql"

	"todo-service/internal/todo"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	dsn := todo.ApplyDSNTimeouts(os.Getenv("TODO_DB_DSN"), todo.DBWriteTimeout)
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		logger.Error("open database failed", "error", err)
		os.Exit(1)
	}
	defer db.Close()
	db.SetMaxOpenConns(20)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(30 * time.Minute)

	enabled := os.Getenv("TODO_CREATE_ENABLED") != "false"
	metrics := todo.NewMemoryMetrics()
	repo := todo.NewMySQLTodoRepository(db)
	service := todo.NewTodoService(repo, todo.ContextIdentityProvider{}, todo.WithServiceMetrics(metrics))
	controllerOpts := []todo.ControllerOption{
		todo.WithMetrics(metrics),
		todo.WithPinger(db),
	}
	if secret := os.Getenv("TODO_GATEWAY_SIGNATURE_SECRET"); secret != "" {
		controllerOpts = append(controllerOpts, todo.WithGatewayVerifier(todo.NewHMACGatewayVerifier(secret)))
	}
	controller := todo.NewTodoController(service, logger, todo.StaticSwitch(enabled), controllerOpts...)
	mux := http.NewServeMux()
	controller.Register(mux)

	addr := os.Getenv("TODO_LISTEN_ADDR")
	if addr == "" {
		addr = ":8080"
	}
	server := &http.Server{
		Addr:              addr,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	shutdownDone := make(chan struct{})
	go func() {
		defer close(shutdownDone)
		signalCh := make(chan os.Signal, 1)
		signal.Notify(signalCh, syscall.SIGINT, syscall.SIGTERM)
		<-signalCh
		ctx, cancel := context.WithTimeout(context.Background(), todo.ShutdownTimeout)
		defer cancel()
		if err := server.Shutdown(ctx); err != nil {
			logger.Error("graceful shutdown failed", "error", err)
		}
	}()

	logger.Info("todo service starting", "addr", addr)
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		logger.Error("service stopped", "error", err)
		os.Exit(1)
	}
	<-shutdownDone
}
