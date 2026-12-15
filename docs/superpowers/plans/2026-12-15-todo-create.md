# 待办事项新增功能（最小闭环：仅创建）Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** 为内部用户提供一个仅包含"新增待办事项"（名称 + 描述）最小闭环的 Go HTTP 服务。

**Architecture:** 三层最小结构：`internal/todo` 承载领域模型（Todo）与并发安全的内存 Store；`internal/server` 承载 HTTP 接口（唯一业务端点 `POST /todos`）；根目录 `main.go` 只做装配与启动。零第三方依赖，数据仅存内存、不持久化。

**Tech Stack:** Go 1.21+（标准库 net/http、encoding/json、sync、time、flag、log），测试使用 testing + net/http/httptest。

## Global Constraints

- 仅使用 Go 标准库，禁止引入任何第三方依赖。
- 最小闭环仅实现"新增待办事项"一个业务能力：唯一业务端点为 `POST /todos`；不实现列表 / 更新 / 删除 / 持久化 / 鉴权。
- 待办事项字段：`name`（事项名称，必填，去除首尾空白后不得为空）、`description`（事项描述，可选，允许为空字符串）。
- 目标用户为内部用户：服务面向内网监听，最小闭环不引入认证授权。
- 模块名 `todo`；go.mod 声明 `go 1.21`（若执行环境工具链自动写入更高版本，保留不降）。
- 新增代码仅位于 `internal/todo`、`internal/server` 与根 `main.go`；禁止修改既有 `sort.go` 与 `review_test.go`。
- 测试 / vet 命令限定 `./internal/...`：根包 `review_test.go` 已含 `func main()`，与 `go test` 生成的 main 冲突，属既有问题（与本任务无关，禁止顺手修复；`go build ./...` 不编译 `_test.go` 文件，不受影响）。
- 数据仅保存在内存中，服务重启即清空（最小闭环明确不持久化）。
- 代码注释使用英文（沿用仓库现有约定，如 `sort.go`）；提交信息使用 Conventional Commits（feat / test / docs），并在提交信息末尾空行后追加 `Co-authored-by: AiWork <noreply@aiwork.local>`。
- 环境前置：执行机需安装 Go ≥ 1.21（`go version` 可用）；冒烟步骤可选依赖 `curl`，缺失时按步骤内的降级说明处理。

## 文件结构

| 文件 | 职责 | 动作 |
|------|------|------|
| `go.mod` | 模块定义（module todo） | 新建（Task 1，由 `go mod init` 生成） |
| `internal/todo/todo.go` | Todo 领域模型 + 并发安全内存 Store + `Add` | 新建（Task 1） |
| `internal/todo/todo_test.go` | `Store.Add` 行为测试 | 新建（Task 1） |
| `internal/server/server.go` | `POST /todos` 处理器、JSON 编解码、错误响应 | 新建（Task 2） |
| `internal/server/server_test.go` | HTTP 契约测试（201 / 400 / 405） | 新建（Task 2） |
| `main.go` | 装配 store / server 并启动 HTTP 监听 | 新建（Task 3） |
| `README.md` | 面向内部用户的使用说明 | 重写（Task 3） |
| `sort.go`、`review_test.go` | 既有文件 | 不修改 |

## 验收标准（Definition of Done）

1. `go build ./...` 成功（无输出、退出码 0）。
2. `go test ./internal/...` 全部 PASS。
3. 冒烟验证：`POST /todos` 携带 `{"name":"冒烟测试","description":"验证创建接口"}` 返回 `HTTP 201`，响应 JSON 含 `id`（`todo-000001`）、`name`、`description`、非空 `createdAt`。
4. `name` 缺失或仅空白时返回 `400` 与 `{"error":"name is required"}`。
5. 未实现任何列表 / 更新 / 删除端点（最小闭环约束）。

---

### Task 1: 领域模型与内存存储（internal/todo）

**Files:**
- Create: `go.mod`（由 `go mod init todo` 生成）
- Create: `internal/todo/todo.go`
- Test: `internal/todo/todo_test.go`

**Interfaces:**
- Consumes: 无（首个任务）。
- Produces:
  - `type Todo struct { ID, Name, Description string; CreatedAt time.Time }`，JSON 标签依次为 `id`、`name`、`description`、`createdAt`。
  - `func NewStore() *Store` —— 返回空内存存储。
  - `func (s *Store) Add(name, description string) Todo` —— 创建并存储一条待办，返回赋值了 ID 与创建时间的对象；ID 由 Store 内部自增序号生成，格式 `todo-%06d`（如 `todo-000001`、`todo-000002`）。

- [ ] **Step 1: 写失败测试**

创建 `internal/todo/todo_test.go`，内容如下：

```go
package todo

import (
	"testing"
	"time"
)

func TestStoreAddCreatesTodo(t *testing.T) {
	s := NewStore()

	got := s.Add("写周报", "整理本周进展并同步给团队")

	if got.ID != "todo-000001" {
		t.Errorf("expected ID %q, got %q", "todo-000001", got.ID)
	}
	if got.Name != "写周报" {
		t.Errorf("expected Name %q, got %q", "写周报", got.Name)
	}
	if got.Description != "整理本周进展并同步给团队" {
		t.Errorf("expected Description %q, got %q", "整理本周进展并同步给团队", got.Description)
	}
	if got.CreatedAt.IsZero() {
		t.Error("expected non-zero CreatedAt")
	}
	if elapsed := time.Since(got.CreatedAt); elapsed < 0 || elapsed > time.Minute {
		t.Errorf("CreatedAt should be within the last minute, got %v", elapsed)
	}
}

func TestStoreAddAssignsSequentialIDs(t *testing.T) {
	s := NewStore()

	first := s.Add("买咖啡豆", "")
	second := s.Add("订会议室", "周四下午 2 点")

	if first.ID != "todo-000001" || second.ID != "todo-000002" {
		t.Errorf("expected sequential IDs todo-000001/todo-000002, got %q/%q", first.ID, second.ID)
	}
}

func TestStoreAddEmptyDescriptionAllowed(t *testing.T) {
	s := NewStore()

	got := s.Add("设置日历提醒", "")

	if got.Description != "" {
		t.Errorf("expected empty Description, got %q", got.Description)
	}
}

func TestStoreAddConcurrentHasNoDuplicateIDs(t *testing.T) {
	s := NewStore()

	const n = 50
	ids := make(chan string, n)
	for i := 0; i < n; i++ {
		go func() {
			ids <- s.Add("并发事项", "并发写入测试").ID
		}()
	}

	seen := make(map[string]bool, n)
	for i := 0; i < n; i++ {
		id := <-ids
		if seen[id] {
			t.Fatalf("duplicate ID %q under concurrent Add", id)
		}
		seen[id] = true
	}
}
```

- [ ] **Step 2: 初始化模块（setup）**

Run: `go mod init todo`
Expected: 输出 `go: creating new go.mod: module todo`，退出码 0。生成的 go.mod 中 `go` 版本 ≥ 1.21 即可（更高版本保留不降）。

- [ ] **Step 3: 运行测试确认失败**

Run: `go test ./internal/todo`
Expected: FAIL，编译错误 `undefined: NewStore`（尚未实现）。

- [ ] **Step 4: 写最小实现**

创建 `internal/todo/todo.go`，内容如下：

```go
// Package todo provides the domain model and an in-memory store for
// daily todo items. The minimum closed loop supports creation only:
// a name plus an optional description.
package todo

import (
	"fmt"
	"sync"
	"time"
)

// Todo is a single todo item created by an internal user.
type Todo struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	CreatedAt   time.Time `json:"createdAt"`
}

// Store keeps created todos in memory and is safe for concurrent use.
// The minimum loop only needs creation, so Add is the only mutation.
type Store struct {
	mu    sync.Mutex
	items []Todo
	next  int64
}

// NewStore returns an empty in-memory todo store.
func NewStore() *Store {
	return &Store{}
}

// Add creates a new todo from name and description, stores it, and
// returns the created item with its ID and creation time assigned.
// IDs are sequential and formatted as "todo-%06d".
func (s *Store) Add(name, description string) Todo {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.next++
	item := Todo{
		ID:          fmt.Sprintf("todo-%06d", s.next),
		Name:        name,
		Description: description,
		CreatedAt:   time.Now(),
	}
	s.items = append(s.items, item)

	return item
}
```

- [ ] **Step 5: 运行测试确认通过**

Run: `go test ./internal/todo -v`
Expected: PASS（4 个测试全部通过），末行 `ok  	todo/internal/todo`。

Run: `go vet ./internal/...`
Expected: 无输出，退出码 0。

- [ ] **Step 6: 提交**

```bash
git add go.mod internal/todo/
git commit -m "feat(todo): add Todo model and in-memory store with Add

Co-authored-by: AiWork <noreply@aiwork.local>"
```

---

### Task 2: HTTP 创建接口 POST /todos（internal/server）

**Files:**
- Create: `internal/server/server.go`
- Test: `internal/server/server_test.go`

**Interfaces:**
- Consumes: Task 1 的 `todo.NewStore()`、`(*todo.Store).Add(name, description string) todo.Todo`、`todo.Todo`（含 JSON 标签 id / name / description / createdAt）。
- Produces:
  - `func New(store *todo.Store) *Server` —— 构造绑定存储的服务对象。
  - `func (s *Server) Routes() http.Handler` —— 返回注册了 todo 路由的处理器。
  - HTTP 契约（Task 3 与验收依赖）：
    - `POST /todos`，请求体 `{"name":string,"description":string}`；
    - 成功：`201 Created` + `Content-Type: application/json` + 创建后的 `todo.Todo` JSON；
    - `name` 去空白后为空：`400` + `{"error":"name is required"}`；
    - JSON 解析失败：`400` + `{"error":"invalid JSON body"}`；
    - 非 POST 方法：`405` + `{"error":"method not allowed"}` + 响应头 `Allow: POST`。

- [ ] **Step 1: 写失败测试**

创建 `internal/server/server_test.go`，内容如下：

```go
package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"todo/internal/todo"
)

func newTestHandler() http.Handler {
	return New(todo.NewStore()).Routes()
}

func postJSON(h http.Handler, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPost, "/todos", strings.NewReader(body))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestCreateTodoSuccess(t *testing.T) {
	rec := postJSON(newTestHandler(), `{"name":"写周报","description":"整理本周进展并同步给团队"}`)

	if rec.Code != http.StatusCreated {
		t.Fatalf("expected status %d, got %d", http.StatusCreated, rec.Code)
	}
	if got := rec.Header().Get("Content-Type"); got != "application/json" {
		t.Errorf("expected Content-Type %q, got %q", "application/json", got)
	}

	var got todo.Todo
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("response is not valid JSON: %v", err)
	}
	if got.ID != "todo-000001" {
		t.Errorf("expected ID %q, got %q", "todo-000001", got.ID)
	}
	if got.Name != "写周报" {
		t.Errorf("expected Name %q, got %q", "写周报", got.Name)
	}
	if got.Description != "整理本周进展并同步给团队" {
		t.Errorf("expected Description %q, got %q", "整理本周进展并同步给团队", got.Description)
	}
	if got.CreatedAt.IsZero() {
		t.Error("expected non-zero createdAt")
	}
}

func TestCreateTodoBlankNameReturns400(t *testing.T) {
	rec := postJSON(newTestHandler(), `{"name":"   ","description":"名称仅空格"}`)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d for blank name, got %d", http.StatusBadRequest, rec.Code)
	}
	if body := rec.Body.String(); !strings.Contains(body, "name is required") {
		t.Errorf("expected error message about name, got %q", body)
	}
}

func TestCreateTodoInvalidJSONReturns400(t *testing.T) {
	rec := postJSON(newTestHandler(), `{not json`)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d for invalid JSON, got %d", http.StatusBadRequest, rec.Code)
	}
	if body := rec.Body.String(); !strings.Contains(body, "invalid JSON body") {
		t.Errorf("expected error message about JSON, got %q", body)
	}
}

func TestCreateTodoRejectsNonPost(t *testing.T) {
	h := newTestHandler()
	req := httptest.NewRequest(http.MethodGet, "/todos", nil)
	rec := httptest.NewRecorder()

	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected status %d for GET, got %d", http.StatusMethodNotAllowed, rec.Code)
	}
	if got := rec.Header().Get("Allow"); got != http.MethodPost {
		t.Errorf("expected Allow header %q, got %q", http.MethodPost, got)
	}
}
```

- [ ] **Step 2: 运行测试确认失败**

Run: `go test ./internal/server`
Expected: FAIL，编译错误 `undefined: New`（尚未实现）。

- [ ] **Step 3: 写最小实现**

创建 `internal/server/server.go`，内容如下：

```go
// Package server exposes the HTTP interface of the todo service for
// internal users. The minimum closed loop supports creation only.
package server

import (
	"encoding/json"
	"net/http"
	"strings"

	"todo/internal/todo"
)

// Server serves the todo HTTP API on top of a todo store.
type Server struct {
	store *todo.Store
}

// New returns a Server wired to the given todo store.
func New(store *todo.Store) *Server {
	return &Server{store: store}
}

// Routes returns the HTTP handler with the todo routes registered.
func (s *Server) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/todos", s.handleCreate)
	return mux
}

// createTodoRequest is the JSON body accepted by POST /todos.
type createTodoRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

// errorResponse is the JSON body returned for failed requests.
type errorResponse struct {
	Error string `json:"error"`
}

// handleCreate creates a todo item from a JSON body.
func (s *Server) handleCreate(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		writeJSON(w, http.StatusMethodNotAllowed, errorResponse{Error: "method not allowed"})
		return
	}

	var req createTodoRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, errorResponse{Error: "invalid JSON body"})
		return
	}

	req.Name = strings.TrimSpace(req.Name)
	if req.Name == "" {
		writeJSON(w, http.StatusBadRequest, errorResponse{Error: "name is required"})
		return
	}

	created := s.store.Add(req.Name, strings.TrimSpace(req.Description))
	writeJSON(w, http.StatusCreated, created)
}

// writeJSON responds with the given status and a JSON-encoded body.
func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}
```

- [ ] **Step 4: 运行测试确认通过**

Run: `go test ./internal/... -v`
Expected: PASS（`internal/todo` 4 个 + `internal/server` 4 个测试全部通过）。

Run: `go vet ./internal/...`
Expected: 无输出，退出码 0。

- [ ] **Step 5: 提交**

```bash
git add internal/server/
git commit -m "feat(server): add POST /todos create endpoint

Co-authored-by: AiWork <noreply@aiwork.local>"
```

---

### Task 3: main 装配、README 与冒烟验证

**Files:**
- Create: `main.go`
- Modify: `README.md`（整体重写为服务使用说明）

**Interfaces:**
- Consumes: Task 1 的 `todo.NewStore() *Store`；Task 2 的 `server.New(store *todo.Store) *Server`、`(*Server).Routes() http.Handler`。
- Produces: 可运行服务 `go run . [-addr <地址>]`（默认 `:8080`）；面向内部用户的使用文档 `README.md`。

说明：`go build` 不编译 `_test.go` 文件，因此根目录新增 `func main` 与 `review_test.go` 中的 `func main` 不冲突；不要为此修改 `review_test.go`（见 Global Constraints）。

- [ ] **Step 1: 创建入口 main.go**

创建根目录 `main.go`，内容如下：

```go
package main

import (
	"flag"
	"log"
	"net/http"

	"todo/internal/server"
	"todo/internal/todo"
)

func main() {
	addr := flag.String("addr", ":8080", "HTTP listen address")
	flag.Parse()

	handler := server.New(todo.NewStore()).Routes()

	log.Printf("todo service listening on %s (create todos via POST /todos)", *addr)
	if err := http.ListenAndServe(*addr, handler); err != nil {
		log.Fatalf("server stopped: %v", err)
	}
}
```

- [ ] **Step 2: 构建与测试门禁**

Run: `go build ./...`
Expected: 无输出，退出码 0。

Run: `go test ./internal/...`
Expected: `ok  todo/internal/server` 与 `ok  todo/internal/todo`。

- [ ] **Step 3: 冒烟验证（真实入口路径）**

Run（在仓库根目录执行）:

```bash
go build -o todo-app .
./todo-app -addr 127.0.0.1:18080 > server.log 2>&1 &
SERVER_PID=$!
sleep 1
curl -s -w '\nHTTP %{http_code}\n' -X POST http://127.0.0.1:18080/todos \
  -H 'Content-Type: application/json' \
  -d '{"name":"冒烟测试","description":"验证创建接口"}'
kill $SERVER_PID
rm -f todo-app server.log
```

Expected（`createdAt` 为当前时间）:

```
{"id":"todo-000001","name":"冒烟测试","description":"验证创建接口","createdAt":"2026-12-15T..."}
HTTP 201
```

若执行环境无 `curl`：`[降级说明]` 环境缺少 curl，以 Step 2 的 `go test ./internal/...`（httptest 走同一 `handleCreate` 代码路径）作为等效验证并在交付说明中记录，不安装额外工具、不改用其他绕过手段。

- [ ] **Step 4: 重写 README.md**

将 `README.md` 全文替换为：

````
# Todo Service

帮助内部用户记录日常待办事项。当前为最小闭环，仅支持**新增待办事项**（名称 + 描述）。

## 运行

```bash
go run .              # 默认监听 :8080
go run . -addr :9090  # 自定义监听地址
```

## 新增待办事项

```bash
curl -s -X POST http://localhost:8080/todos \
  -H 'Content-Type: application/json' \
  -d '{"name":"写周报","description":"整理本周进展并同步给团队"}'
```

成功响应 `201 Created`：

```json
{"id":"todo-000001","name":"写周报","description":"整理本周进展并同步给团队","createdAt":"2026-12-15T10:00:00Z"}
```

失败响应 `400 Bad Request`（名称缺失或仅空白、JSON 格式错误）：

```json
{"error":"name is required"}
```

## 字段说明

| 字段 | 必填 | 说明 |
|------|------|------|
| `name` | 是 | 事项名称，去除首尾空白后不得为空 |
| `description` | 否 | 事项描述 |

## 测试

```bash
go test ./internal/...
```

> 说明：数据仅保存在内存中，服务重启后清空；本阶段不提供列表 / 更新 / 删除接口（最小闭环范围）。
> 根目录 `review_test.go` 含 `func main()`，与 `go test` 在根包生成的 main 冲突，属历史遗留问题，因此测试命令限定 `./internal/...`。
````

- [ ] **Step 5: 提交**

```bash
git add main.go README.md
git commit -m "feat(todo): wire HTTP entrypoint and document usage

Co-authored-by: AiWork <noreply@aiwork.local>"
```
