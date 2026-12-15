package todo

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// traceIDHeader 链路追踪头（网关/调用方透传；缺失时服务端生成）。
const traceIDHeader = "X-Trace-Id"

// traceIDContextKey traceId 的 context 键类型。
type traceIDContextKey struct{}

// respRecorder 访问日志所需的响应记录器：捕获 HTTP 状态码与业务 code。
type respRecorder struct {
	http.ResponseWriter
	status  int
	bizCode string
}

// WriteHeader 记录状态码后透传给底层 ResponseWriter。
func (r *respRecorder) WriteHeader(status int) {
	r.status = status
	r.ResponseWriter.WriteHeader(status)
}

// AccessLog 访问日志中间件（系分 6.5/7.1：用户标识、接口、耗时、结果码 + traceId，中间件方式零侵入）。
// 遵循 6.4.3.2：日志不打印 title/description 正文。
func AccessLog(logger *slog.Logger, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if logger == nil {
			logger = slog.Default()
		}
		start := time.Now()
		traceID := strings.TrimSpace(r.Header.Get(traceIDHeader))
		if traceID == "" {
			traceID = newTraceID()
		}
		recorder := &respRecorder{ResponseWriter: w, status: http.StatusOK}
		ctx := context.WithValue(r.Context(), traceIDContextKey{}, traceID)
		next.ServeHTTP(recorder, r.WithContext(ctx))
		// 结构化字段输出（等价于规约的占位符方式，禁止字符串拼接与 JSON 整体转字符串）。
		logger.Info("http access",
			"trace_id", traceID,
			"user_id", r.Header.Get(creatorIDHeader),
			"method", r.Method,
			"path", r.URL.Path,
			"status", recorder.status,
			"code", recorder.bizCode,
			"duration_ms", float64(time.Since(start))/float64(time.Millisecond),
		)
	})
}

// traceIDFromContext 从请求 context 读取 traceId。
func traceIDFromContext(ctx context.Context) string {
	if traceID, ok := ctx.Value(traceIDContextKey{}).(string); ok {
		return traceID
	}
	return ""
}

// newTraceID 生成 16 字节随机十六进制 traceId；随机源不可用时以纳秒时间戳兜底。
func newTraceID() string {
	var buf [16]byte
	if _, err := rand.Read(buf[:]); err != nil {
		return strconv.FormatInt(time.Now().UnixNano(), 16)
	}
	return hex.EncodeToString(buf[:])
}
