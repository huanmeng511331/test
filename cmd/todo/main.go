// Command todo 启动待办事项 HTTP 服务。
package main

import (
	"database/sql"
	"log/slog"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	_ "github.com/go-sql-driver/mysql"

	"todoapp/internal/todo"
)

// headerAuthenticator 从网关注入的请求头解析登录态，实际部署由全局拦截器替换。
type headerAuthenticator struct{}

// Authenticate 解析 X-User-Id / X-Tenant-Id / X-Permissions 请求头。
func (headerAuthenticator) Authenticate(r *http.Request) (todo.AuthContext, bool) {
	userID, err := strconv.ParseInt(r.Header.Get("X-User-Id"), 10, 64)
	if err != nil || userID <= 0 {
		return todo.AuthContext{}, false
	}
	tenantID, err := strconv.ParseInt(r.Header.Get("X-Tenant-Id"), 10, 64)
	if err != nil || tenantID < 0 {
		return todo.AuthContext{}, false
	}
	permissions := make([]string, 0)
	for _, p := range strings.Split(r.Header.Get("X-Permissions"), ",") {
		if trimmed := strings.TrimSpace(p); trimmed != "" {
			permissions = append(permissions, trimmed)
		}
	}
	return todo.AuthContext{UserID: userID, TenantID: tenantID, Permissions: permissions}, true
}

func main() {
	dsn := os.Getenv("TODO_DB_DSN")
	if dsn == "" {
		slog.Error("missing TODO_DB_DSN environment variable")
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
	mux.Handle("/api/todo/create", todo.NewHandler(svc, headerAuthenticator{}))

	addr := os.Getenv("TODO_LISTEN_ADDR")
	if addr == "" {
		addr = ":8080"
	}
	slog.Info("todo service listening", "addr", addr)
	if err := http.ListenAndServe(addr, mux); err != nil {
		slog.Error("todo service stopped", "error", err)
		os.Exit(1)
	}
}
