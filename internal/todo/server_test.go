package todo

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"todoapp/internal/webconsole"
)

// newTestServer 构造完整中间件链的被测服务根 Handler（AccessLog → RequireLogin → Handler）。
func newTestServer(svc TodoItemService, enabled bool) http.Handler {
	h := NewTodoHandler(svc, func() bool { return enabled }, discardLogger())
	return NewServer(h.AddItem, webconsole.Handler(), discardLogger())
}

// ==================== 路由与中间件链（系分 2 集成架构）测试 ====================

func TestServerShouldReturnOKThroughFullChainWhenRequestValid(t *testing.T) {
	// Arrange：完整链路 AccessLog → RequireLogin → TodoHandler
	svc := &fakeService{result: AddItemResult{ID: 10001, GmtCreate: fixedClock()()}}
	server := newTestServer(svc, true)
	req := httptest.NewRequest(http.MethodPost, "/api/todo/item",
		strings.NewReader(`{"title":"整理季度汇报材料","description":"汇总10-12月数据"}`))
	req.Header.Set(creatorIDHeader, "u10001")
	req.Header.Set(traceIDHeader, "trace-full-1")
	w := httptest.NewRecorder()

	// Act
	server.ServeHTTP(w, req)

	// Assert
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200, body=%q", w.Code, w.Body.String())
	}
	resp := decodeAPIResponse(t, w)
	if resp.Code != CodeOK {
		t.Errorf("code = %q, want OK", resp.Code)
	}
	if svc.calls != 1 {
		t.Errorf("service.calls = %d, want 1", svc.calls)
	}
}

func TestServerShouldReturn401WhenAPIRequestWithoutLoginHeader(t *testing.T) {
	// Arrange：系分 6.4.2.3——/api/** 全路径校验登录态
	svc := &fakeService{result: AddItemResult{ID: 10001, GmtCreate: fixedClock()()}}
	server := newTestServer(svc, true)
	req := httptest.NewRequest(http.MethodPost, "/api/todo/item",
		strings.NewReader(`{"title":"整理季度汇报材料","description":""}`))
	w := httptest.NewRecorder()

	// Act
	server.ServeHTTP(w, req)

	// Assert
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401", w.Code)
	}
	resp := decodeAPIResponse(t, w)
	if resp.Code != CodeUnauthorized {
		t.Errorf("code = %q, want %q", resp.Code, CodeUnauthorized)
	}
	if svc.calls != 0 {
		t.Errorf("service.calls = %d, want 0", svc.calls)
	}
}

func TestServerShouldReturn405WhenMethodNotAllowed(t *testing.T) {
	// Arrange：Go 1.22+ 方法路由——非 POST 访问 W01 路径返回 405
	svc := &fakeService{}
	server := newTestServer(svc, true)
	req := httptest.NewRequest(http.MethodGet, "/api/todo/item", nil)
	req.Header.Set(creatorIDHeader, "u10001")
	w := httptest.NewRecorder()

	// Act
	server.ServeHTTP(w, req)

	// Assert
	if w.Code != http.StatusMethodNotAllowed {
		t.Fatalf("status = %d, want 405", w.Code)
	}
}

func TestServerShouldReturn404WhenPathUnknown(t *testing.T) {
	// Arrange：/api/** 全路径先过登录校验（6.4.2.3），登录后未知路径返回 404
	server := newTestServer(&fakeService{}, true)
	req := httptest.NewRequest(http.MethodGet, "/api/not-exist", nil)
	req.Header.Set(creatorIDHeader, "u10001")
	w := httptest.NewRecorder()

	// Act
	server.ServeHTTP(w, req)

	// Assert
	if w.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", w.Code)
	}
}

func TestServerShouldServeConsoleWhenGetRoot(t *testing.T) {
	// Arrange：交互层——Web 控制台“新增待办”表单页
	server := newTestServer(&fakeService{}, true)
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	w := httptest.NewRecorder()

	// Act
	server.ServeHTTP(w, req)

	// Assert
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", w.Code)
	}
	if got := w.Header().Get("Content-Type"); !strings.Contains(got, "text/html") {
		t.Errorf("Content-Type = %q, want text/html", got)
	}
	if !strings.Contains(w.Body.String(), "新增待办事项") {
		t.Errorf("console page should contain 新增待办事项 form, body head: %.120q", w.Body.String())
	}
}

func TestServerShouldHandleRealHTTPRoundTripWhenRequestValid(t *testing.T) {
	// Arrange：真实 TCP 监听 + HTTP 客户端往返（真实网络执行路径，非进程内 Recorder）
	svc := &fakeService{result: AddItemResult{ID: 20001, GmtCreate: fixedClock()()}}
	ts := httptest.NewServer(newTestServer(svc, true))
	defer ts.Close()

	body := `{"title":"整理季度汇报材料","description":"汇总10-12月数据"}`
	req, err := http.NewRequest(http.MethodPost, ts.URL+"/api/todo/item", strings.NewReader(body))
	if err != nil {
		t.Fatalf("build request: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set(creatorIDHeader, "u10001")

	// Act
	resp, err := ts.Client().Do(req)
	if err != nil {
		t.Fatalf("do request: %v", err)
	}
	defer resp.Body.Close()
	var got apiResponse
	if err := json.NewDecoder(resp.Body).Decode(&got); err != nil {
		t.Fatalf("decode response: %v", err)
	}

	// Assert
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", resp.StatusCode)
	}
	if got.Code != CodeOK {
		t.Errorf("code = %q, want OK", got.Code)
	}
	if got.Data["id"] != float64(20001) {
		t.Errorf("data.id = %v, want 20001", got.Data["id"])
	}
	if got.Data["gmt_create"] != "2026-12-15 10:30:00" {
		t.Errorf("data.gmt_create = %v, want 2026-12-15 10:30:00", got.Data["gmt_create"])
	}
	if svc.calls != 1 {
		t.Errorf("service.calls = %d, want 1", svc.calls)
	}
}
