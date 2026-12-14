package hrm

import (
	"sort"
	"strings"
	"sync"
	"time"
)

// Department is a stored department record. Callers only ever receive copies.
type Department struct {
	ID        int64
	Name      string // 同一下属层级内唯一（同 parent 下不区分大小写唯一）
	ParentID  int64  // 0 = 顶级
	ManagerID int64  // 可为 0
	CreatedAt time.Time
}

// DepartmentNode is one node in the department tree returned by Tree.
type DepartmentNode struct {
	Department *Department
	Children   []*DepartmentNode
}

// DepartmentService is an in-memory, concurrency-safe department store.
type DepartmentService struct {
	mu          sync.RWMutex
	departments map[int64]*Department
	nextID      int64
}

// NewDepartmentService returns an empty DepartmentService.
func NewDepartmentService() *DepartmentService {
	return &DepartmentService{departments: make(map[int64]*Department)}
}

// copyDepartment returns a shallow copy of d (all fields are value types).
func copyDepartment(d *Department) *Department {
	c := *d
	return &c
}

// sortDepartments sorts ds by ID ascending in place.
func sortDepartments(ds []*Department) {
	sort.Slice(ds, func(i, j int) bool { return ds[i].ID < ds[j].ID })
}

// nameTakenSibling reports whether another department under parentID already
// uses name (case-insensitive), ignoring excludeID. Caller must hold the lock.
func (s *DepartmentService) nameTakenSibling(name string, parentID, excludeID int64) bool {
	lower := strings.ToLower(name)
	for id, d := range s.departments {
		if id == excludeID || d.ParentID != parentID {
			continue
		}
		if strings.ToLower(d.Name) == lower {
			return true
		}
	}
	return false
}

// isDescendant reports whether candidateID is id itself or a descendant of id.
// It walks parent links defensively, treating a cycle as "not a descendant"
// (MoveDepartment's own validation keeps the tree acyclic). Caller must hold
// the lock.
func (s *DepartmentService) isDescendant(candidateID, id int64) bool {
	seen := make(map[int64]bool)
	cur := candidateID
	for cur != 0 {
		if cur == id {
			return true
		}
		if seen[cur] {
			return false
		}
		seen[cur] = true
		d, ok := s.departments[cur]
		if !ok {
			return false
		}
		cur = d.ParentID
	}
	return false
}

// CreateDepartment validates inputs, assigns a new ID and stores the department.
func (s *DepartmentService) CreateDepartment(name string, parentID int64) (*Department, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, ErrInvalidInput
	}
	if parentID < 0 {
		return nil, ErrInvalidInput
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if parentID != 0 {
		if _, ok := s.departments[parentID]; !ok {
			return nil, ErrNotFound
		}
	}
	if s.nameTakenSibling(name, parentID, 0) {
		return nil, ErrDuplicateName
	}

	s.nextID++
	d := &Department{
		ID:        s.nextID,
		Name:      name,
		ParentID:  parentID,
		CreatedAt: time.Now().UTC(),
	}
	s.departments[d.ID] = d
	return copyDepartment(d), nil
}

// GetDepartment returns a copy of the department with the given ID.
func (s *DepartmentService) GetDepartment(id int64) (*Department, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	d, ok := s.departments[id]
	if !ok {
		return nil, ErrNotFound
	}
	return copyDepartment(d), nil
}

// ListDepartments returns copies of the direct children of parentID sorted by
// ID ascending. A negative parentID lists every department.
func (s *DepartmentService) ListDepartments(parentID int64) []*Department {
	s.mu.RLock()
	defer s.mu.RUnlock()

	out := make([]*Department, 0)
	for _, d := range s.departments {
		if parentID >= 0 && d.ParentID != parentID {
			continue
		}
		out = append(out, copyDepartment(d))
	}
	sortDepartments(out)
	return out
}

// MoveDepartment reparents the department id under newParentID (0 = top level).
func (s *DepartmentService) MoveDepartment(id, newParentID int64) error {
	if newParentID < 0 {
		return ErrInvalidInput
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	d, ok := s.departments[id]
	if !ok {
		return ErrNotFound
	}
	if newParentID != 0 {
		if _, ok := s.departments[newParentID]; !ok {
			return ErrNotFound
		}
		// Moving into self or any descendant would create a cycle.
		if s.isDescendant(newParentID, id) {
			return ErrCycle
		}
	}
	// Name must stay unique among siblings of the new parent.
	if s.nameTakenSibling(d.Name, newParentID, id) {
		return ErrDuplicateName
	}
	d.ParentID = newParentID
	return nil
}

// DeleteDepartment removes a department. It refuses when the department has
// child departments or (when employees is non-nil) assigned employees.
func (s *DepartmentService) DeleteDepartment(id int64, employees *EmployeeService) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.departments[id]; !ok {
		return ErrNotFound
	}
	for cid, d := range s.departments {
		if cid != id && d.ParentID == id {
			return ErrHasChildren
		}
	}
	if employees != nil {
		if len(employees.ListEmployees(EmployeeFilter{DepartmentID: id})) > 0 {
			return ErrHasEmployees
		}
	}
	delete(s.departments, id)
	return nil
}

// Ancestors returns the ancestor chain of id (excluding id), ordered from the
// immediate parent up to the top. A malformed tree cycle yields ErrCycle.
func (s *DepartmentService) Ancestors(id int64) ([]*Department, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	d, ok := s.departments[id]
	if !ok {
		return nil, ErrNotFound
	}
	out := make([]*Department, 0)
	seen := map[int64]bool{id: true}
	cur := d.ParentID
	for cur != 0 {
		if seen[cur] {
			return nil, ErrCycle
		}
		seen[cur] = true
		p, ok := s.departments[cur]
		if !ok {
			break
		}
		out = append(out, copyDepartment(p))
		cur = p.ParentID
	}
	return out, nil
}

// Tree returns the complete department forest with children sorted by Name
// (rune order) at every level; roots are also sorted by Name.
func (s *DepartmentService) Tree() []*DepartmentNode {
	s.mu.RLock()
	defer s.mu.RUnlock()

	children := make(map[int64][]*Department)
	for _, d := range s.departments {
		children[d.ParentID] = append(children[d.ParentID], d)
	}
	for _, list := range children {
		sort.Slice(list, func(i, j int) bool { return list[i].Name < list[j].Name })
	}

	// Recursion depth is bounded by tree height; visited guards against
	// corrupted (cyclic) parent links, which would otherwise recurse forever.
	visited := make(map[int64]bool)
	var build func(parentID int64) []*DepartmentNode
	build = func(parentID int64) []*DepartmentNode {
		nodes := make([]*DepartmentNode, 0, len(children[parentID]))
		for _, d := range children[parentID] {
			if visited[d.ID] {
				continue
			}
			visited[d.ID] = true
			nodes = append(nodes, &DepartmentNode{
				Department: copyDepartment(d),
				Children:   build(d.ID),
			})
		}
		return nodes
	}
	roots := build(0)

	// Defensive: any department unreachable from the root set (e.g. a cycle)
	// still appears as its own root so no stored department is silently lost.
	var orphans []*Department
	for id, d := range s.departments {
		if !visited[id] {
			orphans = append(orphans, d)
		}
	}
	sort.Slice(orphans, func(i, j int) bool { return orphans[i].Name < orphans[j].Name })
	for _, d := range orphans {
		visited[d.ID] = true
		roots = append(roots, &DepartmentNode{Department: copyDepartment(d)})
	}
	return roots
}

// EmployeesIn returns copies of employees assigned to departmentID. When
// recursive is true it includes all descendant departments. Results are sorted
// by Employee.ID ascending. A missing department yields ErrNotFound; a nil
// employees service yields ErrInvalidInput.
func (s *DepartmentService) EmployeesIn(departmentID int64, employees *EmployeeService, recursive bool) ([]*Employee, error) {
	s.mu.RLock()
	if _, ok := s.departments[departmentID]; !ok {
		s.mu.RUnlock()
		return nil, ErrNotFound
	}
	ids := map[int64]bool{departmentID: true}
	if recursive {
		// Breadth-first expansion over child links.
		for added := true; added; {
			added = false
			for _, d := range s.departments {
				if !ids[d.ID] && ids[d.ParentID] {
					ids[d.ID] = true
					added = true
				}
			}
		}
	}
	s.mu.RUnlock()

	if employees == nil {
		// Refuse instead of silently reporting an empty department.
		return nil, ErrInvalidInput
	}

	out := make([]*Employee, 0)
	for id := range ids {
		out = append(out, employees.ListEmployees(EmployeeFilter{DepartmentID: id})...)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out, nil
}
