# Code Review Report

> **Change** 待办事项-新增待办（F01 / W01） · **分支** `task/DEV-d885ee0d-78e2-11f1-8f3f-75954cb1c56f-8f571d69-991b-4019-bf3f-3dbf3959ea3b` · **Commit** `7061025` · **日期** 2026-12-15 · **审查者** AI
>
> 说明：仓库为 Go 工程（无 `.java` 文件），未满足技能 Step 1 的 Java 守卫条件；按任务产物硬性要求，本次以 Go 等价语义执行同一审查清单（Step 2–5）并输出本报告。

---

## 1. 审查范围

| 项 | 值 |
|----|-----|
| 变更文件数 | 14（Go 源码 7、测试 2、SQL 1、文档 4） |
| 变更行数 | `+859 / -0` |
| `.java` 文件数 | 0（Go 工程） |

| 类/接口（等价） | 路径 | 角色 |
|---------|------|--------------|
| `TodoController` | `todo/internal/todo/controller.go` | HTTP 接入、协议校验、响应封装 |
| `TodoService` / `todoServiceImpl` | `todo/internal/todo/service.go` | 参数校验、身份读取、默认值填充 |
| `TodoRepository` / `mysqlTodoRepository` | `todo/internal/todo/repository.go` | 单条 INSERT 持久化 |
| `IdentityProvider` / `IdentityFromHeaders` | `todo/internal/todo/identity.go` | 网关透传身份解析 |
| 模型/常量/错误码 | `todo/internal/todo/model.go` | DTO、常量、AppError |
| 服务入口 | `todo/cmd/todo/main.go` | DB 连接池、HTTP Server 装配 |
| 建表脚本 | `todo/migrations/V1__create_todo_item.sql` | `todo_item` 表 |

验证证据：`go vet ./...` 通过；`go test ./... -count=1` 通过（`todo-service/internal/todo ok 0.020s`）；`scan-all-rules.sh todo` 输出 `No findings. 52/222 rules scanned`（脚本仅覆盖 Java/XML/SQL，Go 文件由 LLM 补扫）。

---

## 2. 问题计数

| P0 | P1 | P2 |
|----|----|-----|
| 2 | 4 | 5 |

---

## 3. Step 2 — 功能（REQ）

### REQ-F01: 新增待办事项（title + description，返回 id）

| Scenario | 结果 | Spec证据 | 代码证据 | 说明 |
|----------|------|----------|----------|------|
| POST `/api/todo/create`，方法/路由正确 | ✅ | design §5.1.2 W01 "URI: POST /api/todo/create" | `todo/internal/todo/controller.go:47-58` | 路由注册与 405 处理存在 |
| title 去空白后为空 → TODO_001 | ✅ | design §5.1.3.1 R01 | `todo/internal/todo/service.go:33-36`, `model.go:108-110` | 返回错误码与提示一致 |
| title >128 字符 → TODO_002 | ✅ | R02 "长度不超过 128 字符（按 Unicode 字符计数）" | `service.go:37-39`（`utf8.RuneCountInString`） | 按 rune 计数正确 |
| description >1024 → TODO_003 | ✅ | R03 | `service.go:40-43` | 选填空串合法 |
| requestId >64 → TODO_005 | ✅ | R04 | `service.go:44-47` | 一致 |
| Content-Type / JSON 非法 → TODO_004 | ✅ | R05 | `controller.go:63-80` | 一致 |
| 身份缺失 → TODO_006（401） | ✅ | R06、异常场景"HTTP 401" | `controller.go:81-87`, `identity.go:48-62` | 一致 |
| status=0 / is_deleted=0 / 时间由代码写入 | ✅ | R08 | `service.go:49-60` | 一致 |
| 返回体 title/description HTML 转义、时间格式 | ✅ | R09、W01 出参 `gmtCreate` `yyyy-MM-dd HH:mm:ss` | `controller.go:94-101`, `model.go:46` | 与 design 完全一致 |
| 校验失败不写库 | ✅ | R10 | `service.go:29-60`（校验全部先于 `repo.Insert`） | 单测 `service_test.go:91-93` 断言 repo 未调用 |
| 开关关闭 → TODO_503 | ✅ | design §7.3 "关闭时返回明确错误码 TODO_503" | `controller.go:59-62`, `main.go:28,31` | 一致 |
| 表结构字段/索引与 design §5.1.1.1 一致 | ✅ | design 表字段定义 | `todo/migrations/V1__create_todo_item.sql:1-15` | 字段名、长度、默认值、索引名一致 |

---

## 4. Step 3 — 可读性检查

| 结果 | 说明（违规写 Ax.x 与 `path:行`） |
|------|--------------------------------|
| ✅ | A1 命名分层清晰（导出/未导出、错误构造函数风格一致） |
| ✅ | A3 注释：关键类型、函数、常量均有中文注释 |
| ✅ | A5 编码实践：错误显式处理，无空分支；返回错误带上下文 `%w` |
| ⚠️ P2 | 405 场景复用 `CodeInvalidRequest`（TODO_004 定义为"请求格式非法"），语义不匹配：`todo/internal/todo/controller.go:56` |
| ⚠️ P2 | `ErrServiceUnavailable()` 已定义但未被使用（控制器内联构造响应），死代码：`todo/internal/todo/model.go:143`、`controller.go:60` |
| ⚠️ P2 | `writeResponse` 使用 `slog.Default()` 而非注入的 `c.logger`，日志配置不统一：`todo/internal/todo/controller.go:119` |

---

## 5. Step 4 — 可靠性检查

| 域 | 参考 | 结果 | 等级 | 说明（列命中 ID 或「已扫无命中」） |
|----|------|------|------|-------------------------------------|
| 可靠性 | `reliability-checklist.md` G1–G17 | ❌ | P0 | **G9.2** DB 调用（`ExecContext`）未设置任何超时：`main.go:18-39` 未配置 `context.WithTimeout`，设计 §6.1 要求"连接池超时上限 1s"未落地，`service.go:61` 直接透传请求 ctx（无 deadline）。DB 卡死时请求 goroutine 无限阻塞。<br>**G16.1** 核心链路无指标埋点：设计 §6.5/§7.1 要求调用量、成功率、耗时、错误码分维度计数、DB 写入耗时，代码全程无埋点（`controller.go`、`service.go` 无任何 metrics）。 |
| 可靠性（其他） | 同上 | ⚠️ | P1 | **G16.2** 成功请求无日志（request_id/用户标识/接口/耗时/结果码，设计 §6.5），排障不可追溯：`controller.go:54-102` 仅 Warn/Error 打日志，且日志键取 `X-Request-Id` 请求头而非设计入参 `requestId`。<br>**G8.4/可靠** HTTP Server 仅设 `ReadHeaderTimeout`，无 `ReadTimeout/WriteTimeout/IdleTimeout` 与优雅关闭：`main.go:39-44`。<br>**设计 §6.5** 就绪探针未校验 DB 可连：`controller.go:49-51` 固定返回 200。 |
| 安全 | `security-checklist.md` S1–S10 | ⚠️ | P1 | **S1.1/S2.1/S9.1** 通过（SQL `?` 参数化、输出 HTML 转义、DSN 来自环境变量）。<br>**S8.1** 身份完全取自可伪造请求头 `X-Creator-Id`/`X-Tenant-Id`（`identity.go:48-62`、`controller.go:82`），未校验请求确经网关（无可信来源标记/内网校验）；服务若被直连可伪造归属，影响 `tenant_id`/`creator_id` 写入。 |
| Bug 模式 | `bug-pattern-checklist.md` B/M/I（120） | ⚠️ | P2 | 预扫 `scan-all-rules.sh`：No findings（仅覆盖 Java/XML/SQL）。LLM 补扫：JSON 解码未校验尾随数据，`{"title":"a"}garbage` 仍被接受：`controller.go:75-80`。单测 `service_test.go:11-25` fakeRepo 无并发保护，非缺陷但覆盖有限。 |

---

## 6. Step 5 — 自定义扩展检查

| 域 | 参考 | 结果 | 等级 | 说明（列命中 ID 或「未启用自定义规则」） |
|----|------|------|------|------------------------------------------|
| 自定义扩展 | `customized-checklist.md` U* | N/A | — | N/A(未启用自定义规则) |

---

## 7. 结论

- **合并建议**：修复后合并（2 项 P0 需在合并前处理）
- **P0**：
  1. DB 调用缺少超时控制（G9.2，`main.go:18-39`、`service.go:61`），与设计 §6.1"连接池超时上限 1s"不符；
  2. 核心链路指标埋点完全缺失（G16.1，设计 §6.5/§7.1 要求调用量/成功率/耗时/错误码计数）。
- **P1/P2**：成功请求日志与 request_id 关联缺失、就绪探针未校验 DB、HTTP Server 无读写超时与优雅关闭、身份头可伪造；405 错误码语义、未使用错误构造函数、默认 logger、尾随 JSON、Repository 无单测。
- **一句话**：F01 功能与错误码实现与 design 高度一致且单测齐全，但可观测性与超时兜底未落地，存在 DB 卡死拖垮服务与线上不可监控风险。

---

## 7.1 问题片段（必填）

> 本仓库为 Go 工程，以下片段为对应 `.go` 代码（非 Java，按 Go 等价语义审查）。

- **P0** `G9.2` `todo/cmd/todo/main.go:18` — DB 连接与调用无超时，设计 §6.1 要求 1s 上限，DB 慢/卡死会阻塞请求 goroutine。
  片段范围：`todo/cmd/todo/main.go:17-39`

```go
L17|	dsn := os.Getenv("TODO_DB_DSN")
L18|	db, err := sql.Open("mysql", dsn)
L19|	if err != nil {
L20|		logger.Error("open database failed", "error", err)
L21|		os.Exit(1)
L22|	}
...
L39|	server := &http.Server{Addr: addr, Handler: mux, ReadHeaderTimeout: 5 * time.Second}
```

- **P0** `G16.1` `todo/internal/todo/controller.go:89` — 入口与写库前后无任何指标埋点（调用量/耗时/结果码计数），设计 §6.5/§7.1 要求的可监控能力未实现。
  片段范围：`todo/internal/todo/controller.go:89-102`

```go
L89|	result, err := c.service.CreateTodo(ctx, req)
L90|	if err != nil {
L91|		c.writeError(w, r, err)
L92|		return
L93|	}
L94|	data := CreateTodoData{
L95|		ID:          result.ID,
...
L101|	writeResponse(w, http.StatusOK, Response{Code: CodeOK, Msg: MsgSuccess, Data: data})
L102|}
```

- **P1** `G16.2` `todo/internal/todo/controller.go:54` — 成功路径无访问日志/耗时/结果码，且日志关联键取 `X-Request-Id` 头而非设计入参 `requestId`。
  片段范围：`todo/internal/todo/controller.go:54-101`

```go
L54|func (c *TodoController) handleCreate(w http.ResponseWriter, r *http.Request) {
L55|	if r.Method != http.MethodPost {
L56|		writeResponse(w, http.StatusMethodNotAllowed, Response{Code: CodeInvalidRequest, Msg: msgMethodNotAllowed})
...
L99|		GmtCreate:   result.GmtCreate.Format(TimeLayout),
L100|	}
L101|	writeResponse(w, http.StatusOK, Response{Code: CodeOK, Msg: MsgSuccess, Data: data})
```

- **P1** `§6.5` `todo/internal/todo/controller.go:49` — 就绪探针固定 200，未校验 DB 可连，故障实例不会被摘除。
  片段范围：`todo/internal/todo/controller.go:47-52`

```go
L47|func (c *TodoController) Register(mux *http.ServeMux) {
L48|	mux.HandleFunc("/api/todo/create", c.handleCreate)
L49|	mux.HandleFunc("/healthz", func(w http.ResponseWriter, _ *http.Request) {
L50|		w.WriteHeader(http.StatusOK)
L51|	})
L52|}
```

- **P1** `可靠性` `todo/cmd/todo/main.go:39` — Server 缺少 ReadTimeout/WriteTimeout/IdleTimeout 与信号优雅关闭。
  片段范围：`todo/cmd/todo/main.go:39-44`

```go
L39|	server := &http.Server{Addr: addr, Handler: mux, ReadHeaderTimeout: 5 * time.Second}
L40|	logger.Info("todo service starting", "addr", addr)
L41|	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
L42|		logger.Error("service stopped", "error", err)
L43|		os.Exit(1)
L44|	}
```

- **P1** `S8.1` `todo/internal/todo/identity.go:48` — 身份完全取自客户端可控请求头，无可信网关校验。
  片段范围：`todo/internal/todo/identity.go:48-61`

```go
L48|func IdentityFromHeaders(header http.Header) (Identity, error) {
L49|	creatorID := strings.TrimSpace(header.Get(HeaderCreatorID))
L50|	if creatorID == "" || utf8.RuneCountInString(creatorID) > 64 {
L51|		return Identity{}, ErrIdentityMissing()
L52|	}
L53|	tenantID := int64(0)
L54|	if raw := strings.TrimSpace(header.Get(HeaderTenantID)); raw != "" {
...
L60|	}
L61|	return Identity{TenantID: tenantID, CreatorID: creatorID}, nil
```

- **P2** `可读性` `todo/internal/todo/controller.go:56` — 405 复用 TODO_004（定义"请求格式非法"），语义偏差。
  片段范围：`todo/internal/todo/controller.go:55-58`

```go
L55|	if r.Method != http.MethodPost {
L56|		writeResponse(w, http.StatusMethodNotAllowed, Response{Code: CodeInvalidRequest, Msg: msgMethodNotAllowed})
L57|		return
L58|	}
```

- **P2** `可读性` `todo/internal/todo/model.go:143` — `ErrServiceUnavailable()` 已定义但控制器内联构造响应，未使用。
  片段范围：`todo/internal/todo/model.go:142-145`

```go
L142|// ErrServiceUnavailable 功能开关关闭导致服务暂不可用。
L143|func ErrServiceUnavailable() *AppError {
L144|	return &AppError{Code: CodeServiceUnavailable, Msg: msgServiceUnavailable, HTTPStatus: http.StatusServiceUnavailable}
L145|}
```

- **P2** `可读性` `todo/internal/todo/controller.go:119` — 响应写失败使用全局 `slog.Default()`，绕过注入 logger。
  片段范围：`todo/internal/todo/controller.go:115-121`

```go
L115|func writeResponse(w http.ResponseWriter, status int, response Response) {
L116|	w.Header().Set("Content-Type", "application/json; charset=utf-8")
L117|	w.WriteHeader(status)
L118|	if err := json.NewEncoder(w).Encode(response); err != nil {
L119|		slog.Default().Warn("write response failed", "error", err)
L120|	}
L121|}
```

- **P2** `Bug 模式` `todo/internal/todo/controller.go:75` — JSON 解码未拒绝尾随数据，`{"title":"a"}garbage` 被接受。
  片段范围：`todo/internal/todo/controller.go:74-80`

```go
L74|	var req CreateTodoRequest
L75|	decoder := json.NewDecoder(bytes.NewReader(body))
L76|	if err := decoder.Decode(&req); err != nil {
L77|		c.logger.Warn("decode request body failed", "requestId", r.Header.Get("X-Request-Id"), "error", err)
L78|		writeResponse(w, http.StatusBadRequest, Response{Code: CodeInvalidRequest, Msg: msgInvalidRequest})
L79|		return
L80|	}
```

- **P2** `G11.1` `todo/internal/todo/repository.go:29` — `mysqlTodoRepository.Insert` 无单测覆盖（SQL 参数顺序、LastInsertId 失败分支未验证）。
  片段范围：`todo/internal/todo/repository.go:29-51`

```go
L29|func (r *mysqlTodoRepository) Insert(ctx context.Context, item *TodoItem) (int64, error) {
L30|	if item == nil {
L31|		return 0, errors.New("todo item is nil")
L32|	}
L33|	result, err := r.db.ExecContext(ctx, insertTodoItemSQL,
...
L51|	return id, nil
```
---

## 8. 修复任务列表

### P0

- [ ] **P0** `todo/cmd/todo/main.go:18` — 为 DB 调用配置超时（DSN `timeout/readTimeout/writeTimeout` 或请求级 `context.WithTimeout`，上限 1s），对齐设计 §6.1。
- [ ] **P0** `todo/internal/todo/controller.go:89` — 补齐核心链路指标埋点（接口调用量、成功率、耗时、错误码分维度计数、DB 写入耗时），对齐设计 §6.5/§7.1。

### P1

- [ ] **P1** `todo/cmd/todo/main.go:39` — 为 `http.Server` 设置 `ReadTimeout`/`WriteTimeout`/`IdleTimeout`，并监听信号执行 `Shutdown` 优雅关闭。
- [ ] **P1** `todo/internal/todo/controller.go:49` — `/healthz` 增加 DB `PingContext` 校验，失败返回非 200（就绪探针降级）。
- [ ] **P1** `todo/internal/todo/controller.go:54` — 为成功/失败请求补结构化访问日志（`requestId`/用户标识/接口/耗时/结果码），日志关联键统一使用请求入参 `requestId`。
- [ ] **P1** `todo/internal/todo/identity.go:48` — 明确并加固身份来源可信性（网关签名/内网来源校验或由网关剥离客户端同名头），防止 `X-Creator-Id`/`X-Tenant-Id` 伪造。

### P2（可选）

- [ ] **P2** `todo/internal/todo/controller.go:56` — 为 405 增加独立错误码（或复用 `ErrInvalidRequest` 之外的语义），避免与 TODO_004 混淆。
- [ ] **P2** `todo/internal/todo/controller.go:60` — 改用 `ErrServiceUnavailable()` 或删除未使用的构造函数（`model.go:143`）。
- [ ] **P2** `todo/internal/todo/controller.go:75` — 解码后校验 `decoder.More()`/EOF，拒绝尾随 JSON 内容。
- [ ] **P2** `todo/internal/todo/controller.go:119` — `writeResponse` 接收 logger 参数，避免使用 `slog.Default()`。
- [ ] **P2** `todo/internal/todo/repository.go:29` — 为 `Insert` 补充 SQL 执行与错误分支单测。
