// Package hr provides an in-memory employee records service (CRUD) for HR
// management. Every HRService method is safe for concurrent use.
package hr

import (
	"errors"
	"sort"
	"sync"
	"time"
)

// EmployeeStatus is the employment status of an employee.
type EmployeeStatus string

const (
	StatusActive   EmployeeStatus = "active"
	StatusResigned EmployeeStatus = "resigned"
)

// Employee is a single employee record.
type Employee struct {
	ID         string
	Name       string
	Department string
	Position   string
	Salary     float64
	Status     EmployeeStatus
	HiredAt    time.Time
}

var (
	ErrDuplicateEmployee = errors.New("hr: duplicate employee id")
	ErrEmployeeNotFound  = errors.New("hr: employee not found")
)

// Validation errors are unexported on purpose: the public contract only
// guarantees the two sentinel errors above, so callers treat validation
// failures as ordinary non-nil errors.
var (
	errEmptyID         = errors.New("hr: employee id must not be empty")
	errEmptyName       = errors.New("hr: employee name must not be empty")
	errEmptyDepartment = errors.New("hr: employee department must not be empty")
	errNegativeSalary  = errors.New("hr: salary must not be negative")
)

// HRService is an in-memory employee store. All methods are safe for
// concurrent use; read paths take the read lock and never leak the
// internal map.
type HRService struct {
	mu        sync.RWMutex
	employees map[string]Employee
}

// NewHRService returns an empty, ready-to-use HRService.
func NewHRService() *HRService {
	return &HRService{employees: make(map[string]Employee)}
}

// Add validates e, applies defaults (empty Status -> StatusActive, zero
// HiredAt -> time.Now().UTC()), and stores a copy; the caller's struct is
// never modified. A duplicate ID yields ErrDuplicateEmployee.
func (s *HRService) Add(e Employee) error {
	stored, err := normalize(e)
	if err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.employees[stored.ID]; exists {
		return ErrDuplicateEmployee
	}
	s.employees[stored.ID] = stored
	return nil
}

// Get returns a copy of the employee with the given id, or
// ErrEmployeeNotFound.
func (s *HRService) Get(id string) (Employee, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	e, ok := s.employees[id]
	if !ok {
		return Employee{}, ErrEmployeeNotFound
	}
	return e, nil
}

// Update validates e (same rules and defaults as Add) and replaces the whole
// record identified by e.ID. A missing ID yields ErrEmployeeNotFound;
// validation errors take precedence over the not-found check.
func (s *HRService) Update(e Employee) error {
	stored, err := normalize(e)
	if err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.employees[stored.ID]; !exists {
		return ErrEmployeeNotFound
	}
	s.employees[stored.ID] = stored
	return nil
}

// Delete removes the employee with the given id, or returns
// ErrEmployeeNotFound.
func (s *HRService) Delete(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.employees[id]; !exists {
		return ErrEmployeeNotFound
	}
	delete(s.employees, id)
	return nil
}

// List returns a defensive copy of all employees sorted by ID ascending.
func (s *HRService) List() []Employee {
	return s.filter(func(Employee) bool { return true })
}

// FindByDepartment returns a defensive copy of the employees whose
// Department equals dept, sorted by ID ascending.
func (s *HRService) FindByDepartment(dept string) []Employee {
	return s.filter(func(e Employee) bool { return e.Department == dept })
}

// FindByStatus returns a defensive copy of the employees with the given
// status, sorted by ID ascending.
func (s *HRService) FindByStatus(status EmployeeStatus) []Employee {
	return s.filter(func(e Employee) bool { return e.Status == status })
}

// Count returns the number of stored employees.
func (s *HRService) Count() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.employees)
}

// filter snapshots the employees matching pred under the read lock. Employee
// holds only value types, so a slice of copied structs is a full defensive
// copy and mutations by callers cannot reach the internal map.
func (s *HRService) filter(pred func(Employee) bool) []Employee {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]Employee, 0, len(s.employees))
	for _, e := range s.employees {
		if pred(e) {
			out = append(out, e)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

// normalize validates e and applies defaults, returning a storable copy.
func normalize(e Employee) (Employee, error) {
	if e.ID == "" {
		return Employee{}, errEmptyID
	}
	if e.Name == "" {
		return Employee{}, errEmptyName
	}
	if e.Department == "" {
		return Employee{}, errEmptyDepartment
	}
	if !(e.Salary >= 0) {
		return Employee{}, errNegativeSalary
	}
	if e.Status == "" {
		e.Status = StatusActive
	}
	if e.HiredAt.IsZero() {
		e.HiredAt = time.Now().UTC()
	}
	return e, nil
}
