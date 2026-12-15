// Command todo-server 是待办服务的 HTTP 入口。
package main

import (
	"database/sql"
	"log/slog"
	"net/http"
	"os"
	"time"

	_ "github.com/go-sql-driver/mysql"

	"todo-service/internal/todo/controller"
	"todo-service/internal/todo/repository"
	"todo-service/internal/todo/service"
)

const (
	defaultAddr  = ":8080"
	defaultDSN   = "root:root@tcp(127.0.0.1:3306)/todo?parseTime=true&charset=utf8mb4"
	dialTimeout  = 5 * time.Second
	maxConns     = 20
	maxIdleConns = 10
	connMaxLife  = 30 * time.Minute
	shutdownWait = 10 * time.Second
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	dsn := getenv("DB_DSN", defaultDSN)
	addr := getenv("HTTP_ADDR", defaultAddr)

	db, err := sql.Open("mysql", dsn)
	if err != nil {
		logger.Error("open database failed", "err", err)
		os.Exit(1)
	}
	db.SetMaxOpenConns(maxConns)
	db.SetMaxIdleConns(maxIdleConns)
	db.SetConnMaxLifetime(connMaxLife)
	defer db.Close()

	repo := repository.NewMySQLTodoRepository(db)
	svc := service.NewTodoServiceImpl(repo, logger)
	ctrl := controller.NewTodoController(svc, logger)

	mux := http.NewServeMux()
	ctrl.RegisterRoutes(mux)

	server := &http.Server{
		Addr:              addr,
		Handler:           mux,
		ReadHeaderTimeout: dialTimeout,
	}
	logger.Info("todo-server starting", "addr", addr)
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		logger.Error("http server exited with error", "err", err)
		os.Exit(1)
	}
}

// getenv 读取环境变量，缺省返回默认值。
func getenv(key string, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
