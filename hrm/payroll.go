package hrm

import (
	"sort"
	"sync"
	"time"
)

// taxRatePercent is the flat demo tax rate applied to the taxable base. It is
// deliberately a simplification for demo purposes only: real payroll taxes use
// progressive brackets, thresholds and statutory deductions that are out of
// scope here. Keep it as an integer so the payroll math stays in exact cents.
const taxRatePercent int64 = 3

// SalaryStructure is one employee's monthly salary configuration. All amounts
// are int64 cents; there is no floating point anywhere in payroll math.
type SalaryStructure struct {
	EmployeeID           int64
	BaseCents            int64 // 月基本工资
	AllowanceCents       int64 // 月度补贴
	SocialInsuranceCents int64 // 个人社保扣除
	HousingFundCents     int64 // 个人公积金扣除
}

// Payslip is one generated monthly payslip. Callers only ever receive copies.
type Payslip struct {
	ID             int64
	EmployeeID     int64
	Year           int
	Month          time.Month
	GrossCents     int64
	DeductionCents int64
	TaxCents       int64
	NetCents       int64
	GeneratedAt    time.Time
}

// payslipKey identifies a payslip by employee, year and month.
type payslipKey struct {
	employeeID int64
	year       int
	month      time.Month
}

// PayrollService is an in-memory, concurrency-safe payroll store.
//
// The leaves dependency is accepted and validated because every HRM service
// wiring in this package passes it, but the documented calculation rules do not
// use leave data, so no unpaid-leave deduction is applied. Extending the rules
// is intentionally out of scope.
type PayrollService struct {
	mu         sync.RWMutex
	structures map[int64]*SalaryStructure // employeeID -> structure
	payslips   map[payslipKey]*Payslip    // employee + (year, month) -> payslip
	nextID     int64
	employee   *EmployeeService
	leave      *LeaveService
	setupErr   error
	now        func() time.Time
}

// NewPayrollService returns a PayrollService backed by employees and leaves. A
// nil dependency is remembered and reported as ErrInvalidInput by every method
// instead of panicking.
func NewPayrollService(employees *EmployeeService, leaves *LeaveService) *PayrollService {
	s := &PayrollService{
		structures: make(map[int64]*SalaryStructure),
		payslips:   make(map[payslipKey]*Payslip),
		employee:   employees,
		leave:      leaves,
		now:        time.Now,
	}
	if employees == nil || leaves == nil {
		s.setupErr = ErrInvalidInput
	}
	return s
}

// ready reports whether the service was constructed with valid inputs.
func (s *PayrollService) ready() bool {
	return s != nil && s.setupErr == nil
}

// copyPayslip returns a copy of p (no reference fields).
func copyPayslip(p *Payslip) *Payslip {
	out := *p
	return &out
}

// copySalaryStructure returns a copy of st (no reference fields).
func copySalaryStructure(st *SalaryStructure) *SalaryStructure {
	out := *st
	return &out
}

// SetStructure creates or replaces the salary structure of an existing
// employee. Unknown employees yield ErrNotFound; any negative amount yields
// ErrInvalidInput.
func (s *PayrollService) SetStructure(st SalaryStructure) error {
	if !s.ready() {
		return ErrInvalidInput
	}
	if st.BaseCents < 0 || st.AllowanceCents < 0 ||
		st.SocialInsuranceCents < 0 || st.HousingFundCents < 0 {
		return ErrInvalidInput
	}
	if _, err := s.employee.GetEmployee(st.EmployeeID); err != nil {
		return err
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	s.structures[st.EmployeeID] = copySalaryStructure(&st)
	return nil
}

// computePayslip derives the amounts of one payslip from st. The documented
// rules are:
//
//	Gross = Base + Allowance
//	Deduction = SocialInsurance + HousingFund
//	Taxable = Gross - Deduction; if Taxable <= 0 then Tax = 0,
//	          otherwise Tax = Taxable * 3 / 100 (floor, flat demo rate)
//	Net = Gross - Deduction - Tax; Net < 0 means the structure is unusable and
//	      yields ErrInvalidInput.
//
// The tax is intentionally the flat 3% demo rate described above, not a real
// progressive schedule.
func computePayslip(st *SalaryStructure) (gross, deduction, tax, net int64, err error) {
	gross = st.BaseCents + st.AllowanceCents
	deduction = st.SocialInsuranceCents + st.HousingFundCents
	taxable := gross - deduction
	if taxable > 0 {
		tax = taxable * taxRatePercent / 100
	}
	net = gross - deduction - tax
	if net < 0 {
		return 0, 0, 0, 0, ErrInvalidInput
	}
	return gross, deduction, tax, net, nil
}

// Payroll generates payslips for year/month for every non-departed employee
// that has a salary structure; employees without a structure are skipped. When
// no employee at all is payable (nobody is non-departed with a structure) it
// returns ErrNotFound.
//
// Payroll is idempotent: a payslip that already exists for the employee in that
// month (including for an employee who has since departed) is returned as a
// copy and no new payslip is created. A structure whose amounts produce a
// negative net yields ErrInvalidInput and no payslip is stored. The result is
// ordered by ascending employee ID.
func (s *PayrollService) Payroll(year int, month time.Month) ([]*Payslip, error) {
	if !s.ready() {
		return nil, ErrInvalidInput
	}
	if year <= 0 {
		return nil, ErrInvalidInput
	}
	if month < time.January || month > time.December {
		return nil, ErrInvalidInput
	}

	// Employees are listed before taking the payroll lock: ListEmployees takes
	// the employee store's lock, and SetStructure takes them in the opposite
	// direction (employee read, then payroll write). Looking up employees up
	// front keeps the lock ordering acyclic.
	all := s.employee.ListEmployees(EmployeeFilter{})

	s.mu.Lock()
	defer s.mu.Unlock()

	out := make([]*Payslip, 0, len(all))
	for _, emp := range all {
		key := payslipKey{employeeID: emp.ID, year: year, month: month}
		if existing, ok := s.payslips[key]; ok {
			// Idempotency wins over the departed check: historical payslips of
			// employees who have since left are returned as-is.
			out = append(out, copyPayslip(existing))
			continue
		}
		if emp.Status == StatusLeft {
			continue
		}
		st, ok := s.structures[emp.ID]
		if !ok {
			continue
		}
		gross, deduction, tax, net, err := computePayslip(st)
		if err != nil {
			return nil, err
		}
		s.nextID++
		p := &Payslip{
			ID:             s.nextID,
			EmployeeID:     emp.ID,
			Year:           year,
			Month:          month,
			GrossCents:     gross,
			DeductionCents: deduction,
			TaxCents:       tax,
			NetCents:       net,
			GeneratedAt:    s.now().UTC(),
		}
		s.payslips[key] = p
		out = append(out, copyPayslip(p))
	}

	if len(out) == 0 {
		return nil, ErrNotFound
	}
	sort.Slice(out, func(i, j int) bool { return out[i].EmployeeID < out[j].EmployeeID })
	return out, nil
}

// GeneratePayslip creates the payslip for one employee and year/month. Unlike
// Payroll (which is idempotent), generating twice is an explicit error:
// ErrDuplicatePayslip is returned and nothing changes.
func (s *PayrollService) GeneratePayslip(employeeID int64, year int, month time.Month) (*Payslip, error) {
	if !s.ready() {
		return nil, ErrInvalidInput
	}
	if year <= 0 || month < time.January || month > time.December {
		return nil, ErrInvalidInput
	}
	emp, err := s.employee.GetEmployee(employeeID)
	if err != nil {
		return nil, err
	}
	if emp.Status == StatusLeft {
		return nil, ErrInvalidEmployeeState
	}

	// Structure lookup takes the payroll lock once; the employee lock is never
	// acquired while it is held (GetEmployee above ran lock-free of s.mu).
	s.mu.Lock()
	defer s.mu.Unlock()
	key := payslipKey{employeeID: employeeID, year: year, month: month}
	if _, ok := s.payslips[key]; ok {
		return nil, ErrDuplicatePayslip
	}
	st, ok := s.structures[employeeID]
	if !ok {
		return nil, ErrNotFound
	}
	gross, deduction, tax, net, err := computePayslip(st)
	if err != nil {
		return nil, err
	}
	s.nextID++
	p := &Payslip{
		ID:             s.nextID,
		EmployeeID:     employeeID,
		Year:           year,
		Month:          month,
		GrossCents:     gross,
		DeductionCents: deduction,
		TaxCents:       tax,
		NetCents:       net,
		GeneratedAt:    s.now().UTC(),
	}
	s.payslips[key] = p
	return copyPayslip(p), nil
}

// Payslips returns copies of the employee's payslips ordered by ascending year
// then month. employeeID <= 0 selects every employee. Unknown employees yield
// ErrNotFound.
func (s *PayrollService) Payslips(employeeID int64) ([]*Payslip, error) {
	if !s.ready() {
		return nil, ErrInvalidInput
	}
	if employeeID > 0 {
		if _, err := s.employee.GetEmployee(employeeID); err != nil {
			return nil, err
		}
	}

	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]*Payslip, 0, len(s.payslips))
	for _, p := range s.payslips {
		if employeeID > 0 && p.EmployeeID != employeeID {
			continue
		}
		out = append(out, copyPayslip(p))
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Year != out[j].Year {
			return out[i].Year < out[j].Year
		}
		if out[i].Month != out[j].Month {
			return out[i].Month < out[j].Month
		}
		return out[i].EmployeeID < out[j].EmployeeID
	})
	return out, nil
}
