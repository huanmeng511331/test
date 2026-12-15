package todo

import (
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// newBufferLogger 输出到内存缓冲的 logger，用于断言日志内容。
func newBufferLogger(buf *strings.Builder) *slog.Logger {
	return slog.New(slog.NewTextHandler(buf, nil))
}

// ==================== AccessLog（6.5 访问日志）测试 ====================

func TestAccessLogShouldRecordStatusAndBizCodeWhenRequestHandled(t *testing.T) {
	// Arrange：访问日志须包含 用户标识/接口/耗时/结果码/traceId（系分 6.5）
	var buf strings.Builder
	logger := newBufferLogger(&buf)
	inner := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusBadRequest, CodeTitleInvalid, "事项名称必填且不超过128字符", nil)
	})
	req := httptest.NewRequest(http.MethodPost, "/api/todo/item", nil)
	req.Header.Set(creatorIDHeader, "u10001")
	w := httptest.NewRecorder()

	// Act
	AccessLog(logger, inner).ServeHTTP(w, req)

	// Assert：响应正常透传
	if w.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", w.Code)
	}
	// 日志字段断言
	logOut := buf.String()
	for _, want := range []string{
		"trace_id=", "user_id=u10001", "method=POST", "path=/api/todo/item",
		"status=400", "code=TODO_001", "duration_ms=",
	} {
		if !strings.Contains(logOut, want) {
			t.Errorf("access log should contain %q, got: %s", want, logOut)
		}
	}
}

func TestAccessLogShouldUseIncomingTraceIDWhenHeaderPresent(t *testing.T) {
	// Arrange：网关/调用方透传 traceId 时优先沿用
	var buf strings.Builder
	inner := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	req := httptest.NewRequest(http.MethodPost, "/api/todo/item", nil)
	req.Header.Set(traceIDHeader, "trace-incoming-9")
	w := httptest.NewRecorder()

	// Act
	AccessLog(newBufferLogger(&buf), inner).ServeHTTP(w, req)

	// Assert
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", w.Code)
	}
	if !strings.Contains(buf.String(), "trace_id=trace-incoming-9") {
		t.Errorf("access log should reuse incoming trace id, got: %s", buf.String())
	}
}

func TestAccessLogShouldGenerateTraceIDWhenHeaderMissing(t *testing.T) {
	// Arrange：无透传 traceId 时服务端生成（非空、32 位十六进制）
	var buf strings.Builder
	var innerTraceID string
	inner := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		innerTraceID = traceIDFromContext(r.Context())
		w.WriteHeader(http.StatusOK)
	})
	req := httptest.NewRequest(http.MethodPost, "/api/todo/item", nil)
	w := httptest.NewRecorder()

	// Act
	AccessLog(newBufferLogger(&buf), inner).ServeHTTP(w, req)

	// Assert
	if innerTraceID == "" {
		t.Fatal("inner handler should see generated trace id in context")
	}
	if len(innerTraceID) != 32 {
		t.Errorf("generated trace id length = %d, want 32 (16 bytes hex), got %q", len(innerTraceID), innerTraceID)
	}
}

// ==================== writeJSON 出参行为测试 ====================

func TestWriteJSONShouldOutputEmptyObjectWhenDataNil(t *testing.T) {
	// Arrange：系分 5.0——data 无数据时为空对象
	w := httptest.NewRecorder()

	// Act
	writeJSON(w, http.StatusBadRequest, CodeTitleInvalid, "事项名称必填且不超过128字符", nil)

	// Assert
	if !strings.Contains(w.Body.String(), `"data":{}`) {
		t.Errorf("response body should contain \"data\":{}, got %q", w.Body.String())
	}
}

func TestRespRecorderShouldCaptureStatus(t *testing.T) {
	// Arrange
	recorder := &respRecorder{ResponseWriter: httptest.NewRecorder(), status: http.StatusOK}

	// Act
	recorder.WriteHeader(http.StatusServiceUnavailable)

	// Assert
	if recorder.status != http.StatusServiceUnavailable {
		t.Errorf("recorder.status = %d, want 503", recorder.status)
	}
}
