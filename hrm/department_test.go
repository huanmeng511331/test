package hrm

import (
	"errors"
	"strings"
	"sync"
	"testing"
	"time"
)

// mustCreateDept creates a department and fails the test on error.
func mustCreateDept(t *testing.T, s *DepartmentService, name string, parentID int64) *Department {
	t.Helper()
	d, err := s.CreateDepartment(name, parentID)
	if err != nil {
		t.Fatalf("CreateDepartment(%q, %d) unexpected error: %v", name, parentID, err)
	}
	return d
}

// mustCreateEmp creates an employee assigned to departmentID and fails on error.
func mustCreateEmp(t *testing.T, es *EmployeeService, no, name string, departmentID int64) *Employee {
	t.Helper()
	in := baseInput(no, name, no+"@example.com")
	in.DepartmentID = departmentID
	return mustCreate(t, es, in)
}

func deptNames(ds []*Department) []string {
	out := make([]string, len(ds))
	for i, d := range ds {
		out[i] = d.Name
	}
	return out
}

func TestDepartmentCreate(t *testing.T) {
	s := NewDepartmentService()

	root, err := s.CreateDepartment(" 总部 ", 0)
	if err != nil {
		t.Fatalf("CreateDepartment root: %v", err)
	}
	if root.ID <= 0 {
		t.Errorf("ID = %d, want > 0", root.ID)
	}
	if root.Name != "总部" {
		t.Errorf("Name = %q, want trimmed %q", root.Name, "总部")
	}
	if root.ParentID != 0 {
		t.Errorf("ParentID = %d, want 0", root.ParentID)
	}
	if root.CreatedAt.IsZero() || root.CreatedAt.Location() != time.UTC {
		t.Errorf("CreatedAt = %v, want non-zero UTC", root.CreatedAt)
	}

	child := mustCreateDept(t, s, "研发部", root.ID)
	if child.ParentID != root.ID {
		t.Errorf("child ParentID = %d, want %d", child.ParentID, root.ID)
	}
	if child.ID == root.ID {
		t.Errorf("child ID must differ from root ID")
	}
}

func TestDepartmentCreateErrors(t *testing.T) {
	s := NewDepartmentService()
	root := mustCreateDept(t, s, "总部", 0)
	mustCreateDept(t, s, "研发部", root.ID)
	mustCreateDept(t, s, "HR", root.ID)

	tests := []struct {
		name     string
		create   string
		parentID int64
		wantErr  error
	}{
		{"empty name", "", 0, ErrInvalidInput},
		{"blank name", "   ", root.ID, ErrInvalidInput},
		{"missing parent", "市场部", 9999, ErrNotFound},
		{"duplicate same parent", "研发部", root.ID, ErrDuplicateName},
		{"duplicate case-insensitive", "hr", root.ID, ErrDuplicateName},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := s.CreateDepartment(tt.create, tt.parentID); !errors.Is(err, tt.wantErr) {
				t.Fatalf("CreateDepartment(%q, %d) err = %v, want %v", tt.create, tt.parentID, err, tt.wantErr)
			}
		})
	}

	// Same name under a different parent is allowed.
	other := mustCreateDept(t, s, "市场部", 0)
	got, err := s.CreateDepartment("研发部", other.ID)
	if err != nil {
		t.Fatalf("same name under different parent should be allowed: %v", err)
	}
	if got.ParentID != other.ID {
		t.Errorf("ParentID = %d, want %d", got.ParentID, other.ID)
	}

	// Duplicate check is case-insensitive: create "HR" then "hr" under same parent.
	mustCreateDept(t, s, "HR", other.ID)
	if _, err := s.CreateDepartment("hr", other.ID); !errors.Is(err, ErrDuplicateName) {
		t.Fatalf("case-insensitive duplicate err = %v, want ErrDuplicateName", err)
	}
}

func TestDepartmentGetAndList(t *testing.T) {
	s := NewDepartmentService()
	root := mustCreateDept(t, s, "总部", 0)
	childA := mustCreateDept(t, s, "研发部", root.ID)
	childB := mustCreateDept(t, s, "市场部", root.ID)

	got, err := s.GetDepartment(childA.ID)
	if err != nil {
		t.Fatalf("GetDepartment: %v", err)
	}
	if got.Name != "研发部" {
		t.Errorf("Name = %q, want 研发部", got.Name)
	}

	// Returned value is a copy: mutating it must not affect stored state.
	got.Name = "被篡改"
	stored, err := s.GetDepartment(childA.ID)
	if err != nil {
		t.Fatalf("GetDepartment after mutation: %v", err)
	}
	if stored.Name != "研发部" {
		t.Errorf("stored Name changed to %q; copy contract violated", stored.Name)
	}

	if _, err := s.GetDepartment(9999); !errors.Is(err, ErrNotFound) {
		t.Fatalf("GetDepartment(missing) err = %v, want ErrNotFound", err)
	}

	children := s.ListDepartments(root.ID)
	if len(children) != 2 {
		t.Fatalf("ListDepartments(root) len = %d, want 2", len(children))
	}
	// Sorted by ID ascending: childA then childB.
	if children[0].ID != childA.ID || children[1].ID != childB.ID {
		t.Errorf("children order = %v, want [%d %d]", []int64{children[0].ID, children[1].ID}, childA.ID, childB.ID)
	}

	all := s.ListDepartments(-1)
	if len(all) != 3 {
		t.Fatalf("ListDepartments(-1) len = %d, want 3", len(all))
	}
	for i := 1; i < len(all); i++ {
		if all[i-1].ID >= all[i].ID {
			t.Fatalf("ListDepartments(-1) not sorted by ID: %v", all)
		}
	}

	if none := s.ListDepartments(childA.ID); len(none) != 0 {
		t.Errorf("ListDepartments(leaf) len = %d, want 0", len(none))
	}
}

func TestDepartmentMove(t *testing.T) {
	s := NewDepartmentService()
	root := mustCreateDept(t, s, "总部", 0)
	a := mustCreateDept(t, s, "研发部", root.ID)
	b := mustCreateDept(t, s, "后端组", a.ID)

	// Valid move: b becomes a direct child of root.
	if err := s.MoveDepartment(b.ID, root.ID); err != nil {
		t.Fatalf("MoveDepartment valid: %v", err)
	}
	moved, _ := s.GetDepartment(b.ID)
	if moved.ParentID != root.ID {
		t.Errorf("after move ParentID = %d, want %d", moved.ParentID, root.ID)
	}

	// Move to top level.
	if err := s.MoveDepartment(b.ID, 0); err != nil {
		t.Fatalf("MoveDepartment to top: %v", err)
	}
	moved, _ = s.GetDepartment(b.ID)
	if moved.ParentID != 0 {
		t.Errorf("after move to top ParentID = %d, want 0", moved.ParentID)
	}

	tests := []struct {
		name     string
		id       int64
		newParen int64
		wantErr  error
	}{
		{"missing department", 9999, root.ID, ErrNotFound},
		{"missing new parent", a.ID, 9999, ErrNotFound},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := s.MoveDepartment(tt.id, tt.newParen); !errors.Is(err, tt.wantErr) {
				t.Fatalf("MoveDepartment(%d, %d) err = %v, want %v", tt.id, tt.newParen, err, tt.wantErr)
			}
		})
	}
}

func TestDepartmentMoveCycle(t *testing.T) {
	s := NewDepartmentService()
	root := mustCreateDept(t, s, "总部", 0)
	a := mustCreateDept(t, s, "研发部", root.ID)
	b := mustCreateDept(t, s, "后端组", a.ID)
	c := mustCreateDept(t, s, "平台小组", b.ID)

	tests := []struct {
		name     string
		id       int64
		newParen int64
	}{
		{"move into self", a.ID, a.ID},
		{"move into child", a.ID, b.ID},
		{"move into grandchild", a.ID, c.ID},
		{"move root into grandchild", root.ID, c.ID},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := s.MoveDepartment(tt.id, tt.newParen); !errors.Is(err, ErrCycle) {
				t.Fatalf("MoveDepartment(%d, %d) err = %v, want ErrCycle", tt.id, tt.newParen, err)
			}
		})
	}

	// Cycle failure must not change the tree.
	r, _ := s.GetDepartment(root.ID)
	if r.ParentID != 0 {
		t.Errorf("root ParentID mutated to %d after failed moves", r.ParentID)
	}
}

func TestDepartmentDeleteGuards(t *testing.T) {
	s := NewDepartmentService()
	es := NewEmployeeService()

	root := mustCreateDept(t, s, "总部", 0)
	child := mustCreateDept(t, s, "研发部", root.ID)
	empty := mustCreateDept(t, s, "市场部", root.ID)
	withEmp := mustCreateDept(t, s, "财务部", root.ID)

	mustCreateEmp(t, es, "E001", "张三", withEmp.ID)

	// Has child departments.
	if err := s.DeleteDepartment(root.ID, es); !errors.Is(err, ErrHasChildren) {
		t.Fatalf("DeleteDepartment(root) err = %v, want ErrHasChildren", err)
	}

	// Has employees.
	if err := s.DeleteDepartment(withEmp.ID, es); !errors.Is(err, ErrHasEmployees) {
		t.Fatalf("DeleteDepartment(withEmp) err = %v, want ErrHasEmployees", err)
	}
	// With nil employees service, the employee check is skipped.
	if err := s.DeleteDepartment(withEmp.ID, nil); err != nil {
		t.Fatalf("DeleteDepartment(withEmp, nil) err = %v, want nil", err)
	}

	// Empty department deletes fine.
	if err := s.DeleteDepartment(empty.ID, es); err != nil {
		t.Fatalf("DeleteDepartment(empty) err = %v, want nil", err)
	}
	if _, err := s.GetDepartment(empty.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("Get after delete err = %v, want ErrNotFound", err)
	}

	// Leaf (no children, no employees) deletes fine.
	if err := s.DeleteDepartment(child.ID, es); err != nil {
		t.Fatalf("DeleteDepartment(leaf child) err = %v, want nil", err)
	}

	// Missing department.
	if err := s.DeleteDepartment(9999, es); !errors.Is(err, ErrNotFound) {
		t.Fatalf("DeleteDepartment(missing) err = %v, want ErrNotFound", err)
	}
}

func TestDepartmentAncestors(t *testing.T) {
	s := NewDepartmentService()
	root := mustCreateDept(t, s, "总部", 0)
	a := mustCreateDept(t, s, "研发部", root.ID)
	b := mustCreateDept(t, s, "后端组", a.ID)
	c := mustCreateDept(t, s, "平台小组", b.ID)

	got, err := s.Ancestors(c.ID)
	if err != nil {
		t.Fatalf("Ancestors: %v", err)
	}
	want := []string{"后端组", "研发部", "总部"}
	if strings.Join(deptNames(got), ",") != strings.Join(want, ",") {
		t.Fatalf("Ancestors order = %v, want %v (bottom-up, excluding self)", deptNames(got), want)
	}

	// Root has no ancestors.
	got, err = s.Ancestors(root.ID)
	if err != nil {
		t.Fatalf("Ancestors(root): %v", err)
	}
	if len(got) != 0 {
		t.Errorf("Ancestors(root) = %v, want empty", deptNames(got))
	}

	if _, err := s.Ancestors(9999); !errors.Is(err, ErrNotFound) {
		t.Fatalf("Ancestors(missing) err = %v, want ErrNotFound", err)
	}
}

func TestDepartmentAncestorsCycle(t *testing.T) {
	s := NewDepartmentService()
	a := mustCreateDept(t, s, "A", 0)
	b := mustCreateDept(t, s, "B", a.ID)

	// Corrupt the internal tree to build a cycle a->b->a. This bypasses
	// MoveDepartment's guard so the defensive check in Ancestors is exercised.
	s.mu.Lock()
	s.departments[a.ID].ParentID = b.ID
	s.mu.Unlock()

	if _, err := s.Ancestors(b.ID); !errors.Is(err, ErrCycle) {
		t.Fatalf("Ancestors(cycle) err = %v, want ErrCycle", err)
	}
	if _, err := s.Ancestors(a.ID); !errors.Is(err, ErrCycle) {
		t.Fatalf("Ancestors(cycle from a) err = %v, want ErrCycle", err)
	}
}

func TestDepartmentTree(t *testing.T) {
	s := NewDepartmentService()
	root := mustCreateDept(t, s, "总部", 0)
	// Children deliberately created out of name order.
	rd := mustCreateDept(t, s, "研发部", root.ID)
	mk := mustCreateDept(t, s, "市场部", root.ID)
	mustCreateDept(t, s, "后端组", rd.ID)
	mustCreateDept(t, s, "前端组", rd.ID)
	second := mustCreateDept(t, s, "分部", 0)

	tree := s.Tree()
	// Two roots, sorted by name (rune order): "分部" (U+5206) < "总部" (U+603B).
	if len(tree) != 2 {
		t.Fatalf("len(tree) = %d, want 2", len(tree))
	}
	if tree[0].Department.ID != second.ID || tree[1].Department.ID != root.ID {
		t.Fatalf("root order = [%s %s], want [分部 总部]", tree[0].Department.Name, tree[1].Department.Name)
	}

	rootNode := tree[1]
	if len(rootNode.Children) != 2 {
		t.Fatalf("root children = %d, want 2", len(rootNode.Children))
	}
	// 市场部 (U+5E02) < 研发部 (U+7814)
	if rootNode.Children[0].Department.ID != mk.ID || rootNode.Children[1].Department.ID != rd.ID {
		t.Fatalf("root children order = [%s %s], want [市场部 研发部]",
			rootNode.Children[0].Department.Name, rootNode.Children[1].Department.Name)
	}
	rdNode := rootNode.Children[1]
	if len(rdNode.Children) != 2 {
		t.Fatalf("研发部 children = %d, want 2", len(rdNode.Children))
	}
	// 前端组 (U+524D) < 后端组 (U+540E)
	if rdNode.Children[0].Department.Name != "前端组" || rdNode.Children[1].Department.Name != "后端组" {
		t.Fatalf("研发部 children order = [%s %s], want [前端组 后端组]",
			rdNode.Children[0].Department.Name, rdNode.Children[1].Department.Name)
	}
	if len(tree[0].Children) != 0 {
		t.Errorf("分部 children = %d, want 0", len(tree[0].Children))
	}

	// Returned tree is a copy: mutating a node must not affect stored state.
	rootNode.Department.Name = "篡改"
	again, _ := s.GetDepartment(root.ID)
	if again.Name != "总部" {
		t.Errorf("stored Name mutated through Tree() copy: %q", again.Name)
	}
}

func TestDepartmentTreeEmpty(t *testing.T) {
	s := NewDepartmentService()
	if tree := s.Tree(); tree == nil || len(tree) != 0 {
		t.Fatalf("Tree() on empty service = %v, want empty non-nil slice", tree)
	}
}

func TestDepartmentEmployeesIn(t *testing.T) {
	s := NewDepartmentService()
	es := NewEmployeeService()

	root := mustCreateDept(t, s, "总部", 0)
	rd := mustCreateDept(t, s, "研发部", root.ID)
	be := mustCreateDept(t, s, "后端组", rd.ID)
	mk := mustCreateDept(t, s, "市场部", root.ID)

	eRoot := mustCreateEmp(t, es, "E001", "张三", root.ID)
	eRd := mustCreateEmp(t, es, "E002", "李四", rd.ID)
	eBe1 := mustCreateEmp(t, es, "E003", "王五", be.ID)
	eBe2 := mustCreateEmp(t, es, "E004", "赵六", be.ID)
	eMk := mustCreateEmp(t, es, "E005", "孙七", mk.ID)
	mustCreateEmp(t, es, "E006", "周八", 0) // unassigned, must never appear

	ids := func(emps []*Employee) []int64 {
		out := make([]int64, len(emps))
		for i, e := range emps {
			out[i] = e.ID
		}
		return out
	}
	eqIDs := func(a, b []int64) bool {
		if len(a) != len(b) {
			return false
		}
		for i := range a {
			if a[i] != b[i] {
				return false
			}
		}
		return true
	}

	// Non-recursive: only direct members.
	direct, err := s.EmployeesIn(rd.ID, es, false)
	if err != nil {
		t.Fatalf("EmployeesIn(rd, non-recursive): %v", err)
	}
	if want := []int64{eRd.ID}; !eqIDs(ids(direct), want) {
		t.Errorf("EmployeesIn(rd, false) = %v, want %v", ids(direct), want)
	}

	// Recursive: rd + all descendants, sorted by ID.
	rec, err := s.EmployeesIn(rd.ID, es, true)
	if err != nil {
		t.Fatalf("EmployeesIn(rd, recursive): %v", err)
	}
	if want := []int64{eRd.ID, eBe1.ID, eBe2.ID}; !eqIDs(ids(rec), want) {
		t.Errorf("EmployeesIn(rd, true) = %v, want %v", ids(rec), want)
	}

	// Recursive from root: everyone assigned.
	all, err := s.EmployeesIn(root.ID, es, true)
	if err != nil {
		t.Fatalf("EmployeesIn(root, recursive): %v", err)
	}
	if want := []int64{eRoot.ID, eRd.ID, eBe1.ID, eBe2.ID, eMk.ID}; !eqIDs(ids(all), want) {
		t.Errorf("EmployeesIn(root, true) = %v, want %v", ids(all), want)
	}

	// Recursion must not leak across sibling subtrees.
	mkRec, err := s.EmployeesIn(mk.ID, es, true)
	if err != nil {
		t.Fatalf("EmployeesIn(mk, recursive): %v", err)
	}
	if want := []int64{eMk.ID}; !eqIDs(ids(mkRec), want) {
		t.Errorf("EmployeesIn(mk, true) = %v, want %v", ids(mkRec), want)
	}

	// Missing department.
	if _, err := s.EmployeesIn(9999, es, true); !errors.Is(err, ErrNotFound) {
		t.Fatalf("EmployeesIn(missing) err = %v, want ErrNotFound", err)
	}

	// Returned employees are copies.
	rec, _ = s.EmployeesIn(be.ID, es, false)
	rec[0].Name = "篡改"
	stored, _ := es.GetEmployee(eBe1.ID)
	if stored.Name != "王五" {
		t.Errorf("employee copy contract violated: stored Name = %q", stored.Name)
	}
}

func TestDepartmentConcurrentAccess(t *testing.T) {
	s := NewDepartmentService()
	es := NewEmployeeService()
	root := mustCreateDept(t, s, "总部", 0)

	const workers = 8
	var wg sync.WaitGroup
	wg.Add(workers)
	for i := 0; i < workers; i++ {
		go func(i int) {
			defer wg.Done()
			if d, err := s.CreateDepartment("部门"+string(rune('A'+i)), root.ID); err == nil {
				_, _ = s.EmployeesIn(root.ID, es, true)
				_ = s.Tree()
				_, _ = s.Ancestors(d.ID)
				_ = s.ListDepartments(-1)
			}
		}(i)
	}
	wg.Wait()

	if got := len(s.ListDepartments(root.ID)); got != workers {
		t.Fatalf("children after concurrent creation = %d, want %d", got, workers)
	}
}
