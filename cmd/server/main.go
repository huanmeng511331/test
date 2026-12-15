package main

import (
	"context"
	"database/sql"
	"errors"
	"log"
	"net/http"
	"os"
	"time"

	"todo/internal/todo"
)

const (
	defaultAddr  = ":8080"
	dsnEnvKey    = "TODO_DB_DSN"
	addrEnvKey   = "TODO_ADDR"
	enableSwitch = "TODO_CREATE_ENABLED"
	repoEnvKey   = "TODO_REPO"
	repoMemory   = "memory"
)

func main() {
	repo, cleanup, err := buildRepository()
	if err != nil {
		log.Fatalf("init repository failed: %v", err)
	}
	defer cleanup()

	service := todo.NewTodoItemServiceImpl(repo)
	if os.Getenv(enableSwitch) == "false" {
		service.SetCreateEnabled(false)
	}

	addr := os.Getenv(addrEnvKey)
	if addr == "" {
		addr = defaultAddr
	}
	server := &http.Server{
		Addr:              addr,
		Handler:           todo.NewRouter(service),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	log.Printf("todo server listening on %s", addr)
	if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatalf("server exited: %v", err)
	}
}

func buildRepository() (todo.TodoItemRepository, func(), error) {
	if os.Getenv(repoEnvKey) == repoMemory {
		log.Printf("%s=%s, use in-memory repository", repoEnvKey, repoMemory)
		return todo.NewMemoryTodoItemRepository(), func() {}, nil
	}
	dsn := os.Getenv(dsnEnvKey)
	if dsn == "" {
		return nil, nil, errors.New("TODO_DB_DSN is required unless TODO_REPO=memory")
	}
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, nil, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if err := db.PingContext(ctx); err != nil {
		_ = db.Close()
		return nil, nil, err
	}
	return todo.NewMySQLTodoItemRepository(db), func() { _ = db.Close() }, nil
}
