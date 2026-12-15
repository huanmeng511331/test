package main

import (
	"flag"
	"log"
	"net/http"

	"todo/internal/server"
	"todo/internal/todo"
)

func main() {
	addr := flag.String("addr", ":8080", "HTTP listen address")
	flag.Parse()

	handler := server.New(todo.NewStore()).Routes()

	log.Printf("todo service listening on %s (create todos via POST /todos)", *addr)
	if err := http.ListenAndServe(*addr, handler); err != nil {
		log.Fatalf("server stopped: %v", err)
	}
}
