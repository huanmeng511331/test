// Command todo-server 启动待办事项服务（系分 2 应用集成架构：Go 标准库 net/http 单体 + MySQL 单写）。
//
// 环境变量配置（生产通过内部配置平台下发；开关秒级生效，系分 7.3）：
//   - TODO_SERVER_ADDR    监听地址，缺省 :8080
//   - TODO_DB_DSN         MySQL DSN，缺省本机示例（charset=utf8mb4&parseTime=true&loc=Local）
//   - TODO_CREATE_ENABLED 创建入口开关，缺省开启；false/0 关闭（返回“系统维护中”）
package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	_ "github.com/go-sql-driver/mysql" // 注册 MySQL 驱动：database/sql 接口唯一第三方依赖（系分 5.1.4 选型①）

	"todoapp/internal/todo"
	"todoapp/internal/webconsole"
)

// 服务配置默认值。
const (
	defaultServerAddr = ":8080"
	defaultDBDSN      = "todo:todo@tcp(127.0.0.1:3306)/todo?charset=utf8mb4&parseTime=true&loc=Local"
)

// 数据库连接池配置（系分 6.3：连接池上限 + 获取超时快速失败；写超时由 Service 层 2s 控制）。
const (
	dbMaxOpenConns    = 20
	dbMaxIdleConns    = 10
	dbConnMaxLifetime = 30 * time.Minute
	dbConnMaxIdleTime = 5 * time.Minute
	dbPingTimeout     = 5 * time.Second
)

// HTTP 服务超时与优雅退出窗口（系分 6.3 边界防护：排空在途请求后退出）。
const (
	readHeaderTimeout = 5 * time.Second
	readTimeout       = 10 * time.Second
	writeTimeout      = 10 * time.Second
	idleTimeout       = 60 * time.Second
	shutdownTimeout   = 10 * time.Second
)

func main() {
	if err := run(); err != nil {
		slog.Error("todo-server exited with error", "err", err)
		os.Exit(1)
	}
}

// run 承载服务生命周期，便于错误统一返回与退出码控制。
func run() error {
	// 结构化 JSON 日志输出到 stdout（内部日志采集约定）。
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	db, err := openDB()
	if err != nil {
		return err
	}
	defer db.Close()

	repository := todo.NewMySQLTodoItemRepository(db)
	service := todo.NewTodoItemService(repository)
	handler := todo.NewTodoHandler(service, todo.CreateEnabled, logger)

	server := &http.Server{
		Addr:              envOrDefault("TODO_SERVER_ADDR", defaultServerAddr),
		Handler:           todo.NewServer(handler.AddItem, webconsole.Handler(), logger),
		ReadHeaderTimeout: readHeaderTimeout,
		ReadTimeout:       readTimeout,
		WriteTimeout:      writeTimeout,
		IdleTimeout:       idleTimeout,
	}

	// 进程优雅退出：收到 SIGINT/SIGTERM 后排空在途请求再退出（系分 6.3）。
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	errCh := make(chan error, 1)
	go func() {
		logger.Info("todo-server listening", "addr", server.Addr)
		errCh <- server.ListenAndServe()
	}()

	select {
	case err := <-errCh:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			return fmt.Errorf("http server: %w", err)
		}
		return nil
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
		defer cancel()
		if err := server.Shutdown(shutdownCtx); err != nil {
			return fmt.Errorf("graceful shutdown: %w", err)
		}
		logger.Info("todo-server stopped gracefully")
		return nil
	}
}

// openDB 打开 MySQL 连接、配置连接池并做启动连通性检查（快速暴露配置问题）。
func openDB() (*sql.DB, error) {
	db, err := sql.Open("mysql", envOrDefault("TODO_DB_DSN", defaultDBDSN))
	if err != nil {
		return nil, fmt.Errorf("open mysql: %w", err)
	}
	db.SetMaxOpenConns(dbMaxOpenConns)
	db.SetMaxIdleConns(dbMaxIdleConns)
	db.SetConnMaxLifetime(dbConnMaxLifetime)
	db.SetConnMaxIdleTime(dbConnMaxIdleTime)

	ctx, cancel := context.WithTimeout(context.Background(), dbPingTimeout)
	defer cancel()
	if err := db.PingContext(ctx); err != nil {
		db.Close()
		return nil, fmt.Errorf("ping mysql (check TODO_DB_DSN): %w", err)
	}
	return db, nil
}

// envOrDefault 读取环境变量，为空时返回默认值。
func envOrDefault(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
