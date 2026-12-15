package todo

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"strings"
	"testing"
	"time"
)

// fakeRepo 内存仓储，模拟唯一索引与幂等查询。
type fakeRepo struct {
	items     []TodoItem
	nextID    int64
	queryErr  error
	insertErr error
	inserts   int
}

func (f *fakeRepo) Insert(_ context.Context, entity *TodoItem) (int64, error) {
	if f.insertErr != nil {
		return 0, f.insertErr
	}
	for _, it := range f.items {
		if it.TenantID == entity.TenantID && it.UserID == entity.UserID &&
			it.ClientRequestID == entity.ClientRequestID {
			return 0, ErrDuplicateKey
		}
	}
	f.inserts++
	f.nextID++
	entity.ID = f.nextID
	f.items = append(f.items, *entity)
	return f.nextID, nil
}

func (f *fakeRepo) SelectByUserAndRequestId(_ context.Context, tenantID, userID, reqID string) (*TodoItem, error) {
	if f.queryErr != nil {
		return nil, f.queryErr
	}
	for i := range f.items {
		it := f.items[i]
		if it.TenantID == tenantID && it.UserID == userID && it.ClientRequestID == reqID {
			cp := it
			return &cp, nil
		}
	}
	return nil, nil
}

func newTestService(repo TodoRepository) *TodoService {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	fixed := time.Date(2026, 12, 15, 10, 20, 30, 0, time.UTC)
	return NewTodoService(repo, logger, func() time.Time { return fixed })
}

func validReq() CreateTodoRequest {
	return CreateTodoRequest{
		ItemName:        "整理周会纪要",
		Description:     "汇总本周项目进展并同步给组内",
		ClientRequestID: "3f2c9a6e-8c1f-4d2b-9a77-1c2e4b6d8f01",
	}
}

func TestCreateTodo_Success(t *testing.T) {
	repo := &fakeRepo{}
	svc := newTestService(repo)
	dto, err := svc.CreateTodo(context.Background(), validReq(), UserContext{UserID: "u1"})
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if dto.ID != 1 || dto.ItemName != "整理周会纪要" || dto.Status != 0 || dto.GmtCreate != "2026-12-15 10:20:30" {
		t.Fatalf("unexpected dto: %+v", dto)
	}
	if repo.items[0].TenantID != DefaultTenantID || repo.items[0].Status != TodoStatusPending || repo.items[0].IsDeleted != DeleteFlagNormal {
		t.Fatalf("unexpected entity defaults: %+v", repo.items[0])
	}
}

func TestCreateTodo_ValidationErrors(t *testing.T) {
	cases := []struct {
		name string
		req  CreateTodoRequest
		ctx  UserContext
		code string
	}{
		{"no login user", validReq(), UserContext{}, CodeNoLoginUser},
		{"blank name", CreateTodoRequest{ItemName: "   ", ClientRequestID: "req-1"}, UserContext{UserID: "u1"}, CodeNameEmpty},
		{"name too long", CreateTodoRequest{ItemName: strings.Repeat("a", 101), ClientRequestID: "req-1"}, UserContext{UserID: "u1"}, CodeNameTooLong},
		{"description too long", CreateTodoRequest{ItemName: "n", Description: strings.Repeat("b", 1001), ClientRequestID: "req-1"}, UserContext{UserID: "u1"}, CodeDescTooLong},
		{"missing request id", CreateTodoRequest{ItemName: "n"}, UserContext{UserID: "u1"}, CodeInvalidReqID},
		{"invalid request id", CreateTodoRequest{ItemName: "n", ClientRequestID: "bad id!"}, UserContext{UserID: "u1"}, CodeInvalidReqID},
		{"request id too long", CreateTodoRequest{ItemName: "n", ClientRequestID: strings.Repeat("x", 65)}, UserContext{UserID: "u1"}, CodeInvalidReqID},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			repo := &fakeRepo{}
			_, err := newTestService(repo).CreateTodo(context.Background(), tc.req, tc.ctx)
			bizErr, ok := AsBizError(err)
			if !ok || bizErr.Code != tc.code {
				t.Fatalf("want code %s, got %v", tc.code, err)
			}
			if repo.inserts != 0 {
				t.Fatalf("should not insert on validation error")
			}
		})
	}
}

func TestCreateTodo_BoundaryLengths(t *testing.T) {
	repo := &fakeRepo{}
	req := CreateTodoRequest{
		ItemName:        strings.Repeat("名", MaxItemNameLen),
		Description:     strings.Repeat("述", MaxDescriptionLen),
		ClientRequestID: "req-boundary",
	}
	dto, err := newTestService(repo).CreateTodo(context.Background(), req, UserContext{UserID: "u1"})
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if len([]rune(dto.ItemName)) != MaxItemNameLen {
		t.Fatalf("name length wrong")
	}
}

func TestCreateTodo_TrimsName(t *testing.T) {
	repo := &fakeRepo{}
	req := validReq()
	req.ItemName = "  写周报  "
	dto, err := newTestService(repo).CreateTodo(context.Background(), req, UserContext{UserID: "u1"})
	if err != nil || dto.ItemName != "写周报" {
		t.Fatalf("want trimmed name, got %q err=%v", dto.ItemName, err)
	}
}

func TestCreateTodo_IdempotentHit(t *testing.T) {
	repo := &fakeRepo{}
	svc := newTestService(repo)
	first, err := svc.CreateTodo(context.Background(), validReq(), UserContext{UserID: "u1"})
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	second, err := svc.CreateTodo(context.Background(), validReq(), UserContext{UserID: "u1"})
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if first.ID != second.ID || repo.inserts != 1 {
		t.Fatalf("idempotency broken: first=%d second=%d inserts=%d", first.ID, second.ID, repo.inserts)
	}
}

func TestCreateTodo_DifferentUserSameRequestID(t *testing.T) {
	repo := &fakeRepo{}
	svc := newTestService(repo)
	_, err := svc.CreateTodo(context.Background(), validReq(), UserContext{UserID: "u1"})
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	_, err = svc.CreateTodo(context.Background(), validReq(), UserContext{UserID: "u2"})
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if repo.inserts != 2 {
		t.Fatalf("different users should both insert, inserts=%d", repo.inserts)
	}
}

// conflictRepo 模拟并发穿透：查询时看不到记录，插入返回唯一键冲突，随后回查可见。
type conflictRepo struct {
	inserted *TodoItem
}

func (c *conflictRepo) Insert(_ context.Context, entity *TodoItem) (int64, error) {
	if c.inserted == nil {
		cp := *entity
		cp.ID = 10001
		c.inserted = &cp
	}
	return 0, ErrDuplicateKey
}

func (c *conflictRepo) SelectByUserAndRequestId(_ context.Context, tenantID, userID, reqID string) (*TodoItem, error) {
	if c.inserted != nil && c.inserted.TenantID == tenantID && c.inserted.UserID == userID && c.inserted.ClientRequestID == reqID {
		return c.inserted, nil
	}
	return nil, nil
}

func TestCreateTodo_ConcurrentDuplicateResolvedByRequery(t *testing.T) {
	repo := &conflictRepo{}
	dto, err := newTestService(repo).CreateTodo(context.Background(), validReq(), UserContext{UserID: "u1"})
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if dto.ID != 10001 {
		t.Fatalf("want existing record id, got %d", dto.ID)
	}
}

func TestCreateTodo_RepoErrors(t *testing.T) {
	t.Run("query error", func(t *testing.T) {
		repo := &fakeRepo{queryErr: errors.New("db down")}
		_, err := newTestService(repo).CreateTodo(context.Background(), validReq(), UserContext{UserID: "u1"})
		bizErr, ok := AsBizError(err)
		if !ok || bizErr.Code != CodeWriteFailed {
			t.Fatalf("want TODO_006, got %v", err)
		}
	})
	t.Run("insert error", func(t *testing.T) {
		repo := &fakeRepo{insertErr: errors.New("db timeout")}
		_, err := newTestService(repo).CreateTodo(context.Background(), validReq(), UserContext{UserID: "u1"})
		bizErr, ok := AsBizError(err)
		if !ok || bizErr.Code != CodeWriteFailed {
			t.Fatalf("want TODO_006, got %v", err)
		}
	})
}

func TestFindByIdempotentKey(t *testing.T) {
	repo := &fakeRepo{}
	svc := newTestService(repo)
	got, err := svc.FindByIdempotentKey(context.Background(), DefaultTenantID, "u1", "nope")
	if err != nil || got != nil {
		t.Fatalf("want nil nil, got %v %v", got, err)
	}
	created, _ := svc.CreateTodo(context.Background(), validReq(), UserContext{UserID: "u1"})
	got, err = svc.FindByIdempotentKey(context.Background(), DefaultTenantID, "u1", validReq().ClientRequestID)
	if err != nil || got == nil || got.ID != created.ID {
		t.Fatalf("want existing dto, got %v %v", got, err)
	}
}

func TestTruncateForLog(t *testing.T) {
	long := strings.Repeat("字", 100)
	got := truncateForLog(long)
	if len([]rune(got)) > LogDescriptionMaxLen+40 || !strings.Contains(got, "truncated") {
		t.Fatalf("unexpected truncate: %s", got)
	}
	if truncateForLog("short") != "short" {
		t.Fatalf("short text should stay unchanged")
	}
}
