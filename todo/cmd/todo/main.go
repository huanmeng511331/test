package main

import (
	"database/sql"
	"log/slog"
	"net/http"
	"os"
	"time"

	_ "github.com/go-sql-driver/mysql"

	"todo-service/internal/todo"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	dsn := os.Getenv("TODO_DB_DSN")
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
	repo := todo.NewMySQLTodoRepository(db)
	service := todo.NewTodoService(repo, todo.ContextIdentityProvider{})
	controller := todo.NewTodoController(service, logger, todo.StaticSwitch(enabled))
	mux := http.NewServeMux()
	controller.Register(mux)

	addr := os.Getenv("TODO_LISTEN_ADDR")
	if addr == "" {
		addr = ":8080"
	}
	server := &http.Server{Addr: addr, Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	logger.Info("todo service starting", "addr", addr)
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		logger.Error("service stopped", "error", err)
		os.Exit(1)
	}
}
