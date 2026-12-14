package hrm

import (
	"sort"
	"strings"
	"sync"
	"time"
)

// ChangeType classifies a personnel change recorded in the audit trail.
type ChangeType int

const (
	// ChangeHire records an employee joining the company.
	ChangeHire ChangeType = iota + 1
	// ChangeTransfer records a move between departments.
	ChangeTransfer
	// ChangePromotion records a job title change.
	ChangePromotion
	// ChangeResign records an employee leaving the company.
	ChangeResign
)

// PersonnelChange is one immutable entry in an employee's change history.
// FromDeptID is 0 for hires and ToDeptID keeps the department for promotions.
type PersonnelChange struct {
	ID            int64
	EmployeeID    int64
	Type          ChangeType
	FromDeptID    int64
	ToDeptID      int64
	FromTitle     string
	ToTitle       string
	EffectiveDate time.Time // UTC 日粒度
	Reason        string
	RecordedAt    time.Time
}

// HireInput carries the employee fields supplied when hiring.
type HireInput struct {
	No           string
	Name         string
	Gender       Gender
	Email        string
	Phone        string
	DepartmentID int64
	JobTitle     string
	HireDate     time.Time
	Status       EmployeeStatus
}

// PersonnelService records personnel movements and keeps the employee store in
// sync. It is safe for concurrent use.
type PersonnelService struct {
	mu       sync.RWMutex
	changes  map[int64][]*PersonnelChange // employeeID -> changes in insertion order
	nextID   int64
	employee *EmployeeService
	dept     *DepartmentService
}

// NewPersonnelService returns a PersonnelService backed by the given employee
// and department stores. Nil stores are tolerated: every method then returns
// ErrInvalidInput instead of panicking.
func NewPersonnelService(employees *EmployeeService, departments *DepartmentService) *PersonnelService {
	return &PersonnelService{
		changes:  make(map[int64][]*PersonnelChange),
		employee: employees,
		dept:     departments,
	}
}

// ready reports whether the service can operate.
func (s *PersonnelService) ready() bool {
	return s != nil && s.employee != nil && s.dept != nil
}

// ensureDepartment validates that deptID exists when it is non-zero. A zero
// department means "unassigned" and is always accepted.
func (s *PersonnelService) ensureDepartment(deptID int64) error {
	if deptID == 0 {
		return nil
	}
	if _, err := s.dept.GetDepartment(deptID); err != nil {
		return err
	}
	return nil
}

// appendChange stores a copy of c and returns a copy of the stored record.
func (s *PersonnelService) appendChange(c PersonnelChange) *PersonnelChange {
	s.nextID++
	c.ID = s.nextID
	c.RecordedAt = time.Now().UTC()
	stored := c
	s.changes[c.EmployeeID] = append(s.changes[c.EmployeeID], &stored)
	out := stored
	return &out
}

// Hire creates an employee and records the hire event.
func (s *PersonnelService) Hire(in HireInput) (*Employee, error) {
	if !s.ready() {
		return nil, ErrInvalidInput
	}
	if in.DepartmentID < 0 {
		return nil, ErrInvalidInput
	}
	// A hire event cannot create an already-departed employee: departure is
	// recorded through Resign, which also supplies the leave date.
	if in.Status == StatusLeft {
		return nil, ErrInvalidInput
	}
	// Validate the department before creating anything so a failure leaves no
	// orphan employee behind.
	if err := s.ensureDepartment(in.DepartmentID); err != nil {
		return nil, err
	}

	emp, err := s.employee.CreateEmployee(EmployeeInput{
		No:           in.No,
		Name:         in.Name,
		Gender:       in.Gender,
		Email:        in.Email,
		Phone:        in.Phone,
		DepartmentID: in.DepartmentID,
		JobTitle:     in.JobTitle,
		HireDate:     in.HireDate,
		Status:       in.Status,
	})
	if err != nil {
		return nil, err
	}

	s.mu.Lock()
	s.appendChange(PersonnelChange{
		EmployeeID:    emp.ID,
		Type:          ChangeHire,
		FromDeptID:    0,
		ToDeptID:      emp.DepartmentID,
		FromTitle:     "",
		ToTitle:       emp.JobTitle,
		EffectiveDate: emp.HireDate,
	})
	s.mu.Unlock()
	return emp, nil
}

// Transfer moves an employee to another department and records the change.
func (s *PersonnelService) Transfer(employeeID, toDeptID int64, effectiveDate time.Time, reason string) error {
	if !s.ready() {
		return ErrInvalidInput
	}
	if effectiveDate.IsZero() {
		return ErrInvalidInput
	}
	if toDeptID < 0 {
		return ErrInvalidInput
	}

	if _, err := s.employee.GetEmployee(employeeID); err != nil {
		return err
	}
	if err := s.ensureDepartment(toDeptID); err != nil {
		return err
	}

	// Re-check invariants inside the employee write lock. The closure runs on a
	// copy; a failure leaves the stored employee untouched. The "from" values
	// recorded in the audit trail are captured inside the lock so they always
	// match the state that was actually mutated, even under concurrent changes.
	var fromDept int64
	var fromTitle string
	var toTitle string
	err := s.employee.mutate(employeeID, func(e *Employee) error {
		if e.Status == StatusLeft {
			return ErrInvalidEmployeeState
		}
		if toDeptID == e.DepartmentID {
			return ErrInvalidInput
		}
		fromDept, fromTitle = e.DepartmentID, e.JobTitle
		e.DepartmentID = toDeptID
		// A transfer leaves the job title untouched; record the title as it
		// stands after the write so the audit trail matches reality.
		toTitle = e.JobTitle
		return nil
	})
	if err != nil {
		return err
	}

	s.mu.Lock()
	s.appendChange(PersonnelChange{
		EmployeeID:    employeeID,
		Type:          ChangeTransfer,
		FromDeptID:    fromDept,
		ToDeptID:      toDeptID,
		FromTitle:     fromTitle,
		ToTitle:       toTitle,
		EffectiveDate: dayOf(effectiveDate),
		Reason:        strings.TrimSpace(reason),
	})
	s.mu.Unlock()
	return nil
}

// Promote changes an employee's job title and records the change.
func (s *PersonnelService) Promote(employeeID int64, newTitle string, effectiveDate time.Time, reason string) error {
	if !s.ready() {
		return ErrInvalidInput
	}
	if effectiveDate.IsZero() {
		return ErrInvalidInput
	}

	if _, err := s.employee.GetEmployee(employeeID); err != nil {
		return err
	}
	if newTitle == "" {
		return ErrInvalidInput
	}

	var fromDept int64
	var fromTitle string
	err := s.employee.mutate(employeeID, func(e *Employee) error {
		if e.Status == StatusLeft {
			return ErrInvalidEmployeeState
		}
		if newTitle == "" || newTitle == e.JobTitle {
			return ErrInvalidInput
		}
		fromDept, fromTitle = e.DepartmentID, e.JobTitle
		e.JobTitle = newTitle
		return nil
	})
	if err != nil {
		return err
	}

	s.mu.Lock()
	s.appendChange(PersonnelChange{
		EmployeeID:    employeeID,
		Type:          ChangePromotion,
		FromDeptID:    fromDept,
		ToDeptID:      fromDept,
		FromTitle:     fromTitle,
		ToTitle:       newTitle,
		EffectiveDate: dayOf(effectiveDate),
		Reason:        strings.TrimSpace(reason),
	})
	s.mu.Unlock()
	return nil
}

// Resign marks an employee as departed and records the change. leaveDate must
// not precede the employee's hire date.
func (s *PersonnelService) Resign(employeeID int64, leaveDate time.Time, reason string) error {
	if !s.ready() {
		return ErrInvalidInput
	}
	if leaveDate.IsZero() {
		return ErrInvalidInput
	}
	leave := dayOf(leaveDate)

	var fromDept int64
	var fromTitle string
	err := s.employee.mutate(employeeID, func(e *Employee) error {
		if e.Status == StatusLeft {
			return ErrInvalidEmployeeState
		}
		if leave.Before(e.HireDate) {
			return ErrInvalidInput
		}
		fromDept, fromTitle = e.DepartmentID, e.JobTitle
		e.Status = StatusLeft
		d := leave
		e.LeaveDate = &d
		return nil
	})
	if err != nil {
		return err
	}

	s.mu.Lock()
	s.appendChange(PersonnelChange{
		EmployeeID:    employeeID,
		Type:          ChangeResign,
		FromDeptID:    fromDept,
		ToDeptID:      fromDept,
		FromTitle:     fromTitle,
		ToTitle:       fromTitle,
		EffectiveDate: leave,
		Reason:        strings.TrimSpace(reason),
	})
	s.mu.Unlock()
	return nil
}

// History returns copies of an employee's changes sorted by EffectiveDate
// ascending, with ties broken by record ID ascending.
func (s *PersonnelService) History(employeeID int64) ([]*PersonnelChange, error) {
	if !s.ready() {
		return nil, ErrInvalidInput
	}
	if _, err := s.employee.GetEmployee(employeeID); err != nil {
		return nil, err
	}

	s.mu.RLock()
	src := s.changes[employeeID]
	out := make([]*PersonnelChange, len(src))
	for i, c := range src {
		cp := *c
		out[i] = &cp
	}
	s.mu.RUnlock()

	sort.SliceStable(out, func(i, j int) bool {
		if !out[i].EffectiveDate.Equal(out[j].EffectiveDate) {
			return out[i].EffectiveDate.Before(out[j].EffectiveDate)
		}
		return out[i].ID < out[j].ID
	})
	return out, nil
}
