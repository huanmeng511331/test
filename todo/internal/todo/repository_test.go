package todo

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"strings"
	"testing"
)

type stubDriver struct {
	execErr error
	lastID  int64
	idErr   error
}

func (d *stubDriver) Open(string) (driver.Conn, error) { return &stubConn{d: d}, nil }

type stubConn struct{ d *stubDriver }

func (c *stubConn) Prepare(string) (driver.Stmt, error) { return nil, errors.New("not supported") }
func (c *stubConn) Close() error                        { return nil }
func (c *stubConn) Begin() (driver.Tx, error)           { return nil, errors.New("not supported") }

func (c *stubConn) ExecContext(_ context.Context, query string, _ []driver.NamedValue) (driver.Result, error) {
	if !strings.HasPrefix(query, "INSERT INTO todo_item") {
		return nil, errors.New("unexpected SQL")
	}
	if c.d.execErr != nil {
		return nil, c.d.execErr
	}
	return stubResult{id: c.d.lastID, idErr: c.d.idErr}, nil
}

type stubResult struct {
	id    int64
	idErr error
}

func (r stubResult) LastInsertId() (int64, error) {
	if r.idErr != nil {
		return 0, r.idErr
	}
	return r.id, nil
}
func (r stubResult) RowsAffected() (int64, error) { return 1, nil }

func newStubDB(t *testing.T, d *stubDriver) *sql.DB {
	t.Helper()
	name := "stub-" + t.Name()
	sql.Register(name, d)
	db, err := sql.Open(name, "")
	if err != nil {
		t.Fatalf("open stub db: %v", err)
	}
	t.Cleanup(func() { db.Close() })
	return db
}

func TestRepositoryInsert(t *testing.T) {
	repo := NewMySQLTodoRepository(newStubDB(t, &stubDriver{lastID: 42}))
	item := &TodoItem{Title: "x", Status: StatusPending, IsDeleted: NotDeleted}
	id, err := repo.Insert(context.Background(), item)
	if err != nil || id != 42 {
		t.Fatalf("expected id 42, got %d %v", id, err)
	}
}

func TestRepositoryInsertNilItem(t *testing.T) {
	repo := NewMySQLTodoRepository(newStubDB(t, &stubDriver{}))
	if _, err := repo.Insert(context.Background(), nil); err == nil {
		t.Fatalf("expected error for nil item")
	}
}

func TestRepositoryInsertExecError(t *testing.T) {
	repo := NewMySQLTodoRepository(newStubDB(t, &stubDriver{execErr: errors.New("db down")}))
	if _, err := repo.Insert(context.Background(), &TodoItem{}); err == nil || !strings.Contains(err.Error(), "exec insert") {
		t.Fatalf("expected wrapped exec error, got %v", err)
	}
}

func TestRepositoryInsertLastIDError(t *testing.T) {
	repo := NewMySQLTodoRepository(newStubDB(t, &stubDriver{idErr: errors.New("no id")}))
	if _, err := repo.Insert(context.Background(), &TodoItem{}); err == nil || !strings.Contains(err.Error(), "last insert id") {
		t.Fatalf("expected wrapped last id error, got %v", err)
	}
}
