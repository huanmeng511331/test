package hr

import (
	"errors"
	"fmt"
	"math"
	"sync"
	"testing"
	"time"
)

// sampleEmployee returns a fully populated employee with a fixed identity;
// individual tests tweak specific fields as needed.
func sampleEmployee(id string) Employee {
	return Employee{
		ID:         id,
		Name:       "employee-" + id,
		Department: "engineering",
		Position:   "engineer",
		Salary:     10000,
		Status:     StatusActive,
		HiredAt:    time.Date(2024, 1, 2, 3, 4, 5, 0, time.UTC),
	}
}

// assertRecentUTCHiredAt verifies a defaulted HiredAt is a UTC timestamp
// captured between before and after (with 1s clock-granularity slack).
func assertRecentUTCHiredAt(t *testing.T, got, before, after time.Time) {
	t.Helper()
	if got.IsZero() {
		t.Fatal("HiredAt is zero, want time.Now().UTC()")
	}
	if loc := got.Location(); loc != time.UTC {
		t.Fatalf("HiredAt location = %v, want UTC", loc)
	}
	if got.Before(before.Add(-time.Second)) || got.After(after.Add(time.Second)) {
		t.Fatalf("HiredAt = %v, want within [%v, %v]", got, before, after)
	}
}

func TestAddAndGet(t *testing.T) {
	s := NewHRService()

	e1 := sampleEmployee("E001")
	if err := s.Add(e1); err != nil {
		t.Fatalf("Add(E001) error = %v, want nil", err)
	}
	e2 := sampleEmployee("E002")
	e2.Salary = 0 // boundary: Salary == 0 is valid
	if err := s.Add(e2); err != nil {
		t.Fatalf("Add(E002, Salary=0) error = %v, want nil", err)
	}

	if got := s.Count(); got != 2 {
		t.Fatalf("Count() = %d, want 2", got)
	}
	got, err := s.Get("E001")
	if err != nil {
		t.Fatalf("Get(E001) error = %v, want nil", err)
	}
	if got != e1 {
		t.Fatalf("Get(E001) = %+v, want %+v", got, e1)
	}
	got, err = s.Get("E002")
	if err != nil {
		t.Fatalf("Get(E002) error = %v, want nil", err)
	}
	if got != e2 {
		t.Fatalf("Get(E002) = %+v, want %+v", got, e2)
	}
}

func TestAddAppliesDefaults(t *testing.T) {
	s := NewHRService()
	in := sampleEmployee("E002")
	in.Status = ""
	in.HiredAt = time.Time{}
	before := time.Now().UTC()
	if err := s.Add(in); err != nil {
		t.Fatalf("Add() error = %v, want nil", err)
	}
	after := time.Now().UTC()

	if in.Status != "" || !in.HiredAt.IsZero() {
		t.Errorf("Add must not mutate the caller's argument: Status=%q HiredAt=%v", in.Status, in.HiredAt)
	}
	got, err := s.Get("E002")
	if err != nil {
		t.Fatalf("Get(E002) error = %v, want nil", err)
	}
	if got.Status != StatusActive {
		t.Errorf("default Status = %q, want %q", got.Status, StatusActive)
	}
	assertRecentUTCHiredAt(t, got.HiredAt, before, after)
}

func TestAddDuplicateID(t *testing.T) {
	s := NewHRService()
	first := sampleEmployee("E001")
	if err := s.Add(first); err != nil {
		t.Fatalf("first Add(E001) error = %v, want nil", err)
	}
	second := sampleEmployee("E001")
	second.Name = "duplicate-name"
	err := s.Add(second)
	if !errors.Is(err, ErrDuplicateEmployee) {
		t.Fatalf("duplicate Add(E001) error = %v, want ErrDuplicateEmployee", err)
	}
	if got := s.Count(); got != 1 {
		t.Fatalf("Count() after duplicate Add = %d, want 1", got)
	}
	got, err := s.Get("E001")
	if err != nil {
		t.Fatalf("Get(E001) error = %v, want nil", err)
	}
	if got != first {
		t.Fatalf("duplicate Add must not overwrite the record: got %+v, want %+v", got, first)
	}
}

func TestAddValidation(t *testing.T) {
	tests := []struct {
		name    string
		mutate  func(*Employee)
		wantErr error
	}{
		{"empty id", func(e *Employee) { e.ID = "" }, errEmptyID},
		{"empty name", func(e *Employee) { e.Name = "" }, errEmptyName},
		{"empty department", func(e *Employee) { e.Department = "" }, errEmptyDepartment},
		{"negative salary", func(e *Employee) { e.Salary = -0.01 }, errNegativeSalary},
		{"NaN salary", func(e *Employee) { e.Salary = math.NaN() }, errNegativeSalary},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := NewHRService()
			e := sampleEmployee("E100")
			tt.mutate(&e)
			err := s.Add(e)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Add() error = %v, want %v", err, tt.wantErr)
			}
			if got := s.Count(); got != 0 {
				t.Fatalf("Count() after failed validation = %d, want 0 (record must not be stored)", got)
			}
		})
	}
}

func TestGetNotFound(t *testing.T) {
	s := NewHRService()
	got, err := s.Get("missing")
	if !errors.Is(err, ErrEmployeeNotFound) {
		t.Fatalf("Get(missing) error = %v, want ErrEmployeeNotFound", err)
	}
	if got != (Employee{}) {
		t.Fatalf("Get(missing) returned %+v, want zero Employee", got)
	}
}

func TestUpdateSuccess(t *testing.T) {
	s := NewHRService()
	if err := s.Add(sampleEmployee("E001")); err != nil {
		t.Fatalf("Add(E001) error = %v, want nil", err)
	}
	updated := sampleEmployee("E001")
	updated.Name = "li-si"
	updated.Department = "sales"
	updated.Position = "manager"
	updated.Salary = 20000
	updated.Status = StatusResigned
	if err := s.Update(updated); err != nil {
		t.Fatalf("Update(E001) error = %v, want nil", err)
	}
	got, err := s.Get("E001")
	if err != nil {
		t.Fatalf("Get(E001) error = %v, want nil", err)
	}
	if got != updated {
		t.Fatalf("Update must replace the whole record: got %+v, want %+v", got, updated)
	}
	if got := s.Count(); got != 1 {
		t.Fatalf("Count() after Update = %d, want 1 (Update must not insert)", got)
	}
}

func TestUpdateAppliesDefaults(t *testing.T) {
	s := NewHRService()
	if err := s.Add(sampleEmployee("E001")); err != nil {
		t.Fatalf("Add(E001) error = %v, want nil", err)
	}
	updated := sampleEmployee("E001")
	updated.Status = ""
	updated.HiredAt = time.Time{}
	before := time.Now().UTC()
	if err := s.Update(updated); err != nil {
		t.Fatalf("Update(E001) error = %v, want nil", err)
	}
	after := time.Now().UTC()
	got, err := s.Get("E001")
	if err != nil {
		t.Fatalf("Get(E001) error = %v, want nil", err)
	}
	if got.Status != StatusActive {
		t.Errorf("default Status after Update = %q, want %q", got.Status, StatusActive)
	}
	assertRecentUTCHiredAt(t, got.HiredAt, before, after)
}

func TestUpdateNotFound(t *testing.T) {
	s := NewHRService()
	err := s.Update(sampleEmployee("ghost"))
	if !errors.Is(err, ErrEmployeeNotFound) {
		t.Fatalf("Update(ghost) error = %v, want ErrEmployeeNotFound", err)
	}
	if got := s.Count(); got != 0 {
		t.Fatalf("Count() after Update on missing record = %d, want 0 (must not insert)", got)
	}
}

func TestUpdateValidation(t *testing.T) {
	tests := []struct {
		name     string
		preAddID string // non-empty: pre-store a record with this ID
		mutate   func(*Employee)
		wantErr  error
	}{
		{"empty id", "", func(e *Employee) { e.ID = "" }, errEmptyID},
		{"empty name", "", func(e *Employee) { e.Name = "" }, errEmptyName},
		{"empty department", "", func(e *Employee) { e.Department = "" }, errEmptyDepartment},
		{"negative salary must not clobber existing record", "E100", func(e *Employee) { e.Salary = -1 }, errNegativeSalary},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := NewHRService()
			if tt.preAddID != "" {
				if err := s.Add(sampleEmployee(tt.preAddID)); err != nil {
					t.Fatalf("preset Add(%s) error = %v, want nil", tt.preAddID, err)
				}
			}
			e := sampleEmployee("E100")
			tt.mutate(&e)
			err := s.Update(e)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Update() error = %v, want %v", err, tt.wantErr)
			}
			wantCount := 0
			if tt.preAddID != "" {
				wantCount = 1
				got, getErr := s.Get(tt.preAddID)
				if getErr != nil {
					t.Fatalf("Get(%s) error = %v, want nil", tt.preAddID, getErr)
				}
				if got != sampleEmployee(tt.preAddID) {
					t.Fatalf("failed Update must not modify the existing record: got %+v, want %+v", got, sampleEmployee(tt.preAddID))
				}
			}
			if got := s.Count(); got != wantCount {
				t.Fatalf("Count() after failed Update = %d, want %d", got, wantCount)
			}
		})
	}
}

func TestDelete(t *testing.T) {
	s := NewHRService()
	if err := s.Add(sampleEmployee("E001")); err != nil {
		t.Fatalf("Add(E001) error = %v, want nil", err)
	}
	if err := s.Add(sampleEmployee("E002")); err != nil {
		t.Fatalf("Add(E002) error = %v, want nil", err)
	}
	if err := s.Delete("E001"); err != nil {
		t.Fatalf("Delete(E001) error = %v, want nil", err)
	}
	if got := s.Count(); got != 1 {
		t.Fatalf("Count() after Delete = %d, want 1", got)
	}
	if _, err := s.Get("E001"); !errors.Is(err, ErrEmployeeNotFound) {
		t.Fatalf("Get(E001) after Delete error = %v, want ErrEmployeeNotFound", err)
	}
	if err := s.Delete("E001"); !errors.Is(err, ErrEmployeeNotFound) {
		t.Fatalf("repeated Delete(E001) error = %v, want ErrEmployeeNotFound", err)
	}
	if err := s.Delete(""); !errors.Is(err, ErrEmployeeNotFound) {
		t.Fatalf("Delete(\"\") error = %v, want ErrEmployeeNotFound", err)
	}
	if _, err := s.Get("E002"); err != nil {
		t.Fatalf("Delete(E001) must not affect E002: Get error = %v", err)
	}
}

func TestListSortedAscending(t *testing.T) {
	s := NewHRService()
	for _, id := range []string{"E003", "E001", "E002"} {
		if err := s.Add(sampleEmployee(id)); err != nil {
			t.Fatalf("Add(%s) error = %v, want nil", id, err)
		}
	}
	list := s.List()
	if len(list) != 3 {
		t.Fatalf("len(List()) = %d, want 3", len(list))
	}
	wantIDs := []string{"E001", "E002", "E003"}
	for i, want := range wantIDs {
		if list[i].ID != want {
			t.Fatalf("List()[%d].ID = %s, want %s (ascending by ID)", i, list[i].ID, want)
		}
	}
	// Defensive copy: mutating the returned slice must not touch the service.
	list[0].Name = "tampered"
	got, err := s.Get("E001")
	if err != nil {
		t.Fatalf("Get(E001) error = %v, want nil", err)
	}
	if got.Name != sampleEmployee("E001").Name {
		t.Fatalf("List() leaks internal state: Get(E001).Name = %q", got.Name)
	}
}

func TestListEmpty(t *testing.T) {
	s := NewHRService()
	list := s.List()
	if list == nil {
		t.Fatal("List() on empty service = nil, want non-nil empty slice")
	}
	if len(list) != 0 {
		t.Fatalf("len(List()) = %d, want 0", len(list))
	}
}

func TestFindByDepartment(t *testing.T) {
	s := NewHRService()
	e1 := sampleEmployee("E001")
	e2 := sampleEmployee("E002")
	e2.Department = "sales"
	e3 := sampleEmployee("E003")
	for _, e := range []Employee{e1, e2, e3} {
		if err := s.Add(e); err != nil {
			t.Fatalf("Add(%s) error = %v, want nil", e.ID, err)
		}
	}
	got := s.FindByDepartment("engineering")
	if len(got) != 2 {
		t.Fatalf("len(FindByDepartment(engineering)) = %d, want 2", len(got))
	}
	if got[0].ID != "E001" || got[1].ID != "E003" {
		t.Fatalf("FindByDepartment returned [%s, %s], want [E001, E003] (ascending by ID)", got[0].ID, got[1].ID)
	}
	// Defensive copy check.
	got[0].Name = "tampered"
	after, err := s.Get("E001")
	if err != nil {
		t.Fatalf("Get(E001) error = %v, want nil", err)
	}
	if after.Name == "tampered" {
		t.Fatal("FindByDepartment leaks internal state")
	}
	if got := s.FindByDepartment("no-such-department"); len(got) != 0 {
		t.Fatalf("len(FindByDepartment(no-such-department)) = %d, want 0", len(got))
	}
}

func TestFindByStatus(t *testing.T) {
	s := NewHRService()
	e1 := sampleEmployee("E001")
	e2 := sampleEmployee("E002")
	e2.Status = StatusResigned
	e3 := sampleEmployee("E003")
	for _, e := range []Employee{e1, e2, e3} {
		if err := s.Add(e); err != nil {
			t.Fatalf("Add(%s) error = %v, want nil", e.ID, err)
		}
	}
	active := s.FindByStatus(StatusActive)
	if len(active) != 2 || active[0].ID != "E001" || active[1].ID != "E003" {
		t.Fatalf("FindByStatus(active) = %+v, want [E001, E003]", active)
	}
	resigned := s.FindByStatus(StatusResigned)
	if len(resigned) != 1 || resigned[0].ID != "E002" {
		t.Fatalf("FindByStatus(resigned) = %+v, want [E002]", resigned)
	}
	// Defensive copy check.
	resigned[0].Name = "tampered"
	after, err := s.Get("E002")
	if err != nil {
		t.Fatalf("Get(E002) error = %v, want nil", err)
	}
	if after.Name == "tampered" {
		t.Fatal("FindByStatus leaks internal state")
	}
	if got := s.FindByStatus(EmployeeStatus("unknown")); len(got) != 0 {
		t.Fatalf("len(FindByStatus(unknown)) = %d, want 0", len(got))
	}
}

func TestCount(t *testing.T) {
	s := NewHRService()
	if got := s.Count(); got != 0 {
		t.Fatalf("Count() on empty service = %d, want 0", got)
	}
	if err := s.Add(sampleEmployee("E001")); err != nil {
		t.Fatalf("Add(E001) error = %v, want nil", err)
	}
	if err := s.Add(sampleEmployee("E002")); err != nil {
		t.Fatalf("Add(E002) error = %v, want nil", err)
	}
	if got := s.Count(); got != 2 {
		t.Fatalf("Count() = %d, want 2", got)
	}
	if err := s.Delete("E001"); err != nil {
		t.Fatalf("Delete(E001) error = %v, want nil", err)
	}
	if got := s.Count(); got != 1 {
		t.Fatalf("Count() after Delete = %d, want 1", got)
	}
}

// TestConcurrentAddGetDelete is a concurrency smoke test: several writers
// loop Add->Get->Delete on unique IDs while several readers only read stable
// records and drain the read paths. Designed to be clean under -race.
func TestConcurrentAddGetDelete(t *testing.T) {
	s := NewHRService()
	stableActive := sampleEmployee("stable-active")
	stableResigned := sampleEmployee("stable-resigned")
	stableResigned.Status = StatusResigned
	if err := s.Add(stableActive); err != nil {
		t.Fatalf("Add(stable-active) error = %v, want nil", err)
	}
	if err := s.Add(stableResigned); err != nil {
		t.Fatalf("Add(stable-resigned) error = %v, want nil", err)
	}

	const (
		writers    = 8
		readers    = 4
		iterations = 25
	)
	var wg sync.WaitGroup
	for w := 0; w < writers; w++ {
		wg.Add(1)
		go func(writer int) {
			defer wg.Done()
			for i := 0; i < iterations; i++ {
				id := fmt.Sprintf("w%d-%02d", writer, i)
				e := sampleEmployee(id)
				if err := s.Add(e); err != nil {
					t.Errorf("concurrent Add(%s) error = %v, want nil", id, err)
					return
				}
				if _, err := s.Get(id); err != nil {
					t.Errorf("concurrent Get(%s) error = %v, want nil", id, err)
					return
				}
				if err := s.Delete(id); err != nil {
					t.Errorf("concurrent Delete(%s) error = %v, want nil", id, err)
					return
				}
			}
		}(w)
	}
	for r := 0; r < readers; r++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < iterations; i++ {
				if _, err := s.Get("stable-active"); err != nil {
					t.Errorf("concurrent read stable-active error = %v, want nil", err)
					return
				}
				if _, err := s.Get("stable-resigned"); err != nil {
					t.Errorf("concurrent read stable-resigned error = %v, want nil", err)
					return
				}
				if c := s.Count(); c < 2 {
					t.Errorf("concurrent read Count() = %d, want >= 2", c)
					return
				}
				_ = s.List()
				_ = s.FindByDepartment("engineering")
				_ = s.FindByStatus(StatusResigned)
			}
		}()
	}
	wg.Wait()

	if got := s.Count(); got != 2 {
		t.Fatalf("Count() after concurrency = %d, want 2 (all temporary records must be deleted)", got)
	}
	list := s.List()
	if len(list) != 2 || list[0].ID != "stable-active" || list[1].ID != "stable-resigned" {
		t.Fatalf("List() after concurrency = %+v, want [stable-active, stable-resigned]", list)
	}
}
