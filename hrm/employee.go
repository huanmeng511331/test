package hrm

import (
	"sort"
	"strings"
	"sync"
	"time"
	"unicode/utf8"
)

// Gender is the employee's gender.
type Gender int

const (
	GenderUnknown Gender = 0
	GenderMale    Gender = 1
	GenderFemale  Gender = 2
)

// EmployeeStatus is the employee's employment status.
type EmployeeStatus int

const (
	StatusActive    EmployeeStatus = 0
	StatusProbation EmployeeStatus = 1
	StatusLeft      EmployeeStatus = 2
)

const (
	maxEmployeeNoLen   = 32
	maxEmployeeNameLen = 64
)

// Employee is a stored employee record. Callers only ever receive copies.
type Employee struct {
	ID           int64
	No           string // 工号，全局唯一（大小写敏感精确匹配）
	Name         string
	Gender       Gender
	Email        string // 可空；非空时全局唯一（忽略大小写）
	Phone        string
	DepartmentID int64 // 0 表示未分配
	JobTitle     string
	HireDate     time.Time // UTC 日粒度
	Status       EmployeeStatus
	LeaveDate    *time.Time // 仅 Status==StatusLeft 时非空
}

// EmployeeInput carries the user-supplied fields for creating or updating an
// employee. ID and LeaveDate are managed by the service.
type EmployeeInput struct {
	No           string
	Name         string
	Gender       Gender
	Email        string
	Phone        string
	DepartmentID int64
	JobTitle     string
	HireDate     time.Time
	Status       EmployeeStatus
	// LeaveDate is only honored on create when Status is StatusLeft.
	LeaveDate *time.Time
}

// EmployeeFilter selects employees for ListEmployees. Zero values mean "no
// filter" except Status, where nil means "no filter".
type EmployeeFilter struct {
	DepartmentID int64 // >0 精确匹配
	Status       *EmployeeStatus
	Keyword      string // 对 No/Name/Email 做不区分大小写子串匹配
}

// EmployeeService is an in-memory, concurrency-safe employee store.
type EmployeeService struct {
	mu        sync.RWMutex
	employees map[int64]*Employee
	nextID    int64
}

// NewEmployeeService returns an empty EmployeeService.
func NewEmployeeService() *EmployeeService {
	return &EmployeeService{employees: make(map[int64]*Employee)}
}

// dayOf normalizes t to UTC midnight at day granularity. A zero time stays zero.
func dayOf(t time.Time) time.Time {
	if t.IsZero() {
		return time.Time{}
	}
	y, m, d := t.Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

// validateInput normalizes and validates in, returning the cleaned input.
func validateInput(in EmployeeInput) (EmployeeInput, error) {
	in.No = strings.TrimSpace(in.No)
	if in.No == "" || utf8.RuneCountInString(in.No) > maxEmployeeNoLen {
		return in, ErrInvalidInput
	}
	in.Name = strings.TrimSpace(in.Name)
	if in.Name == "" || utf8.RuneCountInString(in.Name) > maxEmployeeNameLen {
		return in, ErrInvalidInput
	}
	in.Email = strings.TrimSpace(in.Email)
	if in.Email != "" && !strings.Contains(in.Email, "@") {
		return in, ErrInvalidInput
	}
	in.Phone = strings.TrimSpace(in.Phone)
	in.JobTitle = strings.TrimSpace(in.JobTitle)
	if in.Gender < GenderUnknown || in.Gender > GenderFemale {
		return in, ErrInvalidInput
	}
	if in.Status < StatusActive || in.Status > StatusLeft {
		return in, ErrInvalidInput
	}
	if in.HireDate.IsZero() {
		return in, ErrInvalidInput
	}
	in.HireDate = dayOf(in.HireDate)
	if in.DepartmentID < 0 {
		return in, ErrInvalidInput
	}
	return in, nil
}

// noTaken reports whether no is used by an employee other than excludeID.
// Caller must hold the lock.
func (s *EmployeeService) noTaken(no string, excludeID int64) bool {
	for id, e := range s.employees {
		if id == excludeID {
			continue
		}
		if e.No == no {
			return true
		}
	}
	return false
}

// emailTaken reports whether email is used by an employee other than
// excludeID. Comparison is case-insensitive and empty emails never collide.
// Caller must hold the lock.
func (s *EmployeeService) emailTaken(email string, excludeID int64) bool {
	if email == "" {
		return false
	}
	lower := strings.ToLower(email)
	for id, e := range s.employees {
		if id == excludeID {
			continue
		}
		if e.Email != "" && strings.ToLower(e.Email) == lower {
			return true
		}
	}
	return false
}

// CreateEmployee validates in, assigns a new ID and stores the employee.
func (s *EmployeeService) CreateEmployee(in EmployeeInput) (*Employee, error) {
	clean, err := validateInput(in)
	if err != nil {
		return nil, err
	}
	if clean.Status == StatusLeft && (in.LeaveDate == nil || in.LeaveDate.IsZero()) {
		return nil, ErrInvalidInput
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if s.noTaken(clean.No, 0) {
		return nil, ErrDuplicateNo
	}
	if s.emailTaken(clean.Email, 0) {
		return nil, ErrDuplicateEmail
	}

	var leave *time.Time
	if clean.Status == StatusLeft {
		d := dayOf(*in.LeaveDate)
		leave = &d
	}

	s.nextID++
	e := &Employee{
		ID:           s.nextID,
		No:           clean.No,
		Name:         clean.Name,
		Gender:       clean.Gender,
		Email:        clean.Email,
		Phone:        clean.Phone,
		DepartmentID: clean.DepartmentID,
		JobTitle:     clean.JobTitle,
		HireDate:     clean.HireDate,
		Status:       clean.Status,
		LeaveDate:    leave,
	}
	s.employees[e.ID] = e
	return copyEmployee(e), nil
}

// GetEmployee returns a copy of the employee with the given ID.
func (s *EmployeeService) GetEmployee(id int64) (*Employee, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	e, ok := s.employees[id]
	if !ok {
		return nil, ErrNotFound
	}
	return copyEmployee(e), nil
}

// UpdateEmployee replaces the editable fields of an existing employee.
// It cannot transition an employee to StatusLeft; use the movement service.
func (s *EmployeeService) UpdateEmployee(id int64, in EmployeeInput) (*Employee, error) {
	clean, err := validateInput(in)
	if err != nil {
		return nil, err
	}
	if clean.Status == StatusLeft {
		return nil, ErrInvalidInput
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	e, ok := s.employees[id]
	if !ok {
		return nil, ErrNotFound
	}
	if s.noTaken(clean.No, id) {
		return nil, ErrDuplicateNo
	}
	if s.emailTaken(clean.Email, id) {
		return nil, ErrDuplicateEmail
	}

	e.No = clean.No
	e.Name = clean.Name
	e.Gender = clean.Gender
	e.Email = clean.Email
	e.Phone = clean.Phone
	e.DepartmentID = clean.DepartmentID
	e.JobTitle = clean.JobTitle
	e.HireDate = clean.HireDate
	e.Status = clean.Status
	return copyEmployee(e), nil
}

// DeleteEmployee removes the employee, releasing its No and Email uniqueness.
func (s *EmployeeService) DeleteEmployee(id int64) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.employees[id]; !ok {
		return ErrNotFound
	}
	delete(s.employees, id)
	return nil
}

// mutate atomically applies fn to a copy of the stored employee with the given
// ID and writes the result back. It returns ErrNotFound when the employee does
// not exist. fn may reject the change by returning an error; in that case the
// stored employee is left untouched. Uniqueness invariants (No, Email) and
// field-level validity are re-checked before the copy replaces the stored
// record, so fn cannot introduce a partially-invalid state.
func (s *EmployeeService) mutate(id int64, fn func(e *Employee) error) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	stored, ok := s.employees[id]
	if !ok {
		return ErrNotFound
	}
	next := copyEmployee(stored)
	if err := fn(next); err != nil {
		return err
	}
	if next.ID != id {
		return ErrInvalidInput
	}
	if err := validateEmployeeState(next); err != nil {
		return err
	}
	if s.noTaken(next.No, id) {
		return ErrDuplicateNo
	}
	if s.emailTaken(next.Email, id) {
		return ErrDuplicateEmail
	}
	s.employees[id] = next
	return nil
}

// validateEmployeeState checks the invariants of a fully-formed employee
// record. Caller must hold the lock.
func validateEmployeeState(e *Employee) error {
	if e.No == "" || utf8.RuneCountInString(e.No) > maxEmployeeNoLen {
		return ErrInvalidInput
	}
	if strings.TrimSpace(e.Name) == "" || utf8.RuneCountInString(e.Name) > maxEmployeeNameLen {
		return ErrInvalidInput
	}
	if e.Email != "" && !strings.Contains(e.Email, "@") {
		return ErrInvalidInput
	}
	if e.Gender < GenderUnknown || e.Gender > GenderFemale {
		return ErrInvalidInput
	}
	if e.Status < StatusActive || e.Status > StatusLeft {
		return ErrInvalidInput
	}
	if e.HireDate.IsZero() || e.DepartmentID < 0 {
		return ErrInvalidInput
	}
	if e.Status == StatusLeft && e.LeaveDate == nil {
		return ErrInvalidInput
	}
	if e.Status != StatusLeft && e.LeaveDate != nil {
		return ErrInvalidInput
	}
	return nil
}

// ListEmployees returns copies of employees matching f, sorted by ID ascending.
func (s *EmployeeService) ListEmployees(f EmployeeFilter) []*Employee {
	keyword := strings.ToLower(strings.TrimSpace(f.Keyword))

	s.mu.RLock()
	defer s.mu.RUnlock()

	out := make([]*Employee, 0, len(s.employees))
	for _, e := range s.employees {
		if f.DepartmentID > 0 && e.DepartmentID != f.DepartmentID {
			continue
		}
		if f.Status != nil && e.Status != *f.Status {
			continue
		}
		if keyword != "" && !employeeMatchesKeyword(e, keyword) {
			continue
		}
		out = append(out, copyEmployee(e))
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

func employeeMatchesKeyword(e *Employee, keyword string) bool {
	return strings.Contains(strings.ToLower(e.No), keyword) ||
		strings.Contains(strings.ToLower(e.Name), keyword) ||
		strings.Contains(strings.ToLower(e.Email), keyword)
}

// copyEmployee returns a deep copy of e (including LeaveDate).
func copyEmployee(e *Employee) *Employee {
	c := *e
	if e.LeaveDate != nil {
		d := *e.LeaveDate
		c.LeaveDate = &d
	}
	return &c
}
