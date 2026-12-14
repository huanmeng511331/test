package hrm

import (
	"errors"
	"sync"
	"testing"
	"time"
)

// newTestAttendance builds an attendance service with a 09:00–18:00 workday and
// one active employee hired before any punch used in these tests.
func newTestAttendance(t *testing.T) (*AttendanceService, int64) {
	t.Helper()
	employees := NewEmployeeService()
	emp, err := employees.CreateEmployee(EmployeeInput{
		No:       "A1001",
		Name:     "李四",
		Gender:   GenderFemale,
		HireDate: atUTC(2025, 1, 1, 0, 0),
		Status:   StatusActive,
	})
	if err != nil {
		t.Fatalf("create employee: %v", err)
	}
	return NewAttendanceService(employees, atUTC(2000, 1, 1, 9, 0), atUTC(2000, 1, 1, 18, 0)), emp.ID
}

// atUTC builds a UTC time with the given wall-clock hour and minute.
func atUTC(y int, m time.Month, d, hour, minute int) time.Time {
	return time.Date(y, m, d, hour, minute, 0, 0, time.UTC)
}

func TestNewAttendanceServiceRejectsInvalidSetup(t *testing.T) {
	t.Parallel()
	employees := NewEmployeeService()
	cases := []struct {
		name      string
		employees *EmployeeService
		start     time.Time
		end       time.Time
	}{
		{"nil employees", nil, atUTC(2000, 1, 1, 9, 0), atUTC(2000, 1, 1, 18, 0)},
		{"zero times", employees, time.Time{}, time.Time{}},
		{"end before start", employees, atUTC(2000, 1, 1, 18, 0), atUTC(2000, 1, 1, 9, 0)},
		{"end equals start", employees, atUTC(2000, 1, 1, 9, 0), atUTC(2000, 1, 1, 9, 0)},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			svc := NewAttendanceService(tc.employees, tc.start, tc.end)
			if _, err := svc.PunchIn(1, atUTC(2026, 3, 2, 9, 0)); !errors.Is(err, ErrInvalidInput) {
				t.Fatalf("PunchIn err = %v, want ErrInvalidInput", err)
			}
			if err := svc.PunchOut(1, atUTC(2026, 3, 2, 18, 0)); !errors.Is(err, ErrInvalidInput) {
				t.Fatalf("PunchOut err = %v, want ErrInvalidInput", err)
			}
			if _, err := svc.Daily(1, atUTC(2026, 3, 2, 0, 0)); !errors.Is(err, ErrInvalidInput) {
				t.Fatalf("Daily err = %v, want ErrInvalidInput", err)
			}
			if _, err := svc.Month(1, 2026, time.March); !errors.Is(err, ErrInvalidInput) {
				t.Fatalf("Month err = %v, want ErrInvalidInput", err)
			}
		})
	}
}

func TestAttendancePunchInAndDuplicate(t *testing.T) {
	t.Parallel()
	svc, id := newTestAttendance(t)
	in := atUTC(2026, 3, 2, 8, 55) // Monday
	rec, err := svc.PunchIn(id, in)
	if err != nil {
		t.Fatalf("PunchIn: %v", err)
	}
	if rec.EmployeeID != id || !rec.Date.Equal(atUTC(2026, 3, 2, 0, 0)) {
		t.Fatalf("record = %+v, want employee %d on 2026-03-02", rec, id)
	}
	if !rec.CheckIn.Equal(in) {
		t.Fatalf("CheckIn = %v, want %v", rec.CheckIn, in)
	}
	if rec.Status != AttendanceNormal || rec.WorkedMinutes != 0 {
		t.Fatalf("status/minutes = %v/%d, want Normal/0 before punch out", rec.Status, rec.WorkedMinutes)
	}
	if _, err := svc.PunchIn(id, atUTC(2026, 3, 2, 9, 30)); !errors.Is(err, ErrDuplicatePunch) {
		t.Fatalf("duplicate PunchIn err = %v, want ErrDuplicatePunch", err)
	}
	// The original record must be unaffected by the failed duplicate.
	got, err := svc.Daily(id, atUTC(2026, 3, 2, 15, 0))
	if err != nil {
		t.Fatalf("Daily: %v", err)
	}
	if !got.CheckIn.Equal(in) {
		t.Fatalf("CheckIn after duplicate = %v, want %v", got.CheckIn, in)
	}
}

func TestAttendancePunchInUnknownEmployee(t *testing.T) {
	t.Parallel()
	svc, _ := newTestAttendance(t)
	if _, err := svc.PunchIn(999, atUTC(2026, 3, 2, 9, 0)); !errors.Is(err, ErrNotFound) {
		t.Fatalf("err = %v, want ErrNotFound", err)
	}
}

func TestAttendancePunchOut(t *testing.T) {
	t.Parallel()
	svc, id := newTestAttendance(t)

	// No check-in on that day.
	if err := svc.PunchOut(id, atUTC(2026, 3, 2, 18, 0)); !errors.Is(err, ErrNotFound) {
		t.Fatalf("PunchOut without check-in err = %v, want ErrNotFound", err)
	}

	if _, err := svc.PunchIn(id, atUTC(2026, 3, 2, 9, 0)); err != nil {
		t.Fatalf("PunchIn: %v", err)
	}
	// Out before in.
	if err := svc.PunchOut(id, atUTC(2026, 3, 2, 8, 0)); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("PunchOut before in err = %v, want ErrInvalidInput", err)
	}
	out := atUTC(2026, 3, 2, 18, 10)
	if err := svc.PunchOut(id, out); err != nil {
		t.Fatalf("PunchOut: %v", err)
	}
	// Duplicate check-out.
	if err := svc.PunchOut(id, atUTC(2026, 3, 2, 19, 0)); !errors.Is(err, ErrDuplicatePunch) {
		t.Fatalf("duplicate PunchOut err = %v, want ErrDuplicatePunch", err)
	}

	rec, err := svc.Daily(id, atUTC(2026, 3, 2, 0, 0))
	if err != nil {
		t.Fatalf("Daily: %v", err)
	}
	if !rec.CheckOut.Equal(out) {
		t.Fatalf("CheckOut = %v, want %v", rec.CheckOut, out)
	}
	if rec.WorkedMinutes != 550 { // 09:00 -> 18:10
		t.Fatalf("WorkedMinutes = %d, want 550", rec.WorkedMinutes)
	}
	if rec.Status != AttendanceNormal {
		t.Fatalf("Status = %v, want Normal", rec.Status)
	}
}

func TestAttendanceStatusRules(t *testing.T) {
	t.Parallel()
	// 2026-03-02 is a Monday; 03-03 Tuesday; 03-04 Wednesday.
	cases := []struct {
		name     string
		in, out  time.Time
		want     AttendanceStatus
		wantMins int
	}{
		{"on time", atUTC(2026, 3, 2, 9, 0), atUTC(2026, 3, 2, 18, 0), AttendanceNormal, 540},
		{"late", atUTC(2026, 3, 3, 9, 1), atUTC(2026, 3, 3, 18, 0), AttendanceLate, 539},
		{"early leave", atUTC(2026, 3, 4, 9, 0), atUTC(2026, 3, 4, 17, 59), AttendanceEarlyLeave, 539},
		{"late and early, late wins", atUTC(2026, 3, 5, 9, 30), atUTC(2026, 3, 5, 17, 0), AttendanceLate, 450},
		{"partial day", atUTC(2026, 3, 6, 10, 0), atUTC(2026, 3, 6, 12, 0), AttendanceLate, 120},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			svc, id := newTestAttendance(t)
			if _, err := svc.PunchIn(id, tc.in); err != nil {
				t.Fatalf("PunchIn: %v", err)
			}
			if err := svc.PunchOut(id, tc.out); err != nil {
				t.Fatalf("PunchOut: %v", err)
			}
			rec, err := svc.Daily(id, tc.in)
			if err != nil {
				t.Fatalf("Daily: %v", err)
			}
			if rec.Status != tc.want {
				t.Fatalf("Status = %v, want %v", rec.Status, tc.want)
			}
			if rec.WorkedMinutes != tc.wantMins {
				t.Fatalf("WorkedMinutes = %d, want %d", rec.WorkedMinutes, tc.wantMins)
			}
		})
	}
}

func TestAttendanceWeekendPunchIsAbsent(t *testing.T) {
	t.Parallel()
	svc, id := newTestAttendance(t)
	// 2026-03-07 is a Saturday.
	sat := atUTC(2026, 3, 7, 9, 0)
	rec, err := svc.PunchIn(id, sat)
	if err != nil {
		t.Fatalf("PunchIn: %v", err)
	}
	if rec.Status != AttendanceAbsent || rec.WorkedMinutes != 0 {
		t.Fatalf("weekend record status/minutes = %v/%d, want Absent/0", rec.Status, rec.WorkedMinutes)
	}
	if err := svc.PunchOut(id, atUTC(2026, 3, 7, 18, 0)); err != nil {
		t.Fatalf("PunchOut: %v", err)
	}
	rec, err = svc.Daily(id, sat)
	if err != nil {
		t.Fatalf("Daily: %v", err)
	}
	if rec.Status != AttendanceAbsent || rec.WorkedMinutes != 0 {
		t.Fatalf("weekend after punch out status/minutes = %v/%d, want Absent/0", rec.Status, rec.WorkedMinutes)
	}
}

func TestAttendanceDailyMissing(t *testing.T) {
	t.Parallel()
	svc, id := newTestAttendance(t)
	if _, err := svc.Daily(id, atUTC(2026, 3, 2, 0, 0)); !errors.Is(err, ErrNotFound) {
		t.Fatalf("err = %v, want ErrNotFound", err)
	}
	if _, err := svc.Daily(999, atUTC(2026, 3, 2, 0, 0)); !errors.Is(err, ErrNotFound) {
		t.Fatalf("unknown employee err = %v, want ErrNotFound", err)
	}
}

func TestAttendanceMonthSummary(t *testing.T) {
	t.Parallel()
	svc, id := newTestAttendance(t)
	// Two full work weeks: 2026-03-02 (Mon) .. 2026-03-13 (Fri) = 10 workdays.
	type punch struct{ day, inH, inM, outH, outM int }
	punches := []punch{
		{2, 9, 0, 18, 0},   // Mon: normal
		{3, 9, 30, 18, 0},  // Tue: late
		{4, 9, 0, 17, 0},   // Wed: early leave
		{5, 9, 45, 17, 0},  // Thu: late + early, late wins
		{6, 9, 0, 19, 0},   // Fri: normal
		{9, 9, 10, 18, 30}, // Mon: late
		{10, 9, 0, 17, 30}, // Tue: early leave
		{12, 10, 0, 18, 0}, // Thu: late
		// 03-11 (Wed) and 03-13 (Fri) intentionally absent.
	}
	for _, p := range punches {
		if _, err := svc.PunchIn(id, atUTC(2026, 3, p.day, p.inH, p.inM)); err != nil {
			t.Fatalf("PunchIn day %d: %v", p.day, err)
		}
		if err := svc.PunchOut(id, atUTC(2026, 3, p.day, p.outH, p.outM)); err != nil {
			t.Fatalf("PunchOut day %d: %v", p.day, err)
		}
	}

	got, err := svc.Month(id, 2026, time.March)
	if err != nil {
		t.Fatalf("Month: %v", err)
	}
	// March 2026 has 31 days starting on a Sunday: 22 Monday–Friday days.
	want := AttendanceSummary{
		EmployeeID:         id,
		Year:               2026,
		Month:              time.March,
		Workdays:           22,
		PresentDays:        8,
		LateCount:          4,
		EarlyLeaveCount:    2,
		AbsentDays:         14, // 22 workdays - 8 present
		TotalWorkedMinutes: 540 + 510 + 480 + 435 + 600 + 560 + 510 + 480,
	}
	if got == nil {
		t.Fatal("Month returned nil summary")
	}
	if *got != want {
		t.Fatalf("summary = %+v, want %+v", *got, want)
	}
}

func TestAttendanceMonthEmptyMonth(t *testing.T) {
	t.Parallel()
	svc, id := newTestAttendance(t)
	// February 2026: 28 days, starts Sunday → 20 workdays, nothing recorded.
	got, err := svc.Month(id, 2026, time.February)
	if err != nil {
		t.Fatalf("Month: %v", err)
	}
	want := AttendanceSummary{EmployeeID: id, Year: 2026, Month: time.February, Workdays: 20, AbsentDays: 20}
	if *got != want {
		t.Fatalf("summary = %+v, want %+v", *got, want)
	}
	if _, err := svc.Month(999, 2026, time.March); !errors.Is(err, ErrNotFound) {
		t.Fatalf("unknown employee err = %v, want ErrNotFound", err)
	}
	if _, err := svc.Month(id, 2026, time.Month(13)); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("bad month err = %v, want ErrInvalidInput", err)
	}
}

func TestAttendanceLeftEmployee(t *testing.T) {
	t.Parallel()
	employees := NewEmployeeService()
	emp, err := employees.CreateEmployee(EmployeeInput{
		No:       "A2001",
		Name:     "王五",
		HireDate: atUTC(2025, 1, 1, 0, 0),
		Status:   StatusActive,
	})
	if err != nil {
		t.Fatalf("create employee: %v", err)
	}
	svc := NewAttendanceService(employees, atUTC(2000, 1, 1, 9, 0), atUTC(2000, 1, 1, 18, 0))
	personnel := NewPersonnelService(employees, NewDepartmentService())
	if err := personnel.Resign(emp.ID, atUTC(2026, 2, 27, 0, 0), "personal"); err != nil {
		t.Fatalf("Resign: %v", err)
	}
	if _, err := svc.PunchIn(emp.ID, atUTC(2026, 3, 2, 9, 0)); !errors.Is(err, ErrInvalidEmployeeState) {
		t.Fatalf("PunchIn err = %v, want ErrInvalidEmployeeState", err)
	}
}

func TestAttendanceReturnsCopies(t *testing.T) {
	t.Parallel()
	svc, id := newTestAttendance(t)
	if _, err := svc.PunchIn(id, atUTC(2026, 3, 2, 9, 0)); err != nil {
		t.Fatalf("PunchIn: %v", err)
	}
	rec, err := svc.Daily(id, atUTC(2026, 3, 2, 0, 0))
	if err != nil {
		t.Fatalf("Daily: %v", err)
	}
	rec.Status = AttendanceAbsent
	rec.CheckIn = time.Time{}
	again, err := svc.Daily(id, atUTC(2026, 3, 2, 0, 0))
	if err != nil {
		t.Fatalf("Daily: %v", err)
	}
	if again.Status != AttendanceNormal || again.CheckIn.IsZero() {
		t.Fatalf("stored record mutated through returned copy: %+v", again)
	}
}

func TestAttendanceConcurrentPunchIns(t *testing.T) {
	t.Parallel()
	svc, id := newTestAttendance(t)
	const workers = 16
	var wg sync.WaitGroup
	var mu sync.Mutex
	ok, dup := 0, 0
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := svc.PunchIn(id, atUTC(2026, 3, 2, 9, 0))
			mu.Lock()
			switch {
			case err == nil:
				ok++
			case errors.Is(err, ErrDuplicatePunch):
				dup++
			}
			mu.Unlock()
		}()
	}
	wg.Wait()
	if ok != 1 || dup != workers-1 {
		t.Fatalf("ok/dup = %d/%d, want 1/%d", ok, dup, workers-1)
	}
}
