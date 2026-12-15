# Code Review Report

> **Change** `20261215-目标_帮助用户记录日常待办事项_核心功能` · **分支/Commit** `task/DEV-d885ee0d-…` / `3534423`（含 `03ffe4a`） · **日期** 2026-12-15 · **审查者** AI
>
> **AI**：等级 **P0 / P1 / P2**；G/S 以 checklist 行内定义为准；Bug 模式以 `bug-pattern-checklist.md` 表头为准（Blocker→P0、Major→P1、Info→P2）。
>
> **技能适用性说明（Java 守卫）**：本次变更**不包含任何 `.java` 文件**。系分文档（`design.md` 假设 A01）明确本仓库为 Go 栈，编码阶段以 Go + HTTP JSON 实现（见 `impl.md`「注意」）。`dtazziboot-java-code-review` 的 Java 守卫要求「无 .java 文件则终止」，但本节点为流水线强制产物节点（必须输出 `cr_report.md` 与 `blocker_count`），故**改造执行**：沿用同一套 Step 1–5 检查维度（REQ / 可读性 A / 可靠性 G / 安全 S / Bug 模式 B-M-I / 自定义 U），对 Go 变更逐文件审查，Java 专属条目（如 `@Override`、Javadoc、`@Transactional`）记为 `N/A(非 Java)`。
>
> **自动化预扫（强制）**：已执行
> `bash /root/.agentix/skills/managed/dtazziboot-java-code-review/references/script/scan-all-rules.sh todo`
> 结果：`=== Step 4 Rule Scan (B/M/I + A/S/G) === Targets: todo  Engine: ripgrep  === No findings. 52/222 rules scanned ===`（退出码 0）。脚本仅扫描 `.java/.xml/.sql`，对 Go 源码天然空结果；本节结论以 LLM 人工复核为准，`todo/migrations/001_init_todo.sql` 已被脚本扫描且无命中。

---

## 1. 审查范围

| 项 | 值 |
|----|-----|
| `.java` 文件数 | 0（Go 源码 11 个、测试 2 个、SQL 1 个、文档 2 个、报告 1 个） |
| 变更行数 | `+1550 / -0`（`git diff --numstat HEAD~2 HEAD`，含文档） |
| 变更范围 | `git show --stat 3534423`（编码实现提交，18 个新增文件） |

| 类/接口 | 路径 | 角色（可选） |
|---------|------|--------------|
| `TodoTask` / `TodoIdempotentRecord` / `TodoStatus` / `DeletedFlag` | `todo/internal/model/todo.go:31-49` | 数据模型与枚举 |
| `AppError` / 结果码常量 | `todo/internal/model/errors.go:6-38` | 统一错误码 |
| `TodoTaskRepository` / `TodoIdempotentRepository` / `Transactor` | `todo/internal/repo/repository.go:17-34` | 仓储与事务抽象 |
| `taskRepo` / `idemRepo` / `sqlTransactor` | `todo/internal/repo/mysql/todo_task_repo.go:17-111` | MySQL 实现 |
| `withTx` / `execContext` / `queryRowContext` | `todo/internal/repo/mysql/tx_context.go:10-34` | 事务上下文透传 |
| `TodoTaskService` / `todoTaskServiceImpl` | `todo/internal/service/service.go:18-21`、`todo/internal/service/todo_task_service.go:15-110` | 业务编排（校验/幂等/事务） |
| `UserIdentity` / `WithUserIdentity` | `todo/internal/service/context.go:8-25` | 登录态上下文 |
| `TodoTaskHandler` | `todo/internal/handler/todo_task_handler.go:26-132` | HTTP 入口 |
| `main` | `todo/cmd/server/main.go:18-56` | 装配与启动 |
| 建表脚本 | `todo/migrations/001_init_todo.sql:1-27` | 表结构/索引 |
| 单测 | `todo/internal/service/todo_task_service_test.go`、`todo/internal/handler/todo_task_handler_test.go` | 回归测试 |

**独立验证（本节点实测）**：
- `PATH=$PATH:/usr/local/go/bin; cd todo && go build ./...` → 退出码 0。
- `go test ./...` → `ok aiwork/todo/internal/handler`、`ok aiwork/todo/internal/service`，退出码 0。
- `go vet ./...` → 无输出，退出码 0。
- `gofmt -l .` → 3 个文件未格式化：`internal/model/errors.go`、`internal/model/todo.go`、`internal/repo/mysql/todo_task_repo.go`。
- 环境无 MySQL 实例，未执行真实端到端写入（与 `impl.md`「未执行」一致）。

---

## 2. 问题计数

| P0 | P1 | P2 |
|----|----|-----|
| 0 | 3 | 5 |

---

## 3. Step 2 — 功能（REQ）

依据 `design.md` §5.1.2 W01 / §5.1.3.1 业务规则 R01–R07 与功能清单 F01–F04。

### REQ-1: F01 新增待办事项（POST /api/todo/task/create，返回 taskId）

| Scenario | 结果 | Spec证据 | 代码证据 | 说明 |
|----------|------|----------|----------|------|
| 成功创建并返回统一结构 `{result:"OK",msg:"SUCCESS",data:{taskId}}` | ✅ | design.md:239-257、280-287 | `todo/internal/handler/todo_task_handler.go:43-51,112-124`；测试 `todo_task_handler_test.go:31-58` | 结构与示例一致 |
| 路由装配 `POST /api/todo/task/create` | ✅ | design.md:164 | `todo/cmd/server/main.go:37-38` | 路由已注册 |
| 未显式限制 HTTP 方法，GET/PUT 亦可进入处理函数 | ⚠️ P1（S8.2） | design.md:239「URI: POST」 | `todo/internal/handler/todo_task_handler.go:54-55`、`main.go:38` | 见 §5 安全表 |

### REQ-2: F02 入参校验 R01/R02/R03/R07

| Scenario | 结果 | Spec证据 | 代码证据 | 说明 |
|----------|------|----------|----------|------|
| R01 名称去首尾空白后非空且 ≤128 字符，否则 TODO_001 | ✅ | design.md:246,327 | `todo_task_service.go:33-36,91-96` | 用 `TrimSpace` + `[]rune` 计数，符合字符口径；测试覆盖 |
| R02 描述 0–1024 字符，否则 TODO_002 | ✅ | design.md:247,328 | `todo_task_service.go:37-39,98-103` | 允许空串 |
| R03 幂等键必填、1–64、`^[A-Za-z0-9_-]+$`，否则 TODO_003 | ✅ | design.md:248,329 | `todo_task_service.go:13,40-42,105-110` | 正则与长度一致（65 字符及以上被拒） |
| R07 请求体 ≤8KB、非法 JSON 返回 TODO_005 | ✅ | design.md:333,343 | `todo_task_handler.go:16-17,65-74` | `LimitReader(n+1)` 正确识别超限；非法 JSON 返 TODO_005 |

### REQ-3: F03 归属当前登录用户 R05/R06

| Scenario | 结果 | Spec证据 | 代码证据 | 说明 |
|----------|------|----------|----------|------|
| R06 无登录身份返回 TODO_004 且不落库 | ✅ | design.md:241,332,338 | `todo_task_handler.go:60-64`、`todo_task_service.go:28-31` | 两层均校验 |
| R05 写入 user_id/tenant_id 取网关透传值，status=0、is_deleted=0 | ✅ | design.md:331,385 | `todo_task_service.go:52-60` | 不接受入参指定 user_id，符合水平权限要求 |
| 登录态来源为请求头直读，服务侧无鉴权中间件 | ⚠️ P1（S8.1） | design.md:381,388-389「全局统一拦截器校验登录态」 | `todo_task_handler.go:96-110`、`main.go:37-50` | 见 §5 安全表 |

### REQ-4: F04 幂等控制 R04

| Scenario | 结果 | Spec证据 | 代码证据 | 说明 |
|----------|------|----------|----------|------|
| 同 (tenant,user,requestId) 已存在返回原 taskId，不新建 | ✅ | design.md:270,330 | `todo_task_service.go:44-47`；测试 `TestCreateTask_IdempotentHit` | 多次提交返回稳定结果 |
| 并发同 requestId：唯一索引冲突后回查返回既有 taskId | ✅ | design.md:339,347 | `todo_task_service.go:61-78,83-89`、`todo_task_repo.go:108-111` | 识别 MySQL 1062；任务与幂等记录同一本地事务 |
| 冲突分支：设计写「逻辑删除本次 task 并返回原 taskId」，实现改为整事务回滚 | ⚠️ P2（规格偏差，等价实现） | design.md:341 | `todo_task_service.go:61-78`、`todo_task_repo.go:95-106` | 同事务回滚已消除脏 task，结果等价；报告记录以便文档对齐 |
| 并发冲突后回查时对方事务尚未提交 → 查不到返回 TODO_005 | ⚠️ P2（边界） | design.md:339 | `todo_task_service.go:83-89` | 客户端带同一 requestId 重试即可收敛，可接受；建议补一次短延时回查或返回「处理中」语义 |

### REQ-5: 表结构与索引一致性

| Scenario | 结果 | Spec证据 | 代码证据 | 说明 |
|----------|------|----------|----------|------|
| `todo_task` 字段/默认值/索引与设计一致（UK `uk_todo_task_user_request`、IDX `idx_todo_task_user_create`） | ✅ | design.md:195-209 | `todo/migrations/001_init_todo.sql:1-15` | 字段顺序、类型、注释齐备；主键名与设计 `pk_todo_task` 表述略有差异（MySQL 主键无命名语义，不构成问题） |
| `todo_idempotent` 字段/UK 与设计一致 | ✅ | design.md:215-225 | `todo/migrations/001_init_todo.sql:17-27` | 一致 |
| 字符集 utf8mb4 + VARCHAR 长度与 `[]rune` 计数口径一致 | ✅ | design.md:198-199 | `todo/migrations/001_init_todo.sql:5-6`、`todo_task_service.go:92,99` | 字符数口径一致，无截断风险 |

### REQ-6: 可监控 / 可灰度 / 可应急

| Scenario | 结果 | Spec证据 | 代码证据 | 说明 |
|----------|------|----------|----------|------|
| 功能开关 `todo.task.create.enabled` 关闭后快速返回 TODO_005 | ✅ | design.md:412 | `main.go:34`、`todo_task_handler.go:56-59`；测试 `TestCreateTaskHandler_FeatureDisabled` | 以环境变量 `TODO_TASK_CREATE_ENABLED` 承载，等价实现 |
| 日志记录 userId/taskId/结果码，不打印完整描述 | ✅ | design.md:393,399 | `todo_task_handler.go:84,88,92` | 未打印 taskDesc |
| 指标（QPS/错误码计数/幂等命中率）未实现 | ⚠️ P2 | design.md:398,405 | 全仓无 metrics 埋点 | 最小闭环可后补，见 §4 观察项 |

---

## 4. Step 3 — 可读性检查

> 非 Java 文件，按通用可读性等价核对；Java 专属规则标 `N/A(非 Java)`。

| 结果 | 说明（违规写 Ax.x 与 `path:行`） |
|------|--------------------------------|
| ⚠️ P2 | `gofmt` 未通过：`todo/internal/model/errors.go:6-13`（常量赋值 `=` 未对齐）、`todo/internal/model/todo.go:23-40`（常量/结构体字段未对齐）、`todo/internal/repo/mysql/todo_task_repo.go:111-112`（文件末尾多余空行）。Go 工程惯例要求提交前 `gofmt -w`。 |
| ✅ | 命名、分层与包边界清晰；接口定义与实现分离（`repo/repository.go`、`service/service.go`），私有实现类型未导出，符合 Go 惯例。 |
| ✅ | 导出类型/函数均有中文注释（`TodoTaskService`、`NewTodoTaskService`、`CreateTask`、`Repository` 接口方法等）。 |
| ✅ | 错误码使用常量 `model.ResultTodo00x`，未硬编码字面量（`errors.go:6-13`）。 |
| ✅ | `createTaskRequest`/`createTaskData`/`apiResponse` 为 handler 私有 DTO，字段语义清晰。 |
| N/A(非 Java) | A5.1 `@Override`、A6.2 switch default、A7 Javadoc 块标记顺序等 Java 专属条目。 |

---

## 5. Step 4 — 可靠性检查

| 域 | 参考 | 结果 | 等级 | 说明（列命中 ID 或「已扫无命中」） |
|----|------|------|------|-------------------------------------|
| 可靠性 | `reliability-checklist.md` G1–G17 | ⚠️ | P1/P2 | 见下方逐条 |
| 安全 | `security-checklist.md` S1–S10 | ⚠️ | P1 | 见下方逐条 |
| Bug 模式 | `bug-pattern-checklist.md` B/M/I（120） | ✅ | — | 预扫：`scan-all-rules.sh todo` → `No findings`（52/222 条，仅覆盖 .java/.xml/.sql）；LLM 人工扫描 Go 源码：无空指针解引用、无资源泄漏（`sql.Tx` 在 `WithinTx` 内 Rollback/Commit）、`LastInsertId` 错误均检查、`errors.As` 目标为指针类型 `&appErr` 正确、无 goroutine/通道、无整数溢出风险（ID 为 int64）。 |

**可靠性逐条（G）**

- **✅ G2 幂等**：写接口带 `requestId` 幂等键，`todo_task` 与 `todo_idempotent` 双唯一索引兜底（`001_init_todo.sql:13,26`），幂等键查询与冲突回查均在 `todo_task_service.go:44-47,76-78`，满足「幂等新老兼容、异常场景防击穿」的基本要求。
- **✅ G3 事务**：`todo_task` 插入与 `todo_idempotent` 插入处于同一本地事务（`todo_task_service.go:61-72`，`todo_task_repo.go:95-106`），事务内无外部 I/O（G3.2 不命中）。
- **✅ G1.1（复核）**：事务外先查幂等表、事务内未加 `FOR UPDATE` 的「先读后写」——由 `uk_todo_task_user_request` / `uk_todo_idempotent_user_request` 唯一约束兜底，冲突走 `ErrDuplicateKey` 回查分支，不构成数据不一致，判定**已缓解，不命中 P0**。
- **⚠️ P2 `todo_task_service.go:83-89`**：并发唯一键冲突后立即回查，若对方事务未提交将返回 `TODO_005`；客户端同 requestId 重试可收敛，但建议补「短退避重查一次」或明确返回可重试语义。
- **✅ G4 SQL 与索引**：全部使用 `?` 占位参数化 SQL（`todo_task_repo.go:28,55,69`），无字符串拼接；查询条件命中 UK 前缀 `(tenant_id, user_id, request_id)`；写入单条无 N+1。
- **✅ G6 资源释放**：`sql.Tx` 在错误分支 `Rollback`、成功分支 `Commit`（`todo_task_repo.go:100-105`）；`tx.Rollback()` 错误以 `_ =` 显式忽略，符合 Go 惯例。`main.go` 未 `defer db.Close()` —— **⚠️ P2** `todo/cmd/server/main.go:21-28`，进程退出前未关闭连接池（可读性/规范化建议，非阻塞）。
- **⚠️ P2 `todo/cmd/server/main.go:21`**：`sql.Open` 为惰性连接，DSN 为空或 DB 不可达时启动阶段不暴露错误，首个请求才返回 `TODO_005`；缺少启动期 `PingContext` 探活与失败快速退出。
- **⚠️ P2 `todo/cmd/server/main.go:44-55`**：无优雅停机（未监听 `SIGTERM/SIGINT` 调用 `server.Shutdown`），滚动发布时在途请求可能被硬中断；同时 `ListenAndServe` 返回 `http.ErrServerClosed` 也会被当作错误记录并 `os.Exit(1)`。
- **✅ G 超时**：`ReadHeaderTimeout=5s`、`ReadTimeout=10s`、`WriteTimeout=10s`（`main.go:47-49`），写路径未设置数据库语句超时，但请求级超时由 server 超时与客户端 context 传递兜底；`todo/task` 写路径无重试（符合设计 342 行「不重试」）。
- **✅ G 边界条件**：`parseIdentity` 拒绝 `userID<=0` 与负 `tenantID`（`todo_task_handler.go:96-110`）；`LimitReader(n+1)` 正确区分超限（`todo_task_handler.go:65-69`）；空 JSON `{}` 走业务校验返回 `TODO_001`，不落库。
- **⚠️ P2 `todo/internal/handler/todo_task_handler.go:126-131`**：`mustMarshal` 吞掉序列化错误返回 `nil`，叠加 `apiResponse.Data` 的 `omitempty`，理论上会静默返回 `{"result":"OK","msg":"SUCCESS"}` 无 `data`（当前仅序列化 `int64` 不会失败，属防御性缺陷）；`writeResponse` 亦忽略 `Encode` 错误（`todo_task_handler.go:123`）。

**安全逐条（S）**

- **⚠️ P1 S8.1 `todo/internal/handler/todo_task_handler.go:96-110` + `todo/cmd/server/main.go:37-50`**：身份完全取自请求头 `X-User-Id` / `X-Tenant-Id`，服务内**无任何鉴权中间件/网关来源校验**。设计 §6.4.2.3（design.md:389）要求「全局统一拦截器校验登录态，白名单不包含 /api/todo/**」。若网关未强制剥离客户端自带的同名头，任意可达调用方可伪造任意 `userId` 创建归属于他人的待办，突破设计 §6.4.2.1 的「仅操作自有数据」水平权限约束。建议：在服务入口增加「仅信任网关来源/签名头」的校验（如校验 `X-Forwarded-For`/内部 token、或部署层面禁止直连），并将 `X-User-Id` 解析收敛到统一中间件。
- **⚠️ P1 S8.2 `todo/internal/handler/todo_task_handler.go:54-55` + `main.go:38`**：路由未校验 HTTP 方法，`POST` 之外的 GET/PUT 也会进入写处理函数。虽 GET 无 body 通常触发 JSON 解析失败，但违反「禁止 GET 执行增删改」红线，应显式 `if r.Method != http.MethodPost { 405 }`（或在 mux 使用 `"POST /api/todo/task/create"` 模式）。
- **✅ S1 SQL 注入**：全部参数化（`todo_task_repo.go:28,55,69`），无 `fmt.Sprintf` 拼 SQL，无动态表名/排序字段。
- **✅ S2 XSS**：仅返回 JSON（`Content-Type: application/json; charset=utf-8`，`todo_task_handler.go:121`），无 HTML 拼接；展示侧转义由前端承担（设计 393 行）。
- **✅ S9.1 密钥**：DSN 来自环境变量 `TODO_MYSQL_DSN`（`main.go:20`），未硬编码；`go.sum` 仅 `go-sql-driver/mysql` 及传递依赖 `edwards25519`（`go.mod:5-7`），无已知恶意依赖。
- **✅ S9.2 日志**：仅记录 `userId`/`taskId`/错误码，未打印 `taskDesc` 与完整 DSN（`todo_task_handler.go:84,88,92`）。
- **N/A**：S3 SSRF / S4 命令执行 / S5 XXE / S6 反序列化（仅 `encoding/json` 到静态 struct，无多态）/ S7 文件上传 / S9.4 随机数。

---

## 6. Step 5 — 自定义扩展检查

| 域 | 参考 | 结果 | 等级 | 说明（列命中 ID 或「未启用自定义规则」） |
|----|------|------|------|------------------------------------------|
| 自定义扩展 | `customized-checklist.md` U* | N/A | — | `N/A(未启用自定义规则)`（清单仅有示例项 U1.1，仓库无团队私有规则配置） |

---

## 7. 结论

- **合并建议**：**修复后合并**（无 P0 阻塞项；建议合并前修复 3 项 P1）。
- **P0**：无。
- **P1**：
  1. `todo/internal/handler/todo_task_handler.go:96-110` + `todo/cmd/server/main.go:37-50` — 身份仅信任请求头且服务内无登录态校验/鉴权拦截，与 design.md:389 不一致（S8.1）。
  2. `todo/internal/handler/todo_task_handler.go:54-55` + `main.go:38` — 未校验 HTTP 方法，GET/PUT 可进入写处理（S8.2）。
  3. `todo/internal/model/errors.go:6-13`、`todo/internal/model/todo.go:23-40`、`todo/internal/repo/mysql/todo_task_repo.go:111-112` — 未通过 `gofmt`，Go 工程格式规范违规（A-风格，影响可维护性）。
- **P2**：并发唯一键冲突后立即回查可能返回 `TODO_005`；设计 341 行「逻辑删除本次 task」实现为整事务回滚（文档待对齐）；`sql.Open` 无启动期 `Ping`；无优雅停机且 `ErrServerClosed` 被记为错误；`mustMarshal` 吞错 + `Encode` 错误忽略；指标埋点未落地。
- **一句话**：功能闭环（F01–F04、R01–R07）实现完整且 `go build`/`go vet`/`go test` 全通过，幂等与事务设计扎实；主要风险是请求头身份信任缺少服务侧校验与方法/格式规范等工程化细节。

---

## 7.1 问题片段（必填）

> **规则**：对 §3–§7 中每个 `❌/⚠️` 问题，提供一段对应代码片段（最少 3 行，建议 5–15 行），并在片段前写清 `等级 + 规则ID + path:line + 问题说明`。片段必须带行号。本变更代码为 Go，片段按原语言给出。

- **P1** `S8.1` `todo/internal/handler/todo_task_handler.go:96-110` — 用户身份直接取自请求头，无服务侧鉴定/网关来源校验，可被伪造 `X-User-Id` 越权创建他人待办。
  片段范围：`todo/internal/handler/todo_task_handler.go:96-110`

```go
L96 | func parseIdentity(r *http.Request) (service.UserIdentity, bool) {
L97 |     userID, err := strconv.ParseInt(strings.TrimSpace(r.Header.Get(headerUserID)), 10, 64)
L98 |     if err != nil || userID <= 0 {
L99 |         return service.UserIdentity{}, false
L100|     }
L101|     tenantID := model.DefaultTenantID
L102|     if raw := strings.TrimSpace(r.Header.Get(headerTenantID)); raw != "" {
L103|         parsed, parseErr := strconv.ParseInt(raw, 10, 64)
L104|         if parseErr != nil || parsed < 0 {
L105|             return service.UserIdentity{}, false
L106|         }
L107|         tenantID = parsed
L108|     }
L109|     return service.UserIdentity{TenantID: tenantID, UserID: userID}, true
L110| }
```

- **P1** `S8.2` `todo/internal/handler/todo_task_handler.go:54-59` — 未校验 HTTP 方法，GET/PUT 可进入写处理函数。
  片段范围：`todo/internal/handler/todo_task_handler.go:53-59`

```go
L53 | // CreateTask 处理 POST /api/todo/task/create。
L54 | func (h *TodoTaskHandler) CreateTask(w http.ResponseWriter, r *http.Request) {
L55 |     ctx := r.Context()
L56 |     if !h.enabled {
L57 |         writeError(w, model.ResultTodo005, "系统内部错误")
L58 |         return
L59 |     }
```

- **P1** `A-格式` `todo/internal/model/errors.go:6-13` — 未 `gofmt`，常量对齐不符合 Go 格式规范（同问题见 `todo/internal/model/todo.go:23-40`、`todo/internal/repo/mysql/todo_task_repo.go:111-112`）。
  片段范围：`todo/internal/model/errors.go:6-13`

```go
L6  | const (
L7  |     ResultOK       = "OK"
L8  |     ResultTodo001  = "TODO_001"
L9  |     ResultTodo002  = "TODO_002"
L10 |     ResultTodo003  = "TODO_003"
L11 |     ResultTodo004  = "TODO_004"
L12 |     ResultTodo005  = "TODO_005"
L13 | )
```

- **P2** `G-边界` `todo/internal/service/todo_task_service.go:83-89` — 并发唯一键冲突后立即回查，可能因对方事务未提交而查不到，返回 `TODO_005`。
  片段范围：`todo/internal/service/todo_task_service.go:82-89`

```go
L82 | // resolveDuplicate 并发同幂等键提交时回查已存在记录，返回首次创建的 taskId。
L83 | func (s *todoTaskServiceImpl) resolveDuplicate(ctx context.Context, identity UserIdentity, requestID string) (CreateTaskResponse, error) {
L84 |     existing, err := s.idemRepo.GetByIdempotentKey(ctx, identity.TenantID, identity.UserID, requestID)
L85 |     if err != nil {
L86 |         return CreateTaskResponse{}, model.NewAppError(model.ResultTodo005, "系统内部错误", err)
L87 |     }
L88 |     return CreateTaskResponse{TaskID: existing.TaskID}, nil
L89 | }
```

- **P2** `G-资源` `todo/cmd/server/main.go:20-25` — `sql.Open` 惰性连接，启动期未 `Ping` 校验 DSN/DB 可达性，故障推迟到首请求暴露。
  片段范围：`todo/cmd/server/main.go:20-28`

```go
L20 | dsn := os.Getenv("TODO_MYSQL_DSN")
L21 | db, err := sql.Open("mysql", dsn)
L22 | if err != nil {
L23 |     logger.Error("open mysql failed", "error", err)
L24 |     os.Exit(1)
L25 | }
L26 | db.SetMaxOpenConns(20)
L27 | db.SetMaxIdleConns(10)
L28 | db.SetConnMaxLifetime(30 * time.Minute)
```

- **P2** `G-可用性` `todo/cmd/server/main.go:52-55` — 无优雅停机；`ErrServerClosed` 被记录为错误并 `os.Exit(1)`。
  片段范围：`todo/cmd/server/main.go:44-55`

```go
L44 | server := &http.Server{
L45 |     Addr:              ":" + port,
L46 |     Handler:           mux,
L47 |     ReadHeaderTimeout: 5 * time.Second,
L48 |     ReadTimeout:       10 * time.Second,
L49 |     WriteTimeout:      10 * time.Second,
L50 | }
L51 | logger.Info("todo server starting", "port", port, "createEnabled", strconv.FormatBool(enabled))
L52 | if err = server.ListenAndServe(); err != nil {
L53 |     logger.Error("server stopped", "error", err)
L54 |     os.Exit(1)
L55 | }
```

- **P2** `B-缺陷` `todo/internal/handler/todo_task_handler.go:120-131` — `mustMarshal` 吞掉序列化错误返回 `nil`，`writeResponse` 忽略 `Encode` 错误。
  片段范围：`todo/internal/handler/todo_task_handler.go:120-131`

```go
L120| func writeResponse(w http.ResponseWriter, payload apiResponse) {
L121|     w.Header().Set("Content-Type", "application/json; charset=utf-8")
L122|     w.WriteHeader(http.StatusOK)
L123|     _ = json.NewEncoder(w).Encode(payload)
L124| }
L125| 
L126| func mustMarshal(data any) json.RawMessage {
L127|     raw, err := json.Marshal(data)
L128|     if err != nil {
L129|         return nil
L130|     }
L131|     return raw
L132| }
```

- **P2** `规格偏差` `todo/internal/service/todo_task_service.go:61-78` — 设计 design.md:341 规定冲突时「逻辑删除本次 task 并返回原 taskId」，实现为整事务回滚（结果等价，需对齐文档）。
  片段范围：`todo/internal/service/todo_task_service.go:61-78`

```go
L61 | err = s.tx.WithinTx(ctx, func(txCtx context.Context) error {
L62 |     if insertErr := s.taskRepo.Insert(txCtx, task); insertErr != nil {
L63 |         return insertErr
L64 |     }
L65 |     record := &model.TodoIdempotentRecord{
L66 |         TenantID:  identity.TenantID,
L67 |         UserID:    identity.UserID,
L68 |         RequestID: req.RequestID,
L69 |         TaskID:    task.ID,
L70 |     }
L71 |     return s.idemRepo.Insert(txCtx, record)
L72 | })
L73 | if err == nil {
L74 |     return CreateTaskResponse{TaskID: task.ID}, nil
L75 | }
L76 | if errors.Is(err, repo.ErrDuplicateKey) {
L77 |     return s.resolveDuplicate(ctx, identity, req.RequestID)
L78 | }
```

---

## 8. 修复任务列表

### P0

- 无 P0 阻塞项。

### P1

- [ ] **P1** `todo/internal/handler/todo_task_handler.go:96-110` — 增加网关来源/登录态校验（统一鉴权中间件或仅信任内部签名头），并校验 `X-User-Id` 不得由客户端直连伪造；与 design.md:389 的登录态拦截约定对齐。
- [ ] **P1** `todo/internal/handler/todo_task_handler.go:54-55` — 显式校验 `r.Method == http.MethodPost`（或在 `main.go:38` 使用 `"POST /api/todo/task/create"` 路由模式），非 POST 返回 405。
- [ ] **P1** `todo/internal/model/errors.go:6-13` — 执行 `gofmt -w` 修复未格式化文件（同时覆盖 `todo/internal/model/todo.go:23-40`、`todo/internal/repo/mysql/todo_task_repo.go:111-112`）。

### P2（可选）

- [ ] **P2** `todo/internal/service/todo_task_service.go:83-89` — 冲突回查未命中时短退避重查一次（或返回可重试语义），避免并发下误报 `TODO_005`。
- [ ] **P2** `todo/cmd/server/main.go:21` — 启动时 `db.PingContext` 校验连接可用性并快速失败，退出前 `defer db.Close()`。
- [ ] **P2** `todo/cmd/server/main.go:52-55` — 增加 `SIGTERM/SIGINT` 优雅停机（`server.Shutdown`），并忽略 `http.ErrServerClosed`。
- [ ] **P2** `todo/internal/handler/todo_task_handler.go:126-131` — `mustMarshal` 改为返回错误由调用方处理，`writeResponse` 记录 `Encode` 失败。
- [ ] **P2** `todo/internal/service/todo_task_service.go:61-78` — 同步 design.md:341 文字描述为「整事务回滚后回查返回原 taskId」（或按原设计实现逻辑删除），消除文档与实现偏差。
- [ ] **P2** `todo/cmd/server/main.go:34` — 补充 design.md:398/405 约定的指标埋点（调用量、错误码计数、幂等命中率）。
