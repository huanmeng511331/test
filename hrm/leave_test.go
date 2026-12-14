package hrm

import (
	"errors"
	"sync"
	"testing"
	"time"
)

// leaveDay builds a UTC day-granularity date.
func leaveDay(y int, m time.Month, d int) time.Time {
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

// newTestLeave builds a leave service with annualAllowanceDays and one active
// employee hired on 2025-01-01.
func newTestLeave(t *testing.T, annualAllowanceDays int) (*LeaveService, int64) {
	t.Helper()
	employees := NewEmployeeService()
	emp, err := employees.CreateEmployee(EmployeeInput{
		No:       "L1001",
		Name:     "王五",
		Gender:   GenderMale,
		HireDate: leaveDay(2025, 1, 1),
		Status:   StatusActive,
	})
	if err != nil {
		t.Fatalf("create employee: %v", err)
	}
	return NewLeaveService(employees, annualAllowanceDays), emp.ID
}

func TestLeaveApplyCountsWeekdaysOnly(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name       string
		start, end time.Time
		wantDays   int
	}{
		{"friday to monday spans weekend", leaveDay(2026, 3, 6), leaveDay(2026, 3, 9), 2},
		{"single friday", leaveDay(2026, 3, 6), leaveDay(2026, 3, 6), 1},
		{"whole week", leaveDay(2026, 3, 2), leaveDay(2026, 3, 6), 5},
		{"saturday to sunday", leaveDay(2026, 3, 7), leaveDay(2026, 3, 8), 0},
		{"two weeks", leaveDay(2026, 3, 2), leaveDay(2026, 3, 13), 10},
		{"end before start", leaveDay(2026, 3, 9), leaveDay(2026, 3, 6), 0},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			// Fresh service per case: the ranges overlap each other.
			svc, empID := newTestLeave(t, 10)
			got, err := svc.Apply(LeaveApplyInput{
				EmployeeID: empID,
				Type:       LeavePersonal,
				StartDate:  tc.start,
				EndDate:    tc.end,
			})
			if tc.wantDays == 0 {
				if !errors.Is(err, ErrInvalidInput) {
					t.Fatalf("Apply err = %v, want ErrInvalidInput", err)
				}
				return
			}
			if err != nil {
				t.Fatalf("Apply err = %v", err)
			}
			if got.Days != tc.wantDays {
				t.Fatalf("Days = %d, want %d", got.Days, tc.wantDays)
			}
			if got.Status != LeavePending {
				t.Fatalf("Status = %v, want LeavePending", got.Status)
			}
			if got.ID <= 0 {
				t.Fatalf("ID = %d, want > 0", got.ID)
			}
		})
	}
}

func TestLeaveApplyValidatesEmployeeAndType(t *testing.T) {
	t.Parallel()
	svc, empID := newTestLeave(t, 10)

	if _, err := svc.Apply(LeaveApplyInput{
		EmployeeID: 999, Type: LeaveSick,
		StartDate: leaveDay(2026, 3, 2), EndDate: leaveDay(2026, 3, 2),
	}); !errors.Is(err, ErrNotFound) {
		t.Fatalf("unknown employee err = %v, want ErrNotFound", err)
	}

	for _, lt := range []LeaveType{0, 4, LeaveType(-1)} {
		if _, err := svc.Apply(LeaveApplyInput{
			EmployeeID: empID, Type: lt,
			StartDate: leaveDay(2026, 3, 2), EndDate: leaveDay(2026, 3, 2),
		}); !errors.Is(err, ErrInvalidInput) {
			t.Fatalf("type %d err = %v, want ErrInvalidInput", lt, err)
		}
	}

	if _, err := svc.Apply(LeaveApplyInput{
		EmployeeID: empID, Type: LeaveAnnual,
		StartDate: time.Time{}, EndDate: leaveDay(2026, 3, 2),
	}); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("zero start err = %v, want ErrInvalidInput", err)
	}

	// Hired 2025-01-01: starting the year before is rejected.
	if _, err := svc.Apply(LeaveApplyInput{
		EmployeeID: empID, Type: LeaveAnnual,
		StartDate: leaveDay(2024, 12, 31), EndDate: leaveDay(2025, 1, 2),
	}); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("before hire err = %v, want ErrInvalidInput", err)
	}
}

func TestLeaveApplyRejectsDepartedEmployee(t *testing.T) {
	t.Parallel()
	employees := NewEmployeeService()
	left := leaveDay(2026, 1, 30)
	emp, err := employees.CreateEmployee(EmployeeInput{
		No:        "L1002",
		Name:      "赵六",
		Gender:    GenderFemale,
		HireDate:  leaveDay(2025, 1, 1),
		Status:    StatusLeft,
		LeaveDate: &left,
	})
	if err != nil {
		t.Fatalf("create employee: %v", err)
	}
	svc := NewLeaveService(employees, 10)
	if _, err := svc.Apply(LeaveApplyInput{
		EmployeeID: emp.ID, Type: LeaveAnnual,
		StartDate: leaveDay(2026, 3, 2), EndDate: leaveDay(2026, 3, 2),
	}); !errors.Is(err, ErrInvalidEmployeeState) {
		t.Fatalf("departed err = %v, want ErrInvalidEmployeeState", err)
	}
}

func TestLeaveApplyDetectsOverlap(t *testing.T) {
	t.Parallel()
	svc, empID := newTestLeave(t, 20)
	if _, err := svc.Apply(LeaveApplyInput{
		EmployeeID: empID, Type: LeaveAnnual,
		StartDate: leaveDay(2026, 3, 4), EndDate: leaveDay(2026, 3, 6),
	}); err != nil {
		t.Fatalf("first apply: %v", err)
	}

	overlaps := []struct {
		name       string
		start, end time.Time
	}{
		{"same range", leaveDay(2026, 3, 4), leaveDay(2026, 3, 6)},
		{"left overlap", leaveDay(2026, 3, 3), leaveDay(2026, 3, 4)},
		{"right overlap", leaveDay(2026, 3, 6), leaveDay(2026, 3, 9)},
		{"contained", leaveDay(2026, 3, 5), leaveDay(2026, 3, 5)},
		{"contains", leaveDay(2026, 3, 2), leaveDay(2026, 3, 9)},
	}
	for _, tc := range overlaps {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			_, err := svc.Apply(LeaveApplyInput{
				EmployeeID: empID, Type: LeaveSick, StartDate: tc.start, EndDate: tc.end,
			})
			if !errors.Is(err, ErrLeaveOverlap) {
				t.Fatalf("err = %v, want ErrLeaveOverlap", err)
			}
		})
	}

	// Adjacent ranges (end day + 1) do not overlap.
	if _, err := svc.Apply(LeaveApplyInput{
		EmployeeID: empID, Type: LeaveSick,
		StartDate: leaveDay(2026, 3, 9), EndDate: leaveDay(2026, 3, 9),
	}); err != nil {
		t.Fatalf("adjacent apply err = %v", err)
	}
	if _, err := svc.Apply(LeaveApplyInput{
		EmployeeID: empID, Type: LeaveSick,
		StartDate: leaveDay(2026, 3, 2), EndDate: leaveDay(2026, 3, 3),
	}); err != nil {
		t.Fatalf("adjacent-before apply err = %v", err)
	}
}

func TestLeaveOverlapIgnoresRejectedAndCancelled(t *testing.T) {
	t.Parallel()
	svc, empID := newTestLeave(t, 20)
	start, end := leaveDay(2026, 3, 2), leaveDay(2026, 3, 2)

	rejected, err := svc.Apply(LeaveApplyInput{EmployeeID: empID, Type: LeaveSick, StartDate: start, EndDate: end})
	if err != nil {
		t.Fatalf("apply rejected-candidate: %v", err)
	}
	if err := svc.Reject(rejected.ID); err != nil {
		t.Fatalf("Reject: %v", err)
	}
	cancelled, err := svc.Apply(LeaveApplyInput{EmployeeID: empID, Type: LeaveSick, StartDate: start, EndDate: end})
	if err != nil {
		t.Fatalf("apply cancelled-candidate: %v", err)
	}
	if err := svc.Cancel(cancelled.ID); err != nil {
		t.Fatalf("Cancel: %v", err)
	}
	// The slot is free again because neither request is pending nor approved.
	if _, err := svc.Apply(LeaveApplyInput{EmployeeID: empID, Type: LeaveSick, StartDate: start, EndDate: end}); err != nil {
		t.Fatalf("re-apply over non-active requests err = %v", err)
	}
}

func TestLeaveApproveBalanceBookkeeping(t *testing.T) {
	t.Parallel()
	svc, empID := newTestLeave(t, 3)

	rem, err := svc.RemainingAnnualLeave(empID)
	if err != nil {
		t.Fatalf("RemainingAnnualLeave: %v", err)
	}
	if rem != 3 {
		t.Fatalf("initial remaining = %d, want 3", rem)
	}

	annual, err := svc.Apply(LeaveApplyInput{
		EmployeeID: empID, Type: LeaveAnnual,
		StartDate: leaveDay(2026, 3, 2), EndDate: leaveDay(2026, 3, 4),
	})
	if err != nil {
		t.Fatalf("apply annual: %v", err)
	}
	if annual.Days != 3 {
		t.Fatalf("annual.Days = %d, want 3", annual.Days)
	}
	// Pending requests do not consume balance yet.
	if rem, _ := svc.RemainingAnnualLeave(empID); rem != 3 {
		t.Fatalf("pending remaining = %d, want 3", rem)
	}
	if err := svc.Approve(annual.ID); err != nil {
		t.Fatalf("Approve: %v", err)
	}
	if rem, _ := svc.RemainingAnnualLeave(empID); rem != 0 {
		t.Fatalf("approved remaining = %d, want 0", rem)
	}

	// No balance left: a further annual request cannot be approved.
	extra, err := svc.Apply(LeaveApplyInput{
		EmployeeID: empID, Type: LeaveAnnual,
		StartDate: leaveDay(2026, 3, 9), EndDate: leaveDay(2026, 3, 9),
	})
	if err != nil {
		t.Fatalf("apply extra: %v", err)
	}
	if err := svc.Approve(extra.ID); !errors.Is(err, ErrInsufficientLeaveBalance) {
		t.Fatalf("Approve extra err = %v, want ErrInsufficientLeaveBalance", err)
	}

	// Sick leave is not balance-limited.
	sick, err := svc.Apply(LeaveApplyInput{
		EmployeeID: empID, Type: LeaveSick,
		StartDate: leaveDay(2026, 3, 10), EndDate: leaveDay(2026, 3, 10),
	})
	if err != nil {
		t.Fatalf("apply sick: %v", err)
	}
	if err := svc.Approve(sick.ID); err != nil {
		t.Fatalf("Approve sick err = %v", err)
	}

	// Cancelling the approved annual request releases the balance.
	if err := svc.Cancel(annual.ID); err != nil {
		t.Fatalf("Cancel approved: %v", err)
	}
	if rem, _ := svc.RemainingAnnualLeave(empID); rem != 3 {
		t.Fatalf("after cancel remaining = %d, want 3", rem)
	}
	// Now extra fits again.
	if err := svc.Approve(extra.ID); err != nil {
		t.Fatalf("Approve extra after release err = %v", err)
	}
	if rem, _ := svc.RemainingAnnualLeave(empID); rem != 2 {
		t.Fatalf("remaining after re-approve = %d, want 2", rem)
	}
}

func TestLeaveApproveRejectsInsufficientBalance(t *testing.T) {
	t.Parallel()
	svc, empID := newTestLeave(t, 2)
	req, err := svc.Apply(LeaveApplyInput{
		EmployeeID: empID, Type: LeaveAnnual,
		StartDate: leaveDay(2026, 3, 2), EndDate: leaveDay(2026, 3, 4),
	})
	if err != nil {
		t.Fatalf("apply: %v", err)
	}
	if err := svc.Approve(req.ID); !errors.Is(err, ErrInsufficientLeaveBalance) {
		t.Fatalf("Approve err = %v, want ErrInsufficientLeaveBalance", err)
	}
	// The rejected approval leaves the request pending and untouched.
	list, err := svc.List(empID)
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(list) != 1 || list[0].Status != LeavePending {
		t.Fatalf("list = %+v, want single pending request", list)
	}
}

func TestLeaveApproveRejectStateErrors(t *testing.T) {
	t.Parallel()
	svc, empID := newTestLeave(t, 10)
	apply := func(start, end time.Time) *LeaveRequest {
		t.Helper()
		req, err := svc.Apply(LeaveApplyInput{EmployeeID: empID, Type: LeaveSick, StartDate: start, EndDate: end})
		if err != nil {
			t.Fatalf("apply: %v", err)
		}
		return req
	}

	rejected := apply(leaveDay(2026, 3, 2), leaveDay(2026, 3, 2))
	if err := svc.Reject(rejected.ID); err != nil {
		t.Fatalf("Reject: %v", err)
	}
	if err := svc.Approve(rejected.ID); !errors.Is(err, ErrInvalidEmployeeState) {
		t.Fatalf("Approve rejected err = %v, want ErrInvalidEmployeeState", err)
	}
	if err := svc.Reject(rejected.ID); !errors.Is(err, ErrInvalidEmployeeState) {
		t.Fatalf("Reject rejected err = %v, want ErrInvalidEmployeeState", err)
	}

	approved := apply(leaveDay(2026, 3, 3), leaveDay(2026, 3, 3))
	if err := svc.Approve(approved.ID); err != nil {
		t.Fatalf("Approve: %v", err)
	}
	if err := svc.Approve(approved.ID); !errors.Is(err, ErrInvalidEmployeeState) {
		t.Fatalf("double Approve err = %v, want ErrInvalidEmployeeState", err)
	}
	if err := svc.Reject(approved.ID); !errors.Is(err, ErrInvalidEmployeeState) {
		t.Fatalf("Reject approved err = %v, want ErrInvalidEmployeeState", err)
	}

	cancelled := apply(leaveDay(2026, 3, 4), leaveDay(2026, 3, 4))
	if err := svc.Cancel(cancelled.ID); err != nil {
		t.Fatalf("Cancel pending: %v", err)
	}
	for _, name := range []string{"Approve", "Reject", "Cancel"} {
		var err error
		switch name {
		case "Approve":
			err = svc.Approve(cancelled.ID)
		case "Reject":
			err = svc.Reject(cancelled.ID)
		case "Cancel":
			err = svc.Cancel(cancelled.ID)
		}
		if !errors.Is(err, ErrInvalidEmployeeState) {
			t.Fatalf("%s cancelled err = %v, want ErrInvalidEmployeeState", name, err)
		}
	}

	if err := svc.Approve(9999); !errors.Is(err, ErrNotFound) {
		t.Fatalf("Approve unknown err = %v, want ErrNotFound", err)
	}
	if err := svc.Reject(9999); !errors.Is(err, ErrNotFound) {
		t.Fatalf("Reject unknown err = %v, want ErrNotFound", err)
	}
	if err := svc.Cancel(9999); !errors.Is(err, ErrNotFound) {
		t.Fatalf("Cancel unknown err = %v, want ErrNotFound", err)
	}
}

func TestLeaveCancelApprovedRecordsStatus(t *testing.T) {
	t.Parallel()
	svc, empID := newTestLeave(t, 5)
	req, err := svc.Apply(LeaveApplyInput{
		EmployeeID: empID, Type: LeaveAnnual,
		StartDate: leaveDay(2026, 3, 2), EndDate: leaveDay(2026, 3, 2),
	})
	if err != nil {
		t.Fatalf("apply: %v", err)
	}
	if err := svc.Approve(req.ID); err != nil {
		t.Fatalf("Approve: %v", err)
	}
	if err := svc.Cancel(req.ID); err != nil {
		t.Fatalf("Cancel approved: %v", err)
	}
	list, err := svc.List(empID)
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(list) != 1 || list[0].Status != LeaveCancelled {
		t.Fatalf("list = %+v, want single cancelled request", list)
	}
}

func TestLeaveListOrderAndCopies(t *testing.T) {
	t.Parallel()
	svc, empID := newTestLeave(t, 10)
	// "b" and "c" share the same StartDate so ID ordering is exercised. They
	// must not overlap, so "b" is rejected before "c" is applied.
	b, err := svc.Apply(LeaveApplyInput{
		EmployeeID: empID, Type: LeaveSick,
		StartDate: leaveDay(2026, 3, 4), EndDate: leaveDay(2026, 3, 4), Reason: "b",
	})
	if err != nil {
		t.Fatalf("apply b: %v", err)
	}
	if _, err := svc.Apply(LeaveApplyInput{
		EmployeeID: empID, Type: LeaveSick,
		StartDate: leaveDay(2026, 3, 2), EndDate: leaveDay(2026, 3, 2), Reason: "a",
	}); err != nil {
		t.Fatalf("apply a: %v", err)
	}
	// Reuse b's slot on a same-day request after rejecting b: a new ID whose
	// StartDate ties with b's, which is what the sort fallback needs.
	if err := svc.Reject(b.ID); err != nil {
		t.Fatalf("reject b: %v", err)
	}
	if _, err := svc.Apply(LeaveApplyInput{
		EmployeeID: empID, Type: LeaveSick,
		StartDate: leaveDay(2026, 3, 4), EndDate: leaveDay(2026, 3, 4), Reason: "c",
	}); err != nil {
		t.Fatalf("apply c: %v", err)
	}

	list, err := svc.List(empID)
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(list) != 3 {
		t.Fatalf("len = %d, want 3", len(list))
	}
	// Same StartDate sorted by ascending ID: "b" was created before "c".
	wantReasons := []string{"a", "b", "c"}
	for i, want := range wantReasons {
		if list[i].Reason != want {
			t.Fatalf("list[%d].Reason = %q, want %q", i, list[i].Reason, want)
		}
	}

	// Mutating a returned copy must not change the stored request.
	list[0].Reason = "mutated"
	list[0].Status = LeaveApproved
	again, err := svc.List(empID)
	if err != nil {
		t.Fatalf("List again: %v", err)
	}
	if again[0].Reason != "a" || again[0].Status != LeavePending {
		t.Fatalf("stored request mutated: %+v", again[0])
	}

	// employeeID <= 0 returns every employee's requests.
	emp2, err := svc.employee.CreateEmployee(EmployeeInput{
		No: "L2002", Name: "钱七", Gender: GenderMale,
		HireDate: leaveDay(2025, 1, 1), Status: StatusActive,
	})
	if err != nil {
		t.Fatalf("create second employee: %v", err)
	}
	if _, err := svc.Apply(LeaveApplyInput{
		EmployeeID: emp2.ID, Type: LeaveSick,
		StartDate: leaveDay(2026, 3, 3), EndDate: leaveDay(2026, 3, 3),
	}); err != nil {
		t.Fatalf("apply second employee: %v", err)
	}
	all, err := svc.List(0)
	if err != nil {
		t.Fatalf("List all: %v", err)
	}
	if len(all) != 4 {
		t.Fatalf("len(all) = %d, want 4", len(all))
	}
	if all[1].EmployeeID != emp2.ID {
		t.Fatalf("all[1].EmployeeID = %d, want %d", all[1].EmployeeID, emp2.ID)
	}

	if _, err := svc.List(-1); err != nil {
		t.Fatalf("List(-1) err = %v", err)
	}
}

func TestLeaveRemainingAnnualLeaveErrors(t *testing.T) {
	t.Parallel()
	svc, empID := newTestLeave(t, 7)
	if got, err := svc.RemainingAnnualLeave(empID); err != nil || got != 7 {
		t.Fatalf("RemainingAnnualLeave = (%d, %v), want (7, nil)", got, err)
	}
	if _, err := svc.RemainingAnnualLeave(999); !errors.Is(err, ErrNotFound) {
		t.Fatalf("unknown employee err = %v, want ErrNotFound", err)
	}

	// A negative configured allowance is treated as zero, not a panic.
	zero := NewLeaveService(svc.employee, -5)
	if got, err := zero.RemainingAnnualLeave(empID); err != nil || got != 0 {
		t.Fatalf("negative allowance RemainingAnnualLeave = (%d, %v), want (0, nil)", got, err)
	}
	req, err := zero.Apply(LeaveApplyInput{
		EmployeeID: empID, Type: LeaveAnnual,
		StartDate: leaveDay(2026, 3, 2), EndDate: leaveDay(2026, 3, 2),
	})
	if err != nil {
		t.Fatalf("apply: %v", err)
	}
	if err := zero.Approve(req.ID); !errors.Is(err, ErrInsufficientLeaveBalance) {
		t.Fatalf("Approve with zero allowance err = %v, want ErrInsufficientLeaveBalance", err)
	}
}

func TestNewLeaveServiceValidation(t *testing.T) {
	t.Parallel()
	svc := NewLeaveService(nil, 10)
	if _, err := svc.RemainingAnnualLeave(1); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("RemainingAnnualLeave err = %v, want ErrInvalidInput", err)
	}
	if _, err := svc.List(0); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("List err = %v, want ErrInvalidInput", err)
	}
	if _, err := svc.Apply(LeaveApplyInput{
		EmployeeID: 1, Type: LeaveSick,
		StartDate: leaveDay(2026, 3, 2), EndDate: leaveDay(2026, 3, 2),
	}); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("Apply err = %v, want ErrInvalidInput", err)
	}
	if err := svc.Approve(1); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("Approve err = %v, want ErrInvalidInput", err)
	}
	if err := svc.Reject(1); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("Reject err = %v, want ErrInvalidInput", err)
	}
	if err := svc.Cancel(1); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("Cancel err = %v, want ErrInvalidInput", err)
	}
}

func TestLeaveConcurrentApproveRespectsBalance(t *testing.T) {
	t.Parallel()
	svc, empID := newTestLeave(t, 2)

	// Five pending single-day annual requests; only two may be approved.
	ids := make([]int64, 5)
	for i := range ids {
		req, err := svc.Apply(LeaveApplyInput{
			EmployeeID: empID, Type: LeaveAnnual,
			StartDate: leaveDay(2026, 3, 2+i), EndDate: leaveDay(2026, 3, 2+i),
		})
		if err != nil {
			t.Fatalf("apply %d: %v", i, err)
		}
		ids[i] = req.ID
	}

	var wg sync.WaitGroup
	var mu sync.Mutex
	approved := 0
	for _, id := range ids {
		id := id
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := svc.Approve(id); err == nil {
				mu.Lock()
				approved++
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
	if approved != 2 {
		t.Fatalf("approved = %d, want 2", approved)
	}
	if rem, err := svc.RemainingAnnualLeave(empID); err != nil || rem != 0 {
		t.Fatalf("remaining = (%d, %v), want (0, nil)", rem, err)
	}
}
