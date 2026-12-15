// Package server exposes the HTTP interface of the todo service for
// internal users. The minimum closed loop supports creation only.
package server

import (
	"encoding/json"
	"net/http"
	"strings"

	"todo/internal/todo"
)

// Server serves the todo HTTP API on top of a todo store.
type Server struct {
	store *todo.Store
}

// New returns a Server wired to the given todo store.
func New(store *todo.Store) *Server {
	return &Server{store: store}
}

// Routes returns the HTTP handler with the todo routes registered.
func (s *Server) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/todos", s.handleCreate)
	return mux
}

// createTodoRequest is the JSON body accepted by POST /todos.
type createTodoRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

// errorResponse is the JSON body returned for failed requests.
type errorResponse struct {
	Error string `json:"error"`
}

// handleCreate creates a todo item from a JSON body.
func (s *Server) handleCreate(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		writeJSON(w, http.StatusMethodNotAllowed, errorResponse{Error: "method not allowed"})
		return
	}

	var req createTodoRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, errorResponse{Error: "invalid JSON body"})
		return
	}

	req.Name = strings.TrimSpace(req.Name)
	if req.Name == "" {
		writeJSON(w, http.StatusBadRequest, errorResponse{Error: "name is required"})
		return
	}

	created := s.store.Add(req.Name, strings.TrimSpace(req.Description))
	writeJSON(w, http.StatusCreated, created)
}

// writeJSON responds with the given status and a JSON-encoded body.
func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}
