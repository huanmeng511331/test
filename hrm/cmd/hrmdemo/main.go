// Command hrmdemo is a small, fully deterministic end-to-end demo of the hrm
// package. It builds a department tree, hires and transfers employees, runs one
// through the annual-leave approval flow, records attendance and produces a
// monthly payslip, printing a readable summary.
//
// All dates are fixed constants: no time.Now value reaches the output, so
// running the demo twice yields byte-identical results.
package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"hrm-demo/hrm"
)

// Fixed dates used by the demo. Everything is UTC day granularity except the
// punch timestamps, which carry wall-clock times.
var (
	hireDate      = day(2024, time.March, 4) // Monday
	transferDate  = day(2024, time.June, 3)  // Monday
	leaveStart    = day(2024, time.June, 10) // Monday
	leaveEnd      = day(2024, time.June, 14) // Friday
	punchDate     = day(2024, time.June, 17) // Monday
	payrollYear   = 2024
	payrollMonth  = time.June
	annualAllowed = 10
)

// day returns the UTC midnight of the given calendar date.
func day(y int, m time.Month, d int) time.Time {
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

// at returns a UTC timestamp on date's calendar day at hour:minute.
func at(date time.Time, hour, minute int) time.Time {
	y, m, d := date.Date()
	return time.Date(y, m, d, hour, minute, 0, 0, time.UTC)
}

// run wires the hrm services together, exercises the documented flow and
// writes a summary to out. It returns the first unexpected error encountered.
func run(out io.Writer) error {
	employees := hrm.NewEmployeeService()
	departments := hrm.NewDepartmentService()
	personnel := hrm.NewPersonnelService(employees, departments)
	leaves := hrm.NewLeaveService(employees, annualAllowed)
	attendance := hrm.NewAttendanceService(employees, at(punchDate, 9, 0), at(punchDate, 18, 0))
	payroll := hrm.NewPayrollService(employees, leaves)

	// 1. Departments: build a small tree.
	root, err := departments.CreateDepartment("Headquarters", 0)
	if err != nil {
		return fmt.Errorf("create root department: %w", err)
	}
	tech, err := departments.CreateDepartment("Engineering", root.ID)
	if err != nil {
		return fmt.Errorf("create engineering department: %w", err)
	}
	platform, err := departments.CreateDepartment("Platform", tech.ID)
	if err != nil {
		return fmt.Errorf("create platform department: %w", err)
	}
	hr, err := departments.CreateDepartment("Human Resources", root.ID)
	if err != nil {
		return fmt.Errorf("create hr department: %w", err)
	}

	fmt.Fprintln(out, "== Departments ==")
	printTree(out, departments.Tree())
	fmt.Fprintln(out)

	// 2. Hire two employees.
	alice, err := personnel.Hire(hrm.HireInput{
		No:           "E1001",
		Name:         "Alice Chen",
		Gender:       hrm.GenderFemale,
		Email:        "alice@example.com",
		Phone:        "13800000001",
		DepartmentID: platform.ID,
		JobTitle:     "Backend Engineer",
		HireDate:     hireDate,
		Status:       hrm.StatusActive,
	})
	if err != nil {
		return fmt.Errorf("hire alice: %w", err)
	}
	bob, err := personnel.Hire(hrm.HireInput{
		No:           "E1002",
		Name:         "Bob Li",
		Gender:       hrm.GenderMale,
		Email:        "bob@example.com",
		Phone:        "13800000002",
		DepartmentID: tech.ID,
		JobTitle:     "Frontend Engineer",
		HireDate:     hireDate,
		Status:       hrm.StatusProbation,
	})
	if err != nil {
		return fmt.Errorf("hire bob: %w", err)
	}

	fmt.Fprintln(out, "== Hires ==")
	fmt.Fprintf(out, "ID=%d No=%s Name=%s Dept=%s Title=%s Status=%s HireDate=%s\n",
		alice.ID, alice.No, alice.Name, deptName(departments, alice.DepartmentID), alice.JobTitle, statusName(alice.Status), fmtDate(alice.HireDate))
	fmt.Fprintf(out, "ID=%d No=%s Name=%s Dept=%s Title=%s Status=%s HireDate=%s\n",
		bob.ID, bob.No, bob.Name, deptName(departments, bob.DepartmentID), bob.JobTitle, statusName(bob.Status), fmtDate(bob.HireDate))
	fmt.Fprintln(out)

	// 3. Transfer Bob from Engineering to Platform.
	if err := personnel.Transfer(bob.ID, platform.ID, transferDate, "team consolidation"); err != nil {
		return fmt.Errorf("transfer bob: %w", err)
	}
	fmt.Fprintln(out, "== Transfer ==")
	fmt.Fprintf(out, "No=%s moved to Dept=%s effective=%s\n", bob.No, deptName(departments, platform.ID), fmtDate(transferDate))
	fmt.Fprintln(out)

	// 4. Apply for and approve annual leave for Alice.
	req, err := leaves.Apply(hrm.LeaveApplyInput{
		EmployeeID: alice.ID,
		Type:       hrm.LeaveAnnual,
		StartDate:  leaveStart,
		EndDate:    leaveEnd,
		Reason:     "family trip",
	})
	if err != nil {
		return fmt.Errorf("apply leave: %w", err)
	}
	if err := leaves.Approve(req.ID); err != nil {
		return fmt.Errorf("approve leave: %w", err)
	}
	remaining, err := leaves.RemainingAnnualLeave(alice.ID)
	if err != nil {
		return fmt.Errorf("remaining leave: %w", err)
	}
	fmt.Fprintln(out, "== Annual Leave ==")
	fmt.Fprintf(out, "Request=%d Employee=%s %s..%s Days=%d Status=%s Remaining=%d/%d\n",
		req.ID, alice.No, fmtDate(leaveStart), fmtDate(leaveEnd), req.Days, "approved", remaining, annualAllowed)
	fmt.Fprintln(out)

	// 5. Attendance: one normal day.
	if _, err := attendance.PunchIn(alice.ID, at(punchDate, 8, 55)); err != nil {
		return fmt.Errorf("punch in: %w", err)
	}
	if err := attendance.PunchOut(alice.ID, at(punchDate, 18, 10)); err != nil {
		return fmt.Errorf("punch out: %w", err)
	}
	rec, err := attendance.Daily(alice.ID, punchDate)
	if err != nil {
		return fmt.Errorf("attendance daily: %w", err)
	}
	fmt.Fprintln(out, "== Attendance ==")
	fmt.Fprintf(out, "Employee=%s Date=%s In=%s Out=%s Status=%s Worked=%dm\n",
		alice.No, fmtDate(rec.Date), fmtClock(rec.CheckIn), fmtClock(rec.CheckOut),
		attendanceStatusName(rec.Status), rec.WorkedMinutes)
	fmt.Fprintln(out)

	// 6. Payroll: set structures and generate payslips.
	if err := payroll.SetStructure(hrm.SalaryStructure{
		EmployeeID:           alice.ID,
		BaseCents:            2000000, // 20,000.00
		AllowanceCents:       300000,  // 3,000.00
		SocialInsuranceCents: 200000,  // 2,000.00
		HousingFundCents:     120000,  // 1,200.00
	}); err != nil {
		return fmt.Errorf("set alice structure: %w", err)
	}
	if err := payroll.SetStructure(hrm.SalaryStructure{
		EmployeeID:           bob.ID,
		BaseCents:            1500000, // 15,000.00
		AllowanceCents:       150000,  // 1,500.00
		SocialInsuranceCents: 150000,  // 1,500.00
		HousingFundCents:     90000,   // 900.00
	}); err != nil {
		return fmt.Errorf("set bob structure: %w", err)
	}
	payslips, err := payroll.Payroll(payrollYear, payrollMonth)
	if err != nil {
		return fmt.Errorf("payroll: %w", err)
	}

	fmt.Fprintf(out, "== Payroll %d-%02d ==\n", payrollYear, int(payrollMonth))
	for _, p := range payslips {
		emp, err := employees.GetEmployee(p.EmployeeID)
		if err != nil {
			return fmt.Errorf("lookup employee %d: %w", p.EmployeeID, err)
		}
		fmt.Fprintf(out, "No=%s Gross=%s Deduction=%s Tax=%s Net=%s\n",
			emp.No, money(p.GrossCents), money(p.DeductionCents), money(p.TaxCents), money(p.NetCents))
	}
	fmt.Fprintln(out)

	// 7. Sanity summary: headcount per department.
	fmt.Fprintln(out, "== Headcount ==")
	for _, d := range []*hrm.Department{root, tech, platform, hr} {
		staff, err := departments.EmployeesIn(d.ID, employees, true)
		if err != nil {
			return fmt.Errorf("employees in %s: %w", d.Name, err)
		}
		fmt.Fprintf(out, "%s: %d (recursive)\n", d.Name, len(staff))
	}

	if len(payslips) != 2 {
		return errors.New("expected two payslips")
	}
	fmt.Fprintln(out, "Demo completed successfully.")
	return nil
}

// printTree renders the department tree indented by depth.
func printTree(out io.Writer, nodes []*hrm.DepartmentNode) {
	var walk func(depth int, ns []*hrm.DepartmentNode)
	walk = func(depth int, ns []*hrm.DepartmentNode) {
		for _, n := range ns {
			fmt.Fprintf(out, "%s- %s (ID=%d, ParentID=%d)\n",
				strings.Repeat("  ", depth), n.Department.Name, n.Department.ID, n.Department.ParentID)
			walk(depth+1, n.Children)
		}
	}
	walk(0, nodes)
}

func deptName(departments *hrm.DepartmentService, id int64) string {
	if id == 0 {
		return "(unassigned)"
	}
	d, err := departments.GetDepartment(id)
	if err != nil {
		return fmt.Sprintf("dept#%d", id)
	}
	return d.Name
}

func money(cents int64) string {
	sign := ""
	if cents < 0 {
		sign = "-"
		cents = -cents
	}
	return fmt.Sprintf("%s$%d.%02d", sign, cents/100, cents%100)
}

func fmtDate(t time.Time) string { return t.UTC().Format("2006-01-02") }

func fmtClock(t time.Time) string {
	if t.IsZero() {
		return "--:--"
	}
	return t.UTC().Format("15:04")
}

func statusName(s hrm.EmployeeStatus) string {
	switch s {
	case hrm.StatusActive:
		return "active"
	case hrm.StatusProbation:
		return "probation"
	case hrm.StatusLeft:
		return "left"
	default:
		return "unknown"
	}
}

func attendanceStatusName(s hrm.AttendanceStatus) string {
	switch s {
	case hrm.AttendanceNormal:
		return "normal"
	case hrm.AttendanceLate:
		return "late"
	case hrm.AttendanceEarlyLeave:
		return "early-leave"
	case hrm.AttendanceAbsent:
		return "absent"
	default:
		return "unknown"
	}
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintf(os.Stderr, "hrmdemo: %v\n", err)
		os.Exit(1)
	}
}
