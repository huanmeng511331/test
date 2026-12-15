package main

import (
	"log"
	"net/http"

	"todo/internal/todo"
)

func main() {
	repo := todo.NewMemoryTodoRepository()
	service := todo.NewTodoServiceImpl(repo)
	handler := todo.NewTodoHandler(service)
	mux := http.NewServeMux()
	handler.RegisterRoutes(mux)
	log.Println("todo server listening on :8080")
	if err := http.ListenAndServe(":8080", mux); err != nil {
		log.Fatal(err)
	}
}
