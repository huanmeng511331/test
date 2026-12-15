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

	"aiwork/todo/internal/handler"
	"aiwork/todo/internal/repo/mysql"
	"aiwork/todo/internal/service"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	dsn := os.Getenv("TODO_MYSQL_DSN")
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		logger.Error("open mysql failed", "error", err)
		os.Exit(1)
	}
	db.SetMaxOpenConns(20)
	db.SetMaxIdleConns(10)
	db.SetConnMaxLifetime(30 * time.Minute)
	pingCtx, cancelPing := context.WithTimeout(context.Background(), 3*time.Second)
	if err = db.PingContext(pingCtx); err != nil {
		cancelPing()
		logger.Error("ping mysql failed", "error", err)
		os.Exit(1)
	}
	cancelPing()
	defer func() {
		if closeErr := db.Close(); closeErr != nil {
			logger.Warn("close mysql failed", "error", closeErr)
		}
	}()

	taskRepo := mysql.NewTodoTaskRepository(db)
	idemRepo := mysql.NewTodoIdempotentRepository(db)
	tx := mysql.NewTransactor(db)
	svc := service.NewTodoTaskService(taskRepo, idemRepo, tx)
	enabled := os.Getenv("TODO_TASK_CREATE_ENABLED") != "false"
	todoHandler := handler.NewTodoTaskHandler(svc, enabled, logger)

	mux := http.NewServeMux()
	mux.HandleFunc("/api/todo/task/create", todoHandler.CreateTask)
	gatewayToken := os.Getenv("TODO_GATEWAY_TOKEN")
	handlerWithGateway := handler.RequireGateway(gatewayToken, logger, mux)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	server := &http.Server{
		Addr:              ":" + port,
		Handler:           handlerWithGateway,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
	}
	logger.Info("todo server starting", "port", port, "createEnabled", strconv.FormatBool(enabled))
	errCh := make(chan error, 1)
	go func() {
		errCh <- server.ListenAndServe()
	}()
	signalCh := make(chan os.Signal, 1)
	signal.Notify(signalCh, syscall.SIGINT, syscall.SIGTERM)
	select {
	case err = <-errCh:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("server stopped", "error", err)
			os.Exit(1)
		}
	case sig := <-signalCh:
		logger.Info("server shutting down", "signal", sig.String())
		shutdownCtx, cancelShutdown := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancelShutdown()
		if shutdownErr := server.Shutdown(shutdownCtx); shutdownErr != nil {
			logger.Error("server shutdown failed", "error", shutdownErr)
			os.Exit(1)
		}
		if serveErr := <-errCh; serveErr != nil && !errors.Is(serveErr, http.ErrServerClosed) {
			logger.Error("server stopped", "error", serveErr)
			os.Exit(1)
		}
	}
}
