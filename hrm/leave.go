package hrm

import (
	"sort"
	"sync"
	"time"
)

// LeaveType classifies why an employee is absent.
type LeaveType int

const (
	// LeaveAnnual is paid annual leave and is limited by the annual allowance.
	LeaveAnnual LeaveType = 1
	// LeaveSick is sick leave and is not balance-limited.
	LeaveSick LeaveType = 2
	// LeavePersonal is unpaid personal leave and is not balance-limited.
	LeavePersonal LeaveType = 3
)

// LeaveStatus tracks the lifecycle of a leave request.
type LeaveStatus int

const (
	// LeavePending means the request awaits approval and consumes no balance.
	LeavePending LeaveStatus = 0
	// LeaveApproved means the request is granted; annual leave consumes balance.
	LeaveApproved LeaveStatus = 1
	// LeaveRejected means the request was refused.
	LeaveRejected LeaveStatus = 2
	// LeaveCancelled means a pending or approved request was withdrawn.
	LeaveCancelled LeaveStatus = 3
)

// LeaveRequest is a stored leave request. Callers only ever receive copies.
type LeaveRequest struct {
	ID         int64
	EmployeeID int64
	Type       LeaveType
	StartDate  time.Time // UTC 日粒度
	EndDate    time.Time // UTC 日粒度
	Days       int       // StartDate..EndDate 闭区间内的周一至周五天数
	Reason     string
	Status     LeaveStatus
	CreatedAt  time.Time
}

// LeaveApplyInput carries the user-supplied fields for a leave application.
// ID, Days, Status and CreatedAt are managed by the service.
type LeaveApplyInput struct {
	EmployeeID int64
	Type       LeaveType
	StartDate  time.Time
	EndDate    time.Time
	Reason     string
}

// LeaveService is an in-memory, concurrency-safe leave store. Annual balance is
// derived on demand from the approved annual leave days, so there is no
// separate ledger to keep consistent.
type LeaveService struct {
	mu                  sync.RWMutex
	requests            map[int64]*LeaveRequest
	nextID              int64
	employee            *EmployeeService
	annualAllowanceDays int
	setupErr            error
	now                 func() time.Time
}

// NewLeaveService returns a LeaveService backed by employees with the given
// annual allowance. A negative annualAllowanceDays is treated as 0; a nil
// employee store is remembered and reported as ErrInvalidInput by every method
// instead of panicking.
func NewLeaveService(employees *EmployeeService, annualAllowanceDays int) *LeaveService {
	s := &LeaveService{
		requests:            make(map[int64]*LeaveRequest),
		employee:            employees,
		annualAllowanceDays: annualAllowanceDays,
		now:                 time.Now,
	}
	if annualAllowanceDays < 0 {
		s.annualAllowanceDays = 0
	}
	if employees == nil {
		s.setupErr = ErrInvalidInput
	}
	return s
}

// ready reports whether the service was constructed with valid inputs.
func (s *LeaveService) ready() bool {
	return s != nil && s.setupErr == nil
}

// countLeaveDays returns the Monday–Friday days in the inclusive range
// start..end. Callers must have validated start <= end on day granularity.
func countLeaveDays(start, end time.Time) int {
	days := 0
	for d := start; !d.After(end); d = d.AddDate(0, 0, 1) {
		if isWorkday(d) {
			days++
		}
	}
	return days
}

// usesBalance reports whether an approved request of this type consumes the
// annual allowance.
func (r *LeaveRequest) usesBalance() bool {
	return r.Type == LeaveAnnual && r.Status == LeaveApproved
}

// copyLeaveRequest returns a shallow copy of r (no reference fields).
func copyLeaveRequest(r *LeaveRequest) *LeaveRequest {
	out := *r
	return &out
}

// Apply creates a pending leave request. The employee must exist
// (ErrNotFound) and not be departed (ErrInvalidEmployeeState); the type must be
// valid, the range must contain at least one weekday and start no earlier than
// the hire date (ErrInvalidInput); the range must not overlap another pending
// or approved request of the same employee (ErrLeaveOverlap).
func (s *LeaveService) Apply(in LeaveApplyInput) (*LeaveRequest, error) {
	if !s.ready() {
		return nil, ErrInvalidInput
	}
	if in.Type < LeaveAnnual || in.Type > LeavePersonal {
		return nil, ErrInvalidInput
	}
	if in.StartDate.IsZero() || in.EndDate.IsZero() {
		return nil, ErrInvalidInput
	}
	start, end := dayOf(in.StartDate), dayOf(in.EndDate)
	if end.Before(start) {
		return nil, ErrInvalidInput
	}
	days := countLeaveDays(start, end)
	if days == 0 {
		return nil, ErrInvalidInput
	}

	emp, err := s.employee.GetEmployee(in.EmployeeID)
	if err != nil {
		return nil, err
	}
	if emp.Status == StatusLeft {
		return nil, ErrInvalidEmployeeState
	}
	if start.Before(dayOf(emp.HireDate)) {
		return nil, ErrInvalidInput
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	if s.overlapsLocked(in.EmployeeID, start, end) {
		return nil, ErrLeaveOverlap
	}
	s.nextID++
	req := &LeaveRequest{
		ID:         s.nextID,
		EmployeeID: in.EmployeeID,
		Type:       in.Type,
		StartDate:  start,
		EndDate:    end,
		Days:       days,
		Reason:     in.Reason,
		Status:     LeavePending,
		CreatedAt:  s.now().UTC(),
	}
	s.requests[req.ID] = req
	return copyLeaveRequest(req), nil
}

// overlapsLocked reports whether start..end intersects any pending or approved
// request of employeeID. Caller must hold the lock. Ranges are inclusive, so
// adjacency (start == end+1) is not an overlap.
func (s *LeaveService) overlapsLocked(employeeID int64, start, end time.Time) bool {
	for _, r := range s.requests {
		if r.EmployeeID != employeeID {
			continue
		}
		if r.Status != LeavePending && r.Status != LeaveApproved {
			continue
		}
		if !r.EndDate.Before(start) && !end.Before(r.StartDate) {
			return true
		}
	}
	return false
}

// findLocked returns the request or ErrNotFound. Caller must hold the lock.
func (s *LeaveService) findLocked(id int64) (*LeaveRequest, error) {
	r, ok := s.requests[id]
	if !ok {
		return nil, ErrNotFound
	}
	return r, nil
}

// usedAnnualLocked sums the approved annual leave days of employeeID. Caller
// must hold the lock.
func (s *LeaveService) usedAnnualLocked(employeeID int64) int {
	used := 0
	for _, r := range s.requests {
		if r.EmployeeID == employeeID && r.usesBalance() {
			used += r.Days
		}
	}
	return used
}

// Approve grants a pending request. Non-pending requests yield
// ErrInvalidEmployeeState. Approving annual leave whose Days exceed the
// remaining allowance yields ErrInsufficientLeaveBalance and leaves the request
// pending; other leave types are not balance-limited.
func (s *LeaveService) Approve(id int64) error {
	if !s.ready() {
		return ErrInvalidInput
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	r, err := s.findLocked(id)
	if err != nil {
		return err
	}
	if r.Status != LeavePending {
		return ErrInvalidEmployeeState
	}
	if r.Type == LeaveAnnual {
		remaining := s.annualAllowanceDays - s.usedAnnualLocked(r.EmployeeID)
		if r.Days > remaining {
			return ErrInsufficientLeaveBalance
		}
	}
	r.Status = LeaveApproved
	return nil
}

// Reject refuses a pending request. Non-pending requests yield
// ErrInvalidEmployeeState.
func (s *LeaveService) Reject(id int64) error {
	if !s.ready() {
		return ErrInvalidInput
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	r, err := s.findLocked(id)
	if err != nil {
		return err
	}
	if r.Status != LeavePending {
		return ErrInvalidEmployeeState
	}
	r.Status = LeaveRejected
	return nil
}

// Cancel withdraws a pending or approved request. Rejected or already
// cancelled requests yield ErrInvalidEmployeeState. Cancelling an approved
// annual request releases its balance because the balance is derived from
// approved requests.
func (s *LeaveService) Cancel(id int64) error {
	if !s.ready() {
		return ErrInvalidInput
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	r, err := s.findLocked(id)
	if err != nil {
		return err
	}
	if r.Status != LeavePending && r.Status != LeaveApproved {
		return ErrInvalidEmployeeState
	}
	r.Status = LeaveCancelled
	return nil
}

// RemainingAnnualLeave returns annualAllowanceDays minus the employee's total
// approved annual leave days. Unknown employees yield ErrNotFound.
func (s *LeaveService) RemainingAnnualLeave(employeeID int64) (int, error) {
	if !s.ready() {
		return 0, ErrInvalidInput
	}
	if _, err := s.employee.GetEmployee(employeeID); err != nil {
		return 0, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.annualAllowanceDays - s.usedAnnualLocked(employeeID), nil
}

// List returns copies of leave requests ordered by ascending StartDate then
// ascending ID. employeeID <= 0 selects every employee.
func (s *LeaveService) List(employeeID int64) ([]*LeaveRequest, error) {
	if !s.ready() {
		return nil, ErrInvalidInput
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]*LeaveRequest, 0, len(s.requests))
	for _, r := range s.requests {
		if employeeID > 0 && r.EmployeeID != employeeID {
			continue
		}
		out = append(out, copyLeaveRequest(r))
	}
	sort.Slice(out, func(i, j int) bool {
		if !out[i].StartDate.Equal(out[j].StartDate) {
			return out[i].StartDate.Before(out[j].StartDate)
		}
		return out[i].ID < out[j].ID
	})
	return out, nil
}
