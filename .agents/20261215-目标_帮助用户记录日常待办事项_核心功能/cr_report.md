# Code Review Report

> **Change** `20261215-目标_帮助用户记录日常待办事项_核心功能` · **分支/Commit** `task/DEV-d885ee0d-78e2-11f1-8f3f-75954cb1c56f-807685fb-0958-41fb-9c9c-30e91ba60af8` / `41b6073` · **日期** 2026-12-15 · **审查者** AI
>
> **Java 守卫说明**：本次变更**不含任何 `.java` 文件**（仓库为 Go 技术栈，实现为 `cmd/todoserver/main.go` + `internal/**/*.go`）。按 `dtazziboot-java-code-review` 的 Java 守卫本应终止；因流水线要求产出评审报告，故在标注该守卫命中的前提下，以同等 SDD 维度（功能 REQ / 可读性 / 可靠性 G / 安全 S / Bug 模式 / 自定义扩展）对 Go 变更做等价审查，规则 ID 沿用清单编号。已执行 `scan-all-rules.sh`（作用于 Java 语法特征，对 Go 代码无有效命中，52/222 条规则扫描）、`go vet`（通过）、`go test ./internal/... -count=1`（全部通过）、`gofmt -l internal cmd`（无输出）、`go build ./cmd/...`（通过）。

---

## 1. 审查范围

| 项 | 值 |
|----|-----|
| `.java` 文件数 | 0（Go 文件 10 个） |
| 变更行数 | `+1028 / -0`（16 个文件，commit `41b6073`） |

| 类/接口（Go 类型） | 路径 | 角色（可选） |
|---------|------|--------------|
| `main` | `cmd/todoserver/main.go` | 服务装配、HTTP Server、优雅停机 |
| `AuthInterceptor` / `UserContext` | `internal/common/auth.go` | 登录态拦截与上下文注入（F03） |
| `TodoController` | `internal/todo/controller.go` | 路由、JSON 绑定、统一出参（W01） |
| `TodoService` | `internal/todo/service.go` | 业务规则 R01~R07（S01） |
| `TodoRepository` / `MySQLTodoRepository` | `internal/todo/repository.go` | 参数化 INSERT（S02） |
| `TodoError` / 错误码 | `internal/todo/errors.go` | 错误码约定 |
| `TodoItemEntity` / 请求响应模型 | `internal/todo/model.go` | 实体与契约模型 |
| `todo_item` DDL | `internal/todo/schema/todo_item.sql` | 表结构（5.1.1.1） |
| 测试 | `internal/common/auth_test.go`、`internal/todo/service_test.go`、`internal/todo/controller_test.go` | 单测 |
| 文档/依赖 | `docs/ARCHITECTURE.md`、`docs/modules/todo/README.md`、`go.mod`、`go.sum`、`.agents/.../impl.md` | 非代码，已审阅一致性 |

---

## 2. 问题计数

| P0 | P1 | P2 |
|----|----|----|
| 2 | 3 | 3 |

---

## 3. Step 2 — 功能（REQ）

### REQ-1: `新增待办事项（F01/W01）` — 提交 name/description 后持久化并返回新建 id

| Scenario | 结果 | Spec证据 | 代码证据 | 说明 |
|----------|------|----------|----------|------|
| Given 已登录内部用户，When POST `/api/todo/create` 提交合法 title/description，Then 落库一条 `todo_item` 且返回 `{code:OK,msg:SUCCESS,data:{id}}` | ✅ | design 4.1 W01、5.1.2 响应示例、R06 | `internal/todo/controller.go:38-93`、`service.go:47-96`、`repository.go:30-49`；`controller_test.go:28`、`service_test.go:37` 均通过 | 入参、出参结构、字段绑定一致 |
| Given title 去除首尾空白后为空/纯空白/超 100 字符，Then 返回 TODO_001 且不落库 | ✅ | design R02/R03 | `service.go:59-65`；`service_test.go:84`、`controller_test.go:84` | 按 rune 计数，与 `varchar(100)` 一致 |
| Given description 超 500 字符，Then 返回 TODO_002 | ✅ | design R04 | `service.go:68-70`；`service_test.go:116` | 未传/空串按空串保存 |
| Given 非法 JSON 或字段类型不匹配，Then 返回 TODO_001 且不落库 | ❌ | design 5.1.3.1 异常场景表「请求体非法 JSON 或字段类型不匹配 → 返回 TODO_001，不落库」 | `internal/todo/controller.go:66-77`；实测 `{"title":"x"} GARBAGE` 返回 `code=OK` 且插入 1 行 | Decoder 只 Decode 一次，未校验尾部残留 token，非法 JSON 被接受（P0-1） |
| Given 客户端在 body 中伪造 `creator_id/tenant_id/is_deleted`，Then 被服务端忽略 | ✅ | design R05、6.4.2.1 | `service.go:73-82`、`controller_test.go:112` | 服务端强制覆盖 |
| Given 同一用户重复提交相同内容，Then 各自创建（不去重） | ✅ | design R07、并发控制方案 A | `service_test.go:142` | 符合设计 |

### REQ-2: `登录态与租户隔离（F03）`

| Scenario | 结果 | Spec证据 | 代码证据 | 说明 |
|----------|------|----------|----------|------|
| Given 请求未携带登录身份，Then 拦截器返回 TODO_003，不进入业务 | ✅ | design 6.4.2.3、异常场景表 | `internal/common/auth.go:39-60`、`auth_test.go:10`、`controller_test.go:56` | 业务层亦有二次校验 `service.go:48-51` |
| Given 携带合法 `X-Tenant-Id`，Then 注入上下文并写入 `tenant_id` | ✅ | design 4.1 / 5.1.1.1 | `auth.go:47-57`、`auth_test.go:30` | 非法租户被拒绝 |
| Given 网关未做身份清洗，客户端直接伪造 `X-User-Id/X-Tenant-Id`，Then 应不可绕过 | ⚠️ | design 6.4.2.3「经全局统一登录态拦截器校验」 | `internal/common/auth.go:41-57` | 仅信任明文 Header，无签名/HMAC/会话校验；若服务端口直连即可冒充任意用户与租户（P1-3，见下） |

### REQ-3: `校验与错误码（F02 / 5.1.1.2 错误码表）`

| Scenario | 结果 | Spec证据 | 代码证据 | 说明 |
|----------|------|----------|----------|------|
| 错误码 `TODO_001~TODO_005` 与常量定义一致 | ✅ | design 5.1.1.2 枚举与常量定义 | `internal/todo/errors.go:8-24`、`auth.go:12` | 文案与错误码表一致 |
| 出参 `{code,msg,data}` 成功 `OK/SUCCESS` | ✅ | design 全局约定 | `controller.go:79-93`、`errors.go:10-12` | |
| 方法不匹配 | ⚠️ | design 未定义方法错误码 | `controller.go:39-43` | 复用 TODO_001「请求参数格式错误」且返回 HTTP 200，语义偏弱（P2-3） |

### REQ-4: `非功能要求（6.3 限流 / 6.5 监控日志 / 7.3 应急开关）`

| Scenario | 结果 | Spec证据 | 代码证据 | 说明 |
|----------|------|----------|----------|------|
| 应急开关关闭时返回 TODO_005，且开关支持不重启关闭 | ⚠️ | design R01、7.3「配置中心动态配置，关闭后返回 TODO_005，无需发布回滚」 | `service.go:15-23,54-56`；`cmd/todoserver/main.go:42` 固定注入 `AlwaysEnabledSwitcher{}` | 代码仅有接口与永远开启的默认实现，无动态配置来源，生产无法在不发版情况下关闭（P1-2） |
| 接口层按用户维度限流（约 20 QPS/用户） | ❌ | design 6.3「接口层按用户维度做基础 QPS 限流」 | 全仓无任何限流/令牌桶代码（已检索 `internal/`、`cmd/`），`main.go:45-59` 仅挂载路由 | 未实现（P1-1） |
| 记录 traceId、接口、结果码、耗时的结构化日志与业务埋点 | ❌ | design 6.5、7.1「关键埋点 / 业务埋点 todo_create_total 等」 | `controller.go:79-93` 无访问日志与耗时；全仓无 metrics 埋点（检索 `metric/prometheus` 无命中）；仅 `service.go:86-90` 记录 DB 失败 ERROR 日志 | 成功路径、校验失败、开关拦截均无日志/指标，无法满足告警阈值要求（P1-1） |
| 开关读取异常回退开启，避免误伤主流程 | ✅ | design 7.3「配置读取异常取默认开启」 | `service.go:99-108`（panic recover 回退 true） | 符合 |

---

## 4. Step 3 — 可读性检查

> 非 Java 语言，按 Go 惯例等价核对（`gofmt -l internal cmd` 无输出）。

| 结果 | 说明（违规写 Ax.x 与 `path:行`） |
|------|--------------------------------|
| ✅ | A1 文件格式/编码：UTF-8、无 Tab（gofmt 通过），单文件职责清晰 |
| ✅ | A2 导入分组：标准库/第三方/本模块分组正确，无通配引入，见 `controller.go:3-11` |
| ✅ | A3 样式：行宽、括号、运算符空格符合 gofmt；最长行在 100 字符内 |
| ✅ | A4 命名：导出/非导出命名清晰，常量集中定义（`model.go:5-14`、`errors.go:8-24`），与设计常量一致 |
| ✅ | A5 编码实践：错误全部显式处理或有意忽略并赋值 `_ =`（`controller.go:88,92`），无空 catch 吞异常；`service.go:86-91` 记录日志并封装 cause |
| ✅ | A6 特定元素：无 switch/无 C 风格声明；`main.go:62-65` 仅用 `errors.Is` 判断 `ErrServerClosed` |
| ⚠️ | A7 注释：公共类型/函数均有 Go doc 注释；但 `httpStatusFor` 参数命名 `_` 且永远返回 200，函数表意与实现脱节，易误读（P2-2，`errors.go:66-69`） |

---

## 5. Step 4 — 可靠性检查

| 域 | 参考 | 结果 | 等级 | 说明（列命中 ID 或「已扫无命中」） |
|----|------|------|------|-------------------------------------|
| 可靠性 | `reliability-checklist.md` G1–G17 | ❌ | P0/P1 | **G9.2**（P0）：`cmd/todoserver/main.go:30` `sql.Open` 未配置连接/读超时、未设置连接池上限，DSN 未强制含 `timeout/readTimeout/writeTimeout`，DB 停滞将阻塞请求直至客户端断开（P0-2）。**G16.1/G16.2/G16.3**（P1）：无耗时/调用量指标与访问日志（P1-1）。**G17.1**（P1）：开关无动态配置实现（P1-2）。**G8.1**：`main.go:61-66` ListenAndServe 失败用 `os.Exit(1)` 跳过 defer `db.Close()`（P2-1）。**G11.1/G11.2**：单测覆盖成功/边界/未登录/开关/DB 异常/不去重，✅。G1/G2/G3/G4/G5/G6/G7/G12/G13/G15：N/A（insert-only 无锁无幂等表、无 MQ/缓存/调度/资金/灰度切换）。**G14.2** ✅ 租户取自上下文；**G14.3** `time.Now()` 本地时区写 DATETIME，建议显式 UTC（P2，见 §7.1）。 |
| 安全 | `security-checklist.md` S1–S10 | ⚠️ | P0/P1 | **S1.1** ✅ `repository.go:24-39` 全参数化 `?`，无字符串拼接 SQL；**S2** 出参仅 id，前端负责转义，N/A；**S3/S4/S5/S6** 无外部 URL/命令/XML/多态反序列化，N/A；**S7** 无文件操作，N/A；**S8.1** ⚠️ 鉴权依赖信任网关注入的明文 Header（`auth.go:41-57`），无签名校验，存在越权伪造风险（P1-3）；**S9.1** ✅ 无硬编码凭证，DSN 取自环境变量 `main.go:24`；**S9.2** ✅ 日志打码用户标识、仅打标题长度，不打请求体全文（`service.go:86-90`、`service.go:111-117`）；**S9.3** 传输加密由网关承担（设计 6.4.3），N/A；**S10** 内部系统无 Cookie/CORS 配置，N/A（建议补 CSRF 说明，P2）。 |
| Bug 模式 | `bug-pattern-checklist.md` B/M/I（120） | ✅/⚠️ | P0/P2 | 预扫：`bash references/script/scan-all-rules.sh internal cmd` → `No findings. 52/222 rules scanned`（脚本针对 Java 语法，Go 代码无有效信号）。LLM 复核：**B0xx/B0xx 空指针/资源泄漏/集合遍历** 类无命中，`db` 有 `defer Close()`、`Rows` 未使用、错误均检查；**M0xx 异常/安全** 类：`context` 值使用私有 key ✅；`decodeCreateRequest` 对超长请求体用 `MaxBytesReader` ✅，但对尾部残留数据未校验（已在 REQ-1 记为 P0-1）；**I0xx**：`fmt.Errorf("%w")` 包装保留了 cause ✅。 |

---

## 6. Step 5 — 自定义扩展检查

| 域 | 参考 | 结果 | 等级 | 说明（列命中 ID 或「未启用自定义规则」） |
|----|------|------|------|------------------------------------------|
| 自定义扩展 | `customized-checklist.md` U* | N/A | - | `N/A(未启用自定义规则)`（清单仅含示例项 U1.1） |

---

## 7. 结论

- **合并建议**：修复后合并
- **P0**：
  1. `internal/todo/controller.go:66-77` 请求体解析未拒绝尾部非法数据，违背「非法 JSON 返回 TODO_001 且不落库」。
  2. `cmd/todoserver/main.go:30-39` 数据库调用未设置连接/读写超时与连接池上限，下游停滞会拖死 HTTP 处理。
- **P1/P2**：
  1. 未实现设计 6.3 的接口限流与 6.5/7.1 的日志/指标埋点（P1）。
  2. 应急开关仅注入永远开启的 `AlwaysEnabledSwitcher`，无法不重启关闭（P1）。
  3. 鉴权仅信任明文 `X-User-Id/X-Tenant-Id` Header，缺少可信来源约束（P1）。
  4. `ListenAndServe` 失败分支 `os.Exit` 跳过 `db.Close()`；`httpStatusFor` 恒返 200 的可读性瑕疵；方法不匹配复用 TODO_001（P2）。
- **一句话**：核心「新增待办」链路与 R01~R07 功能规则实现正确、单测齐全，但入口参数校验存在非法 JSON 放行缺口，且超时/限流/可观测/动态开关等非功能项未落地，建议修复 2 个 P0 后合并。

---

## 7.1 问题片段

- **P0** `REQ-1 异常场景表 / controller.go:66-77` — JSON 解码仅处理首个值，尾部垃圾被接受并成功落库（实测：`{"title":"x"} GARBAGE` → `{"code":"OK","msg":"SUCCESS","data":{"id":1}}`，inserts=1）。
  片段范围：`internal/todo/controller.go:66-77`

```go
L66|func decodeCreateRequest(w http.ResponseWriter, r *http.Request) (CreateTodoRequest, error) {
L67|	r.Body = http.MaxBytesReader(w, r.Body, maxRequestBodyBytes)
L68|	decoder := json.NewDecoder(r.Body)
L69|	var req CreateTodoRequest
L70|	if err := decoder.Decode(&req); err != nil {
L71|		if errors.Is(err, io.EOF) {
L72|			return CreateTodoRequest{}, nil
L73|		}
L74|		return CreateTodoRequest{}, err
L75|	}
L76|	return req, nil // 问题：未校验 decoder 之后是否还有残留 token
L77|}
```

- **P0** `G9.2 / cmd/todoserver/main.go:30-39` — `sql.Open` 后未设置 DSN 超时、`Ping` 与连接池参数，DB 阻塞时请求线程无上限等待。
  片段范围：`cmd/todoserver/main.go:24-39`

```go
L24|	dsn := os.Getenv("TODO_DB_DSN")
L25|	if dsn == "" {
L26|		logger.Error("TODO_DB_DSN is required")
L27|		os.Exit(1)
L28|	}
L29|
L30|	db, err := sql.Open("mysql", dsn)
L31|	if err != nil {
L32|		logger.Error("open mysql failed", "error", err)
L33|		os.Exit(1)
L34|	}
L35|	defer func() {
L36|		if closeErr := db.Close(); closeErr != nil {
L37|			logger.Error("close mysql failed", "error", closeErr)
L38|		}
L39|	}()
```

- **P1** `G16.1/G16.2/G14.3 / internal/todo/controller.go:79-93` — 统一响应层未记录接口、结果码、耗时与 traceId，成功/校验失败路径无日志与指标；且时间戳由 `time.Now()`（本地时区）写入 DATETIME，建议显式 UTC。
  片段范围：`internal/todo/controller.go:79-93`

```go
L79|func writeEnvelope(w http.ResponseWriter, bizErr error, data any) {
L80|	w.Header().Set("Content-Type", "application/json; charset=utf-8")
L81|	if bizErr != nil {
L82|		todoErr, ok := AsTodoError(bizErr)
L83|		if !ok {
L84|			todoErr = NewTodoError(CodeCreateFailed, "创建失败，请稍后重试")
L85|			slog.Error("unexpected todo error", "error", bizErr)
L86|		}
L87|		w.WriteHeader(httpStatusFor(todoErr.Code))
L88|		_ = json.NewEncoder(w).Encode(Envelope{Code: todoErr.Code, Msg: todoErr.Message})
L89|		return
L90|	}
L91|	w.WriteHeader(httpStatusFor(CodeOK))
L92|	_ = json.NewEncoder(w).Encode(Envelope{Code: CodeOK, Msg: CodeMsgOK, Data: data})
L93|}
```

- **P1** `G17.1 / cmd/todoserver/main.go:41-43` — 应急开关被固定为永远开启，无配置中心/动态读取实现，无法在不发版的情况下返回 TODO_005。
  片段范围：`cmd/todoserver/main.go:41-43`

```go
L41|	repo := todo.NewMySQLTodoRepository(db)
L42|	svc := todo.NewTodoService(repo, todo.AlwaysEnabledSwitcher{})
L43|	controller := todo.NewTodoController(svc)
```

- **P1** `S8.1 / internal/common/auth.go:41-57` — 身份与租户完全取自客户端可伪造的明文 Header，服务未校验网关签名，若绕过网关即可冒充任意用户/租户。
  片段范围：`internal/common/auth.go:39-59`

```go
L41|		userID := strings.TrimSpace(r.Header.Get("X-User-Id"))
L42|		if userID == "" {
L43|			writeUnauthorized(w)
L44|			return
L45|		}
L46|
L47|		tenantID := int64(0)
L48|		if raw := strings.TrimSpace(r.Header.Get("X-Tenant-Id")); raw != "" {
L49|			parsed, err := strconv.ParseInt(raw, 10, 64)
L50|			if err != nil {
L51|				writeUnauthorized(w)
L52|				return
L53|			}
L54|			tenantID = parsed
L55|		}
```

- **P2** `G8.1 / cmd/todoserver/main.go:61-66` — 监听失败时 `os.Exit(1)` 直接终止，`defer db.Close()` 不会执行（进程退出可回收，但日志/资源释放顺序不规范）。
  片段范围：`cmd/todoserver/main.go:61-66`

```go
L61|	go func() {
L62|		if listenErr := server.ListenAndServe(); listenErr != nil && !errors.Is(listenErr, http.ErrServerClosed) {
L63|			logger.Error("http server stopped unexpectedly", "error", listenErr)
L64|			os.Exit(1)
L65|		}
L66|	}()
```

- **P2** `A7 / internal/todo/errors.go:66-69` — `httpStatusFor` 忽略入参恒返回 200，函数签名具有误导性。
  片段范围：`internal/todo/errors.go:65-69`

```go
L65|// httpStatusFor returns the HTTP status paired with a business code.
L66|// oneapi keeps HTTP 200 for all business envelopes.
L67|func httpStatusFor(_ string) int {
L68|	return http.StatusOK
L69|}
```

- **P2** `REQ-3 / internal/todo/controller.go:39-43` — 非 POST 方法错误复用 TODO_001「请求参数格式错误」，语义不清；建议返回专门的参数/方法错误码或在设计错误码表中补充说明。
  片段范围：`internal/todo/controller.go:38-43`

```go
L38|func (c *TodoController) handleCreate(w http.ResponseWriter, r *http.Request) {
L39|	if r.Method != http.MethodPost {
L40|		w.Header().Set("Allow", http.MethodPost)
L41|		writeEnvelope(w, NewTodoError(CodeParamInvalid, "请求参数格式错误"), nil)
L42|		return
L43|	}
```

---

## 8. 修复任务列表

### P0

- [ ] **P0** `internal/todo/controller.go:66-77` — 校验 `json.Decoder` 解码后无尾部残留 token（`decoder.Decode(&struct{}{})` 须返回 `io.EOF`），否则按非法 JSON 返回 TODO_001 且不落库。
- [ ] **P0** `cmd/todoserver/main.go:30-39` — 为 MySQL 调用设置连接/读写超时（DSN 参数或 `context.WithTimeout` 包裹 `ExecContext`），并配置连接池上限（`SetMaxOpenConns/SetMaxIdleConns/SetConnMaxLifetime`）与启动期 `PingContext`。

### P1

- [ ] **P1** `internal/todo/controller.go:79-93` — 补充接口级结构化日志（接口、结果码、耗时、traceId、打码用户标识）与业务埋点指标（成功/校验失败/开关拦截/DB 异常）。
- [ ] **P1** `cmd/todoserver/main.go:41-43` — 将 `AlwaysEnabledSwitcher` 替换为可从配置中心/环境变量动态读取的 `Switcher` 实现（支持不重启关闭，读取异常回退开启）。
- [ ] **P1** `internal/common/auth.go:41-57` — 为网关身份头增加可信来源校验（签名/HMAC 或仅监听内网并校验来源），防止绕过网关伪造 `X-User-Id/X-Tenant-Id`。
- [ ] **P1** `cmd/todoserver/main.go:45-59` — 按设计 6.3 增加按用户维度的基础限流（如 20 QPS/用户）。

### P2（可选）

- [ ] **P2** `cmd/todoserver/main.go:61-66` — 监听失败路径通过 channel 通知主协程退出，确保 `db.Close()` 等清理逻辑执行。
- [ ] **P2** `internal/todo/errors.go:66-69` — 移除无意义的 `httpStatusFor` 入参或改为按错误码映射，避免误导。
- [ ] **P2** `internal/todo/controller.go:39-43` — 为方法不匹配补充明确错误码/说明，并与设计错误码表保持一致。
- [ ] **P2** `internal/todo/service.go:73-82` — 明确时间戳写入时区（UTC）与 DSN `loc` 配置保持一致，避免跨区展示偏差。
