package todo

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// ==================== W01 AddItem（Handler）测试 ====================

// doAddItem 以指定登录头与请求体、经登录中间件（真实调用链）调用被测 Handler，返回响应记录器。
func doAddItem(h http.Handler, creatorID, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPost, "/api/todo/item", strings.NewReader(body))
	if creatorID != "" {
		req.Header.Set(creatorIDHeader, creatorID)
	}
	w := httptest.NewRecorder()
	RequireLogin(h).ServeHTTP(w, req)
	return w
}

func TestAddItemShouldReturnOKWhenRequestValid(t *testing.T) {
	// Arrange
	svc := &fakeService{result: AddItemResult{ID: 10001, GmtCreate: fixedClock()()}}
	h := NewTodoHandler(svc, nil, discardLogger())
	body := `{"title":"  整理季度汇报材料  ","description":"汇总10-12月数据，输出PPT初稿"}`

	// Act
	w := doAddItem(h, "u10001", body)

	// Assert
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d, body=%q", w.Code, http.StatusOK, w.Body.String())
	}
	if got := w.Header().Get("Content-Type"); got != "application/json; charset=utf-8" {
		t.Errorf("Content-Type = %q, want application/json; charset=utf-8", got)
	}
	resp := decodeAPIResponse(t, w)
	if resp.Code != CodeOK {
		t.Errorf("code = %q, want %q", resp.Code, CodeOK)
	}
	if resp.Msg != "SUCCESS" {
		t.Errorf("msg = %q, want SUCCESS", resp.Msg)
	}
	if resp.Data["id"] != float64(10001) {
		t.Errorf("data.id = %v, want 10001", resp.Data["id"])
	}
	if resp.Data["gmt_create"] != "2026-12-15 10:30:00" {
		t.Errorf("data.gmt_create = %v, want 2026-12-15 10:30:00", resp.Data["gmt_create"])
	}
	if svc.calls != 1 {
		t.Errorf("service.calls = %d, want 1", svc.calls)
	}
	// R03：creator 一律取登录态注入
	if svc.lastReq.CreatorID != "u10001" {
		t.Errorf("service req.CreatorID = %q, want u10001（登录态注入）", svc.lastReq.CreatorID)
	}
	// R01：名称去首尾空白后传递
	if svc.lastReq.Title != "整理季度汇报材料" {
		t.Errorf("service req.Title = %q, want %q", svc.lastReq.Title, "整理季度汇报材料")
	}
	if svc.lastReq.Description != "汇总10-12月数据，输出PPT初稿" {
		t.Errorf("service req.Description = %q, want 原样透传", svc.lastReq.Description)
	}
}

func TestAddItemShouldIgnoreCreatorFieldsInBodyWhenRequestContainsThem(t *testing.T) {
	// Arrange：入参携带 creator 类字段一律忽略（R03），防止伪造他人待办
	svc := &fakeService{result: AddItemResult{ID: 10002, GmtCreate: fixedClock()()}}
	h := NewTodoHandler(svc, nil, discardLogger())
	body := `{"title":"买咖啡豆","description":"","creator_id":"u99999","creator":"u88888","userId":"u77777"}`

	// Act
	w := doAddItem(h, "u10001", body)

	// Assert
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d, body=%q", w.Code, http.StatusOK, w.Body.String())
	}
	if svc.lastReq.CreatorID != "u10001" {
		t.Errorf("service req.CreatorID = %q, want u10001（body 中 creator 字段应被忽略）", svc.lastReq.CreatorID)
	}
}

func TestAddItemShouldReturn400AndSkipServiceWhenTitleInvalid(t *testing.T) {
	cases := []struct {
		name  string
		title string
	}{
		{"名称为空", ""},
		{"名称仅空白", "   "},
		{"名称129字符", strings.Repeat("事", 129)},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			// Arrange
			svc := &fakeService{}
			h := NewTodoHandler(svc, nil, discardLogger())
			body := `{"title":"` + c.title + `","description":""}`

			// Act
			w := doAddItem(h, "u10001", body)

			// Assert
			if w.Code != http.StatusBadRequest {
				t.Fatalf("status = %d, want 400", w.Code)
			}
			resp := decodeAPIResponse(t, w)
			if resp.Code != CodeTitleInvalid {
				t.Errorf("code = %q, want %q", resp.Code, CodeTitleInvalid)
			}
			if resp.Msg != "事项名称必填且不超过128字符" {
				t.Errorf("msg = %q, want 事项名称必填且不超过128字符", resp.Msg)
			}
			if len(resp.Data) != 0 {
				t.Errorf("data = %v, want 空对象", resp.Data)
			}
			if svc.calls != 0 {
				t.Errorf("service.calls = %d, want 0（校验失败不落库）", svc.calls)
			}
		})
	}
}

func TestAddItemShouldReturn400WhenDescriptionTooLong(t *testing.T) {
	// Arrange
	svc := &fakeService{}
	h := NewTodoHandler(svc, nil, discardLogger())
	body := `{"title":"写周报","description":"` + strings.Repeat("描", 2049) + `"}`

	// Act
	w := doAddItem(h, "u10001", body)

	// Assert
	if w.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", w.Code)
	}
	resp := decodeAPIResponse(t, w)
	if resp.Code != CodeDescTooLong {
		t.Errorf("code = %q, want %q", resp.Code, CodeDescTooLong)
	}
	if svc.calls != 0 {
		t.Errorf("service.calls = %d, want 0（校验失败不落库）", svc.calls)
	}
}

func TestAddItemShouldReturn400WhenBodyMalformed(t *testing.T) {
	// Arrange
	svc := &fakeService{}
	h := NewTodoHandler(svc, nil, discardLogger())

	// Act
	w := doAddItem(h, "u10001", `{"title":"bad json`)

	// Assert
	if w.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", w.Code)
	}
	resp := decodeAPIResponse(t, w)
	if resp.Code != CodeBadRequest {
		t.Errorf("code = %q, want %q", resp.Code, CodeBadRequest)
	}
	if svc.calls != 0 {
		t.Errorf("service.calls = %d, want 0", svc.calls)
	}
}

func TestAddItemShouldReturn400WhenBodyExceeds64KB(t *testing.T) {
	// Arrange：title 字符串本身超过 64KB，解码必然触发 MaxBytesReader
	svc := &fakeService{}
	h := NewTodoHandler(svc, nil, discardLogger())
	body := `{"title":"` + strings.Repeat("a", 70*1024) + `"}`

	// Act
	w := doAddItem(h, "u10001", body)

	// Assert
	if w.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400（参数类错误）", w.Code)
	}
	resp := decodeAPIResponse(t, w)
	if resp.Code != CodeBadRequest {
		t.Errorf("code = %q, want %q", resp.Code, CodeBadRequest)
	}
	if resp.Msg != "请求体超过64KB上限" {
		t.Errorf("msg = %q, want 请求体超过64KB上限", resp.Msg)
	}
	if svc.calls != 0 {
		t.Errorf("service.calls = %d, want 0", svc.calls)
	}
}

func TestAddItemShouldReturn503WhenCreateSwitchOff(t *testing.T) {
	// Arrange：系分 7.3 todo.create.enabled 关闭 → 系统维护中
	svc := &fakeService{}
	h := NewTodoHandler(svc, func() bool { return false }, discardLogger())

	// Act
	w := doAddItem(h, "u10001", `{"title":"写周报","description":""}`)

	// Assert
	if w.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want 503", w.Code)
	}
	resp := decodeAPIResponse(t, w)
	if resp.Code != CodeMaintenance {
		t.Errorf("code = %q, want %q", resp.Code, CodeMaintenance)
	}
	if resp.Msg != "系统维护中" {
		t.Errorf("msg = %q, want 系统维护中", resp.Msg)
	}
	if svc.calls != 0 {
		t.Errorf("service.calls = %d, want 0（开关关闭不落库）", svc.calls)
	}
}

func TestAddItemShouldReturn500WhenServiceFails(t *testing.T) {
	// Arrange：非业务错误（如 DB 异常）→ TODO_999
	svc := &fakeService{err: errors.New("dial tcp 127.0.0.1:3306: connection refused")}
	h := NewTodoHandler(svc, nil, discardLogger())

	// Act
	w := doAddItem(h, "u10001", `{"title":"写周报","description":""}`)

	// Assert
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500", w.Code)
	}
	resp := decodeAPIResponse(t, w)
	if resp.Code != CodeInternalError {
		t.Errorf("code = %q, want %q", resp.Code, CodeInternalError)
	}
	if len(resp.Data) != 0 {
		t.Errorf("data = %v, want 空对象", resp.Data)
	}
}

func TestAddItemShouldPassThroughBizErrorWhenServiceReturnsBizError(t *testing.T) {
	// Arrange
	svc := &fakeService{err: errUnauthorized()}
	h := NewTodoHandler(svc, nil, discardLogger())

	// Act
	w := doAddItem(h, "u10001", `{"title":"写周报","description":""}`)

	// Assert
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401", w.Code)
	}
	resp := decodeAPIResponse(t, w)
	if resp.Code != CodeUnauthorized {
		t.Errorf("code = %q, want %q", resp.Code, CodeUnauthorized)
	}
}

func TestAddItemShouldReturnUnauthorizedWhenCreatorIDMissingInContext(t *testing.T) {
	// Arrange：防御分支——不经过登录中间件直接调用 Handler（ctx 无登录用户标识）
	svc := &fakeService{}
	h := NewTodoHandler(svc, nil, discardLogger())
	req := httptest.NewRequest(http.MethodPost, "/api/todo/item", strings.NewReader(`{"title":"写周报","description":""}`))
	w := httptest.NewRecorder()

	// Act（直连 Handler，不走 RequireLogin）
	h.ServeHTTP(w, req)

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

func TestAddItemShouldLogErrorWithTraceIdAndTitleLenWithoutDescription(t *testing.T) {
	// Arrange：校验 6.4.3.2——ERROR 日志含 traceId 与 title 长度，不打印 description 正文
	var buf strings.Builder
	logger := newBufferLogger(&buf)
	svc := &fakeService{err: errors.New("insert todo_item: context deadline exceeded")}
	h := NewTodoHandler(svc, nil, logger)
	body := `{"title":"写周报","description":"绝密描述内容不应出现在日志中"}`

	req := httptest.NewRequest(http.MethodPost, "/api/todo/item", strings.NewReader(body))
	req.Header.Set(creatorIDHeader, "u10001")
	req.Header.Set(traceIDHeader, "trace-abc-123")
	w := httptest.NewRecorder()

	// Act（经 AccessLog + 登录中间件，还原真实调用链；traceId 由 AccessLog 注入 ctx）
	AccessLog(discardLogger(), RequireLogin(h)).ServeHTTP(w, req)

	// Assert
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500", w.Code)
	}
	logOut := buf.String()
	if !strings.Contains(logOut, "trace_id=trace-abc-123") {
		t.Errorf("log should contain trace_id=trace-abc-123, got: %s", logOut)
	}
	if !strings.Contains(logOut, "title_len=3") {
		t.Errorf("log should contain title_len=3（“写周报”3个字符）, got: %s", logOut)
	}
	if strings.Contains(logOut, "绝密描述内容不应出现在日志中") {
		t.Errorf("log should NOT contain description content (6.4.3.2), got: %s", logOut)
	}
}

func TestCreateEnabledShouldFollowEnvVariable(t *testing.T) {
	// Arrange：系分 7.3 开关秒级生效（每次实时读取环境变量）
	cases := []struct {
		name     string
		envValue string
		want     bool
	}{
		{"未配置视为开启", "", true},
		{"配置true", "true", true},
		{"配置1", "1", true},
		{"配置false", "false", false},
		{"配置0", "0", false},
		{"配置非法值视为关闭", "abc", false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Setenv(createEnabledEnv, c.envValue)

			// Act
			got := CreateEnabled()

			// Assert
			if got != c.want {
				t.Errorf("CreateEnabled() = %v, want %v（env=%q）", got, c.want, c.envValue)
			}
		})
	}
}
