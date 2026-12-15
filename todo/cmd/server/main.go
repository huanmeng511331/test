package main

import (
	"database/sql"
	"log/slog"
	"net/http"
	"os"
	"strconv"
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

	taskRepo := mysql.NewTodoTaskRepository(db)
	idemRepo := mysql.NewTodoIdempotentRepository(db)
	tx := mysql.NewTransactor(db)
	svc := service.NewTodoTaskService(taskRepo, idemRepo, tx)
	enabled := os.Getenv("TODO_TASK_CREATE_ENABLED") != "false"
	todoHandler := handler.NewTodoTaskHandler(svc, enabled, logger)

	mux := http.NewServeMux()
	mux.HandleFunc("/api/todo/task/create", todoHandler.CreateTask)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	server := &http.Server{
		Addr:              ":" + port,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
	}
	logger.Info("todo server starting", "port", port, "createEnabled", strconv.FormatBool(enabled))
	if err = server.ListenAndServe(); err != nil {
		logger.Error("server stopped", "error", err)
		os.Exit(1)
	}
}
