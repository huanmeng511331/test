package hrm

import (
	"sync"
	"time"
)

// AttendanceStatus classifies one working day of attendance.
type AttendanceStatus int

const (
	// AttendanceNormal means the employee arrived no later than workStart and
	// left no earlier than workEnd.
	AttendanceNormal AttendanceStatus = 0
	// AttendanceLate means check-in was after workStart. Late wins over early
	// leave when both apply, so a late-and-early day is reported as Late.
	AttendanceLate AttendanceStatus = 1
	// AttendanceEarlyLeave means check-out was before workEnd and check-in was
	// not late.
	AttendanceEarlyLeave AttendanceStatus = 2
	// AttendanceAbsent means the day was a weekend, or the day has no usable
	// attendance. Weekends have no dedicated status enum; a weekend punch is
	// recorded as AttendanceAbsent with WorkedMinutes == 0.
	AttendanceAbsent AttendanceStatus = 3
)

// Punch is a single clock-in or clock-out event supplied by a caller.
type Punch struct {
	EmployeeID int64
	Date       time.Time // UTC 日粒度
	CheckIn    time.Time // 可零值（缺卡）
	CheckOut   time.Time // 可零值
}

// AttendanceRecord is the stored attendance of one employee on one day.
// Callers only ever receive copies.
type AttendanceRecord struct {
	EmployeeID    int64
	Date          time.Time
	CheckIn       time.Time // 可零值（缺卡）
	CheckOut      time.Time // 可零值
	Status        AttendanceStatus
	WorkedMinutes int
}

// AttendanceSummary aggregates one employee's attendance for a month.
type AttendanceSummary struct {
	EmployeeID         int64
	Year               int
	Month              time.Month
	Workdays           int // 该月周一至周五天数
	PresentDays        int // 有签到记录的工作日数
	LateCount          int
	EarlyLeaveCount    int
	AbsentDays         int // 工作日无任何记录数
	TotalWorkedMinutes int
}

// AttendanceService is an in-memory, concurrency-safe attendance store.
type AttendanceService struct {
	mu        sync.RWMutex
	records   map[attendanceKey]*AttendanceRecord // 员工 + 日期 -> 记录
	nextID    int64
	employee  *EmployeeService
	workStart clockTime // 上班时间基准（仅时分）
	workEnd   clockTime // 下班时间基准（仅时分）
	setupErr  error
}

// attendanceKey identifies one employee's record on one UTC day.
type attendanceKey struct {
	employeeID int64
	date       time.Time
}

// clockTime is a UTC wall-clock time of day with minute precision.
type clockTime struct {
	hour, minute int
}

// at applies the clock time to date (UTC day granularity).
func (c clockTime) at(date time.Time) time.Time {
	return time.Date(date.Year(), date.Month(), date.Day(), c.hour, c.minute, 0, 0, time.UTC)
}

// before reports whether c is strictly earlier than o.
func (c clockTime) before(o clockTime) bool {
	return c.hour < o.hour || (c.hour == o.hour && c.minute < o.minute)
}

// clockOf extracts the UTC wall-clock time of day of t.
func clockOf(t time.Time) clockTime {
	t = t.UTC()
	return clockTime{hour: t.Hour(), minute: t.Minute()}
}

// NewAttendanceService returns an AttendanceService backed by employees.
// workStart and workEnd are the daily shift boundaries; only their wall-clock
// time of day (UTC) is used, the date part is ignored. An invalid setup (nil
// employee store, zero or non-positive-order times) is remembered and reported
// as ErrInvalidInput by every method instead of panicking.
func NewAttendanceService(employees *EmployeeService, workStart, workEnd time.Time) *AttendanceService {
	s := &AttendanceService{
		records:  make(map[attendanceKey]*AttendanceRecord),
		employee: employees,
	}
	switch {
	case employees == nil:
		s.setupErr = ErrInvalidInput
		return s
	case workStart.IsZero() || workEnd.IsZero():
		s.setupErr = ErrInvalidInput
		return s
	case !clockOf(workStart).before(clockOf(workEnd)):
		// Equal boundaries are rejected too: a zero-length shift has no
		// meaningful late/early distinction.
		s.setupErr = ErrInvalidInput
		return s
	}
	s.workStart = clockOf(workStart)
	s.workEnd = clockOf(workEnd)
	return s
}

// ready reports whether the service was constructed with valid inputs.
func (s *AttendanceService) ready() bool {
	return s != nil && s.setupErr == nil
}

// isWorkday reports whether d (UTC day granularity) is Monday through Friday.
func isWorkday(d time.Time) bool {
	wd := d.Weekday()
	return wd != time.Saturday && wd != time.Sunday
}

// lookupEmployee returns the employee record or the appropriate error.
func (s *AttendanceService) lookupEmployee(employeeID int64) (*Employee, error) {
	return s.employee.GetEmployee(employeeID)
}

// PunchIn records a clock-in for employeeID on the UTC day of at. Employees
// that do not exist yield ErrNotFound and departed employees
// ErrInvalidEmployeeState. A second clock-in on the same day yields
// ErrDuplicatePunch. Weekend punches are accepted but recorded as
// AttendanceAbsent with WorkedMinutes == 0. The status on the returned record
// is provisional: it only reflects the clock-in against the work start time
// (late / normal) and is finalized by PunchOut.
func (s *AttendanceService) PunchIn(employeeID int64, at time.Time) (*AttendanceRecord, error) {
	if !s.ready() {
		return nil, ErrInvalidInput
	}
	if at.IsZero() {
		return nil, ErrInvalidInput
	}
	emp, err := s.lookupEmployee(employeeID)
	if err != nil {
		return nil, err
	}
	if emp.Status == StatusLeft {
		return nil, ErrInvalidEmployeeState
	}
	date := dayOf(at)

	s.mu.Lock()
	defer s.mu.Unlock()
	key := attendanceKey{employeeID: employeeID, date: date}
	if rec, ok := s.records[key]; ok && !rec.CheckIn.IsZero() {
		return nil, ErrDuplicatePunch
	}
	s.nextID++
	rec := &AttendanceRecord{
		EmployeeID: employeeID,
		Date:       date,
		CheckIn:    at.UTC(),
		Status:     AttendanceAbsent, // until check-out on a workday confirms presence
	}
	if isWorkday(date) {
		// Provisional status: a late clock-in is already known here; an early
		// departure can only be judged after PunchOut.
		rec.Status = AttendanceNormal
		if at.UTC().After(s.workStart.at(date)) {
			rec.Status = AttendanceLate
		}
	}
	s.records[key] = rec
	out := *rec
	return &out, nil
}

// PunchOut records a clock-out for employeeID on the UTC day of at. It requires
// a prior clock-in that day (ErrNotFound), rejects a second clock-out
// (ErrDuplicatePunch) and a clock-out before the clock-in (ErrInvalidInput).
func (s *AttendanceService) PunchOut(employeeID int64, at time.Time) error {
	if !s.ready() {
		return ErrInvalidInput
	}
	if at.IsZero() {
		return ErrInvalidInput
	}
	if _, err := s.lookupEmployee(employeeID); err != nil {
		return err
	}
	date := dayOf(at)

	s.mu.Lock()
	defer s.mu.Unlock()
	key := attendanceKey{employeeID: employeeID, date: date}
	rec, ok := s.records[key]
	if !ok || rec.CheckIn.IsZero() {
		return ErrNotFound
	}
	if !rec.CheckOut.IsZero() {
		return ErrDuplicatePunch
	}
	out := at.UTC()
	if out.Before(rec.CheckIn) {
		return ErrInvalidInput
	}
	rec.CheckOut = out
	recompute(rec, s.workStart, s.workEnd)
	return nil
}

// recompute refreshes WorkedMinutes and Status from the record's punches.
//
// Status rule: a check-in after workStart is Late, a check-out before workEnd is
// EarlyLeave, and when both hold Late wins. AttendanceRecord carries no separate
// early-leave flag, so the early-leave fact of a late-and-early day is only
// observable through CheckOut; this precedence is intentional and documented
// here. Weekend records stay AttendanceAbsent with WorkedMinutes == 0.
func recompute(rec *AttendanceRecord, workStart, workEnd clockTime) {
	if !isWorkday(rec.Date) {
		rec.Status = AttendanceAbsent
		rec.WorkedMinutes = 0
		return
	}
	rec.WorkedMinutes = 0
	if rec.CheckIn.IsZero() || rec.CheckOut.IsZero() {
		rec.Status = AttendanceNormal
		return
	}
	rec.WorkedMinutes = int(rec.CheckOut.Sub(rec.CheckIn) / time.Minute)
	inLate := rec.CheckIn.After(workStart.at(rec.Date))
	outEarly := rec.CheckOut.Before(workEnd.at(rec.Date))
	switch {
	case inLate:
		rec.Status = AttendanceLate
	case outEarly:
		rec.Status = AttendanceEarlyLeave
	default:
		rec.Status = AttendanceNormal
	}
}

// Daily returns a copy of the attendance record for employeeID on date's UTC day.
func (s *AttendanceService) Daily(employeeID int64, date time.Time) (*AttendanceRecord, error) {
	if !s.ready() {
		return nil, ErrInvalidInput
	}
	if _, err := s.lookupEmployee(employeeID); err != nil {
		return nil, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	rec, ok := s.records[attendanceKey{employeeID: employeeID, date: dayOf(date)}]
	if !ok {
		return nil, ErrNotFound
	}
	out := *rec
	return &out, nil
}

// Month aggregates employeeID's attendance for the given UTC calendar month.
// Workdays counts Monday–Friday days in the month; AbsentDays counts workdays
// without a clock-in (weekend punches never count as presence).
func (s *AttendanceService) Month(employeeID int64, year int, month time.Month) (*AttendanceSummary, error) {
	if !s.ready() {
		return nil, ErrInvalidInput
	}
	if month < time.January || month > time.December {
		return nil, ErrInvalidInput
	}
	if year < 1 {
		return nil, ErrInvalidInput
	}
	if _, err := s.lookupEmployee(employeeID); err != nil {
		return nil, err
	}

	start := time.Date(year, month, 1, 0, 0, 0, 0, time.UTC)
	end := start.AddDate(0, 1, 0)
	sum := AttendanceSummary{EmployeeID: employeeID, Year: year, Month: month}
	present := make(map[time.Time]bool)

	s.mu.RLock()
	defer s.mu.RUnlock()
	for key, rec := range s.records {
		if key.employeeID != employeeID || !isWorkday(key.date) {
			continue
		}
		if key.date.Before(start) || !key.date.Before(end) {
			continue
		}
		present[key.date] = true
		if !rec.CheckIn.IsZero() {
			sum.PresentDays++
		}
		switch rec.Status {
		case AttendanceLate:
			sum.LateCount++
		case AttendanceEarlyLeave:
			sum.EarlyLeaveCount++
		}
		sum.TotalWorkedMinutes += rec.WorkedMinutes
	}
	for d := start; d.Before(end); d = d.AddDate(0, 0, 1) {
		if !isWorkday(d) {
			continue
		}
		sum.Workdays++
		if !present[d] {
			sum.AbsentDays++
		}
	}
	return &sum, nil
}
