package service

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"strings"
	"testing"
	"time"

	"todo-service/internal/todo/errcode"
	"todo-service/internal/todo/model"
	"todo-service/internal/todo/repository"
)

type fakeRepo struct {
	existing   *model.TodoItem
	findErr    error
	insertErr  error
	insertID   int64
	insertCall int
	findItems  []*model.TodoItem
	findCalls  int
}

func (f *fakeRepo) FindByTenantAndRequestID(ctx context.Context, tenantID int64, requestID string) (*model.TodoItem, error) {
	f.findCalls++
	if len(f.findItems) > 0 {
		item := f.findItems[0]
		f.findItems = f.findItems[1:]
		return item, f.findErr
	}
	if f.findErr != nil {
		return nil, f.findErr
	}
	return f.existing, nil
}

func (f *fakeRepo) Insert(ctx context.Context, item *model.TodoItem) (int64, error) {
	f.insertCall++
	if f.insertErr != nil {
		return 0, f.insertErr
	}
	return f.insertID, nil
}

func newTestService(repo repository.TodoRepository) TodoService {
	return NewTodoServiceImpl(repo, slog.New(slog.NewTextHandler(io.Discard, nil)))
}

func validReq() model.CreateTodoRequest {
	return model.CreateTodoRequest{
		Title:       "提交周报",
		Description: "周五前完成",
		RequestID:   "req-001",
		TenantID:    100,
		UserID:      "u-1",
	}
}

func assertBizCode(t *testing.T, err error, want string) {
	t.Helper()
	var bizErr *errcode.BizError
	if !errors.As(err, &bizErr) {
		t.Fatalf("expect BizError %s, got %v", want, err)
	}
	if bizErr.Code != want {
		t.Fatalf("expect code %s, got %s", want, bizErr.Code)
	}
}

func TestCreateTodo(t *testing.T) {
	fixedNow := time.Date(2026, 12, 15, 10, 20, 30, 0, time.UTC)
	origNow := nowFunc
	nowFunc = func() time.Time { return fixedNow }
	defer func() { nowFunc = origNow }()

	tests := []struct {
		name      string
		mutateReq func(*model.CreateTodoRequest)
		repo      *fakeRepo
		wantCode  string
		wantID    int64
	}{
		{
			name:     "create success",
			repo:     &fakeRepo{insertID: 10001},
			wantCode: errcode.OK,
			wantID:   10001,
		},
		{
			name:      "unauthorized when tenant missing",
			mutateReq: func(r *model.CreateTodoRequest) { r.TenantID = 0 },
			repo:      &fakeRepo{},
			wantCode:  errcode.TODO_001,
		},
		{
			name:      "unauthorized when user missing",
			mutateReq: func(r *model.CreateTodoRequest) { r.UserID = "  " },
			repo:      &fakeRepo{},
			wantCode:  errcode.TODO_001,
		},
		{
			name:      "blank title",
			mutateReq: func(r *model.CreateTodoRequest) { r.Title = "   " },
			repo:      &fakeRepo{},
			wantCode:  errcode.TODO_002,
		},
		{
			name:      "title too long",
			mutateReq: func(r *model.CreateTodoRequest) { r.Title = strings.Repeat("a", 101) },
			repo:      &fakeRepo{},
			wantCode:  errcode.TODO_003,
		},
		{
			name:      "description too long",
			mutateReq: func(r *model.CreateTodoRequest) { r.Description = strings.Repeat("a", 501) },
			repo:      &fakeRepo{},
			wantCode:  errcode.TODO_004,
		},
		{
			name:      "invalid requestId chars",
			mutateReq: func(r *model.CreateTodoRequest) { r.RequestID = "req 01!" },
			repo:      &fakeRepo{},
			wantCode:  errcode.TODO_005,
		},
		{
			name:      "requestId too long",
			mutateReq: func(r *model.CreateTodoRequest) { r.RequestID = strings.Repeat("a", 65) },
			repo:      &fakeRepo{},
			wantCode:  errcode.TODO_005,
		},
		{
			name: "idempotent hit returns existing",
			repo: &fakeRepo{existing: &model.TodoItem{
				ID: 20002, Title: "旧事项", Description: "旧描述", Status: model.StatusTodo,
				RequestID: "req-001", GmtCreate: fixedNow,
			}},
			wantCode: errcode.OK,
			wantID:   20002,
		},
		{
			name:     "find error",
			repo:     &fakeRepo{findErr: errors.New("db down")},
			wantCode: errcode.TODO_006,
		},
		{
			name:     "insert error",
			repo:     &fakeRepo{insertErr: errors.New("db down")},
			wantCode: errcode.TODO_006,
		},
		{
			name: "duplicate key re-query existing",
			repo: &fakeRepo{
				insertErr: repository.ErrDuplicateKey,
				findItems: []*model.TodoItem{nil, {
					ID: 30003, Title: "旧事项", Description: "旧描述", Status: model.StatusTodo,
					RequestID: "req-001", GmtCreate: fixedNow,
				}},
			},
			wantCode: errcode.OK,
			wantID:   30003,
		},
		{
			name: "duplicate key re-query still missing",
			repo: &fakeRepo{
				insertErr: repository.ErrDuplicateKey,
				findItems: []*model.TodoItem{nil, nil},
			},
			wantCode: errcode.TODO_006,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			svc := newTestService(tc.repo)
			req := validReq()
			if tc.mutateReq != nil {
				tc.mutateReq(&req)
			}
			resp, err := svc.CreateTodo(context.Background(), req)
			if tc.wantCode != errcode.OK {
				assertBizCode(t, err, tc.wantCode)
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if resp.ID != tc.wantID {
				t.Fatalf("expect id %d, got %d", tc.wantID, resp.ID)
			}
			if resp.GmtCreate != "2026-12-15 10:20:30" {
				t.Fatalf("unexpected gmtCreate: %s", resp.GmtCreate)
			}
		})
	}
}

func TestCreateTodo_DefaultsAndGeneration(t *testing.T) {
	origGen := generateIDFunc
	generateIDFunc = func() (string, error) { return "generated-req-id", nil }
	defer func() { generateIDFunc = origGen }()

	repo := &fakeRepo{insertID: 1}
	svc := newTestService(repo)
	req := validReq()
	req.RequestID = ""
	req.Description = ""

	resp, err := svc.CreateTodo(context.Background(), req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.RequestID != "generated-req-id" {
		t.Fatalf("expect generated requestId, got %s", resp.RequestID)
	}
	if resp.Description != "" || resp.Status != model.StatusTodo {
		t.Fatalf("unexpected default fields: %+v", resp)
	}

	generateIDFunc = func() (string, error) { return "", errors.New("rand failed") }
	_, err = svc.CreateTodo(context.Background(), req)
	assertBizCode(t, err, errcode.TODO_006)
}

func TestNewTodoItem_Fields(t *testing.T) {
	now := time.Now()
	item := repository.NewTodoItem(9, "u-9", "req-9", "t", "d", now)
	if item.Status != model.StatusTodo || item.IsDeleted != model.NotDeleted {
		t.Fatalf("unexpected status/deleted: %+v", item)
	}
	if item.TenantID != 9 || item.CreateBy != "u-9" || item.RequestID != "req-9" {
		t.Fatalf("unexpected owner fields: %+v", item)
	}
}
