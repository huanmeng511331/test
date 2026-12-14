package main

import (
	"bytes"
	"strings"
	"testing"
)

// TestRunProducesSummary executes the demo end to end and checks that it
// succeeds and prints the key sections and the computed payslip totals.
func TestRunProducesSummary(t *testing.T) {
	var buf bytes.Buffer
	if err := run(&buf); err != nil {
		t.Fatalf("run returned error: %v", err)
	}
	out := buf.String()

	want := []string{
		"== Departments ==",
		"- Headquarters (ID=1, ParentID=0)",
		"  - Engineering (ID=2, ParentID=1)",
		"    - Platform (ID=3, ParentID=2)",
		"== Hires ==",
		"ID=1 No=E1001 Name=Alice Chen",
		"== Transfer ==",
		"No=E1002 moved to Dept=Platform effective=2024-06-03",
		"== Annual Leave ==",
		"Days=5 Status=approved Remaining=5/10",
		"== Attendance ==",
		"Status=normal Worked=555m",
		"== Payroll 2024-06 ==",
		"Demo completed successfully.",
	}
	for _, w := range want {
		if !strings.Contains(out, w) {
			t.Errorf("output missing %q\n--- full output ---\n%s", w, out)
		}
	}

	// Alice: gross 23,000.00; deduction 3,200.00; taxable 19,800.00; tax 594.00;
	// net 19,206.00.
	if !strings.Contains(out, "No=E1001 Gross=$23000.00 Deduction=$3200.00 Tax=$594.00 Net=$19206.00") {
		t.Errorf("missing alice payslip line\n--- full output ---\n%s", out)
	}
	// Bob: gross 16,500.00; deduction 2,400.00; taxable 14,100.00; tax 423.00;
	// net 13,677.00.
	if !strings.Contains(out, "No=E1002 Gross=$16500.00 Deduction=$2400.00 Tax=$423.00 Net=$13677.00") {
		t.Errorf("missing bob payslip line\n--- full output ---\n%s", out)
	}

	// The demo must be deterministic: a second run yields identical bytes.
	var buf2 bytes.Buffer
	if err := run(&buf2); err != nil {
		t.Fatalf("second run returned error: %v", err)
	}
	if buf2.String() != out {
		t.Errorf("run is not deterministic")
	}
}

// TestRunNetLine asserts at least one payslip line contains the "Net=" marker
// required by the task acceptance criteria.
func TestRunNetLine(t *testing.T) {
	var buf bytes.Buffer
	if err := run(&buf); err != nil {
		t.Fatalf("run returned error: %v", err)
	}
	for _, line := range strings.Split(buf.String(), "\n") {
		if strings.HasPrefix(line, "No=") && strings.Contains(line, "Net=") {
			return
		}
	}
	t.Fatalf("no payslip line containing Net= found\n%s", buf.String())
}
