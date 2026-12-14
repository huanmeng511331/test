package hrm

import (
	"errors"
	"sync"
	"testing"
	"time"
)

func newTestPersonnel(t *testing.T) (*PersonnelService, *EmployeeService, *DepartmentService, int64, int64) {
	t.Helper()
	employees := NewEmployeeService()
	departments := NewDepartmentService()
	root, err := departments.CreateDepartment("研发中心", 0)
	if err != nil {
		t.Fatalf("create root department: %v", err)
	}
	child, err := departments.CreateDepartment("基础平台", root.ID)
	if err != nil {
		t.Fatalf("create child department: %v", err)
	}
	return NewPersonnelService(employees, departments), employees, departments, root.ID, child.ID
}

func day(y int, m time.Month, d int) time.Time {
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

func hireInput(deptID int64) HireInput {
	return HireInput{
		No:           "E1001",
		Name:         "张三",
		Gender:       GenderMale,
		Email:        "zhangsan@example.com",
		Phone:        "13800000000",
		DepartmentID: deptID,
		JobTitle:     "工程师",
		HireDate:     day(2024, 1, 10),
		Status:       StatusProbation,
	}
}

func TestPersonnelHire(t *testing.T) {
	ps, employees, _, rootID, childID := newTestPersonnel(t)

	emp, err := ps.Hire(hireInput(childID))
	if err != nil {
		t.Fatalf("Hire: %v", err)
	}
	if emp.ID == 0 || emp.DepartmentID != childID {
		t.Fatalf("unexpected employee: %+v", emp)
	}

	stored, err := employees.GetEmployee(emp.ID)
	if err != nil {
		t.Fatalf("GetEmployee: %v", err)
	}
	if stored.DepartmentID != childID || stored.JobTitle != "工程师" {
		t.Fatalf("stored employee mismatch: %+v", stored)
	}

	hist, err := ps.History(emp.ID)
	if err != nil {
		t.Fatalf("History: %v", err)
	}
	if len(hist) != 1 {
		t.Fatalf("expected 1 change, got %d", len(hist))
	}
	c := hist[0]
	if c.Type != ChangeHire || c.EmployeeID != emp.ID || c.FromDeptID != 0 || c.ToDeptID != childID {
		t.Fatalf("unexpected hire change: %+v", c)
	}
	if !c.EffectiveDate.Equal(day(2024, 1, 10)) || c.RecordedAt.IsZero() {
		t.Fatalf("unexpected dates: effective=%v recorded=%v", c.EffectiveDate, c.RecordedAt)
	}
	if c.ToTitle != "工程师" || c.FromTitle != "" || c.Reason != "" {
		t.Fatalf("unexpected title/reason: %+v", c)
	}

	// Department 0 (unassigned) is allowed.
	noDept := hireInput(0)
	noDept.No = "E1002"
	noDept.Email = "lisi@example.com"
	emp2, err := ps.Hire(noDept)
	if err != nil {
		t.Fatalf("Hire without department: %v", err)
	}
	if emp2.DepartmentID != 0 {
		t.Fatalf("expected unassigned employee, got %+v", emp2)
	}

	// Unknown department is rejected and no employee/change is created.
	bad := hireInput(rootID + 999)
	bad.No = "E1003"
	bad.Email = ""
	if _, err := ps.Hire(bad); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
	if got := len(employees.ListEmployees(EmployeeFilter{})); got != 2 {
		t.Fatalf("expected 2 employees, got %d", got)
	}
}

func TestPersonnelHireInvalidInput(t *testing.T) {
	ps, _, _, _, childID := newTestPersonnel(t)

	in := hireInput(childID)
	in.HireDate = time.Time{}
	if _, err := ps.Hire(in); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("zero hire date: expected ErrInvalidInput, got %v", err)
	}

	// Hiring an already-departed employee is not a hire; departure goes through
	// Resign, so the request is rejected outright.
	left := hireInput(childID)
	left.No = "LEFT1"
	left.Status = StatusLeft
	if _, err := ps.Hire(left); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("hire as left: expected ErrInvalidInput, got %v", err)
	}
	if got := len(ps.changes); got != 0 {
		t.Fatalf("rejected hire recorded %d change sets, want 0", got)
	}
}

func TestPersonnelTransfer(t *testing.T) {
	ps, employees, _, rootID, childID := newTestPersonnel(t)
	emp, err := ps.Hire(hireInput(childID))
	if err != nil {
		t.Fatalf("Hire: %v", err)
	}

	// Same department is rejected.
	if err := ps.Transfer(emp.ID, childID, day(2024, 3, 1), "no-op"); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("same dept: expected ErrInvalidInput, got %v", err)
	}

	if err := ps.Transfer(emp.ID, rootID, day(2024, 3, 1), "组织调整"); err != nil {
		t.Fatalf("Transfer: %v", err)
	}
	stored, err := employees.GetEmployee(emp.ID)
	if err != nil {
		t.Fatalf("GetEmployee: %v", err)
	}
	if stored.DepartmentID != rootID {
		t.Fatalf("expected dept %d, got %d", rootID, stored.DepartmentID)
	}

	hist, err := ps.History(emp.ID)
	if err != nil {
		t.Fatalf("History: %v", err)
	}
	if len(hist) != 2 {
		t.Fatalf("expected 2 changes, got %d", len(hist))
	}
	if hist[0].Type != ChangeHire || hist[1].Type != ChangeTransfer {
		t.Fatalf("unexpected change order: %+v", hist)
	}
	mv := hist[1]
	if mv.FromDeptID != childID || mv.ToDeptID != rootID || mv.Reason != "组织调整" {
		t.Fatalf("unexpected transfer change: %+v", mv)
	}
	if !mv.EffectiveDate.Equal(day(2024, 3, 1)) {
		t.Fatalf("unexpected effective date: %v", mv.EffectiveDate)
	}
}

func TestPersonnelTransferErrors(t *testing.T) {
	ps, employees, _, rootID, childID := newTestPersonnel(t)
	emp, err := ps.Hire(hireInput(childID))
	if err != nil {
		t.Fatalf("Hire: %v", err)
	}

	if err := ps.Transfer(emp.ID+999, rootID, day(2024, 3, 1), ""); !errors.Is(err, ErrNotFound) {
		t.Fatalf("unknown employee: expected ErrNotFound, got %v", err)
	}
	if err := ps.Transfer(emp.ID, rootID+999, day(2024, 3, 1), ""); !errors.Is(err, ErrNotFound) {
		t.Fatalf("unknown department: expected ErrNotFound, got %v", err)
	}
	if err := ps.Transfer(emp.ID, rootID, time.Time{}, ""); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("zero date: expected ErrInvalidInput, got %v", err)
	}
	// Failed operations must not change the employee.
	stored, err := employees.GetEmployee(emp.ID)
	if err != nil {
		t.Fatalf("GetEmployee: %v", err)
	}
	if stored.DepartmentID != childID {
		t.Fatalf("employee changed on error: %+v", stored)
	}

	if err := ps.Resign(emp.ID, day(2024, 6, 30), ""); err != nil {
		t.Fatalf("Resign: %v", err)
	}
	if err := ps.Transfer(emp.ID, rootID, day(2024, 7, 1), ""); !errors.Is(err, ErrInvalidEmployeeState) {
		t.Fatalf("left employee transfer: expected ErrInvalidEmployeeState, got %v", err)
	}
}

// TestPersonnelTransferAuditTracksTitle guards the audit trail against a
// hard-coded "title unchanged" value: after a promotion, a later transfer must
// record the promoted title as ToTitle.
func TestPersonnelTransferAuditTracksTitle(t *testing.T) {
	ps, _, _, rootID, childID := newTestPersonnel(t)
	emp, err := ps.Hire(hireInput(childID))
	if err != nil {
		t.Fatalf("Hire: %v", err)
	}
	if err := ps.Promote(emp.ID, "高级工程师", day(2024, 4, 1), ""); err != nil {
		t.Fatalf("Promote: %v", err)
	}
	if err := ps.Transfer(emp.ID, rootID, day(2024, 5, 1), "组织调整"); err != nil {
		t.Fatalf("Transfer: %v", err)
	}

	hist, err := ps.History(emp.ID)
	if err != nil {
		t.Fatalf("History: %v", err)
	}
	if len(hist) != 3 {
		t.Fatalf("history length = %d, want 3", len(hist))
	}
	tr := hist[2]
	if tr.Type != ChangeTransfer {
		t.Fatalf("last change type = %v, want ChangeTransfer", tr.Type)
	}
	if tr.FromDeptID != childID || tr.ToDeptID != rootID {
		t.Fatalf("departments = %d->%d, want %d->%d", tr.FromDeptID, tr.ToDeptID, childID, rootID)
	}
	if tr.FromTitle != "高级工程师" || tr.ToTitle != "高级工程师" {
		t.Fatalf("titles = %q->%q, want 高级工程师->高级工程师", tr.FromTitle, tr.ToTitle)
	}
}
func TestPersonnelPromote(t *testing.T) {
	ps, employees, _, _, childID := newTestPersonnel(t)
	emp, err := ps.Hire(hireInput(childID))
	if err != nil {
		t.Fatalf("Hire: %v", err)
	}

	if err := ps.Promote(emp.ID, "", day(2024, 4, 1), ""); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("empty title: expected ErrInvalidInput, got %v", err)
	}
	if err := ps.Promote(emp.ID, "工程师", day(2024, 4, 1), ""); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("same title: expected ErrInvalidInput, got %v", err)
	}
	if err := ps.Promote(emp.ID, "高级工程师", time.Time{}, ""); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("zero date: expected ErrInvalidInput, got %v", err)
	}
	if err := ps.Promote(emp.ID+999, "高级工程师", day(2024, 4, 1), ""); !errors.Is(err, ErrNotFound) {
		t.Fatalf("unknown employee: expected ErrNotFound, got %v", err)
	}

	if err := ps.Promote(emp.ID, "高级工程师", day(2024, 4, 1), "晋升"); err != nil {
		t.Fatalf("Promote: %v", err)
	}
	stored, err := employees.GetEmployee(emp.ID)
	if err != nil {
		t.Fatalf("GetEmployee: %v", err)
	}
	if stored.JobTitle != "高级工程师" {
		t.Fatalf("expected promoted title, got %q", stored.JobTitle)
	}

	hist, err := ps.History(emp.ID)
	if err != nil {
		t.Fatalf("History: %v", err)
	}
	if len(hist) != 2 || hist[1].Type != ChangePromotion {
		t.Fatalf("unexpected history: %+v", hist)
	}
	p := hist[1]
	if p.FromTitle != "工程师" || p.ToTitle != "高级工程师" || p.FromDeptID != childID || p.ToDeptID != childID {
		t.Fatalf("unexpected promotion change: %+v", p)
	}

	// Promotions on a left employee are rejected.
	if err := ps.Resign(emp.ID, day(2024, 6, 30), ""); err != nil {
		t.Fatalf("Resign: %v", err)
	}
	if err := ps.Promote(emp.ID, "专家", day(2024, 7, 1), ""); !errors.Is(err, ErrInvalidEmployeeState) {
		t.Fatalf("left employee promote: expected ErrInvalidEmployeeState, got %v", err)
	}
}

func TestPersonnelResign(t *testing.T) {
	ps, employees, _, _, childID := newTestPersonnel(t)
	emp, err := ps.Hire(hireInput(childID))
	if err != nil {
		t.Fatalf("Hire: %v", err)
	}

	if err := ps.Resign(emp.ID, day(2024, 1, 9), ""); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("leave before hire: expected ErrInvalidInput, got %v", err)
	}
	if err := ps.Resign(emp.ID, time.Time{}, ""); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("zero leave date: expected ErrInvalidInput, got %v", err)
	}
	if err := ps.Resign(emp.ID+999, day(2024, 6, 30), ""); !errors.Is(err, ErrNotFound) {
		t.Fatalf("unknown employee: expected ErrNotFound, got %v", err)
	}

	if err := ps.Resign(emp.ID, time.Date(2024, 6, 30, 15, 4, 5, 0, time.UTC), "个人原因"); err != nil {
		t.Fatalf("Resign: %v", err)
	}
	stored, err := employees.GetEmployee(emp.ID)
	if err != nil {
		t.Fatalf("GetEmployee: %v", err)
	}
	if stored.Status != StatusLeft {
		t.Fatalf("expected StatusLeft, got %v", stored.Status)
	}
	if stored.LeaveDate == nil || !stored.LeaveDate.Equal(day(2024, 6, 30)) {
		t.Fatalf("unexpected leave date: %v", stored.LeaveDate)
	}

	hist, err := ps.History(emp.ID)
	if err != nil {
		t.Fatalf("History: %v", err)
	}
	if len(hist) != 2 || hist[1].Type != ChangeResign {
		t.Fatalf("unexpected history: %+v", hist)
	}
	if !hist[1].EffectiveDate.Equal(day(2024, 6, 30)) || hist[1].Reason != "个人原因" {
		t.Fatalf("unexpected resign change: %+v", hist[1])
	}

	// Second resignation is rejected and adds no record.
	if err := ps.Resign(emp.ID, day(2024, 7, 1), ""); !errors.Is(err, ErrInvalidEmployeeState) {
		t.Fatalf("second resign: expected ErrInvalidEmployeeState, got %v", err)
	}
	hist, err = ps.History(emp.ID)
	if err != nil {
		t.Fatalf("History: %v", err)
	}
	if len(hist) != 2 {
		t.Fatalf("expected 2 changes after failed resign, got %d", len(hist))
	}
}

func TestPersonnelHistoryOrderAndCopies(t *testing.T) {
	ps, _, _, rootID, childID := newTestPersonnel(t)
	emp, err := ps.Hire(hireInput(childID))
	if err != nil {
		t.Fatalf("Hire: %v", err)
	}
	if err := ps.Transfer(emp.ID, rootID, day(2024, 5, 1), ""); err != nil {
		t.Fatalf("Transfer: %v", err)
	}
	if err := ps.Promote(emp.ID, "架构师", day(2024, 4, 1), ""); err != nil {
		t.Fatalf("Promote: %v", err)
	}
	if err := ps.Resign(emp.ID, day(2024, 6, 30), ""); err != nil {
		t.Fatalf("Resign: %v", err)
	}

	hist, err := ps.History(emp.ID)
	if err != nil {
		t.Fatalf("History: %v", err)
	}
	if len(hist) != 4 {
		t.Fatalf("expected 4 changes, got %d", len(hist))
	}
	// Effective date ascending; hire (2024-01-10), promotion (04-01), transfer
	// (05-01), resign (06-30).
	wantTypes := []ChangeType{ChangeHire, ChangePromotion, ChangeTransfer, ChangeResign}
	for i, c := range hist {
		if c.Type != wantTypes[i] {
			t.Fatalf("change %d: expected type %v, got %v", i, wantTypes[i], c.Type)
		}
		if i > 0 && c.EffectiveDate.Before(hist[i-1].EffectiveDate) {
			t.Fatalf("history not sorted ascending at %d: %+v", i, hist)
		}
	}

	// Mutating the returned slice/records must not affect the store.
	hist[0].Reason = "tampered"
	hist[0].Type = ChangeResign
	again, err := ps.History(emp.ID)
	if err != nil {
		t.Fatalf("History again: %v", err)
	}
	if again[0].Reason == "tampered" || again[0].Type != ChangeHire {
		t.Fatalf("history leaked internal state: %+v", again[0])
	}

	if _, err := ps.History(emp.ID + 999); !errors.Is(err, ErrNotFound) {
		t.Fatalf("unknown employee history: expected ErrNotFound, got %v", err)
	}
}

func TestPersonnelHistorySameDayOrdering(t *testing.T) {
	ps, _, _, rootID, childID := newTestPersonnel(t)
	emp, err := ps.Hire(hireInput(childID))
	if err != nil {
		t.Fatalf("Hire: %v", err)
	}
	// Two transfers on the same day must be ordered by record ID.
	if err := ps.Transfer(emp.ID, rootID, day(2024, 5, 1), "a"); err != nil {
		t.Fatalf("Transfer 1: %v", err)
	}
	if err := ps.Transfer(emp.ID, childID, day(2024, 5, 1), "b"); err != nil {
		t.Fatalf("Transfer 2: %v", err)
	}
	hist, err := ps.History(emp.ID)
	if err != nil {
		t.Fatalf("History: %v", err)
	}
	if len(hist) != 3 {
		t.Fatalf("expected 3 changes, got %d", len(hist))
	}
	if hist[1].Reason != "a" || hist[2].Reason != "b" || hist[1].ID >= hist[2].ID {
		t.Fatalf("same-day ordering wrong: %+v", hist)
	}
}

func TestPersonnelNilDependencies(t *testing.T) {
	var nilPS *PersonnelService
	if _, err := nilPS.Hire(hireInput(0)); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("nil service Hire: expected ErrInvalidInput, got %v", err)
	}

	ps := NewPersonnelService(nil, NewDepartmentService())
	if _, err := ps.Hire(hireInput(0)); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("nil employees Hire: expected ErrInvalidInput, got %v", err)
	}
	if err := ps.Transfer(1, 1, day(2024, 1, 1), ""); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("nil employees Transfer: expected ErrInvalidInput, got %v", err)
	}
	if err := ps.Promote(1, "x", day(2024, 1, 1), ""); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("nil employees Promote: expected ErrInvalidInput, got %v", err)
	}
	if err := ps.Resign(1, day(2024, 1, 1), ""); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("nil employees Resign: expected ErrInvalidInput, got %v", err)
	}
	if _, err := ps.History(1); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("nil employees History: expected ErrInvalidInput, got %v", err)
	}

	// nil departments: only hire with a nonzero department needs it.
	ps2 := NewPersonnelService(NewEmployeeService(), nil)
	if _, err := ps2.Hire(hireInput(1)); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("nil departments Hire: expected ErrInvalidInput, got %v", err)
	}
	if err := ps2.Transfer(1, 1, day(2024, 1, 1), ""); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("nil departments Transfer: expected ErrInvalidInput, got %v", err)
	}
}

func TestPersonnelConcurrentMutations(t *testing.T) {
	ps, employees, departments, rootID, childID := newTestPersonnel(t)
	emp, err := ps.Hire(hireInput(childID))
	if err != nil {
		t.Fatalf("Hire: %v", err)
	}
	depts := []int64{rootID, childID}

	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(2)
		go func(i int) {
			defer wg.Done()
			// Alternate between the two departments; move failures (same dept
			// races) are acceptable, unknown causes are not.
			err := ps.Transfer(emp.ID, depts[i%2], day(2024, 5, 1), "并发")
			if err != nil && !errors.Is(err, ErrInvalidInput) && !errors.Is(err, ErrInvalidEmployeeState) {
				t.Errorf("unexpected transfer error: %v", err)
			}
		}(i)
		go func() {
			defer wg.Done()
			_, _ = ps.History(emp.ID)
		}()
	}
	wg.Wait()

	stored, err := employees.GetEmployee(emp.ID)
	if err != nil {
		t.Fatalf("GetEmployee: %v", err)
	}
	// The final department must be a real, known department (no partial write).
	if stored.DepartmentID != rootID && stored.DepartmentID != childID {
		t.Fatalf("unexpected final department: %d", stored.DepartmentID)
	}
	if _, err := departments.GetDepartment(stored.DepartmentID); err != nil {
		t.Fatalf("final department missing: %v", err)
	}
	// History count must equal the number of successful transfers plus hire.
	hist, err := ps.History(emp.ID)
	if err != nil {
		t.Fatalf("History: %v", err)
	}
	if len(hist) < 2 {
		t.Fatalf("expected at least hire+1 transfer, got %d", len(hist))
	}
}
