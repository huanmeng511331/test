# Code Review Report

> **Change** `todo-create` · **分支/Commit** `task/DEV-d885ee0d-78e2-11f1-8f3f-75954cb1c56f-7eb56c39-ddae-40c7-ad3d-6a26b295ebcb` / `1502be7` · **日期** `2026-12-15` · **审查者** AI
>
> **AI**：等级 **P0 / P1 / P2**；G/S 以 checklist 行内定义为准；Bug 模式以 `bug-pattern-checklist.md` 表头为准（Blocker→P0、Major→P1、Info→P2）。
>
> **技能适配说明**：本次变更全部为 Go 源文件（`*.go`）+ SQL + Markdown，不含任何 `.java` 文件。按任务产物硬性约束，仍以 `dtazziboot-java-code-review` 的 SDD 流程（Step1 队列 → 自动预扫 → Step2 功能 → Step3 可读性 → Step4 可靠性/安全/Bug 模式 → Step5 自定义 → §8 修复任务列表）完成结构化审查；Step3/Step4 中 Java 专属条款按 Go 等价语义核对或标 `N/A(非 Java)`；Bug 模式脚本预扫已执行（0 命中），脚本未覆盖项由 LLM 逐条核对后给出命中。
>
> **自动化预扫**：`bash references/script/scan-all-rules.sh internal/todo cmd/todo-server migrations` → 目标 3 处，引擎 ripgrep，`=== No findings. 52/222 rules scanned ===`。
>
> **构建/测试验证**：`PATH=$PATH:/usr/local/go/bin go build ./cmd/... ./internal/...` → 通过；`go vet` → 通过；`go test ./internal/...` → 通过（`internal/todo/controller`、`internal/todo/service` 均 ok）。仓库根目录 `go build ./...` 因既有 `sort.go`（无 main）与 `review_test.go`（`package main` 带 `func main()`）冲突而失败，属本次变更之外的既有问题，未改动。

---

## 1. 审查范围

| 项 | 值 |
|----|-----|
| `.java` 文件数 | `0`（全部为 Go 源码；按技能 Java 守卫本应终止，依任务产物硬性约束以 Go 等价语义继续完成结构化审查） |
| 变更行数 | `+1102 / -0`（16 文件，commit `1502be7`） |

| 类/接口（Go 类型） | 路径 | 角色（可选） |
|---------|------|--------------|
| `todoController` / `TodoController` | `internal/todo/controller/todo_controller.go` | HTTP 入口、登录态解析、JSON 编解码 |
| `todoServiceImpl` / `TodoService` | `internal/todo/service/todo_service_impl.go`、`internal/todo/service/service.go` | 业务规则 R01~R06：校验、幂等、冲突回查 |
| `mysqlTodoRepository` / `TodoRepository` | `internal/todo/repository/mysql_repository.go`、`internal/todo/repository/repository.go` | MySQL 数据访问（参数化 SQL） |
| `TodoItem` / `CreateTodoRequest` / `CreateTodoResponse` / `APIResponse` | `internal/todo/model/todo.go` | 数据对象与传输对象 |
| `BizError` / `errcode` 常量 | `internal/todo/errcode/errcode.go` | 错误码 TODO_001~TODO_006 与业务异常 |
| `main` | `cmd/todo-server/main.go` | 服务启动与依赖装配 |
| 建表脚本 | `migrations/todo_item.sql` | `todo_item` 表 DDL |
| 单元测试 | `internal/todo/controller/todo_controller_test.go`、`internal/todo/service/todo_service_impl_test.go` | controller / service 表驱动用例 |
| 文档 | `docs/ARCHITECTURE.md`、`docs/modules/todo/README.md`、`.agents/.../impl.md`、`.agents/.../design.md` | 架构/模块/实现/系分文档 |
| 依赖 | `go.mod`、`go.sum` | 仅 `github.com/go-sql-driver/mysql v1.8.1` |

---

## 2. 问题计数

| P0 | P1 | P2 |
|----|----|-----|
| 0 | 5 | 6 |

---

## 3. Step 2 — 功能（REQ）

### REQ-1: `新增待办事项（名称+描述）` — `design.md` §1.2 / §5.1.2 W01 / F01

| Scenario | 结果 | Spec证据 | 代码证据 | 说明 |
|----------|------|----------|----------|------|
| `POST /api/todo/create` 提交 title + description 创建待办，返回 `{code,msg,data}` | ✅ | design.md §5.1.2 W01 接口定义与出参表 | `internal/todo/controller/todo_controller.go:41-78`；`todo_controller_test.go:59-72` | 路由、入参解码、成功响应 `code=OK`、`data` 含 id/title/description/status/requestId/gmtCreate 均与出参表一致 |
| title 必填，去首尾空白后 1~100 字符；空白返回 TODO_002，超长 TODO_003 | ✅ | design.md §5.1.2 业务规则 R02 | `todo_service_impl.go:52-58`；`todo_service_impl_test.go:106-118` | 使用 `strings.TrimSpace` + `utf8.RuneCountInString`，中文按字符计数正确 |
| description 选填，≤500 字符，缺省空字符串，超长 TODO_004 | ✅ | design.md §5.1.2 业务规则 R03 | `todo_service_impl.go:59-61`；`todo_service_impl_test.go:119-124` | 未传默认为 `""`，落库 `NOT NULL DEFAULT ''` |
| 身份取自登录态，入参覆盖被忽略；缺失返回 TODO_001 | ✅ | design.md §5.1.2 R01/R06、§5.1.3 异常场景 | `todo_controller.go:52-64,81-92`；`todo_service_impl.go:48-50`；`todo_controller_test.go:59-90` | 请求头 `X-User-Id`/`X-Tenant-Id` 解析，`json:"-"` 屏蔽入参；测试含 `tenantId/userId` 注入被忽略断言 |
| 新记录 status 固定 0、create_by 取登录用户、gmt_create/gmt_modified 写入 | ✅ | design.md R06、§5.1.1.1 表结构 | `mysql_repository.go:89-101`；`todo_service_impl.go:84-86` | `NewTodoItem` 统一填充 `StatusTodo/NotDeleted` |
| 非法 JSON 返回 TODO_002；错误码 400/401/500 与错误码表一致 | ✅ | design.md §5.1.2 错误码表 TODO_001~TODO_006 | `errcode.go:7-62`；`todo_controller.go:58-76,104-107`；`todo_controller_test.go:180-202` | 6 个错误码与描述逐一对齐 |
| 方法非 POST 返回 TODO_002 | ⚠️ | design.md §5.1.2 W01 仅定义 POST | `todo_controller.go:47-50`；`todo_controller_test.go:204-213` | 返回 400 TODO_002 而非 405，业务码一致但语义可优化（见 §7.1 P2） |

### REQ-2: `幂等创建（同一租户+同一 requestId 不重复创建）` — `design.md` §1.3 / §5.1.3 R05 / F02

| Scenario | 结果 | Spec证据 | 代码证据 | 说明 |
|----------|------|----------|----------|------|
| requestId 缺省由服务端生成 UUID 并在响应返回 | ✅ | design.md §5.1.2 入参 requestId「缺省时服务端生成并在响应中返回」；R04 | `todo_service_impl.go:63-70,129-137` | UUID v4 格式生成，`crypto/rand` 并置版本位 |
| requestId 传入需 1~64 且仅字母/数字/`-`/`_`，非法 TODO_005 | ✅ | design.md §5.1.2 入参 requestId；R04；错误码 TODO_005 | `todo_service_impl.go:71-73,109-115`；`todo_service_impl_test.go:125-136` | 正则 `^[A-Za-z0-9_-]+$` + 长度判断 |
| 重复 requestId 命中已有记录直接返回首次结果 | ✅ | design.md R05、§5.1.3 时序图「幂等命中」分支 | `todo_service_impl.go:75-82`；`todo_service_impl_test.go:138-142` | 先查后插，命中不写库 |
| 并发同 requestId 唯一键冲突后回查返回已有记录 | ✅ | design.md §5.1.3 并发控制：唯一索引 + 冲突回查 | `mysql_repository.go:74-78`；`todo_service_impl.go:87-99`；`migrations/todo_item.sql:13` | 捕获 MySQL 1062 → `ErrDuplicateKey` → 回查；回查为空返回 TODO_006 |
| 幂等查询失败 / 插入失败 / 生成 requestId 失败均返回 TODO_006 且不落库 | ✅ | design.md §5.1.3 异常场景 | `todo_service_impl.go:66-69,76-79,100-103`；`todo_service_impl_test.go:143-175` | 计数断言 insertCall=0 未误写 |
| 逻辑删除记录占用唯一键时回查被 `is_deleted = 0` 过滤 → 持续 TODO_006 | ⚠️ | design.md §5.1.1.1 `is_deleted`「本期不涉及删除」 | `mysql_repository.go:16-19,74-78`；`migrations/todo_item.sql:13` | 本期不开放删除，属潜在缺陷（见 §7.1 P2） |

### REQ-3: `租户/用户归属记录` — `design.md` §1.2 / §6.4.2.1 / F03

| Scenario | 结果 | Spec证据 | 代码证据 | 说明 |
|----------|------|----------|----------|------|
| tenant_id/create_by 强制取自登录态，不接受入参覆盖 | ✅ | design.md §6.4.2.1「所有写入的 tenant_id/create_by 强制取自登录态，不接受入参覆盖」 | `todo_controller.go:52-64`；`todo_service_impl.go:48-50`；`mysql_repository.go:89-101` | controller 层覆盖 `req.TenantID/UserID`，service 层再校验 `TenantID>0` 与 `UserID` 非空 |
| tenant_id/request_id 唯一索引保证租户内幂等、跨租户互不影响 | ✅ | design.md §5.1.1.1 索引 `uk_todo_item_tenant_req (tenant_id, request_id)` | `migrations/todo_item.sql:13`；`mysql_repository.go:18,40` | 查询与索引前导列一致 |

### REQ-4: `非功能约束落地（入口日志/监控、应急开关、快速失败）` — `design.md` §6.5 / §7.1 / §7.3

| Scenario | 结果 | Spec证据 | 代码证据 | 说明 |
|----------|------|----------|----------|------|
| 入口记录 traceId/tenantId/userId/耗时/结果码；接口维度埋点与数据库依赖埋点 | ❌ | design.md §6.5「日志：入口记录 traceId/tenantId/userId/耗时/结果码」；§7.1 可监控埋点 | `todo_controller.go:66-77`（仅错误分支写日志，无耗时/结果码/traceId 日志，无任何 metrics） | 设计明确要求的可监控能力未落地，仅有异常日志（见 §7.1 P1） |
| 提供功能开关，紧急时关闭 `/api/todo/create` 入口 | ❌ | design.md §7.3 可应急「提供功能开关：紧急情况下可关闭 `/api/todo/create` 入口」 | `todo_controller.go:41-43`、`main.go` 全文（无开关/配置读取） | 无任何开关或降级入口（见 §7.1 P1） |
| 数据库不可用时快速失败并返回 TODO_006 | ✅ | design.md §6.1「数据库不可用时快速失败并返回 TODO_006」 | `todo_service_impl.go:76-79,100-103`；`todo_controller.go:73-74`；`main.go:20` DSN 无长超时 | 请求路径快速失败成立；但缺少应用层超时兜底（见 §7.1 P1） |
| 请求体限流 1MB、不打印请求体 | ✅ | design.md §6.4.3.2「日志中不打印完整请求体」；impl.md L1「请求体限流 1MB」 | `todo_controller.go:22,97`；日志仅打印 tenantId/userId | 使用 `io.LimitReader` 1MB，符合；超限时被截断报 TODO_002（P2 可优化提示） |

---

## 4. Step 3 — 可读性检查

> 无 Java：Step3 A1–A7 的 Java 专属条款标 `N/A(非 Java)`，按 Go 等价规范（`gofmt`/import 分组/命名/注释）核对。

| 结果 | 说明（违规写 Ax.x 与 `path:行`） |
|------|--------------------------------|
| ✅ | A1 源文件格式：全部文件为 gofmt 规范缩进，无行尾空白（与 `go build/vet` 一致通过） |
| ✅ | A2 import 顺序：标准库 → 第三方 → 本仓库 `todo-service/internal/...` 三组，符合 Go 惯例（`main.go:4-16`、`mysql_repository.go:3-13`、`todo_service_impl.go:3-17`、`todo_controller.go:4-16`） |
| ✅ | A3 代码样式：分层 Controller-Service-Repository 清晰，函数长度适中；单函数最深 3 层嵌套（`todo_service_impl.go:47-107` 幂等分支可读） |
| ✅ | A4 命名规范：类型大驼峰、函数/变量小驼峰、常量驼峰式（Go 惯例，非全大写）；无缩写歧义 |
| ✅ | A5 编码实践：错误用 `%w` 包装并保留 `errors.As/Is` 判断；无吞异常；不打印请求体 |
| ⚠️ | A6 特定元素样式：`shutdownWait` 常量声明后从未使用（`cmd/todo-server/main.go:25`），属死代码；`NewTodoItem` 构造函数定义在 `mysql_repository.go:89-101` 而非 `model`/仓储接口侧，职责归属略混（P2） |
| ✅ | A7 注释规范：导出类型/函数均有中文注释，错误码与设计章节对应（`errcode.go:6`、`model/todo.go:6,30`）；无注释掉的死代码 |
| ✅ | 其他：`docs/ARCHITECTURE.md`、`docs/modules/todo/README.md`、`impl.md` 与代码结构一致，无过期描述（`docs/ARCHITECTURE.md:14-30`） |

---

## 5. Step 4 — 可靠性检查

| 域 | 参考 | 结果 | 等级 | 说明（列命中 ID 或「已扫无命中」） |
|----|------|------|------|-------------------------------------|
| 可靠性 | `reliability-checklist.md` G1–G17 | ❌ | P1/P2 | 命中：依赖调用的超时控制缺失（G-超时类，`todo_service_impl.go:75,86`、`mysql_repository.go:40,63` 直接用请求 ctx，无 `context.WithTimeout`）；`http.Server` 仅设 `ReadHeaderTimeout`，缺 `ReadTimeout/WriteTimeout/IdleTimeout`（`main.go:52-56`）→ 慢连接可耗尽资源；无优雅停机（`shutdownWait` 声明未使用、未监听 SIGTERM/SIGINT，`main.go:25,58-61`）；无启动期 DB 探活（`sql.Open` 惰性，`main.go:35`）；并发/幂等由唯一键+冲突回查覆盖（`todo_item.sql:13`、`todo_service_impl.go:87-99`）✅；单条 INSERT 原子性满足「无部分写入」✅；资源释放：仅 `defer db.Close()`，响应体无泄漏（无外部 HTTP 调用）✅ |
| 安全 | `security-checklist.md` S1–S10 | ❌ | P1 | 命中：默认 DSN 硬编码 `root:root` 明文凭据（`cmd/todo-server/main.go:20`）；SQL 全部参数化（`mysql_repository.go:16-22`）无注入 ✅；入参长度/字符集校验与 `json:"-"` 身份屏蔽满足「越权写入其他租户」防护 ✅；日志不打印请求体 ✅；无越权/横向权限面（创建仅写当前登录租户）✅；依赖仅 mysql 驱动 v1.8.1，无新增高特权依赖；注意：服务直接信任 `X-User-Id/X-Tenant-Id` 请求头，依赖网关注入（`design.md` §6.4.1 假设 A03），若被直连则可伪造身份 → 应在部署/网关层保证不可直连（见 §7.1 P1） |
| Bug 模式 | `bug-pattern-checklist.md` B/M/I（120） | ⚠️ | P2 | 预扫 `scan-all-rules.sh`：0 命中（52/222 规则，目标 `internal/todo cmd/todo-server migrations`）；LLM 复核脚本未覆盖项，Go 专属缺陷：① `io.LimitReader` 截断超限请求体导致被截断 JSON 走「格式非法」分支，提示不准确（`todo_controller.go:97-100`）；② `json.Decoder` 未校验尾随多余数据（`todo_controller.go:98`）；③ 逻辑删除占用唯一键导致冲突回查恒为空（`mysql_repository.go:18` vs `todo_service_impl.go:94-97`）；④ `CreateTodo` 中 `req.Description` 未 TrimSpace，与 title 规则不一致（`todo_service_impl.go:59`，设计未要求，仅提示）；⑤ `writeJSON` 忽略 Encode 错误（`todo_controller.go:113`，响应已开始写入，可接受）；⑥ repository 层无单元测试（`internal/todo/repository` 无 `*_test.go`） |

---

## 6. Step 5 — 自定义扩展检查

| 域 | 参考 | 结果 | 等级 | 说明（列命中 ID 或「未启用自定义规则」） |
|----|------|------|------|------------------------------------------|
| 自定义扩展 | `customized-checklist.md` U* | N/A | - | N/A(未启用自定义规则) |

---

## 7. 结论

- **合并建议**：修复后合并
- **P0**：无（创建主链路、校验、幂等、性能/正确性均满足系分，编译/单测/vet 通过）
- **P1**：
  1. 硬编码默认 DSN 含明文凭据 `root:root`（`cmd/todo-server/main.go:20`）— 安全
  2. `http.Server` 缺少 `ReadTimeout/WriteTimeout/IdleTimeout`，存在慢连接占用风险（`cmd/todo-server/main.go:52-56`）— 可靠性
  3. 无优雅停机：`shutdownWait` 声明未使用、未处理 SIGTERM/SIGINT，滚动发布丢失在途请求（`cmd/todo-server/main.go:25,58-61`）— 可靠性
  4. 数据库调用无超时兜底，依赖抖动可拖垮连接池/请求堆积（`todo_service_impl.go:75,86`、`mysql_repository.go:40,63`）— 可靠性
  5. 设计 §6.5/§7.1 入口日志与监控埋点、§7.3 应急功能开关未落地 — 功能/可运维
- **P2**：
  1. 非 POST 返回 400/TODO_002 而非 405（`todo_controller.go:47-50`）
  2. `NewTodoItem` 定义在 `mysql_repository.go:89-101`，职责归属略混
  3. 启动时未 `db.Ping` 探活，配置错误延迟到首个请求才暴露（`cmd/todo-server/main.go:35-43`）
  4. 超限请求体被 `LimitReader` 静默截断，报「请求体格式非法」而非明确超限（`todo_controller.go:97-100`）
  5. 逻辑删除预留语义与唯一键冲突回查不兼容，未来开启删除后会持续 TODO_006（`mysql_repository.go:18`、`todo_service_impl.go:94-97`）
  6. repository 层无单测；服务直接信任身份头需部署层保证不可绕过网关（`main.go`、controller）
- **一句话**：核心创建闭环实现干净、幂等与校验扎实且测试充分，但可运维/安全基线（凭据、HTTP 超时、优雅停机、依赖超时、监控与开关）需补齐后再上线。

---

## 7.1 问题片段（必填）

> 本次变更无 `.java` 文件，按 Go 等价语义给出片段（标题行号为 `path:startLine-endLine`，代码行前 `Lxx|` 标注）。

- **P1** `S-凭据泄露` `cmd/todo-server/main.go:20` — 默认 DSN 硬编码明文数据库凭据，未设置 `DB_DSN` 时会使用 `root:root`，存在凭据泄漏与误连风险。  
  片段范围：`cmd/todo-server/main.go:18-26`

```go
L18|const (
L19|	defaultAddr  = ":8080"
L20|	defaultDSN   = "root:root@tcp(127.0.0.1:3306)/todo?parseTime=true&charset=utf8mb4"
L21|	dialTimeout  = 5 * time.Second
L22|	maxConns     = 20
L23|	maxIdleConns = 10
L24|	connMaxLife  = 30 * time.Minute
L25|	shutdownWait = 10 * time.Second
L26|)
```

- **P1** `G-超时类` `cmd/todo-server/main.go:52-56` — `http.Server` 仅设置 `ReadHeaderTimeout`，缺少 `ReadTimeout/WriteTimeout/IdleTimeout`，慢连接/长请求可长期占用连接。  
  片段范围：`cmd/todo-server/main.go:52-61`

```go
L52|	server := &http.Server{
L53|		Addr:              addr,
L54|		Handler:           mux,
L55|		ReadHeaderTimeout: dialTimeout,
L56|	}
L57|	logger.Info("todo-server starting", "addr", addr)
L58|	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
L59|		logger.Error("http server exited with error", "err", err)
L60|		os.Exit(1)
L61|	}
```

- **P1** `G-优雅停机` `cmd/todo-server/main.go:25` — `shutdownWait` 常量声明后从未使用，未监听 SIGTERM/SIGINT 做 `server.Shutdown`，多实例滚动发布时会直接丢弃在途创建请求。  
  片段范围：`cmd/todo-server/main.go:57-62`

```go
L57|	logger.Info("todo-server starting", "addr", addr)
L58|	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
L59|		logger.Error("http server exited with error", "err", err)
L60|		os.Exit(1)
L61|	}
L62|}
```

- **P1** `G-依赖超时` `internal/todo/service/todo_service_impl.go:75-79` — 数据库查询/插入直接使用请求 `ctx`，无 `context.WithTimeout` 上限；下游 MySQL 抖动时连接与 goroutine 堆积，违背「数据库不可用快速失败」。  
  片段范围：`internal/todo/service/todo_service_impl.go:75-79`

```go
L75|	existing, err := s.repo.FindByTenantAndRequestID(ctx, req.TenantID, requestID)
L76|	if err != nil {
L77|		s.logger.Error("find todo by requestId failed", "tenantId", req.TenantID, "userId", req.UserID, "err", err)
L78|		return nil, errcode.ErrSystemBusy()
L79|	}
```

- **P1** `G-可监控/可应急` `internal/todo/controller/todo_controller.go:66-77` — 入口未记录 traceId/耗时/结果码，无成功路径日志与任何 metrics 埋点，也无应急功能开关；与 design.md §6.5、§7.1、§7.3 要求不符。  
  片段范围：`internal/todo/controller/todo_controller.go:66-78`

```go
L66|	resp, err := c.svc.CreateTodo(r.Context(), req)
L67|	if err != nil {
L68|		var bizErr *errcode.BizError
L69|		if errors.As(err, &bizErr) {
L70|			writeError(w, bizErr)
L71|			return
L72|		}
L73|		c.logger.Error("create todo failed", "tenantId", tenantID, "userId", userID, "err", err)
L74|		writeError(w, errcode.ErrSystemBusy())
L75|		return
L76|	}
L77|	writeJSON(w, http.StatusOK, model.APIResponse{Code: errcode.OK, Msg: msgSuccess, Data: resp})
L78|}
```

- **P2** `A6-死代码/职责` `cmd/todo-server/main.go:25` — `shutdownWait` 声明未使用；`NewTodoItem` 定义在 `mysql_repository.go:89-101`，建议移至 model 或仓储包构造处。  
  片段范围：`internal/todo/repository/mysql_repository.go:88-101`

```go
L88|// NewTodoItem 构造待办记录，统一填充状态与归属字段。
L89|func NewTodoItem(tenantID int64, userID string, requestID string, title string, description string, now time.Time) *model.TodoItem {
L90|	return &model.TodoItem{
L91|		TenantID:    tenantID,
L92|		RequestID:   requestID,
L93|		Title:       title,
L94|		Description: description,
L95|		Status:      model.StatusTodo,
L96|		CreateBy:    userID,
L97|		IsDeleted:   model.NotDeleted,
L98|		GmtCreate:   now,
L99|		GmtModified: now,
L100|	}
L101|}
```

- **P2** `B-边界条件` `internal/todo/controller/todo_controller.go:97-100` — 超长请求体被 `io.LimitReader` 静默截断后按「格式非法」返回 TODO_002，错误提示误导；建议 `http.MaxBytesReader` 或显式 413/超限错误码。  
  片段范围：`internal/todo/controller/todo_controller.go:94-102`

```go
L94|// decodeCreateRequest 解析请求体，屏蔽入参中的身份字段。
L95|func decodeCreateRequest(body io.Reader) (model.CreateTodoRequest, *errcode.BizError) {
L96|	var req model.CreateTodoRequest
L97|	decoder := json.NewDecoder(io.LimitReader(body, maxRequestBodyLen))
L98|	if err := decoder.Decode(&req); err != nil {
L99|		return req, errcode.ErrInvalidParam("请求体格式非法")
L100|	}
L101|	return req, nil
L102|}
```

- **P2** `B-缺陷隐患` `internal/todo/repository/mysql_repository.go:16-19` — 唯一键 `uk_todo_item_tenant_req` 不含 `is_deleted`，而幂等回查过滤 `is_deleted = 0`；未来开启逻辑删除后，同一 requestId 再次提交会命中唯一键冲突但回查恒为空，返回 TODO_006。  
  片段范围：`internal/todo/repository/mysql_repository.go:16-19`

```go
L16|	selectByTenantAndRequestSQL = `SELECT id, tenant_id, request_id, title, description, status, create_by, is_deleted, gmt_create, gmt_modified
L17|		FROM todo_item
L18|		WHERE tenant_id = ? AND request_id = ? AND is_deleted = 0
L19|		LIMIT 1`
```

- **P2** `B-语义` `internal/todo/controller/todo_controller.go:47-50` — 非 POST 请求返回 400/TODO_002 而非 405，HTTP 语义可优化；启动时未 `db.Ping` 探活（`cmd/todo-server/main.go:35-43`）；repository 无单测。

---

## 8. 修复任务列表

> 由 §3–§7 中待修复项汇总；P0 无，P1/P2 排序如下。

### P0

- 无。

### P1

- [ ] **P1** `cmd/todo-server/main.go:20` — 移除默认 DSN 中的明文 `root:root` 凭据，改为强制读取 `DB_DSN` 环境变量（缺失时启动失败）。
- [ ] **P1** `cmd/todo-server/main.go:52-56` — 为 `http.Server` 补充 `ReadTimeout`、`WriteTimeout`、`IdleTimeout`，限制慢连接占用。
- [ ] **P1** `cmd/todo-server/main.go:25,58-61` — 实现 SIGTERM/SIGINT 优雅停机，使用已声明的 `shutdownWait` 调用 `server.Shutdown`，避免滚动发布丢失在途请求。
- [ ] **P1** `internal/todo/service/todo_service_impl.go:75,86` — 为数据库查询/写入增加 `context.WithTimeout` 超时兜底（并在 repository 层透传），超时返回 TODO_006。
- [ ] **P1** `internal/todo/controller/todo_controller.go:66-77` — 按 design.md §6.5/§7.1 补齐入口日志（traceId/tenantId/userId/耗时/结果码）与成功/幂等/失败计数埋点；按 §7.3 增加可关闭 `/api/todo/create` 的应急功能开关。

### P2（可选）

- [ ] **P2** `cmd/todo-server/main.go:35-43` — 启动时执行 `db.PingContext` 探活，配置错误快速失败。
- [ ] **P2** `internal/todo/controller/todo_controller.go:47-50` — 非 POST 请求返回 405 Method Not Allowed（保持 TODO_002 业务码或新增专用码）。
- [ ] **P2** `internal/todo/controller/todo_controller.go:97-100` — 使用 `http.MaxBytesReader` 明确区分请求体超限与 JSON 格式错误，并校验解码后无尾随数据。
- [ ] **P2** `internal/todo/repository/mysql_repository.go:16-19` — 调整唯一键/回查语义（如唯一键包含 `is_deleted` 或回查不过滤删除态），避免未来开启逻辑删除后幂等回查恒失败。
- [ ] **P2** `internal/todo/repository/mysql_repository.go:89-101` — 将 `NewTodoItem` 构造函数移至 `model` 包或职责更清晰的位置，并把 `cmd/todo-server/main.go:25` 未使用的 `shutdownWait` 纳入实现。
- [ ] **P2** `internal/todo/repository/mysql_repository.go` — 为 MySQL 仓储补充单元测试（可通过 sqlmock 或集成测试覆盖 1062 冲突映射与查询空值处理）。
