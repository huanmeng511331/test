package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"todo/internal/todo"
)

const (
	serverAddr              = ":8080"
	readHeaderTimeout       = 5 * time.Second
	readTimeout             = 10 * time.Second
	writeTimeout            = 10 * time.Second
	idleTimeout             = 60 * time.Second
	shutdownGracefulTimeout = 10 * time.Second
)

func main() {
	// 降级说明：当前版本未接入 MySQL 驱动，默认使用内存仓储，进程重启数据会丢失；
	// 接入 MySQL 后按 TodoRepository 接口替换实现即可。
	log.Println("WARN: using in-memory repository (degraded mode), data will be lost on restart")
	repo := todo.NewMemoryTodoRepository()
	service := todo.NewTodoServiceImpl(repo)
	handler := todo.NewTodoHandler(service)
	mux := http.NewServeMux()
	handler.RegisterRoutes(mux)

	server := &http.Server{
		Addr:              serverAddr,
		Handler:           mux,
		ReadHeaderTimeout: readHeaderTimeout,
		ReadTimeout:       readTimeout,
		WriteTimeout:      writeTimeout,
		IdleTimeout:       idleTimeout,
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	serverErr := make(chan error, 1)
	go func() {
		log.Printf("todo server listening on %s", serverAddr)
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			serverErr <- err
		}
	}()

	select {
	case err := <-serverErr:
		log.Fatalf("server error: %v", err)
	case <-ctx.Done():
		log.Println("shutting down todo server")
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownGracefulTimeout)
	defer cancel()
	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Printf("graceful shutdown failed: %v", err)
		os.Exit(1)
	}
	log.Println("todo server stopped")
}
