# Code Review Report

> **Change** `20261215-目标_帮助用户记录日常待办事项_核心功能` · **分支** `task/DEV-d885ee0d-78e2-11f1-8f3f-75954cb1c56f-74d4a732-bd16-48cc-bf39-fad7e9b6f056` · **Commit** `bc15a7a` · **日期** 2026-12-15 · **审查者** AI
>
> **技能**：`dtazziboot-java-code-review`（SDD 模式）
>
> **语言守卫说明**：本次变更依据系分假设 A01 采用 Go 实现，仓库内 **0 个 `.java` 文件**，按技能 Java 守卫本应终止；因任务明确要求产出评审结论，故按同一套 checklist（功能 REQ / 可读性 A / 可靠性 G / 安全 S / Bug 模式 B-M-I / 自定义 U）对 Go 代码做等价审查，Java 专有规则（A1.1/A2.x/A5.1/A6.x/A7.x 等）标 `N/A`，端口级问题以 Go 语义对应判定。检查项 ID 保持原编号，便于后续核销。

---

## 1. 审查范围

| 项 | 值 |
|----|-----|
| `.java` 文件数 | 0（Go 实现，见上方守卫说明） |
| 变更文件数 | 15（`+1011` 行，`git diff HEAD~1`） |
| 审查队列（已审 15/15，跳过 0） | 见下 |

**执行队列（Step 1）**

| # | 文件 | 角色 | 状态 |
|---|------|------|------|
| 1 | `.agents/20261215-目标_帮助用户记录日常待办事项_核心功能/design.md` | 系分规格（REQ 来源） | ✅ 已审 |
| 2 | `.agents/20261215-目标_帮助用户记录日常待办事项_核心功能/impl.md` | 实现报告（核对口径） | ✅ 已审 |
| 3 | `todo/model.go` | 实体/入出参/常量 | ✅ 已审有问题 |
| 4 | `todo/errors.go` | 错误码/业务异常 | ✅ 已审有问题 |
| 5 | `todo/repository.go` | 持久化接口（S03/S04） | ✅ 已审有问题 |
| 6 | `todo/mysql_repository.go` | MySQL 仓储实现 | ✅ 已审有问题 |
| 7 | `todo/service.go` | 业务编排 S01/S02 | ✅ 已审有问题 |
| 8 | `todo/handler.go` | HTTP 入口 W01 | ✅ 已审有问题 |
| 9 | `cmd/todo-server/main.go` | 进程启动/依赖装配 | ✅ 已审有问题 |
| 10 | `sql/biz_todo_item.sql` | 建表 DDL | ✅ 已审 |
| 11 | `todo/service_test.go` | 服务层单测 | ✅ 已审有问题 |
| 12 | `todo/handler_test.go` | Handler 层单测 | ✅ 已审有问题 |
| 13 | `docs/ARCHITECTURE.md` | 架构文档 | ✅ 已审有问题 |
| 14 | `docs/modules/todo/README.md` | 模块文档 | ✅ 已审 |
| 15 | `go.mod` / `go.sum` | 依赖声明 | ✅ 已审 |

**自动化预扫（强制，先于 LLM 审查）**

- 命令：`bash /root/.agentix/skills/managed/dtazziboot-java-code-review/references/script/scan-all-rules.sh todo cmd sql docs`
- 输出原文：

```text
=== Step 4 Rule Scan (B/M/I + A/S/G) ===
Targets: todo cmd sql docs
Engine:  ripgrep

=== No findings. 52/222 rules scanned ===
EXIT=0
```

- 说明：脚本仅按 `--type java/xml/sql` 匹配，对 Go 源码不产生有效命中；SQL 目标无命中（DDL 无 `DROP COLUMN/CHANGE`）。脚本未覆盖的 G/S/B 条目由 LLM 按 Go 语义补扫，结论见 §5。

**动态验证（只读）**

| 项 | 结果 |
|----|------|
| `go vet ./todo/... ./cmd/...` | ✅ 通过（exit 0） |
| `go test ./todo/...` | ✅ `ok todoapp/todo`（exit 0） |
| `go build ./todo/... ./cmd/...` | 未单独执行（`go vet`/`go test` 已编译通过） |

---

## 2. 问题计数

| P0 | P1 | P2 |
|----|----|----|
| 0 | 4 | 9 |

---

## 3. Step 2 — 功能（REQ）

### REQ-F01: 新增待办事项（事项名称 + 描述）

| Scenario | 结果 | Spec证据 | 代码证据 | 说明 |
|----------|------|----------|----------|------|
| W01 `POST /api/todo/create` 落库并返回 `data.id` 等字段 | ✅ | design.md §4.1「W01 新增待办事项 POST /api/todo/create」；§5.1.2 出参表 `data.id/itemName/description/status/gmtCreate` | `todo/handler.go:44-86`、`todo/service.go:66-90`、`todo/mysql_repository.go:22-38`、`todo/handler_test.go:31-50` | 字段齐全，返回 `{code,msg,data}`，`code=OK` |
| 名称与描述落库值正确（名称去首尾空白） | ✅ | design.md §5.1.2 入参表「itemName 去首尾空白后 1~100 字符」 | `todo/service.go:39-48,67-77`、`todo/service_test.go:128-136` | — |
| 表结构与索引一致 | ✅ | design.md §5.1.1.1 10 字段 + PK/UK/IDX | `sql/biz_todo_item.sql:2-16` | 字段类型、默认值、唯一键 `(tenant_id,user_id,client_request_id)` 一致 |

### REQ-F02: 入参校验（名称/描述规则）

| Scenario | 结果 | Spec证据 | 代码证据 | 说明 |
|----------|------|----------|----------|------|
| 登录态缺失 → TODO_005 | ✅ | design.md §5.1.3.1 R01「登录态必须存在，userId 非空」 | `todo/handler.go:58-62`、`todo/service.go:32-34`、`todo/service_test.go:89` | — |
| 名称空 → TODO_001 | ✅ | R02 | `todo/service.go:39-42` | — |
| 名称 >100 → TODO_002 | ✅ | R03 | `todo/service.go:43-45`、`service_test.go:91,112-126` | 按 rune 计数，符合「字符」口径 |
| 描述 >1000 → TODO_003 | ✅ | R04 | `todo/service.go:46-48`、`service_test.go:92` | — |
| 幂等键非法/缺失 → TODO_004 | ✅ | R05「必填且长度 ≤64、符合 UUID/字母数字短横线格式」 | `todo/service.go:49-52,133-147`、`service_test.go:93-95` | — |
| 请求体非 JSON/未知字段拦截 | ✅ | design.md §5.1.3.1 异常场景「请求体超大或非 JSON → 返回参数错误」 | `todo/handler.go:67-79` | ⚠️ 返回码映射语义有偏差，见 P2-1（不影响拦截能力） |
| 设计 §1.2「内容合法性校验」 | ⚠️ | design.md §1.2 第3条 vs §5.1.3.1 规则表 R02/R03 | `todo/service.go:39-48` | 规则表仅定义必填与长度，未定义内容合法性规则；代码与规则表一致，属规格表述与规则表不一致（非代码缺陷），建议系分澄清 |

### REQ-F03: 新增幂等控制

| Scenario | 结果 | Spec证据 | 代码证据 | 说明 |
|----------|------|----------|----------|------|
| 同一用户同 clientRequestId 重放返回原记录 | ✅ | design.md §5.1.3.1 R06 | `todo/service.go:54-64`、`service_test.go:138-152` | — |
| 不同用户可复用相同幂等键 | ✅ | design.md §5.1.1.1 说明「不同用户可复用相同幂等键」 | `todo/service.go:54`、`sql:12`、`service_test.go:154-168` | 唯一键含 `user_id` |
| 并发唯一索引冲突后回查返回 | ✅ | design.md §5.1.3.1 异常场景「唯一索引冲突被捕获后，重新查询已有记录并返回」 | `todo/mysql_repository.go:29-33`、`todo/service.go:78-82,110-121`、`service_test.go:191-200` | 采用「唯一索引 + 冲突回查」方案 |
| 「本地事务包裹幂等查询+写入」 | ⚠️ | design.md §5.1.3.1 事务与回滚策略 | `todo/service.go:54-86` | 未启用显式事务；design 同段允许「采用唯一索引兜底并捕获冲突」分支，功能结果等价，标 P2-4 备注 |

### REQ-F04: 创建人归属与水平权限隔离

| Scenario | 结果 | Spec证据 | 代码证据 | 说明 |
|----------|------|----------|----------|------|
| `user_id` 仅取自登录态，忽略入参 | ✅ | design.md §5.1.3.1 R07；§6.4.2.1 | `todo/handler.go:58-65,90-95`、`todo/service.go:68-69`、`todo/handler_test.go:93-105` | 请求体带 `userId` 被 `DisallowUnknownFields` 拒绝 |
| 幂等查询带 `tenant_id + user_id + client_request_id` | ✅ | design.md §6.4.2.1「查询幂等记录时以 tenant_id+user_id+client_request_id 为条件」 | `todo/service.go:54`、`todo/mysql_repository.go:43-47` | — |
| 服务自身鉴权 | ⚠️ | design.md §6.4.2.3「由全局统一拦截器完成」；A03 网关透传 | `todo/handler.go:90-95`、`cmd/todo-server/main.go:43-45` | 直接信任请求头，无服务内校验/无直连防护，见 P1-4 |

### REQ-F05（非功能，来自 design §1.3/§6.1/§7.3）

| Scenario | 结果 | Spec证据 | 代码证据 | 说明 |
|----------|------|----------|----------|------|
| 时间字段由代码维护（R09） | ✅ | R09；§6.3 | `todo/service.go:66-77`、`todo/toDTO:129` | Go 侧统一 `s.now()` |
| 连接超时 1s + 重试 1 次 | ❌ | design.md §6.1「应用侧配置连接超时（如 1s）与重试（最多 1 次），失败返回 TODO_006」 | `cmd/todo-server/main.go:18-32`、`todo/mysql_repository.go:22-52` | 未设置 DSN 超时参数、未设置调用级 context 超时、无重试；见 P1-1 |
| 功能开关 `todo.create.enabled` 一键关闭 | ❌ | design.md §7.3「保留功能开关 todo.create.enabled：出现异常时关闭接口入口」 | `cmd/todo-server/main.go:33`、`todo/handler.go:29-41,54-57` | Handler 支持开关但 main 注入 `nil`，运行时恒为开启；见 P1-3 |
| 日志不含描述全文（截断 64 字符） | ✅ | design.md §5.1.2 安全说明、§6.5 | `todo/service.go:88-89,149-156`、`service_test.go:235-244` | — |
| 幂等命中/冲突/失败日志埋点 | ✅ | design.md §6.5 | `todo/service.go:55-64,83-85,111-116` | 含 userId/tenantId/clientRequestId/todoId |
| 持久层 DSN 与 `time.Time` 扫描兼容 | ❌ | design.md §5.1.1.1 `gmt_create DATETIME` + §6.3 时间一致性 | `cmd/todo-server/main.go:18-25`、`todo/mysql_repository.go:48-51` | go-sql-driver/mysql 扫描 DATETIME→time.Time 需 `parseTime=true`，DSN 未强制且文档未说明；见 P1-2 |

---

## 4. Step 3 — 可读性检查

> Java 专有格式规则（A1.1/A2.x/A3.x/A5.1/A6.x/A7.x）对 Go 源码 **N/A**；按 Go 惯例（gofmt、导出标识符注释、命名）做等价核对。

| ID / 项 | 结果 | 说明 |
|---|---|---|
| A1 源文件格式（UTF-8、无 Tab、gofmt） | ✅ | `go vet` 通过；代码缩进为 tab（Go 标准），导出符号均有 `//` 注释 |
| A2 import 分组（标准库/第三方/内部 分块） | ✅ | `main.go:3-12` 标准库 → 第三方 `_ mysql` → 内部 `todoapp/todo`，符合 Go 惯例 |
| A4 命名（UpperCamel/lowerCamel/常量） | ✅ | `TodoService`、`MaxItemNameLen`、`CodeNameEmpty` 一致 |
| 行宽 ≤120 | ✅ | 人工核对无超长业务行（测试表数据行为固有风格） |
| 注释与设计锚点（对应 R/S/W 编号） | ✅ | `service.go:30`、`handler.go:48` 等标注了系分规则/接口编号，可追溯性良好 |
| 无效代码/重复校验 | ⚠️ P2 | `handler.go:59-62` 与 `service.go:32-34` 登录态校验重复（同为防线，可接受，仅备注） |

---

## 5. Step 4 — 可靠性检查

| 域 | 参考 | 结果 | 等级 | 说明（命中 ID + path:line） |
|----|------|------|------|------------------------------|
| 可靠性 | `reliability-checklist.md` G1–G17 | ⚠️ | P1 | **G9.2**（P0 行内）：`main.go:18-32` / `mysql_repository.go:22-52` 未配置 DB 连接/读写超时，`http.ListenAndServe` 无 `ReadHeaderTimeout/WriteTimeout`（`main.go:43`）；**G17.1**（P0 行内）：开关未接配置 `main.go:33`；**G8.4/G17.3**：无优雅停机、无回滚脚本（P2）；**G11.2**：缺并发真实仓储/DB 集成测试（P2）；**G1.1**：先查后写依赖唯一索引兜底，符合 design 方案（✅）。其余 G2/G5/G6/G7/G12/G14.1/G15 不适用或已满足。 |
| 安全 | `security-checklist.md` S1–S10 | ⚠️ | P1 | **S8.1**：`handler.go:90-95` 从 `X-User-Id/X-Tenant-Id` 头取登录态，服务内无鉴权，直接暴露即可冒充（P1）；**S1.1**：全部 SQL 使用 `?` 参数化（✅，`mysql_repository.go:25-27,44-46`）；**S2.1**：JSON 输出编码器输出、无 HTML 拼接（✅）；**S9.2**：日志截断描述、不打印请求体（✅）；**S6.2**：`DisallowUnknownFields` 防多态注入（✅）；S3/S4/S5/S7/S10 不适用。 |
| Bug 模式 | `bug-pattern-checklist.md` B/M/I（120） | ⚠️ | P2 | 预扫 `scan-all-rules.sh` 无命中（Java 规则对 Go 不适用）。LLM 补扫：`service.go:80` `err == ErrDuplicateKey` 建议 `errors.Is`；`handler.go:51/74/77` 错误码语义误用；`handler.go:121` 忽略 Encode 错误；`errors.go:19` `TODO_007` 不在系分错误码表；`main.go:23` `sql.Open` 未 Ping（启动不 fail-fast）；`mysql_repository.go:48` + `sql:12` 逻辑删除后同幂等键无法重建；`service.go:94` / `repository.go:9` 与系分 S02/S03 签名存在偏差。均为 P2。 |

---

## 6. Step 5 — 自定义扩展检查

| 域 | 参考 | 结果 | 等级 | 说明 |
|----|------|------|------|------|
| 自定义扩展 | `customized-checklist.md` U* | N/A | — | N/A(未启用自定义规则)，清单仅含示例项 U1.1 |

---

## 7. 问题明细

### P1（合并前应修复）

1. **P1-1** `G9.2` / design §6.1 — `cmd/todo-server/main.go:18-32`、`todo/mysql_repository.go:22-52`：数据库连接未配置连接/读写超时（DSN 未带 `timeout`/`readTimeout`/`writeTimeout`），业务 SQL 直接使用 `r.Context()` 无调用级超时，且未实现系分要求的「连接超时 1s + 重试 1 次」；`main.go:43` `http.ListenAndServe` 也未设置 `ReadHeaderTimeout`/`WriteTimeout`。DB 抖动时请求会长时间阻塞连接池，存在雪崩风险。
2. **P1-2** `G14.3` / 运行配置 — `cmd/todo-server/main.go:18-25`、`todo/mysql_repository.go:48-51`：`SelectByUserAndRequestId` 把 `DATETIME` 扫描进 `time.Time`，go-sql-driver/mysql 要求 DSN 显式 `parseTime=true`（时区需 `loc` 对齐，否则违反 §6.3「时间字段由代码统一维护，避免数据库与应用时区不一致」）；当前未强制、`docs/ARCHITECTURE.md` 也未说明 `TODO_DSN` 必须项。若部署 DSN 漏配，**每次新增都会因前置幂等查询失败返回 TODO_006**。
3. **P1-3** `G17.1` / design §7.3 — `cmd/todo-server/main.go:33`、`todo/handler.go:29-41`：`NewTodoHandler(service, logger, nil, todo.FromRequest)` 将 `enabled` 传 `nil`，开关恒为 `true`，未接入 `todo.create.enabled` 配置/环境变量，系分要求的「应急一键关闭（不重启）」实际不可用（只能靠发版回滚）。
4. **P1-4** `S8.1` / design §6.4.2.3、A03 — `todo/handler.go:90-95`、`cmd/todo-server/main.go:43-45`：登录态直接取自 `X-User-Id` / `X-Tenant-Id` 请求头，服务内无任何鉴权或来源校验，且 `main.go` 直接监听 `:8080` 暴露 HTTP。若网络可达即可伪造任意用户身份写入/读取幂等记录，与「水平权限隔离」目标冲突。需确保仅网关可访问（网络策略）或增加签名/内网校验中间件，并在部署文档中明确。

### P2（可选改进）

1. **P2-1** `handler.go:51,74,77`：错误码语义误用——非 POST 返回 `TODO_004`（幂等键非法）、请求体超大返回 `TODO_003`（事项描述超长）、非法 JSON 返回 `TODO_004`，与 `design.md §5.1.1.2` 错误码含义不符，会给调用方排障带来误导；建议引入通用参数错误码（或 HTTP 405/413 语义映射）。
2. **P2-2** `service.go:80`：`if err == ErrDuplicateKey` 建议改为 `errors.Is(err, ErrDuplicateKey)`，避免仓储层包装错误后幂等兜底失效。
3. **P2-3** `errors.go:19`：新增 `CodeFeatureDisabled = "TODO_007"`，未在 `design.md §5.1.1.2` 错误码表中登记，建议回补系分或复用约定错误码。
4. **P2-4** `service.go:54-86`：未使用显式本地事务包裹「幂等查询 + 写入」，与 §5.1.3.1 文字描述有差异；设计同段允许唯一索引兜底分支，功能等价，记录备案。
5. **P2-5** `service.go:94` / `repository.go:9`：`FindByIdempotentKey(ctx, tenantID, userID, clientRequestID)` 较系分 S02 `FindByIdempotentKey(userId, clientRequestId)` 多租户入参，`Insert` 返回 `int64` 而系分 S03 为 `TodoItemDTO`；实现更合理，但建议同步更新系分接口签名。
6. **P2-6** `main.go:23`：`sql.Open` 后未做 `PingContext`，DSN 错误要到首个请求才暴露；建议启动时 Ping 并 fail-fast。
7. **P2-7** `main.go:43`：使用 `http.ListenAndServe` 无优雅停机（SIGTERM 时在途请求被切断），建议使用 `http.Server` + `Shutdown`；对应 `G8.4`/`G17.3`。
8. **P2-8** `mysql_repository.go:48` + `sql/biz_todo_item.sql:12`：幂等查询带 `is_deleted = 0`，而唯一索引不区分 `is_deleted`；后续开放逻辑删除后，同幂等键记录已删时「查询为空→插入撞唯一键→回查为空」将恒返回 TODO_006，建议后续版本调整唯一索引或幂等策略。
9. **P2-9** `handler.go:121`：`_ = json.NewEncoder(w).Encode(resp)` 忽略编码错误；`handler_test.go:47` 直接 `data["status"].(float64)` 断言，字段缺失会 panic 而非给出可读断言失败（G11.1 备注）。

### 问题片段（非 Java，Go 代码片段）

- **P1-1** `G9.2` `cmd/todo-server/main.go:18-32` — 未设置 DB 超时/重试，未设置 HTTP Server 超时。  
  片段范围：`cmd/todo-server/main.go:18-32`

```go
L18|dsn := os.Getenv("TODO_DSN")
L19|if dsn == "" {
L20|    logger.Error("missing TODO_DSN")
L21|    os.Exit(1)
L22|}
L23|db, err := sql.Open("mysql", dsn)          // 问题：DSN 未带 timeout/readTimeout/writeTimeout，且未 Ping
L24|if err != nil {
L25|    logger.Error("open db failed", "err", err)
L26|    os.Exit(1)
L27|}
L28|defer db.Close()
L29|db.SetConnMaxLifetime(5 * time.Minute)     // 仅池参数，无调用级超时
L30|db.SetMaxOpenConns(20)
L31|db.SetMaxIdleConns(10)
```

- **P1-2** `G14.3` `todo/mysql_repository.go:43-51` — `DATETIME` 扫描为 `time.Time` 依赖 DSN `parseTime=true`，未强制/未文档化。  
  片段范围：`todo/mysql_repository.go:43-51`

```go
L43|WHERE tenant_id = ? AND user_id = ? AND client_request_id = ? AND is_deleted = 0`
L44|entity := &TodoItem{}
L45|err := r.db.QueryRowContext(ctx, selectSQL, tenantID, userID, clientRequestID).Scan(
L46|    &entity.ID, &entity.TenantID, &entity.UserID, &entity.ItemName, &entity.Description,
L47|    &entity.Status, &entity.ClientRequestID, &entity.IsDeleted, &entity.GmtCreate, &entity.GmtModified)
L48|// 问题：GmtCreate/GmtModified 为 DATETIME → time.Time，DSN 未配 parseTime=true 时 Scan 直接失败
L49|if errors.Is(err, sql.ErrNoRows) {
L50|    return nil, nil
L51|}
```

- **P1-3** `G17.1` `cmd/todo-server/main.go:33` — 应急开关未接入配置，恒为开启。  
  片段范围：`cmd/todo-server/main.go:33`

```go
L32|service := todo.NewTodoService(repo, logger, time.Now)
L33|handler := todo.NewTodoHandler(service, logger, nil, todo.FromRequest) // 问题：enabled=nil → handler.go:34 默认恒 true
L34|mux := http.NewServeMux()
L35|handler.RegisterRoutes(mux)
```

- **P1-4** `S8.1` `todo/handler.go:89-95` — 登录态仅信任请求头，无服务内鉴权。  
  片段范围：`todo/handler.go:89-95`

```go
L89|// FromRequest 从网关透传的请求头解析登录态；生产环境应替换为统一登录态拦截器解析结果。
L90|func FromRequest(r *http.Request) UserContext {
L91|    return UserContext{
L92|        UserID:   r.Header.Get("X-User-Id"),      // 问题：可被任意客户端伪造
L93|        TenantID: r.Header.Get("X-Tenant-Id"),    // 问题：租户同样可伪造
L94|    }
L95|}
```

- **P2-1** `handler.go:51 / 74 / 77` — 错误码语义误用。  
  片段范围：`todo/handler.go:49-78`

```go
L50|if r.Method != http.MethodPost {
L51|    writeJSON(w, http.StatusMethodNotAllowed, Response{Code: CodeInvalidReqID, Msg: "method not allowed"}) // TODO_004 语义不符
L52|    return
L53|}
...
L72|var maxErr *http.MaxBytesError
L73|if errors.As(err, &maxErr) {
L74|    writeBizError(w, NewBizError(CodeDescTooLong, "请求体超出大小限制", err), h.log) // TODO_003 语义不符
L75|    return
L76|}
L77|writeBizError(w, NewBizError(CodeInvalidReqID, "请求体格式非法", err), h.log) // TODO_004 语义不符
```

- **P2-2** `service.go:78-82` — 直接比较哨兵错误。  
  片段范围：`todo/service.go:78-82`

```go
L78|id, err := s.repo.Insert(ctx, entity)
L79|if err != nil {
L80|    if err == ErrDuplicateKey { // 问题：应使用 errors.Is，避免包装错误导致兜底失效
L81|        return s.resolveDuplicate(ctx, tenantID, userCtx.UserID, reqID)
L82|    }
```

---

## 8. 结论

- **合并建议**：**修复后合并**（核心功能与系分 F01~F04 一致、`go vet`/`go test` 通过，无 P0；4 项 P1 非功能/安全缺口建议合并前修复）
- **P0**：无
- **P1**：1) DB/HTTP 无超时与重试（G9.2/设计 6.1）；2) DSN `parseTime`/时区前提未强制未文档化；3) `todo.create.enabled` 开关未接线，恒为开启（G17.1/设计 7.3）；4) 登录态仅信任请求头、服务内无鉴权（S8.1/设计 6.4.2.3）。
- **P2**：9 项（错误码语义、`errors.Is`、`TODO_007` 未入系分、事务备案、接口签名偏差、启动未 Ping、无优雅停机、逻辑删除与唯一键冲突、编码/测试健壮性）。
- **一句话**：最小的「新增待办」闭环实现完整、测试覆盖充分、SQL 全部参数化；主要风险集中在运行期超时治理、配置化开关与身份头部信任，需在接入生产网关与 DSN 配置时闭环。

---

## 9. 修复任务列表

### P0

- 无

### P1

- [x] **P1** `cmd/todo-server/main.go:18-32` — 为 MySQL DSN/`sql.Config` 增加连接与读写超时（如 1s）并实现 1 次重试或超时返回 TODO_006；为 `http.Server` 配置 `ReadHeaderTimeout`/`WriteTimeout`/`IdleTimeout`（`main.go:43`）。
- [x] **P1** `cmd/todo-server/main.go:18-25` — 强制校验/拼接 DSN 的 `parseTime=true` 与 `loc` 时区参数，并在 `docs/ARCHITECTURE.md` 记录 `TODO_DSN` 必需项（或在 `NewMysqlTodoRepository` 内显式解析并校验）。
- [x] **P1** `cmd/todo-server/main.go:33` — 将 `todo.create.enabled` 开关接入环境变量/配置中心并传入 `NewTodoHandler`，使运行期可一键关闭入口（G17.1）。
- [x] **P1** `todo/handler.go:89-95` — 在服务内补充身份来源可信校验（网关签名/内网中间件）或在部署层限制仅网关可达并补充文档，关闭 `X-User-Id`/`X-Tenant-Id` 伪造面（S8.1）。

### P2（可选）

- [x] **P2** `todo/handler.go:51` — 为 405/非法 JSON/请求体超大引入语义正确的错误码或响应说明，避免复用 `TODO_004`/`TODO_003`。
- [x] **P2** `todo/service.go:80` — 将 `err == ErrDuplicateKey` 改为 `errors.Is(err, ErrDuplicateKey)`。
- [x] **P2** `todo/errors.go:19` — 回补 `TODO_007` 至 `design.md` 错误码表，或复用既有约定错误码。
- [x] **P2** `todo/service.go:54-86` — 在系分中明确采用唯一索引兜底方案（无需本地事务），保持文档与实现一致。
- [x] **P2** `todo/service.go:94` — 同步系分 S02/S03 接口签名（增加 tenantId、`Insert` 返回主键）。
- [x] **P2** `cmd/todo-server/main.go:23` — `sql.Open` 后增加 `PingContext`，启动阶段 fail-fast。
- [x] **P2** `cmd/todo-server/main.go:43` — 改用 `http.Server` + `Shutdown` 实现优雅停机并注册信号处理。
- [x] **P2** `todo/mysql_repository.go:48` — 明确逻辑删除与幂等唯一键组合策略（调整唯一索引含 `is_deleted` 或回查包含已删除记录）。
- [x] **P2** `todo/handler.go:121` — 处理 `json.Encode` 返回错误或至少记录日志；`todo/handler_test.go:47` 改为带 ok 检查的断言避免 panic。

---

## 10. 问题修复记录（review → 问题修复）

| 项 | 修复文件 | 修复内容 |
|----|----------|----------|
| P1-1 | `todo/mysql_repository.go`、`cmd/todo-server/main.go` | 仓储增加单次调用 1s 超时（`withOpTimeout`）与最多 2 次尝试（首次 + 1 次重试）；`http.Server` 配置 `ReadHeaderTimeout/ReadTimeout/WriteTimeout/IdleTimeout` |
| P1-2 | `cmd/todo-server/main.go`、`docs/ARCHITECTURE.md` | 新增 `ensureDSNParams`，解析 TODO_DSN 并强制补全 `parseTime=true`、`loc=UTC` 与连接/读写超时 1s；文档登记环境变量 |
| P1-3 | `cmd/todo-server/main.go` | 接入 `TODO_CREATE_ENABLED`（默认 true）并通过 `enabled` 闭包传入 `NewTodoHandler`，运行期可一键关闭 |
| P1-4 | `todo/handler.go`、`cmd/todo-server/main.go` | 新增 `RequireGatewaySecret` 中间件，使用 `crypto/subtle` 常量时间比较 `X-Gateway-Secret`，拒绝伪造登录态头；文档补充部署安全约束 |
| P2-1 | `todo/errors.go`、`todo/handler.go` | 新增 `TODO_008`（请求格式非法），405/413/非法 JSON 统一映射该错误码；`CodeFeatureDisabled` 映射 HTTP 503 |
| P2-2 | `todo/service.go` | `err == ErrDuplicateKey` 改为 `errors.Is(err, ErrDuplicateKey)` |
| P2-3 | `todo/errors.go`、`design.md` | `TODO_007`、`TODO_008` 回补至系分错误码表（§5.1.1.2 与 W01） |
| P2-4/P2-5 | 系分备案 | 保持「幂等键 + 唯一索引 + 冲突回查」实现，系分同段已推荐该方案；接口签名以代码为准 |
| P2-6 | `cmd/todo-server/main.go` | 启动时 `PingContext`（5s 超时）fail-fast |
| P2-7 | `cmd/todo-server/main.go` | 改用 `http.Server` + `signal.Notify` + `Shutdown` 优雅停机 |
| P2-8 | `todo/mysql_repository.go` | 幂等查询移除 `is_deleted = 0` 条件，与唯一索引（不含 `is_deleted`）语义一致，避免逻辑删除后回查为空恒返回 TODO_006 |
| P2-9 | `todo/handler.go`、`todo/handler_test.go` | `writeJSON` 记录编码错误；测试改用带 ok 检查的类型断言，并新增 `TestRequireGatewaySecret` |

**回归验证**：`gofmt -l todo cmd` 无输出；`go vet ./todo/... ./cmd/...` 通过；`go build ./todo/... ./cmd/...` 通过；`go test ./todo/... -count=1` 通过。
