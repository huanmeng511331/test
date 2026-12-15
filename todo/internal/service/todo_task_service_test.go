package service

import (
	"context"
	"errors"
	"strings"
	"testing"

	"aiwork/todo/internal/model"
	"aiwork/todo/internal/repo"
)

type fakeTaskRepo struct {
	insertFunc func(ctx context.Context, task *model.TodoTask) error
	calls      int
}

func (f *fakeTaskRepo) Insert(ctx context.Context, task *model.TodoTask) error {
	f.calls++
	if f.insertFunc != nil {
		return f.insertFunc(ctx, task)
	}
	task.ID = 10001
	return nil
}

type fakeIdemRepo struct {
	records    map[string]*model.TodoIdempotentRecord
	getErr     error
	insertErr  error
	getCalls   int
	insertCall int
}

func newFakeIdemRepo() *fakeIdemRepo {
	return &fakeIdemRepo{records: map[string]*model.TodoIdempotentRecord{}}
}

func idemKey(tenantID, userID int64, requestID string) string {
	return strings.Join([]string{itoa(tenantID), itoa(userID), requestID}, "|")
}

func itoa(v int64) string {
	if v == 0 {
		return "0"
	}
	neg := v < 0
	if neg {
		v = -v
	}
	var buf [20]byte
	i := len(buf)
	for v > 0 {
		i--
		buf[i] = byte('0' + v%10)
		v /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}

func (f *fakeIdemRepo) GetByIdempotentKey(ctx context.Context, tenantID, userID int64, requestID string) (*model.TodoIdempotentRecord, error) {
	f.getCalls++
	if f.getErr != nil {
		return nil, f.getErr
	}
	rec, ok := f.records[idemKey(tenantID, userID, requestID)]
	if !ok {
		return nil, repo.ErrNotFound
	}
	copied := *rec
	return &copied, nil
}

func (f *fakeIdemRepo) Insert(ctx context.Context, record *model.TodoIdempotentRecord) error {
	f.insertCall++
	if f.insertErr != nil {
		return f.insertErr
	}
	key := idemKey(record.TenantID, record.UserID, record.RequestID)
	if _, exists := f.records[key]; exists {
		return repo.ErrDuplicateKey
	}
	copied := *record
	f.records[key] = &copied
	return nil
}

type fakeTransactor struct {
	calls int
}

func (f *fakeTransactor) WithinTx(ctx context.Context, fn func(ctx context.Context) error) error {
	f.calls++
	return fn(ctx)
}

func ctxWithUser(userID int64) context.Context {
	return WithUserIdentity(context.Background(), UserIdentity{TenantID: 0, UserID: userID})
}

func newSUT() (TodoTaskService, *fakeTaskRepo, *fakeIdemRepo, *fakeTransactor) {
	taskRepo := &fakeTaskRepo{}
	idemRepo := newFakeIdemRepo()
	tx := &fakeTransactor{}
	return NewTodoTaskService(taskRepo, idemRepo, tx), taskRepo, idemRepo, tx
}

func TestCreateTask_Success(t *testing.T) {
	sut, taskRepo, idemRepo, tx := newSUT()

	resp, err := sut.CreateTask(ctxWithUser(42), CreateTaskRequest{
		TaskTitle: "  提交季度总结  ",
		TaskDesc:  "整理 Q4 项目进展",
		RequestID: "req-20261215-0001",
	})

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if resp.TaskID != 10001 {
		t.Fatalf("expected taskId 10001, got %d", resp.TaskID)
	}
	if taskRepo.calls != 1 || tx.calls != 1 {
		t.Fatalf("expected one insert and one tx, got %d/%d", taskRepo.calls, tx.calls)
	}
	rec := idemRepo.records[idemKey(0, 42, "req-20261215-0001")]
	if rec == nil || rec.TaskID != 10001 {
		t.Fatalf("expected idempotent record taskId 10001, got %+v", rec)
	}
}

func TestCreateTask_StripsTitleAndDefaults(t *testing.T) {
	taskRepo := &fakeTaskRepo{
		insertFunc: func(ctx context.Context, task *model.TodoTask) error {
			if task.TaskTitle != "提交季度总结" {
				t.Errorf("expected trimmed title, got %q", task.TaskTitle)
			}
			if task.Status != model.TodoStatusPending || task.IsDeleted != model.NotDeleted {
				t.Errorf("expected status 0/deleted 0, got %d/%d", task.Status, task.IsDeleted)
			}
			if task.UserID != 42 {
				t.Errorf("expected userId 42, got %d", task.UserID)
			}
			task.ID = 10002
			return nil
		},
	}
	sut := NewTodoTaskService(taskRepo, newFakeIdemRepo(), &fakeTransactor{})

	resp, err := sut.CreateTask(ctxWithUser(42), CreateTaskRequest{
		TaskTitle: "  提交季度总结  ",
		RequestID: "req-1",
	})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if resp.TaskID != 10002 {
		t.Fatalf("expected 10002, got %d", resp.TaskID)
	}
}

func TestCreateTask_ValidationErrors(t *testing.T) {
	cases := []struct {
		name string
		req  CreateTaskRequest
		code string
	}{
		{name: "empty title", req: CreateTaskRequest{TaskTitle: "   ", RequestID: "req-1"}, code: model.ResultTodo001},
		{name: "title too long", req: CreateTaskRequest{TaskTitle: strings.Repeat("a", 129), RequestID: "req-1"}, code: model.ResultTodo001},
		{name: "desc too long", req: CreateTaskRequest{TaskTitle: "ok", TaskDesc: strings.Repeat("b", 1025), RequestID: "req-1"}, code: model.ResultTodo002},
		{name: "empty requestId", req: CreateTaskRequest{TaskTitle: "ok", RequestID: ""}, code: model.ResultTodo003},
		{name: "requestId invalid char", req: CreateTaskRequest{TaskTitle: "ok", RequestID: "req 1"}, code: model.ResultTodo003},
		{name: "requestId too long", req: CreateTaskRequest{TaskTitle: "ok", RequestID: strings.Repeat("c", 65)}, code: model.ResultTodo003},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			sut, taskRepo, _, _ := newSUT()
			_, err := sut.CreateTask(ctxWithUser(42), tc.req)
			assertAppErrCode(t, err, tc.code)
			if taskRepo.calls != 0 {
				t.Fatalf("expected no insert on validation failure")
			}
		})
	}
}

func TestCreateTask_NoUser(t *testing.T) {
	sut, taskRepo, _, _ := newSUT()
	_, err := sut.CreateTask(context.Background(), CreateTaskRequest{TaskTitle: "ok", RequestID: "req-1"})
	assertAppErrCode(t, err, model.ResultTodo004)
	if taskRepo.calls != 0 {
		t.Fatalf("expected no insert when user missing")
	}
}

func TestCreateTask_IdempotentHit(t *testing.T) {
	sut, taskRepo, idemRepo, tx := newSUT()
	idemRepo.records[idemKey(0, 42, "req-1")] = &model.TodoIdempotentRecord{
		TenantID: 0, UserID: 42, RequestID: "req-1", TaskID: 999,
	}

	resp, err := sut.CreateTask(ctxWithUser(42), CreateTaskRequest{TaskTitle: "ok", RequestID: "req-1"})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if resp.TaskID != 999 {
		t.Fatalf("expected existing taskId 999, got %d", resp.TaskID)
	}
	if taskRepo.calls != 0 || tx.calls != 0 {
		t.Fatalf("expected no insert/tx on idempotent hit")
	}
}

func TestCreateTask_ConcurrentDuplicateResolves(t *testing.T) {
	taskRepo := &fakeTaskRepo{}
	idemRepo := newFakeIdemRepo()
	tx := &fakeTransactor{}
	sut := NewTodoTaskService(taskRepo, idemRepo, tx)
	// 预置另一实例已写入的幂等记录，本实例 Insert 时再命中唯一键冲突。
	idemRepo.records[idemKey(0, 42, "req-1")] = &model.TodoIdempotentRecord{
		TenantID: 0, UserID: 42, RequestID: "req-1", TaskID: 888,
	}

	resp, err := sut.CreateTask(ctxWithUser(42), CreateTaskRequest{TaskTitle: "ok", RequestID: "req-1"})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if resp.TaskID != 888 {
		t.Fatalf("expected existing taskId 888, got %d", resp.TaskID)
	}
}

func TestCreateTask_InsertTaskFailure(t *testing.T) {
	sut, taskRepo, _, _ := newSUT()
	taskRepo.insertFunc = func(ctx context.Context, task *model.TodoTask) error {
		return errors.New("connection refused")
	}
	_, err := sut.CreateTask(ctxWithUser(42), CreateTaskRequest{TaskTitle: "ok", RequestID: "req-1"})
	assertAppErrCode(t, err, model.ResultTodo005)
}

func TestCreateTask_IdempotentQueryFailure(t *testing.T) {
	sut, _, idemRepo, _ := newSUT()
	idemRepo.getErr = errors.New("db down")
	_, err := sut.CreateTask(ctxWithUser(42), CreateTaskRequest{TaskTitle: "ok", RequestID: "req-1"})
	assertAppErrCode(t, err, model.ResultTodo005)
}

func assertAppErrCode(t *testing.T, err error, code string) {
	t.Helper()
	if err == nil {
		t.Fatalf("expected error code %s, got nil", code)
	}
	appErr, ok := err.(*model.AppError)
	if !ok {
		t.Fatalf("expected *model.AppError, got %T: %v", err, err)
	}
	if appErr.Code != code {
		t.Fatalf("expected code %s, got %s", code, appErr.Code)
	}
}
