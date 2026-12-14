package hrm

import (
	"errors"
	"sync"
	"testing"
	"time"
)

// newTestPayroll builds a payroll service with a fresh employee store and leave
// service.
func newTestPayroll(t *testing.T) (*PayrollService, *EmployeeService) {
	t.Helper()
	employees := NewEmployeeService()
	return NewPayrollService(employees, NewLeaveService(employees, 10)), employees
}

// hirePayrollEmployee creates an employee with a unique number and returns it.
func hirePayrollEmployee(t *testing.T, employees *EmployeeService, no string, status EmployeeStatus) *Employee {
	t.Helper()
	in := EmployeeInput{
		No:       no,
		Name:     "薪酬" + no,
		Gender:   GenderMale,
		HireDate: leaveDay(2025, 1, 1),
		Status:   status,
	}
	if status == StatusLeft {
		d := leaveDay(2025, 6, 1)
		in.LeaveDate = &d
	}
	emp, err := employees.CreateEmployee(in)
	if err != nil {
		t.Fatalf("create employee %s: %v", no, err)
	}
	return emp
}

// demoStructure is the worked example from the task brief: base 10000.00,
// allowance 2000.00, social insurance 1000.00, housing fund 500.00; gross
// 12000.00, deduction 1500.00, taxable 10500.00, tax 315.00, net 10185.00.
func demoStructure(employeeID int64) SalaryStructure {
	return SalaryStructure{
		EmployeeID:           employeeID,
		BaseCents:            1000000,
		AllowanceCents:       200000,
		SocialInsuranceCents: 100000,
		HousingFundCents:     50000,
	}
}

func TestPayrollWorkedExample(t *testing.T) {
	t.Parallel()
	svc, employees := newTestPayroll(t)
	emp := hirePayrollEmployee(t, employees, "P1001", StatusActive)
	if err := svc.SetStructure(demoStructure(emp.ID)); err != nil {
		t.Fatalf("SetStructure err = %v", err)
	}

	slips, err := svc.Payroll(2026, time.March)
	if err != nil {
		t.Fatalf("Payroll err = %v", err)
	}
	if len(slips) != 1 {
		t.Fatalf("len(slips) = %d, want 1", len(slips))
	}
	s := slips[0]
	if s.ID == 0 {
		t.Fatal("payslip ID was not assigned")
	}
	if s.EmployeeID != emp.ID || s.Year != 2026 || s.Month != time.March {
		t.Fatalf("identity = (%d, %d, %v), want (%d, 2026, March)",
			s.EmployeeID, s.Year, s.Month, emp.ID)
	}
	if s.GrossCents != 1200000 {
		t.Errorf("GrossCents = %d, want 1200000", s.GrossCents)
	}
	if s.DeductionCents != 150000 {
		t.Errorf("DeductionCents = %d, want 150000", s.DeductionCents)
	}
	if s.TaxCents != 31500 {
		t.Errorf("TaxCents = %d, want 31500", s.TaxCents)
	}
	if s.NetCents != 1018500 {
		t.Errorf("NetCents = %d, want 1018500", s.NetCents)
	}
	if s.GeneratedAt.IsZero() {
		t.Error("GeneratedAt is zero")
	}
}

func TestPayrollTaxableBaseNotPositive(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name  string
		base  int64
		allow int64
		ins   int64
		fund  int64
		tax   int64
		net   int64
	}{
		// Taxable == 0: no tax, net zero.
		{"taxable zero", 100000, 0, 60000, 40000, 0, 0},
		// Taxable negative: no tax, net negative.
		{"taxable negative", 100000, 0, 90000, 50000, 0, -40000},
		// Plain structure: 3% of the gross, exact cents.
		{"tax rounds down", 100000, 0, 0, 0, 3000, 97000},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			svc, employees := newTestPayroll(t)
			emp := hirePayrollEmployee(t, employees, "P1002", StatusActive)
			err := svc.SetStructure(SalaryStructure{
				EmployeeID:           emp.ID,
				BaseCents:            tc.base,
				AllowanceCents:       tc.allow,
				SocialInsuranceCents: tc.ins,
				HousingFundCents:     tc.fund,
			})
			if err != nil {
				t.Fatalf("SetStructure err = %v", err)
			}
			slips, err := svc.Payroll(2026, time.March)
			if tc.net < 0 {
				if !errors.Is(err, ErrInvalidInput) {
					t.Fatalf("Payroll err = %v, want ErrInvalidInput", err)
				}
				if slips != nil {
					t.Fatalf("Payroll slips = %v, want nil", slips)
				}
				return
			}
			if err != nil {
				t.Fatalf("Payroll err = %v", err)
			}
			if len(slips) != 1 {
				t.Fatalf("len(slips) = %d, want 1", len(slips))
			}
			if slips[0].TaxCents != tc.tax {
				t.Errorf("TaxCents = %d, want %d", slips[0].TaxCents, tc.tax)
			}
			if slips[0].NetCents != tc.net {
				t.Errorf("NetCents = %d, want %d", slips[0].NetCents, tc.net)
			}
		})
	}
}

func TestPayrollTaxFloor(t *testing.T) {
	t.Parallel()
	// Taxable = 1 cent * 3 / 100 = 0 (floor), so tax is 0 while net stays 1.
	svc, employees := newTestPayroll(t)
	emp := hirePayrollEmployee(t, employees, "P1010", StatusActive)
	if err := svc.SetStructure(SalaryStructure{EmployeeID: emp.ID, BaseCents: 1}); err != nil {
		t.Fatalf("SetStructure err = %v", err)
	}
	slips, err := svc.Payroll(2026, time.March)
	if err != nil {
		t.Fatalf("Payroll err = %v", err)
	}
	if slips[0].TaxCents != 0 || slips[0].NetCents != 1 {
		t.Fatalf("tax/net = %d/%d, want 0/1", slips[0].TaxCents, slips[0].NetCents)
	}
}

func TestPayrollSkipsEmployeesWithoutStructure(t *testing.T) {
	t.Parallel()
	svc, employees := newTestPayroll(t)
	with := hirePayrollEmployee(t, employees, "P2001", StatusActive)
	without := hirePayrollEmployee(t, employees, "P2002", StatusActive)
	if err := svc.SetStructure(demoStructure(with.ID)); err != nil {
		t.Fatalf("SetStructure err = %v", err)
	}

	slips, err := svc.Payroll(2026, time.March)
	if err != nil {
		t.Fatalf("Payroll err = %v", err)
	}
	if len(slips) != 1 || slips[0].EmployeeID != with.ID {
		t.Fatalf("slips = %v, want only employee %d", slips, with.ID)
	}

	all, err := svc.Payslips(without.ID)
	if err != nil {
		t.Fatalf("Payslips err = %v", err)
	}
	if len(all) != 0 {
		t.Fatalf("Payslips(%d) = %v, want none", without.ID, all)
	}
}

func TestPayrollAllWithoutStructure(t *testing.T) {
	t.Parallel()
	svc, employees := newTestPayroll(t)
	hirePayrollEmployee(t, employees, "P3001", StatusActive)
	hirePayrollEmployee(t, employees, "P3002", StatusProbation)

	slips, err := svc.Payroll(2026, time.March)
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("Payroll err = %v, want ErrNotFound", err)
	}
	if slips != nil {
		t.Fatalf("Payroll slips = %v, want nil", slips)
	}
	all, err := svc.Payslips(0)
	if err != nil {
		t.Fatalf("Payslips err = %v", err)
	}
	if len(all) != 0 {
		t.Fatalf("Payslips(0) = %v, want none created", all)
	}
}

func TestPayrollIdempotent(t *testing.T) {
	t.Parallel()
	svc, employees := newTestPayroll(t)
	emp := hirePayrollEmployee(t, employees, "P4001", StatusActive)
	if err := svc.SetStructure(demoStructure(emp.ID)); err != nil {
		t.Fatalf("SetStructure err = %v", err)
	}

	first, err := svc.Payroll(2026, time.March)
	if err != nil {
		t.Fatalf("first Payroll err = %v", err)
	}
	second, err := svc.Payroll(2026, time.March)
	if err != nil {
		t.Fatalf("second Payroll err = %v", err)
	}
	if len(first) != 1 || len(second) != 1 {
		t.Fatalf("len(first/second) = %d/%d, want 1/1", len(first), len(second))
	}
	if first[0].ID != second[0].ID {
		t.Fatalf("IDs = %d/%d, want identical", first[0].ID, second[0].ID)
	}
	if !first[0].GeneratedAt.Equal(second[0].GeneratedAt) {
		t.Fatalf("GeneratedAt changed on rerun: %v vs %v", first[0].GeneratedAt, second[0].GeneratedAt)
	}
	// Returning a copy must not mutate the stored slip.
	second[0].NetCents = -1
	stored, err := svc.Payslips(emp.ID)
	if err != nil {
		t.Fatalf("Payslips err = %v", err)
	}
	if len(stored) != 1 {
		t.Fatalf("len(stored) = %d, want 1", len(stored))
	}
	if stored[0].NetCents != 1018500 {
		t.Fatalf("stored NetCents = %d, want 1018500", stored[0].NetCents)
	}
}

func TestGeneratePayslipRejectsDuplicates(t *testing.T) {
	t.Parallel()
	svc, employees := newTestPayroll(t)
	emp := hirePayrollEmployee(t, employees, "P9001", StatusActive)
	if err := svc.SetStructure(demoStructure(emp.ID)); err != nil {
		t.Fatalf("SetStructure err = %v", err)
	}

	p, err := svc.GeneratePayslip(emp.ID, 2026, time.March)
	if err != nil {
		t.Fatalf("first GeneratePayslip err = %v", err)
	}
	if p.NetCents != 1018500 {
		t.Fatalf("NetCents = %d, want 1018500", p.NetCents)
	}
	if _, err := svc.GeneratePayslip(emp.ID, 2026, time.March); !errors.Is(err, ErrDuplicatePayslip) {
		t.Fatalf("second GeneratePayslip err = %v, want ErrDuplicatePayslip", err)
	}
	slips, err := svc.Payslips(emp.ID)
	if err != nil || len(slips) != 1 {
		t.Fatalf("Payslips = %d slips, err %v; want exactly 1", len(slips), err)
	}

	// Missing structure for a known employee: nothing to pay.
	other := hirePayrollEmployee(t, employees, "P9002", StatusActive)
	if _, err := svc.GeneratePayslip(other.ID, 2026, time.March); !errors.Is(err, ErrNotFound) {
		t.Fatalf("GeneratePayslip without structure err = %v, want ErrNotFound", err)
	}
	// Unknown employee and invalid period.
	if _, err := svc.GeneratePayslip(9999, 2026, time.March); !errors.Is(err, ErrNotFound) {
		t.Fatalf("unknown employee err = %v, want ErrNotFound", err)
	}
	if _, err := svc.GeneratePayslip(emp.ID, 2026, time.Month(0)); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("bad month err = %v, want ErrInvalidInput", err)
	}
}

func TestPayrollDepartedEmployees(t *testing.T) {
	t.Parallel()
	svc, employees := newTestPayroll(t)
	active := hirePayrollEmployee(t, employees, "P5001", StatusActive)
	leaver := hirePayrollEmployee(t, employees, "P5002", StatusActive)
	if err := svc.SetStructure(demoStructure(active.ID)); err != nil {
		t.Fatalf("SetStructure active: %v", err)
	}
	if err := svc.SetStructure(demoStructure(leaver.ID)); err != nil {
		t.Fatalf("SetStructure leaver: %v", err)
	}

	// Generate one historical slip for the leaver while still active.
	if _, err := svc.Payroll(2026, time.January); err != nil {
		t.Fatalf("Payroll January err = %v", err)
	}
	// Depart the employee by marking the stored record; UpdateEmployee refuses
	// the StatusLeft transition (Task 1 rule), so go through mutate.
	if err := employees.mutate(leaver.ID, func(e *Employee) error {
		d := leaveDay(2026, 2, 1)
		e.Status = StatusLeft
		e.LeaveDate = &d
		return nil
	}); err != nil {
		t.Fatalf("mark leaver departed: %v", err)
	}

	// A new month only covers the active employee.
	slips, err := svc.Payroll(2026, time.March)
	if err != nil {
		t.Fatalf("Payroll March err = %v", err)
	}
	if len(slips) != 1 || slips[0].EmployeeID != active.ID {
		t.Fatalf("slips = %v, want only active employee %d", slips, active.ID)
	}
	hist, err := svc.Payslips(leaver.ID)
	if err != nil {
		t.Fatalf("Payslips leaver err = %v", err)
	}
	if len(hist) != 1 || hist[0].Month != time.January {
		t.Fatalf("leaver history = %v, want January slip only", hist)
	}
}

func TestPayrollDepartedEmployeeHistoryIsIdempotent(t *testing.T) {
	t.Parallel()
	svc, employees := newTestPayroll(t)
	emp := hirePayrollEmployee(t, employees, "P5101", StatusActive)
	if err := svc.SetStructure(demoStructure(emp.ID)); err != nil {
		t.Fatalf("SetStructure err = %v", err)
	}
	first, err := svc.Payroll(2026, time.February)
	if err != nil {
		t.Fatalf("Payroll err = %v", err)
	}
	if err := employees.mutate(emp.ID, func(e *Employee) error {
		d := leaveDay(2026, 2, 1)
		e.Status = StatusLeft
		e.LeaveDate = &d
		return nil
	}); err != nil {
		t.Fatalf("mark departed: %v", err)
	}
	again, err := svc.Payroll(2026, time.February)
	if err != nil {
		t.Fatalf("rerun Payroll err = %v", err)
	}
	if len(again) != 1 || again[0].ID != first[0].ID {
		t.Fatalf("rerun = %v, want existing slip %d", again, first[0].ID)
	}
}

func TestSetStructureValidation(t *testing.T) {
	t.Parallel()
	svc, employees := newTestPayroll(t)
	emp := hirePayrollEmployee(t, employees, "P6001", StatusActive)

	t.Run("unknown employee", func(t *testing.T) {
		t.Parallel()
		err := svc.SetStructure(demoStructure(9999))
		if !errors.Is(err, ErrNotFound) {
			t.Fatalf("SetStructure err = %v, want ErrNotFound", err)
		}
	})

	negatives := []struct {
		name  string
		patch func(*SalaryStructure)
	}{
		{"base", func(s *SalaryStructure) { s.BaseCents = -1 }},
		{"allowance", func(s *SalaryStructure) { s.AllowanceCents = -1 }},
		{"social insurance", func(s *SalaryStructure) { s.SocialInsuranceCents = -1 }},
		{"housing fund", func(s *SalaryStructure) { s.HousingFundCents = -1 }},
	}
	for _, tc := range negatives {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			s := demoStructure(emp.ID)
			tc.patch(&s)
			if err := svc.SetStructure(s); !errors.Is(err, ErrInvalidInput) {
				t.Fatalf("SetStructure err = %v, want ErrInvalidInput", err)
			}
		})
	}
}

func TestSetStructureOverwrite(t *testing.T) {
	t.Parallel()
	svc, employees := newTestPayroll(t)
	emp := hirePayrollEmployee(t, employees, "P6101", StatusActive)
	if err := svc.SetStructure(demoStructure(emp.ID)); err != nil {
		t.Fatalf("first SetStructure err = %v", err)
	}
	if err := svc.SetStructure(SalaryStructure{EmployeeID: emp.ID, BaseCents: 500000}); err != nil {
		t.Fatalf("second SetStructure err = %v", err)
	}
	slips, err := svc.Payroll(2026, time.March)
	if err != nil {
		t.Fatalf("Payroll err = %v", err)
	}
	if slips[0].GrossCents != 500000 {
		t.Fatalf("GrossCents = %d, want 500000 (last structure wins)", slips[0].GrossCents)
	}
}

func TestPayrollInvalidInput(t *testing.T) {
	t.Parallel()
	svc, _ := newTestPayroll(t)
	cases := []struct {
		name  string
		year  int
		month time.Month
	}{
		{"year zero", 0, time.January},
		{"year negative", -1, time.January},
		{"month zero", 2026, time.Month(0)},
		{"month too large", 2026, time.Month(13)},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if _, err := svc.Payroll(tc.year, tc.month); !errors.Is(err, ErrInvalidInput) {
				t.Fatalf("Payroll err = %v, want ErrInvalidInput", err)
			}
		})
	}
}

func TestPayslipsOrderingAndFilter(t *testing.T) {
	t.Parallel()
	svc, employees := newTestPayroll(t)
	emp := hirePayrollEmployee(t, employees, "P7001", StatusActive)
	other := hirePayrollEmployee(t, employees, "P7002", StatusActive)
	if err := svc.SetStructure(demoStructure(emp.ID)); err != nil {
		t.Fatalf("SetStructure emp: %v", err)
	}
	if err := svc.SetStructure(demoStructure(other.ID)); err != nil {
		t.Fatalf("SetStructure other: %v", err)
	}
	for _, m := range []time.Month{time.December, time.February, time.March} {
		if _, err := svc.Payroll(2025, m); err != nil {
			t.Fatalf("Payroll 2025-%v err = %v", m, err)
		}
	}

	got, err := svc.Payslips(emp.ID)
	if err != nil {
		t.Fatalf("Payslips err = %v", err)
	}
	want := []time.Month{time.February, time.March, time.December}
	if len(got) != len(want) {
		t.Fatalf("len(Payslips) = %d, want %d", len(got), len(want))
	}
	for i, m := range want {
		if got[i].Month != m || got[i].EmployeeID != emp.ID {
			t.Fatalf("Payslips[%d] = (%d, %v), want (%d, %v)", i, got[i].EmployeeID, got[i].Month, emp.ID, m)
		}
	}

	all, err := svc.Payslips(0)
	if err != nil {
		t.Fatalf("Payslips(0) err = %v", err)
	}
	if len(all) != 6 {
		t.Fatalf("len(Payslips(0)) = %d, want 6", len(all))
	}
	for i := 1; i < len(all); i++ {
		prev, cur := all[i-1], all[i]
		if cur.Year < prev.Year || (cur.Year == prev.Year && cur.Month < prev.Month) {
			t.Fatalf("Payslips(0) not ordered by (year, month) at %d: %v then %v", i, prev, cur)
		}
	}
}

func TestPayrollNilDependency(t *testing.T) {
	t.Parallel()
	if svc := NewPayrollService(nil, nil); svc == nil {
		t.Fatal("NewPayrollService returned nil")
	} else {
		if err := svc.SetStructure(demoStructure(1)); !errors.Is(err, ErrInvalidInput) {
			t.Fatalf("SetStructure err = %v, want ErrInvalidInput", err)
		}
		if _, err := svc.Payroll(2026, time.March); !errors.Is(err, ErrInvalidInput) {
			t.Fatalf("Payroll err = %v, want ErrInvalidInput", err)
		}
		if _, err := svc.Payslips(0); !errors.Is(err, ErrInvalidInput) {
			t.Fatalf("Payslips err = %v, want ErrInvalidInput", err)
		}
	}

	employees := NewEmployeeService()
	noLeaves := NewPayrollService(employees, nil)
	if err := noLeaves.SetStructure(demoStructure(1)); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("SetStructure (nil leaves) err = %v, want ErrInvalidInput", err)
	}
}

func TestPayrollConcurrent(t *testing.T) {
	t.Parallel()
	svc, employees := newTestPayroll(t)
	emp := hirePayrollEmployee(t, employees, "P8001", StatusActive)
	if err := svc.SetStructure(demoStructure(emp.ID)); err != nil {
		t.Fatalf("SetStructure err = %v", err)
	}

	const workers = 20
	var wg sync.WaitGroup
	ids := make([]int64, workers)
	errs := make([]error, workers)
	for i := 0; i < workers; i++ {
		i := i
		wg.Add(1)
		go func() {
			defer wg.Done()
			slips, err := svc.Payroll(2026, time.April)
			if err != nil {
				errs[i] = err
				return
			}
			ids[i] = slips[0].ID
		}()
	}
	wg.Wait()
	for i, err := range errs {
		if err != nil {
			t.Fatalf("worker %d err = %v", i, err)
		}
		if ids[i] != ids[0] {
			t.Fatalf("worker %d slip ID = %d, want %d", i, ids[i], ids[0])
		}
	}
	all, err := svc.Payslips(0)
	if err != nil {
		t.Fatalf("Payslips err = %v", err)
	}
	if len(all) != 1 {
		t.Fatalf("len(Payslips(0)) = %d, want 1 (no duplicates)", len(all))
	}
}
