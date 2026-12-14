package hrm

import "errors"

// Sentinel errors returned by HRM services. Callers should compare with
// errors.Is so wrapped context does not change the observable cause.
var (
	// ErrNotFound indicates the requested entity does not exist.
	ErrNotFound = errors.New("hrm: not found")
	// ErrDuplicateNo indicates an employee number already exists.
	ErrDuplicateNo = errors.New("hrm: duplicate employee no")
	// ErrDuplicateEmail indicates an email address already exists.
	ErrDuplicateEmail = errors.New("hrm: duplicate email")
	// ErrInvalidInput indicates the supplied input violates a validation rule.
	ErrInvalidInput = errors.New("hrm: invalid input")
	// ErrDuplicateName indicates a department name already exists under the
	// same parent (case-insensitive).
	ErrDuplicateName = errors.New("hrm: duplicate name")
	// ErrCycle indicates a department move would create a parent/child cycle.
	ErrCycle = errors.New("hrm: department cycle")
	// ErrHasChildren indicates a department still has child departments.
	ErrHasChildren = errors.New("hrm: department has children")
	// ErrHasEmployees indicates a department still has assigned employees.
	ErrHasEmployees = errors.New("hrm: department has employees")
	// ErrInvalidEmployeeState indicates the operation is not allowed in the
	// employee's current state (for example transferring a departed employee,
	// or resigning someone who already left).
	ErrInvalidEmployeeState = errors.New("hrm: invalid employee state")
	// ErrDuplicatePunch indicates the employee already checked in (or already
	// checked out) for the same day.
	ErrDuplicatePunch = errors.New("hrm: duplicate punch")
	// ErrLeaveOverlap indicates a leave request's date range overlaps another
	// pending or approved leave request of the same employee.
	ErrLeaveOverlap = errors.New("hrm: leave overlap")
	// ErrInsufficientLeaveBalance indicates approving an annual leave request
	// would exceed the employee's remaining annual allowance.
	ErrInsufficientLeaveBalance = errors.New("hrm: insufficient leave balance")
	// ErrDuplicatePayslip indicates a payslip already exists for the same
	// employee, year and month. Payroll never returns it for a repeated call
	// (it is idempotent); the sentinel exists for callers that enforce the
	// uniqueness rule themselves.
	ErrDuplicatePayslip = errors.New("hrm: duplicate payslip")
)
