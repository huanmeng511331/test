// Package todo provides the domain model and an in-memory store for
// daily todo items. The minimum closed loop supports creation only:
// a name plus an optional description.
package todo

import (
	"fmt"
	"sync"
	"time"
)

// Todo is a single todo item created by an internal user.
type Todo struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	CreatedAt   time.Time `json:"createdAt"`
}

// Store keeps created todos in memory and is safe for concurrent use.
// The minimum loop only needs creation, so Add is the only mutation.
type Store struct {
	mu    sync.Mutex
	items []Todo
	next  int64
}

// NewStore returns an empty in-memory todo store.
func NewStore() *Store {
	return &Store{}
}

// Add creates a new todo from name and description, stores it, and
// returns the created item with its ID and creation time assigned.
// IDs are sequential and formatted as "todo-%06d".
func (s *Store) Add(name, description string) Todo {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.next++
	item := Todo{
		ID:          fmt.Sprintf("todo-%06d", s.next),
		Name:        name,
		Description: description,
		CreatedAt:   time.Now(),
	}
	s.items = append(s.items, item)

	return item
}
