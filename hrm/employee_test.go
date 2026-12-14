package hrm

import (
	"errors"
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"
)

// helperDate is a convenience constructor for UTC day-granular dates.
func helperDate(y int, m time.Month, d int) time.Time {
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

func mustCreate(t *testing.T, s *EmployeeService, in EmployeeInput) *Employee {
	t.Helper()
	e, err := s.CreateEmployee(in)
	if err != nil {
		t.Fatalf("CreateEmployee(%+v) unexpected error: %v", in, err)
	}
	return e
}

func baseInput(no, name, email string) EmployeeInput {
	return EmployeeInput{
		No:       no,
		Name:     name,
		Gender:   GenderMale,
		Email:    email,
		HireDate: helperDate(2020, time.January, 15),
	}
}

func TestEmployeeCreate(t *testing.T) {
	s := NewEmployeeService()
	in := EmployeeInput{
		No:           "E001",
		Name:         " 张三 ",
		Gender:       GenderFemale,
		Email:        "zhangsan@example.com",
		Phone:        "13800000000",
		DepartmentID: 3,
		JobTitle:     "工程师",
		HireDate:     time.Date(2021, time.March, 5, 10, 30, 0, 0, time.UTC),
		Status:       StatusProbation,
	}
	e, err := s.CreateEmployee(in)
	if err != nil {
		t.Fatalf("CreateEmployee unexpected error: %v", err)
	}
	if e.ID != 1 {
		t.Errorf("ID = %d, want 1", e.ID)
	}
	if e.Name != "张三" {
		t.Errorf("Name = %q, want trimmed %q", e.Name, "张三")
	}
	if !e.HireDate.Equal(helperDate(2021, time.March, 5)) {
		t.Errorf("HireDate = %v, want normalized to UTC midnight", e.HireDate)
	}
	if e.Status != StatusProbation {
		t.Errorf("Status = %v, want %v", e.Status, StatusProbation)
	}
	if e.LeaveDate != nil {
		t.Errorf("LeaveDate = %v, want nil", e.LeaveDate)
	}

	e2 := mustCreate(t, s, baseInput("E002", "李四", ""))
	if e2.ID != 2 {
		t.Errorf("second ID = %d, want 2", e2.ID)
	}
	e3 := mustCreate(t, s, baseInput("E003", "王五", ""))
	if e3.ID != 3 {
		t.Errorf("third ID = %d, want 3", e3.ID)
	}
}

func TestEmployeeCreateValidation(t *testing.T) {
	valid := baseInput("E100", "张三", "z@example.com")

	cases := []struct {
		name   string
		mutate func(in *EmployeeInput)
		want   error
	}{
		{"empty no", func(in *EmployeeInput) { in.No = "   " }, ErrInvalidInput},
		{"no too long", func(in *EmployeeInput) { in.No = string(make([]byte, 33)) }, ErrInvalidInput},
		{"empty name", func(in *EmployeeInput) { in.Name = "   " }, ErrInvalidInput},
		{"name too long", func(in *EmployeeInput) { in.Name = string(make([]byte, 65)) }, ErrInvalidInput},
		{"email without @", func(in *EmployeeInput) { in.Email = "bad-email" }, ErrInvalidInput},
		{"gender negative", func(in *EmployeeInput) { in.Gender = -1 }, ErrInvalidInput},
		{"gender too large", func(in *EmployeeInput) { in.Gender = 3 }, ErrInvalidInput},
		{"status negative", func(in *EmployeeInput) { in.Status = -1 }, ErrInvalidInput},
		{"status too large", func(in *EmployeeInput) { in.Status = 3 }, ErrInvalidInput},
		{"zero hire date", func(in *EmployeeInput) { in.HireDate = time.Time{} }, ErrInvalidInput},
		{"negative department", func(in *EmployeeInput) { in.DepartmentID = -1 }, ErrInvalidInput},
		{"left without leave date", func(in *EmployeeInput) { in.Status = StatusLeft }, ErrInvalidInput},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			s := NewEmployeeService()
			in := valid
			tc.mutate(&in)
			if _, err := s.CreateEmployee(in); !errors.Is(err, tc.want) {
				t.Errorf("CreateEmployee() error = %v, want %v", err, tc.want)
			}
			if got := s.ListEmployees(EmployeeFilter{}); len(got) != 0 {
				t.Errorf("failed create left %d employees in store, want 0", len(got))
			}
		})
	}

	t.Run("boundary lengths accepted", func(t *testing.T) {
		s := NewEmployeeService()
		in := EmployeeInput{
			No:       "12345678901234567890123456789012",                                 // 32
			Name:     "1234567890123456789012345678901234567890123456789012345678901234", // 64
			Gender:   GenderUnknown,
			HireDate: helperDate(2020, time.January, 1),
		}
		if _, err := s.CreateEmployee(in); err != nil {
			t.Fatalf("boundary create error: %v", err)
		}
	})

	t.Run("lengths are counted in characters not bytes", func(t *testing.T) {
		s := NewEmployeeService()
		// 10 CJK characters are 30 bytes; both must pass a character-based limit.
		in := EmployeeInput{
			No:       "张三李四王五赵六孙七",         // 10 chars
			Name:     "欧阳司马诸葛上官慕容独孤南宫长孙宇文", // 18 chars
			Gender:   GenderUnknown,
			HireDate: helperDate(2020, time.January, 1),
		}
		if _, err := s.CreateEmployee(in); err != nil {
			t.Fatalf("multibyte create error = %v, want nil", err)
		}
	})

	t.Run("over-limit lengths rejected", func(t *testing.T) {
		cases := []struct {
			name string
			in   EmployeeInput
		}{
			{"no 33 chars", EmployeeInput{No: strings.Repeat("n", 33), Name: "A"}},
			{"name 65 chars", EmployeeInput{No: "N1", Name: strings.Repeat("名", 65)}},
		}
		for _, tc := range cases {
			s := NewEmployeeService()
			tc.in.HireDate = helperDate(2020, time.January, 1)
			if _, err := s.CreateEmployee(tc.in); !errors.Is(err, ErrInvalidInput) {
				t.Errorf("%s: error = %v, want ErrInvalidInput", tc.name, err)
			}
		}
	})

	t.Run("left with leave date ok", func(t *testing.T) {
		s := NewEmployeeService()
		e := mustCreate(t, s, EmployeeInput{
			No:        "L1",
			Name:      "离职者",
			Status:    StatusLeft,
			HireDate:  helperDate(2018, time.June, 1),
			LeaveDate: ptrTime(helperDate(2022, time.June, 1)),
		})
		if e.LeaveDate == nil || !e.LeaveDate.Equal(helperDate(2022, time.June, 1)) {
			t.Errorf("LeaveDate = %v, want 2022-06-01", e.LeaveDate)
		}
	})
}

func TestEmployeeDuplicateNo(t *testing.T) {
	s := NewEmployeeService()
	mustCreate(t, s, baseInput("E001", "张三", "a@example.com"))
	_, err := s.CreateEmployee(baseInput("E001", "李四", "b@example.com"))
	if !errors.Is(err, ErrDuplicateNo) {
		t.Errorf("duplicate No error = %v, want ErrDuplicateNo", err)
	}
}

func TestEmployeeDuplicateEmailCaseInsensitive(t *testing.T) {
	s := NewEmployeeService()
	mustCreate(t, s, baseInput("E001", "张三", "Alice@Example.com"))
	_, err := s.CreateEmployee(baseInput("E002", "李四", "alice@example.COM"))
	if !errors.Is(err, ErrDuplicateEmail) {
		t.Errorf("duplicate Email error = %v, want ErrDuplicateEmail", err)
	}

	// Empty emails never conflict.
	mustCreate(t, s, baseInput("E003", "王五", ""))
	mustCreate(t, s, baseInput("E004", "赵六", ""))
}

func TestEmployeeGetNotFound(t *testing.T) {
	s := NewEmployeeService()
	if _, err := s.GetEmployee(42); !errors.Is(err, ErrNotFound) {
		t.Errorf("GetEmployee(missing) error = %v, want ErrNotFound", err)
	}
}

func TestEmployeeGetReturnsCopy(t *testing.T) {
	s := NewEmployeeService()
	leave := helperDate(2023, time.March, 1)
	e := mustCreate(t, s, baseInput("E001", "张三", "z@example.com"))
	if _, err := s.UpdateEmployee(e.ID, EmployeeInput{
		No: "E001", Name: "张三", Gender: GenderMale, Email: "z@example.com",
		HireDate: helperDate(2020, time.January, 15),
	}); err != nil {
		t.Fatalf("UpdateEmployee error: %v", err)
	}
	_ = leave

	got, err := s.GetEmployee(e.ID)
	if err != nil {
		t.Fatalf("GetEmployee error: %v", err)
	}
	got.Name = "被篡改"
	got.No = "HACKED"
	again, err := s.GetEmployee(e.ID)
	if err != nil {
		t.Fatalf("GetEmployee second error: %v", err)
	}
	if again.Name != "张三" {
		t.Errorf("stored Name = %q, want 张三 (Get must return a copy)", again.Name)
	}
	if again.No != "E001" {
		t.Errorf("stored No = %q, want E001", again.No)
	}
}

func TestEmployeeUpdate(t *testing.T) {
	s := NewEmployeeService()
	e := mustCreate(t, s, baseInput("E001", "张三", "z@example.com"))

	upd := EmployeeInput{
		No:       "E010",
		Name:     "张三丰",
		Gender:   GenderMale,
		Email:    "new@example.com",
		Phone:    "139",
		HireDate: helperDate(2019, time.May, 1),
		Status:   StatusProbation,
	}
	got, err := s.UpdateEmployee(e.ID, upd)
	if err != nil {
		t.Fatalf("UpdateEmployee error: %v", err)
	}
	if got.No != "E010" || got.Name != "张三丰" || got.Email != "new@example.com" || got.Status != StatusProbation {
		t.Errorf("updated employee = %+v, unexpected fields", got)
	}
	if !got.HireDate.Equal(helperDate(2019, time.May, 1)) {
		t.Errorf("HireDate = %v, want 2019-05-01", got.HireDate)
	}

	t.Run("not found", func(t *testing.T) {
		if _, err := s.UpdateEmployee(999, upd); !errors.Is(err, ErrNotFound) {
			t.Errorf("error = %v, want ErrNotFound", err)
		}
	})

	t.Run("no conflict with other", func(t *testing.T) {
		mustCreate(t, s, baseInput("E002", "李四", ""))
		conflict := upd
		conflict.No = "E002"
		if _, err := s.UpdateEmployee(e.ID, conflict); !errors.Is(err, ErrDuplicateNo) {
			t.Errorf("error = %v, want ErrDuplicateNo", err)
		}
	})

	t.Run("reusing own no is fine", func(t *testing.T) {
		same := upd
		same.No = "E010"
		if _, err := s.UpdateEmployee(e.ID, same); err != nil {
			t.Errorf("updating with own No error = %v, want nil", err)
		}
	})

	t.Run("cannot set status left", func(t *testing.T) {
		left := upd
		left.Status = StatusLeft
		if _, err := s.UpdateEmployee(e.ID, left); !errors.Is(err, ErrInvalidInput) {
			t.Errorf("error = %v, want ErrInvalidInput", err)
		}
	})

	t.Run("invalid input", func(t *testing.T) {
		bad := upd
		bad.Name = ""
		if _, err := s.UpdateEmployee(e.ID, bad); !errors.Is(err, ErrInvalidInput) {
			t.Errorf("error = %v, want ErrInvalidInput", err)
		}
	})
}

func TestEmployeeDeleteAllowsReuse(t *testing.T) {
	s := NewEmployeeService()
	e := mustCreate(t, s, baseInput("E001", "张三", "z@example.com"))

	if err := s.DeleteEmployee(e.ID); err != nil {
		t.Fatalf("DeleteEmployee error: %v", err)
	}
	if _, err := s.GetEmployee(e.ID); !errors.Is(err, ErrNotFound) {
		t.Errorf("GetEmployee after delete error = %v, want ErrNotFound", err)
	}
	if err := s.DeleteEmployee(e.ID); !errors.Is(err, ErrNotFound) {
		t.Errorf("second delete error = %v, want ErrNotFound", err)
	}

	// The No and Email are now free for reuse.
	mustCreate(t, s, baseInput("E001", "新张三", "z@example.com"))
}

func TestEmployeeList(t *testing.T) {
	s := NewEmployeeService()
	mk := func(no, name, email string, dept int64, status EmployeeStatus) {
		in := baseInput(no, name, email)
		in.DepartmentID = dept
		in.Status = status
		mustCreate(t, s, in)
	}
	mk("A001", "Alice", "alice@ex.com", 1, StatusActive)
	mk("A002", "Bob", "bob@ex.com", 2, StatusProbation)
	mk("B001", "Carol", "carol@other.com", 1, StatusActive)
	mk("C001", "Dave", "", 0, StatusActive)

	stOff := StatusProbation
	statusActive := StatusActive

	cases := []struct {
		name   string
		filter EmployeeFilter
		wantNo []string
	}{
		{"by department", EmployeeFilter{DepartmentID: 1}, []string{"A001", "B001"}},
		{"by status", EmployeeFilter{Status: &stOff}, []string{"A002"}},
		{"by keyword", EmployeeFilter{Keyword: "a"}, []string{"A001", "A002", "B001", "C001"}},
		{"keyword email", EmployeeFilter{Keyword: "OTHER"}, []string{"B001"}},
		{"keyword trimmed", EmployeeFilter{Keyword: "  bob  "}, []string{"A002"}},
		{"combined", EmployeeFilter{DepartmentID: 1, Status: &statusActive, Keyword: "carol"}, []string{"B001"}},
		{"no match", EmployeeFilter{DepartmentID: 9}, nil},
		{"all", EmployeeFilter{}, []string{"A001", "A002", "B001", "C001"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := s.ListEmployees(tc.filter)
			var nos []string
			for _, e := range got {
				nos = append(nos, e.No)
			}
			if len(nos) != len(tc.wantNo) {
				t.Fatalf("got %v, want %v", nos, tc.wantNo)
			}
			for i := range nos {
				if nos[i] != tc.wantNo[i] {
					t.Fatalf("got %v, want %v", nos, tc.wantNo)
				}
			}
		})
	}

	t.Run("result is copy", func(t *testing.T) {
		got := s.ListEmployees(EmployeeFilter{})
		got[0].Name = "mutated"
		again := s.ListEmployees(EmployeeFilter{})
		if again[0].Name == "mutated" {
			t.Error("ListEmployees returned shared pointers; mutation leaked into store")
		}
	})
}

func TestEmployeeConcurrentCreate(t *testing.T) {
	s := NewEmployeeService()
	const n = 100
	var wg sync.WaitGroup
	errCh := make(chan error, n)
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			_, err := s.CreateEmployee(EmployeeInput{
				No:       fmt.Sprintf("C%03d", i),
				Name:     fmt.Sprintf("员工%d", i),
				Gender:   GenderMale,
				Email:    fmt.Sprintf("c%d@ex.com", i),
				HireDate: helperDate(2020, time.January, 1),
			})
			if err != nil {
				errCh <- err
			}
			// Concurrent reads must be safe too.
			_ = s.ListEmployees(EmployeeFilter{})
		}(i)
	}
	wg.Wait()
	close(errCh)
	for err := range errCh {
		t.Errorf("concurrent CreateEmployee error: %v", err)
	}
	if got := len(s.ListEmployees(EmployeeFilter{})); got != n {
		t.Errorf("employee count = %d, want %d", got, n)
	}
}

func TestDayOf(t *testing.T) {
	loc := time.FixedZone("UTC+8", 8*3600)
	in := time.Date(2023, time.July, 9, 23, 59, 59, 0, loc)
	got := dayOf(in)
	want := time.Date(2023, time.July, 9, 0, 0, 0, 0, time.UTC)
	if !got.Equal(want) {
		t.Errorf("dayOf = %v, want %v", got, want)
	}
	if got.Location() != time.UTC && got.Location().String() != "UTC" {
		t.Errorf("dayOf location = %v, want UTC", got.Location())
	}
	if z := dayOf(time.Time{}); !z.IsZero() {
		t.Errorf("dayOf(zero) = %v, want zero", z)
	}
}

func ptrTime(t time.Time) *time.Time { return &t }
