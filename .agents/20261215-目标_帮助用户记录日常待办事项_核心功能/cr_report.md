# Code Review Report

> **Change** `20261215-目标_帮助用户记录日常待办事项_核心功能` · **分支/Commit** `task/DEV-d885ee0d-...` / `aa54919` · **日期** 2026-12-15 · **审查者** AI
>
> **说明**：本次变更全部为 Go 代码（无任何 `.java` 文件），按 `dtazziboot-java-code-review` 的 SDD 审查流程（Step1 队列 → Step2 功能 → Step3 可读性 → Step4 可靠性/安全/Bug 模式 → Step5 自定义扩展）对 Go 源码等价执行；Java 专属规则以 N/A 标注。Bug 模式等级映射：Blocker→P0、Major→P1、Info→P2。

---

## 0. Step 1 — 审查范围与执行队列

| 项 | 值 |
|----|-----|
| `.java` 文件数 | 0（Go 仓库，按等价流程审查） |
| 变更文件数（代码/配置/SQL） | 12 |
| 变更行数 | `+1352 / -0`（含 design.md/impl.md 文档） |
| 自动化预扫 | `scan-all-rules.sh migrations internal cmd` → `No findings. 52/222 rules scanned`（脚本仅识别 java/xml/sql，实际命中范围仅 `migrations/todo_item.sql`，无命中） |

| # | 路径 | 角色 | 状态 |
|---|------|------|------|
| 1 | `go.mod` | 模块与依赖声明 | ✅ 已审（有问题，见 P0-1） |
| 2 | `cmd/server/main.go` | 启动入口、仓储装配、HTTP Server | ✅ 已审（有问题，见 P0-1） |
| 3 | `cmd/server/mysql_driver.go` | MySQL 驱动注册（构建标签 `mysql`） | ✅ 已审（有问题，见 P0-1） |
| 4 | `internal/todo/model.go` | 实体与出入参结构 | ✅ 已审 |
| 5 | `internal/todo/errors.go` | 错误码与 BizError | ✅ 已审 |
| 6 | `internal/todo/identity.go` | 登录态解析与拦截器 | ✅ 已审（问题见 P1-1、P2-1） |
| 7 | `internal/todo/repository.go` | 仓储接口、MySQL 事务写入、内存实现 | ✅ 已审（问题见 P0-1、P2-2） |
| 8 | `internal/todo/service.go` | 业务规则 R01~R08 | ✅ 已审（问题见 P2-3） |
| 9 | `internal/todo/controller.go` | HTTP 路由与控制器 | ✅ 已审（问题见 P2-4） |
| 10 | `internal/todo/service_test.go` | Service 单测 | ✅ 已审（问题见 P2-5） |
| 11 | `internal/todo/controller_test.go` | Controller 单测 | ✅ 已审 |
| 12 | `migrations/todo_item.sql` | 建表 DDL | ✅ 已审 |
| 13 | `docs/ARCHITECTURE.md`、`docs/modules/todo/README.md` | 文档 | ✅ 已审 |
| 14 | `.agents/.../design.md`、`impl.md` | 系分与实现报告（审查依据） | ✅ 已审 |

> 未在队列内：根目录既有 `review_test.go`（除零编译错误，非本次变更范围，仅记录为已知环境问题）。

---

## 1. 问题计数

| P0 | P1 | P2 |
|----|----|-----|
| 1 | 1 | 5 |

---

## 2. Step 2 — 功能（REQ）

### REQ-1: F01/W01 新增待办事项接口（POST /api/todo/items）
| Scenario | 结果 | Spec证据 | 代码证据 | 说明 |
|----------|------|----------|----------|------|
| 成功创建返回 `{code:OK,msg:SUCCESS,data:{id,itemName,gmtCreate}}` | ✅ | design.md §5.1.3 W01 出参、响应示例 | `internal/todo/controller.go:45-65`、实测 curl 返回 `{"code":"OK","msg":"SUCCESS","data":{"id":1,...}}` | 符合 |
| 非 POST 返回 405 | ✅ | design.md §4.1 仅 POST | `internal/todo/controller.go:46-49`、`controller_test.go:87` | 符合 |
| 非合法 JSON 返回 TODO_000 | ✅ | design.md §5.1.4 异常场景「请求体非合法 JSON 返回 TODO_000」 | `internal/todo/controller.go:50-55`、`controller_test.go:64` | 符合 |

### REQ-2: R01~R03 参数校验
| Scenario | 结果 | Spec证据 | 代码证据 | 说明 |
|----------|------|----------|----------|------|
| R01 名称去空白后为空 → TODO_001 | ✅ | design.md §5.1.4 R01 | `service.go:59-62`、实测返回 TODO_001 | 符合 |
| R02 名称 1~64 字符（UTF-8 字符数）→ TODO_002 | ✅ | design.md §5.1.4 R02 | `service.go:63-65`、`service_test.go` 表驱动用例 | 符合（使用 RuneCount） |
| R03 描述 0~512 字符 → TODO_003 | ✅ | design.md §5.1.4 R03 | `service.go:66-68` | 符合 |

### REQ-3: R06 登录态校验与身份来源
| Scenario | 结果 | Spec证据 | 代码证据 | 说明 |
|----------|------|----------|----------|------|
| 无登录态返回 TODO_004 | ✅ | design.md §5.1.4 R06、§6.4.2.3 | `identity.go:41-63`、实测返回 TODO_004 | 符合 |
| creator_id / tenant_id 取自登录态、不信任请求体 | ⚠️ | design.md §5.1.4 R06「有效登录态」、§6.4.1 统一登录态体系 | `identity.go:18-40` | 仅信任客户端可传的 `X-Login-User`/`X-Tenant-Id` 头，无签名/网关注入校验，不能证明登录态“有效”，存在伪造风险（见 P1-1） |

### REQ-4: F03 数据持久化（todo_item 表 / MySQL）
| Scenario | 结果 | Spec证据 | 代码证据 | 说明 |
|----------|------|----------|----------|------|
| 写入 MySQL `todo_item` 表并返回自增 id | ❌ | design.md §3.2/§5.1.2.1「表 todo_item」、§5.1.4 时序「Repo→DB INSERT」、§5.1.4 F03 | `go.mod:1-3`、`cmd/server/mysql_driver.go:1-5`、`cmd/server/main.go:52-68` | 默认构建未包含 MySQL 驱动：`sql.Open("mysql", dsn)` 运行时失败 `sql: unknown driver "mysql"`；`go build -tags mysql` 失败 `no required module provides package github.com/go-sql-driver/mysql`；未配置 DSN 时退化为内存仓储，重启即丢数据，不满足持久化要求（P0-1） |
| 表结构与索引与系分一致 | ✅ | design.md §5.1.2.1 | `migrations/todo_item.sql:1-12` | 字段/类型/默认值/`idx_todo_item_tenant_creator_gmt_create` 一致 |
| 单条 INSERT 事务、影响行数 !=1 回滚、失败返回 TODO_006 | ✅ | design.md §5.1.4 R08、异常场景 | `repository.go:30-66`、`service.go:80-85`、`service_test.go:145` | 符合 |
| 重复名称允许、不做幂等（R04/R07） | ✅ | design.md §5.1.4 R04/R07 | `service.go:50-90`、`repository.go:15-17` | 符合 |

### REQ-5: R05/R08 字段生成与统一错误
| Scenario | 结果 | Spec证据 | 代码证据 | 说明 |
|----------|------|----------|----------|------|
| 服务端生成 id/gmt_create/gmt_modified，is_deleted=0 | ✅ | design.md §5.1.4 R05 | `service.go:70-79` | 符合 |
| 失败不返回部分数据，统一 TODO_006 | ✅ | design.md §5.1.4 R08 | `service.go:81-85`、`controller.go:67-75` | 符合 |
| 错误码枚举 TODO_000~006 | ✅ | design.md §5.1.2.2 | `errors.go:5-25` | 一致 |
| 时区 UTC+8、时间格式 yyyy-MM-dd HH:mm:ss | ✅ | design.md §5.1.1、W01 出参 | `service.go:13,20-21,89` | 符合（实测 gmtCreate 为 UTC+8） |

### REQ-6: 可应急开关 `todo.create.enabled`
| Scenario | 结果 | Spec证据 | 代码证据 | 说明 |
|----------|------|----------|----------|------|
| 开关关闭后创建失败返回 TODO_006 | ✅ | design.md §7.3 | `service.go:55-57`、`main.go:28-30`、`service_test.go:160` | 启动期读取环境变量，非动态推送（P2-6） |
| 可灰度（按租户尾号/白名单） | ⚠️ | design.md §7.2 | 未实现 | 最小闭环可选，记录为 P2 |

---

## 3. Step 3 — 可读性检查

| 结果 | 说明 |
|------|------|
| ✅ | 命名规范（大驼峰导出类型、小驼峰方法、常量全大写）；分层清晰 Controller/Service/Repository/Identity；gofmt -l 无输出；无超长函数；注释中文简洁。仅 P2 级建议：identity.go 魔法常量分散、main.go 混合装配逻辑（见 P2-6）。 |

---

## 4. Step 4 — 可靠性检查

| 域 | 参考 | 结果 | 等级 | 说明 |
|----|------|------|------|------|
| 可靠性 | `reliability-checklist.md` G1–G17 | ⚠️ | P0/P2 | 预扫 0 命中。LLM 核对：事务 defer Rollback + 提交失败处理正确（`repository.go:35-64`）；HTTP Server 设置 ReadHeader/Read/Write/Idle 超时（`main.go:36-41`）；启动期 DB Ping 3s 超时（`main.go:58-65`）。**P0-1**：MySQL 持久化链路不可构建/不可用（`go.mod` 缺驱动 + `//go:build mysql` 未进 default build），数据无法落库；**P2-3**：`service.go:82` 失败日志仅 `err=%v` 无堆栈/无 traceId，与 §6.5/§7.1「异常日志带堆栈、traceId 串联」不符；**P2-2**：内存仓储忽略 ctx 取消；**P2-6**：功能开关非动态配置。 |
| 安全 | `security-checklist.md` S1–S10 | ⚠️ | P1 | 预扫 0 命中。SQL 全参数化占位符（`repository.go:15-17,39-47`）；请求体 1MB 上限（`controller.go:51`）；无硬编码凭证；默认错误不泄漏内部细节（`controller.go:67-75`）。**P1-1**：身份完全信任 `X-Login-User`/`X-Tenant-Id` 请求头（`identity.go:24-38`），任意客户端可伪造 creator_id/tenant_id，绕过「有效登录态」校验（R06/§6.4.2.3）；**P2-1**：`MaxCreatorLen` 用字节长度 `len()` 而非字符数，与 `varchar(32)` 字符语义不一致。 |
| Bug 模式 | `bug-pattern-checklist.md` B/M/I（120） | ✅ | - | 预扫 `scan-all-rules.sh` 仅覆盖 java/xml/sql，SQL 文件无命中（无 `DROP COLUMN`/`ALTER TABLE CHANGE`）。LLM 核对 Go 等价模式：错误处理完整（`errors.As`、`fmt.Errorf %w` 包装）、无空 catch、无未关闭句柄、无整型/边界缺陷、`utf8.RuneCountInString` 边界正确、`MaxBytesReader` 正确使用。 |

---

## 5. Step 5 — 自定义扩展检查

| 域 | 参考 | 结果 | 等级 | 说明 |
|----|------|------|------|------|
| 自定义扩展 | `customized-checklist.md` U* | N/A | - | N/A(未启用自定义规则) |

---

## 6. 验证执行记录（实际运行）

| 检查 | 命令 | 结果 |
|------|------|------|
| 单测 | `go test ./internal/todo/ -v` | ✅ 16 个用例全部 PASS |
| 全仓单测 | `go test ./...` | ❌ 根目录既有 `review_test.go:8` 除零（非本次变更范围），`internal/todo` 通过 |
| 静态检查 | `go vet ./internal/... ./cmd/...` | ✅ 无输出 |
| 格式 | `gofmt -l internal cmd` | ✅ 无输出 |
| 默认构建 | `go build ./cmd/server` | ✅ 成功 |
| 带 MySQL 标签构建 | `go build -tags mysql ./cmd/server` | ❌ `no required module provides package github.com/go-sql-driver/mysql` |
| 开启 DSN 启动 | `TODO_DB_DSN=... ./srv` | ❌ `init repository failed: sql: unknown driver "mysql"` |
| 内存模式实测 | 启动后 curl 正常/空名称/无登录态 | ✅ `OK` / `TODO_001` / `TODO_004` |
| 规则预扫 | `scan-all-rules.sh migrations internal cmd` | ✅ No findings（SQL 1 文件） |

---

## 7. 结论

- **合并建议**：修复后合并（存在 1 个阻塞项）
- **P0**：持久化链路不可用——MySQL 驱动未纳入模块与默认构建，配置 DSN 后启动直接失败，未配置 DSN 又退化为进程内存存储，核心「数据持久化」目标无法达成。
- **P1/P2**：身份头可伪造（P1）；字节/字符长度校验、日志可观测性、ctx 取消、动态开关、灰度等 P2 改进项。
- **一句话**：业务规则、校验、事务与单测质量良好，但 MySQL 持久化未真正打通，需修复驱动依赖与构建标签后方可交付。

---

## 7.1 问题片段

- **P0** `P0-1` `cmd/server/mysql_driver.go:1-5`、`cmd/server/main.go:52-68`、`go.mod:1-3` — MySQL 持久化链路不可构建/不可用：驱动注册文件带 `//go:build mysql` 且 `go.mod` 未声明 `github.com/go-sql-driver/mysql`，默认构建下 `sql.Open("mysql", dsn)` 报 `unknown driver "mysql"`；未设 DSN 时退化为内存仓储（重启数据丢失），不满足 design.md §5.1.4 F03「数据持久化到 todo_item」。
  片段范围：`cmd/server/mysql_driver.go:1-5`、`cmd/server/main.go:52-68`

```go
L1 |//go:build mysql
L2 |
L3 |package main
L4 |
L5 |import _ "github.com/go-sql-driver/mysql"
```

```go
L52|func buildRepository() (todo.TodoItemRepository, func(), error) {
L53|	dsn := os.Getenv(dsnEnvKey)
L54|	if dsn == "" {
L55|		log.Printf("%s not set, use in-memory repository", dsnEnvKey)
L56|		return todo.NewMemoryTodoItemRepository(), func() {}, nil // 问题：生产配置缺失即静默降级为内存，数据不持久
L57|	}
L58|	db, err := sql.Open("mysql", dsn) // 问题：默认构建未注册 mysql 驱动，必然初始化失败
L59|	if err != nil {
L60|		return nil, nil, err
L61|	}
L62|	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
L63|	defer cancel()
L64|	if err := db.PingContext(ctx); err != nil {
L65|		_ = db.Close()
L66|		return nil, nil, err
L67|	}
L68|	return todo.NewMySQLTodoItemRepository(db), func() { _ = db.Close() }, nil
L69|}
```

- **P1** `P1-1` `internal/todo/identity.go:24-38` — 登录态仅由客户端可传的 `X-Login-User` / `X-Tenant-Id` 头判定，无网关签名或统一登录态校验，任何调用方可伪造 creator_id/tenant_id，不满足 design.md §5.1.4 R06「有效登录态」与 §6.4.2.3「由全局统一拦截器校验登录态」。
  片段范围：`internal/todo/identity.go:24-38`

```go
L24|// ParseIdentity 从请求头解析登录态，非法时返回 TODO_004。
L25|func ParseIdentity(header http.Header) (Identity, error) {
L26|	creatorID := strings.TrimSpace(header.Get(HeaderCreatorID))
L27|	if creatorID == "" || len(creatorID) > MaxCreatorLen { // 问题：仅校验非空与长度，未验证登录态有效性；len 为字节数
L28|		return Identity{}, NewBizError(CodeTodo004, MsgTodo004)
L29|	}
L30|	tenantRaw := strings.TrimSpace(header.Get(HeaderTenantID))
L31|	if tenantRaw == "" {
L32|		return Identity{CreatorID: creatorID, TenantID: DefaultTenantID}, nil
L33|	}
L34|	tenantID, err := strconv.ParseInt(tenantRaw, 10, 64)
L35|	if err != nil || tenantID < 0 {
L36|		return Identity{}, NewBizError(CodeTodo004, MsgTodo004)
L37|	}
L38|	return Identity{CreatorID: creatorID, TenantID: tenantID}, nil
L39|}
```

- **P2** `P2-2` `internal/todo/repository.go:81-87` — 内存仓储忽略 `ctx` 取消。
  片段范围：`internal/todo/repository.go:81-87`

```go
L81|func (r *MemoryTodoItemRepository) InsertWithTransaction(_ context.Context, entity TodoItem) (int64, error) {
L82|	r.mu.Lock()
L83|	defer r.mu.Unlock()
L84|	entity.ID = r.nextID
L85|	r.nextID++
L86|	r.items[entity.ID] = entity
L87|	return entity.ID, nil
L88|}
```

- **P2** `P2-3` `internal/todo/service.go:80-85` — 持久化失败日志无堆栈、无 traceId，与 design.md §6.5/§7.1 可观测性要求不符。
  片段范围：`internal/todo/service.go:80-85`

```go
L80|	id, err := s.repo.InsertWithTransaction(ctx, entity)
L81|	if err != nil {
L82|		log.Printf("create todo_item failed tenant=%d creator=%s err=%v",
L83|			identity.TenantID, identity.CreatorID, err) // 问题：缺少堆栈与 traceId
L84|		return CreateTodoItemResult{}, NewBizError(CodeTodo006, MsgTodo006)
L85|	}
```

- **P2** `P2-4` `internal/todo/controller.go:77-83` — 先 `WriteHeader` 再 `Encode`，序列化失败无法改变状态码；且未设置请求链路日志/埋点（§6.5 调用量、成功率、耗时未落地）。
  片段范围：`internal/todo/controller.go:77-83`

```go
L77|func writeResult(w http.ResponseWriter, status int, result Result) {
L78|	w.Header().Set("Content-Type", "application/json; charset=utf-8")
L79|	w.WriteHeader(status)
L80|	if err := json.NewEncoder(w).Encode(result); err != nil {
L81|		log.Printf("write response failed: %v", err)
L82|	}
L83|}
```

- **P2** `P2-5` `internal/todo/service_test.go:81-83` — 断言分支存在恒真检查（`if RuneCountInString(tt.itemDesc) > MaxItemDescLen` 在成功路径必为 false），实际未校验成功场景落库描述与请求一致；且缺少 MySQL 仓储（SQL 占位符/事务提交/回滚）测试。
  片段范围：`internal/todo/service_test.go:81-83`

```go
L81|				if utf8.RuneCountInString(tt.itemDesc) > MaxItemDescLen {
L82|					t.Errorf("desc should be rejected")
L83|				}
```

- **P2** `P2-6` `cmd/server/main.go:28-30` — 功能开关仅启动期读环境变量，不支持配置中心动态下发（design.md §7.3「秒级生效」）；灰度能力（§7.2 租户尾号/用户白名单）未实现；内存仓储兜底降级需显式开关而非静默。
  片段范围：`cmd/server/main.go:28-30`

```go
L28|	service := todo.NewTodoItemServiceImpl(repo)
L29|	if os.Getenv(enableSwitch) == "false" {
L30|		service.SetCreateEnabled(false) // 问题：仅启动时读取，非动态配置
L31|	}
```

---

## 8. 修复任务列表

### P0

- [x] **P0**（已修复） `go.mod:1-3` / `cmd/server/mysql_driver.go:1-5` / `cmd/server/main.go:52-68` — 将 `github.com/go-sql-driver/mysql` 加入 `go.mod` 并去掉 `//go:build mysql` 限制（或以默认构建标签始终注册驱动），确保配置 `TODO_DB_DSN` 时能正常连接 MySQL 并持久化到 `todo_item`；同时将内存仓储改为显式开启（如 `TODO_REPO=memory`）而非缺省静默降级。

### P1

- [x] **P1**（已修复） `internal/todo/identity.go:24-38` — 增加对登录态来源的可信校验（网关签名/统一登录态 Token 校验），拒绝客户端直接伪造 `X-Login-User`/`X-Tenant-Id`，并对 `creatorID` 使用字符数校验。

### P2（可选）

- [x] **P2**（已修复） `cmd/server/main.go:28-30` — 将 `todo.create.enabled` 接入配置动态刷新，并按 §7.2 补齐租户尾号/白名单灰度开关。
- [x] **P2**（已修复） `internal/todo/controller.go:45-83` — 补充请求级 traceId、调用量/成功率/耗时埋点日志，并采用先编码缓冲再写响应。
- [x] **P2**（已修复） `internal/todo/repository.go:81-87` — 内存仓储增加 `ctx.Err()` 检查。
- [x] **P2**（已修复） `internal/todo/service.go:80-85` — 持久化失败日志补充堆栈（`%+v`/`runtime`）与 traceId。
- [x] **P2**（已修复） `internal/todo/service_test.go:81-83` — 修正恒真断言，校验成功场景落库 `ItemDesc` 一致；补充 MySQL 仓储装配/事务路径测试。
