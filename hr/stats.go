package hr

import "sort"

// DepartmentStats is the per-department aggregate of all employees currently
// stored in an HRService.
type DepartmentStats struct {
	Department    string
	Headcount     int
	TotalSalary   float64
	AverageSalary float64 // TotalSalary / Headcount
}

// DepartmentStatistics aggregates every stored employee by department and
// returns the per-department headcount, salary total and average salary,
// sorted by department name ascending. Only departments with at least one
// employee appear; an empty service yields a result with len == 0. The
// result is a freshly allocated slice of value structs, so mutating it
// cannot reach the service's internal state. It is safe for concurrent use.
func (s *HRService) DepartmentStatistics() []DepartmentStats {
	s.mu.RLock()
	defer s.mu.RUnlock()

	type deptAggregate struct {
		headcount   int
		totalSalary float64
	}
	byDept := make(map[string]deptAggregate)
	for _, e := range s.employees {
		agg := byDept[e.Department]
		agg.headcount++
		agg.totalSalary += e.Salary
		byDept[e.Department] = agg
	}

	out := make([]DepartmentStats, 0, len(byDept))
	for dept, agg := range byDept {
		out = append(out, DepartmentStats{
			Department:    dept,
			Headcount:     agg.headcount,
			TotalSalary:   agg.totalSalary,
			AverageSalary: agg.totalSalary / float64(agg.headcount),
		})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Department < out[j].Department })
	return out
}

// HeadcountSummary is the employee headcount broken down by employment
// status.
type HeadcountSummary struct {
	Total    int
	Active   int
	Resigned int
}

// HeadcountSummary returns the total number of stored employees together
// with how many are active and how many are resigned. It is a value struct
// with no reference to internal state, and it is safe for concurrent use.
func (s *HRService) HeadcountSummary() HeadcountSummary {
	s.mu.RLock()
	defer s.mu.RUnlock()

	summary := HeadcountSummary{Total: len(s.employees)}
	for _, e := range s.employees {
		switch e.Status {
		case StatusActive:
			summary.Active++
		case StatusResigned:
			summary.Resigned++
		}
	}
	return summary
}
