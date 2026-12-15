package main

import (
	"database/sql"
	"log/slog"
	"net/http"
	"os"
	"time"

	_ "github.com/go-sql-driver/mysql"

	"todoapp/todo"
)

// main 启动待办服务：注册 /api/todo/create。环境变量 TODO_DSN 指定 MySQL 连接串。
func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	dsn := os.Getenv("TODO_DSN")
	if dsn == "" {
		logger.Error("missing TODO_DSN")
		os.Exit(1)
	}
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		logger.Error("open db failed", "err", err)
		os.Exit(1)
	}
	defer db.Close()
	db.SetConnMaxLifetime(5 * time.Minute)
	db.SetMaxOpenConns(20)
	db.SetMaxIdleConns(10)

	repo := todo.NewMysqlTodoRepository(db)
	service := todo.NewTodoService(repo, logger, time.Now)
	handler := todo.NewTodoHandler(service, logger, nil, todo.FromRequest)
	mux := http.NewServeMux()
	handler.RegisterRoutes(mux)

	addr := os.Getenv("TODO_ADDR")
	if addr == "" {
		addr = ":8080"
	}
	logger.Info("todo server starting", "addr", addr)
	if err := http.ListenAndServe(addr, mux); err != nil {
		logger.Error("server exited", "err", err)
		os.Exit(1)
	}
}
