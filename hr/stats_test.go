package hr

import (
	"reflect"
	"sync"
	"testing"
)

// seedStatsEmployees adds each employee to s via Add and fails the test on
// any unexpected error. Zero Status/HiredAt fields rely on the Add defaults.
func seedStatsEmployees(t *testing.T, s *HRService, employees []Employee) {
	t.Helper()
	for _, e := range employees {
		if err := s.Add(e); err != nil {
			t.Fatalf("Add(%q) returned unexpected error: %v", e.ID, err)
		}
	}
}

// assertDepartmentStatsEqual checks that got has exactly the wanted entries
// in order. It compares element by element so an empty non-nil slice and a
// nil slice both satisfy the len==0 contract of an empty service. It only
// calls t.Errorf, so it is safe to use from reader goroutines as well.
func assertDepartmentStatsEqual(t *testing.T, got, want []DepartmentStats) {
	t.Helper()
	if len(got) != len(want) {
		t.Errorf("DepartmentStatistics() length = %d, want %d; got = %+v", len(got), len(want), got)
		return
	}
	for i := range want {
		if !reflect.DeepEqual(got[i], want[i]) {
			t.Errorf("DepartmentStatistics()[%d] = %+v, want %+v", i, got[i], want[i])
		}
	}
}

func TestDepartmentStatistics(t *testing.T) {
	tests := []struct {
		name      string
		employees []Employee
		want      []DepartmentStats
	}{
		{
			name:      "empty service returns zero-length result",
			employees: nil,
			want:      nil,
		},
		{
			name: "single department single employee",
			employees: []Employee{
				{ID: "e1", Name: "Alice", Department: "Engineering", Position: "Developer", Salary: 5000},
			},
			want: []DepartmentStats{
				{Department: "Engineering", Headcount: 1, TotalSalary: 5000, AverageSalary: 5000},
			},
		},
		{
			name: "multiple departments sorted by name ascending",
			employees: []Employee{
				{ID: "e1", Name: "Alice", Department: "Engineering", Salary: 5000},
				{ID: "e2", Name: "Bob", Department: "Sales", Salary: 3000},
				{ID: "e3", Name: "Carol", Department: "Finance", Salary: 4000},
			},
			want: []DepartmentStats{
				{Department: "Engineering", Headcount: 1, TotalSalary: 5000, AverageSalary: 5000},
				{Department: "Finance", Headcount: 1, TotalSalary: 4000, AverageSalary: 4000},
				{Department: "Sales", Headcount: 1, TotalSalary: 3000, AverageSalary: 3000},
			},
		},
		{
			name: "same department multiple employees average salary precision",
			employees: []Employee{
				{ID: "e1", Name: "Alice", Department: "Engineering", Salary: 1000.5},
				{ID: "e2", Name: "Bob", Department: "Engineering", Salary: 2000.25},
				{ID: "e3", Name: "Carol", Department: "Engineering", Salary: 3000.75},
			},
			want: []DepartmentStats{
				{Department: "Engineering", Headcount: 3, TotalSalary: 6001.5, AverageSalary: 2000.5},
			},
		},
		{
			name: "department entries exist even when all employees resigned",
			employees: []Employee{
				{ID: "e1", Name: "Alice", Department: "Engineering", Salary: 5000, Status: StatusActive},
				{ID: "e2", Name: "Bob", Department: "Sales", Salary: 3000, Status: StatusResigned},
			},
			want: []DepartmentStats{
				{Department: "Engineering", Headcount: 1, TotalSalary: 5000, AverageSalary: 5000},
				{Department: "Sales", Headcount: 1, TotalSalary: 3000, AverageSalary: 3000},
			},
		},
		{
			name: "departments disappear once their last employee is removed",
			employees: []Employee{
				{ID: "e1", Name: "Alice", Department: "Engineering", Salary: 5000},
				{ID: "e2", Name: "Bob", Department: "Sales", Salary: 3000},
			},
			want: []DepartmentStats{
				{Department: "Engineering", Headcount: 1, TotalSalary: 5000, AverageSalary: 5000},
				{Department: "Sales", Headcount: 1, TotalSalary: 3000, AverageSalary: 3000},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := NewHRService()
			seedStatsEmployees(t, s, tt.employees)
			if tt.name == "departments disappear once their last employee is removed" {
				if err := s.Delete("e2"); err != nil {
					t.Fatalf("Delete(e2) returned unexpected error: %v", err)
				}
				tt.want = []DepartmentStats{
					{Department: "Engineering", Headcount: 1, TotalSalary: 5000, AverageSalary: 5000},
				}
			}
			got := s.DepartmentStatistics()
			assertDepartmentStatsEqual(t, got, tt.want)
		})
	}
}

// TestDepartmentStatisticsReturnsCopy verifies the result carries no
// reference to internal state: mutating the returned slice must not affect
// later calls.
func TestDepartmentStatisticsReturnsCopy(t *testing.T) {
	s := NewHRService()
	seedStatsEmployees(t, s, []Employee{
		{ID: "e1", Name: "Alice", Department: "Engineering", Salary: 5000},
		{ID: "e2", Name: "Bob", Department: "Sales", Salary: 3000},
	})

	got := s.DepartmentStatistics()
	if len(got) == 0 {
		t.Fatal("DepartmentStatistics() returned no rows for a non-empty service")
	}
	got[0].Headcount = -1
	got[0].TotalSalary = -1
	got[0].AverageSalary = -1
	got = got[:0]
	if cap(got) > 0 {
		got = got[:1]
		got[0] = DepartmentStats{Department: "tampered"}
	}

	want := []DepartmentStats{
		{Department: "Engineering", Headcount: 1, TotalSalary: 5000, AverageSalary: 5000},
		{Department: "Sales", Headcount: 1, TotalSalary: 3000, AverageSalary: 3000},
	}
	assertDepartmentStatsEqual(t, s.DepartmentStatistics(), want)
}

func TestHeadcountSummary(t *testing.T) {
	tests := []struct {
		name      string
		employees []Employee
		want      HeadcountSummary
	}{
		{
			name:      "empty service is all zero",
			employees: nil,
			want:      HeadcountSummary{},
		},
		{
			name: "empty status defaults to active via Add",
			employees: []Employee{
				{ID: "e1", Name: "Alice", Department: "Engineering", Salary: 5000},
				{ID: "e2", Name: "Bob", Department: "Sales", Salary: 3000},
			},
			want: HeadcountSummary{Total: 2, Active: 2, Resigned: 0},
		},
		{
			name: "active and resigned are classified separately",
			employees: []Employee{
				{ID: "e1", Name: "Alice", Department: "Engineering", Salary: 5000, Status: StatusActive},
				{ID: "e2", Name: "Bob", Department: "Engineering", Salary: 4000, Status: StatusResigned},
				{ID: "e3", Name: "Carol", Department: "Sales", Salary: 3000, Status: StatusResigned},
			},
			want: HeadcountSummary{Total: 3, Active: 1, Resigned: 2},
		},
		{
			name: "resigning an employee moves it between buckets",
			employees: []Employee{
				{ID: "e1", Name: "Alice", Department: "Engineering", Salary: 5000},
			},
			want: HeadcountSummary{Total: 1, Active: 0, Resigned: 1},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := NewHRService()
			seedStatsEmployees(t, s, tt.employees)
			if tt.name == "resigning an employee moves it between buckets" {
				e1, err := s.Get("e1")
				if err != nil {
					t.Fatalf("Get(e1) returned unexpected error: %v", err)
				}
				e1.Status = StatusResigned
				if err := s.Update(e1); err != nil {
					t.Fatalf("Update(e1) returned unexpected error: %v", err)
				}
			}
			got := s.HeadcountSummary()
			if got != tt.want {
				t.Errorf("HeadcountSummary() = %+v, want %+v", got, tt.want)
			}
		})
	}
}

// TestStatsConcurrentReads is a smoke test: many goroutines read statistics
// while a writer mutates existing records in place. Values stay stable
// because the writer only replaces records with identical content, so any
// deviation would indicate broken locking or shared internal state.
func TestStatsConcurrentReads(t *testing.T) {
	s := NewHRService()
	seed := []Employee{
		{ID: "e1", Name: "Alice", Department: "Engineering", Salary: 1000.5},
		{ID: "e2", Name: "Bob", Department: "Engineering", Salary: 2000.25},
		{ID: "e3", Name: "Carol", Department: "Sales", Salary: 3000.75},
		{ID: "e4", Name: "Dave", Department: "Sales", Salary: 4000, Status: StatusResigned},
	}
	seedStatsEmployees(t, s, seed)

	wantStats := []DepartmentStats{
		{Department: "Engineering", Headcount: 2, TotalSalary: 3000.75, AverageSalary: 1500.375},
		{Department: "Sales", Headcount: 2, TotalSalary: 7000.75, AverageSalary: 3500.375},
	}
	wantSummary := HeadcountSummary{Total: 4, Active: 3, Resigned: 1}

	const readers = 8
	const iterations = 100
	var wg sync.WaitGroup
	wg.Add(readers + 1)
	for r := 0; r < readers; r++ {
		go func() {
			defer wg.Done()
			for i := 0; i < iterations; i++ {
				got := s.DepartmentStatistics()
				assertDepartmentStatsEqual(t, got, wantStats)
				if summary := s.HeadcountSummary(); summary != wantSummary {
					t.Errorf("HeadcountSummary() = %+v, want %+v", summary, wantSummary)
				}
			}
		}()
	}
	go func() {
		defer wg.Done()
		for i := 0; i < iterations; i++ {
			for _, e := range seed {
				if err := s.Update(e); err != nil {
					t.Errorf("Update(%q) returned unexpected error: %v", e.ID, err)
				}
			}
		}
	}()
	wg.Wait()

	// After the storm the service must still hold exactly the seeded data.
	assertDepartmentStatsEqual(t, s.DepartmentStatistics(), wantStats)
	if got := s.HeadcountSummary(); got != wantSummary {
		t.Errorf("HeadcountSummary() = %+v, want %+v", got, wantSummary)
	}
}
