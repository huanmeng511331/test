package todo

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http/httptest"
	"testing"
	"time"
)

// ==================== 测试公共设施（unit-testing 规约：测试数据构造 + 断言工具） ====================

// fakeRepository 假数据访问实现：隔离 MySQL 外部依赖，保证单测离线可运行。
type fakeRepository struct {
	insertCalls int      // Insert 调用次数（副作用验证）
	lastItem    TodoItem // 最近一次插入的记录
	items       []TodoItem
	err         error
}

// Insert 实现 TodoItemRepository 接口；成功时返回 10001 起始的自增 id。
func (f *fakeRepository) Insert(ctx context.Context, item TodoItem) (int64, error) {
	f.insertCalls++
	f.lastItem = item
	if f.err != nil {
		return 0, f.err
	}
	f.items = append(f.items, item)
	return int64(10000 + len(f.items)), nil
}

// fakeService 假业务服务：隔离 Handler 测试对 Service 的依赖。
type fakeService struct {
	calls   int // AddItem 调用次数（副作用验证）
	lastReq AddItemRequest
	result  AddItemResult
	err     error
}

// AddItem 实现 TodoItemService 接口。
func (f *fakeService) AddItem(ctx context.Context, req AddItemRequest) (AddItemResult, error) {
	f.calls++
	f.lastReq = req
	return f.result, f.err
}

// fixedClock 固定时钟：2026-12-15 10:30:00 UTC，保证测试可重复（不依赖系统时间）。
func fixedClock() func() time.Time {
	return func() time.Time {
		return time.Date(2026, 12, 15, 10, 30, 0, 0, time.UTC)
	}
}

// newFixedService 构造使用固定时钟的被测 Service 实现。
func newFixedService(repo TodoItemRepository) *todoItemServiceImpl {
	return &todoItemServiceImpl{repository: repo, now: fixedClock()}
}

// discardLogger 输出丢弃的 logger，避免测试日志噪声。
func discardLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

// apiResponse 统一出参 {code, msg, data} 的测试解析结构。
type apiResponse struct {
	Code string         `json:"code"`
	Msg  string         `json:"msg"`
	Data map[string]any `json:"data"`
}

// decodeAPIResponse 解析响应体为统一出参结构。
func decodeAPIResponse(t *testing.T, w *httptest.ResponseRecorder) apiResponse {
	t.Helper()
	var resp apiResponse
	if err := json.NewDecoder(w.Body).Decode(&resp); err != nil {
		t.Fatalf("decode response failed: %v, body=%q", err, w.Body.String())
	}
	return resp
}

// assertBizError 断言 err 为指定错误码与 HTTP 状态的业务错误。
func assertBizError(t *testing.T, err error, wantCode string, wantStatus int) {
	t.Helper()
	if err == nil {
		t.Fatalf("want BizError %s, got nil", wantCode)
	}
	var bizErr *BizError
	if !errors.As(err, &bizErr) {
		t.Fatalf("want *BizError, got %T: %v", err, err)
	}
	if bizErr.Code != wantCode {
		t.Errorf("bizErr.Code = %q, want %q", bizErr.Code, wantCode)
	}
	if bizErr.Status != wantStatus {
		t.Errorf("bizErr.Status = %d, want %d", bizErr.Status, wantStatus)
	}
}
