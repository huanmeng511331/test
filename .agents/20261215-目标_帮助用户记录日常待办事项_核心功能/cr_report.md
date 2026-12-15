# Code Review Report

> **Change** `20261215-目标_帮助用户记录日常待办事项_核心功能` · **分支/Commit** `task/DEV-d885ee0d-78e2-11f1-8f3f-75954cb1c56f-9968bdc9-644b-41cd-abbf-8648a234b579` / `bfc8a90` · **日期** `2026-12-15` · **审查者** AI
>
> **语言/技能适用性说明**：本仓库当前变更为 **Go** 工程（`cmd/todo`、`internal/todo`、`db/migration`），**不含任何 `.java` 文件**。按 `dtazziboot-java-code-review` 的 Step 1 Java 守卫本应终止；但本节点交付物要求产出 `cr_report.md` 与 `blocker_count`，因此按技能同等口径（REQ 功能核对 → 可读性 A1–A7 → 可靠性 G/安全 S/Bug 模式 B/M/I → 自定义 U）对 Go 代码做适配性审查，Java 专属规则（如 `@Override`、JVM 线程池、Spring 事务等）统一标 `N/A(非 Java)`。
>
> **自动化预扫**：`bash .../references/script/scan-all-rules.sh internal/todo db/migration cmd/todo` → `No findings. 52/222 rules scanned`（脚本仅识别 `.java/.xml/.sql`，实际仅覆盖 `db/migration/001_create_todo_item.sql`；Go 文件由 LLM 人工补扫）。
>
> **动态验证**：`go vet ./internal/... ./cmd/...` 通过；`go test ./internal/... -count=1` 通过（14 个用例：handler 6 + service 8）。`go` 二进制位于 `/usr/local/go/bin`（需显式加入 PATH）。

---

## 1. 审查范围

| 项 | 值 |
|----|-----|
| `.java` 文件数 | `0`（Go 变更文件 11 个 + SQL 1 个 + 文档 3 个） |
| 变更行数 | `+1016 / -0` |

| 类/接口（Go 类型） | 路径 | 角色（可选） |
|---------|------|--------------|
| `Handler` | `internal/todo/handler.go` | 交互层 W01 POST /api/todo/create |
| `Service` / `TodoServiceImpl` | `internal/todo/service.go` | 业务规则 R03–R06 |
| `Repository` / `MySQLRepository` | `internal/todo/repository.go` | 参数化 INSERT |
| `TodoItemDO` / `Operator` / 入出参 | `internal/todo/model.go` | 数据对象与模型 |
| `BizError` / 错误码 | `internal/todo/errors.go` | 统一错误码 |
| `AuthContext` / `Authenticator` | `internal/todo/auth.go` | 登录态与权限 |
| `headerAuthenticator` / `main` | `cmd/todo/main.go` | 启动入口与默认鉴权 |
| `todo_item` DDL | `db/migration/001_create_todo_item.sql` | 建表脚本 |
| 单测 | `internal/todo/handler_test.go`, `internal/todo/service_test.go` | 6 + 8 用例 |

---

## 2. 问题计数

| P0 | P1 | P2 |
|----|----|-----|
| 1 | 2 | 6 |

---

## 3. Step 2 — 功能（REQ）

### REQ-1: `F01/W01 新增待办事项`

| Scenario | 结果 | Spec证据 | 代码证据 | 说明 |
|----------|------|----------|----------|------|
| 正常创建：录入 title+description，返回 `result=OK,msg=SUCCESS,data.id` | ✅ | design §5.1.2 W01 入参/出参、§5.1.3.1 F01 | `internal/todo/handler.go:87-91`；`TestHandler_should_returnOKAndId_when_requestValid` | 字段名/响应结构与系分一致 |
| R01 登录态：未登录返回 TODO_002 | ✅ | design §5.1.3.1 R01、§6.4.2.3 | `internal/todo/handler.go:52-56`；`handler_test.go:81-97` | 拦截逻辑存在（但默认实现可伪造，见 P0） |
| R02 权限：无 `todo:create` 返回 TODO_005 | ✅ | design §5.1.3.1 R02、§6.4.2.2 | `internal/todo/handler.go:57-60`；`handler_test.go:99-116` | 权限点常量对齐 |
| R03 名称必填、trim 后 1–128：空→TODO_001，超长→TODO_003 | ✅ | design §5.1.3.1 R03、§5.1.2 入参表 | `internal/todo/service.go:36-44`；`service_test.go:96-137` | 使用 `utf8.RuneCountInString` 按字符计数，与 `VARCHAR(128)` 对齐 |
| R04 描述选填、最大 1000：超长→TODO_004 | ✅ | design §5.1.3.1 R04 | `internal/todo/service.go:45-48`；`service_test.go:139-169` | 边界 1000/1001 均有测试 |
| R05 tenant_id/user_id 仅取自登录态，忽略客户端传入 | ✅ | design §5.1.3.1 R05、§6.4.2.1 | `internal/todo/handler.go:33-36,70-75`；`handler_test.go:118-139` | 入参结构体不暴露这两个字段 |
| R06 描述为空落空串不落 NULL | ✅ | design §5.1.3.1 R06 | `internal/todo/service.go:55`；`service_test.go:171-186` | Go 零值即 `""` |
| 异常场景：非法 JSON/缺少 title → TODO_001 | ✅ | design §5.1.3.1 异常场景表 | `internal/todo/handler.go:62-68`；`handler_test.go:141-177` | 与系分一致（错误码混用问题见 P2） |
| 异常场景：DB 写入失败/影响行数≠1 → TODO_999 + 日志 | ✅ | design §5.1.3.1 异常场景表 | `internal/todo/repository.go:41-55`；`service.go:61-69`；`service_test.go:188-199` | 单表 INSERT，无需事务 |
| 表结构 `todo_item` 8 字段/索引 pk_、idx_、无外键 | ✅ | design §5.1.1.1 | `db/migration/001_create_todo_item.sql:2-13` | 与系分字段、类型、默认值逐项一致 |
| 监控埋点/灰度开关（design §7.2/§7.3） | ⚠️ | design §7.2 方案A 灰度开关、§7.3 开关+回滚、§6.5 埋点 | 全仓无开关/埋点实现；`impl.md:79` 说明未引入 SDK | 见 P1 |

---

## 4. Step 3 — 可读性检查

> 适配性核对（Go 代码；A 系列 Java 专属项标 N/A）。

| 结果 | 说明（违规写 Ax.x 与 `path:行`） |
|------|--------------------------------|
| ✅ A1 | UTF-8、无 Tab、`gofmt` 无差异；A1.1/A1.3 按 Go 包命名习惯适配 |
| ✅ A2 | import 分组（标准库/三方/内部）与 `gofmt` 顺序一致，无通配导入 |
| ✅ A3 | 缩进/括号/空行符合 gofmt；行宽 ≤120（A3.4 抽查 `cmd/todo/main.go`、`handler.go` 最长行 101 字符） |
| ✅ A4 | 导出类型/方法大驼峰，常量/错误码大写；测试命名 `Test<Type>_should_<expect>_when_<cond>` |
| ⚠️ A5/A7 | `handler.go:98` 忽略 `Encode` 错误（P2，见 §5）；Go 导出标识符多数有注释，`apiResponse`/`createTodoRequest` 未导出故无强制 Javadoc（N/A） |
| N/A | A6.1/A6.2/A6.3/A6.5（Java 专属语法） |
| P2 | `handler.go:90` 用 `map[string]interface{}{"id": ...}` 构造出参，建议改用强类型 struct，避免键名无编译期约束 |

---

## 5. Step 4 — 可靠性检查

| 域 | 参考 | 结果 | 等级 | 说明（列命中 ID 或「已扫无命中」） |
|----|------|------|------|-------------------------------------|
| 可靠性 | `reliability-checklist.md` G1–G18 | ❌ | P1/P2 | G9.2 缺少 HTTP/DB 超时（`main.go:67` 无超时配置）；G8.4 无优雅关闭；G16.2 失败日志缺耗时；G17.1 未实现系分 §7.3 灰度/应急开关；G14.3 写入本地时间 DATETIME。G1/G2/G3/G5/G6/G7/G10/G11.4/G12/G15 与本次纯 INSERT 变更 N/A 或已扫无命中 |
| 安全 | `security-checklist.md` S1–S10 | ❌ | P0/P2 | **S8.1（P0）**：`cmd/todo/main.go:22-38` 默认鉴权完全信任客户端可伪造的 `X-User-Id/X-Tenant-Id/X-Permissions`，可直接绕过登录与 `todo:create` 权限；**G14.2（P0）**：`tenant_id/user_id` 来自该可伪造头部，可跨租户写数据。S1.1 SQL 注入：`repository.go:26-40` 全 `?` 参数化 ✅；S9.2 日志不打印描述正文 ✅；S1.2/S2/S3/S4/S5/S6/S7/S10 变更无关或已扫无命中 |
| Bug 模式 | `bug-pattern-checklist.md` B/M/I（120） | ⚠️ | P2 | 预扫 `scan-all-rules.sh`：No findings（Go 文件不在脚本覆盖范围）。LLM 补扫 Go 等价风险：`handler.go:98` 忽略写出错误；`handler_test.go:72` 类型断言未做 ok 判断可能 panic（测试代码）；其余 Java 语法/API 专属规则 N/A |

---

## 6. Step 5 — 自定义扩展检查

| 域 | 参考 | 结果 | 等级 | 说明（列命中 ID 或「未启用自定义规则」） |
|----|------|------|------|------------------------------------------|
| 自定义扩展 | `customized-checklist.md` U* | N/A | - | N/A(未启用自定义规则) |

---

## 7. 结论

- **合并建议**：**阻止合并**（存在 1 个 P0 鉴权绕过；修复后可合并）
- **P0**：
  1. **S8.1 / G14.2** `cmd/todo/main.go:22-38` — 默认 `headerAuthenticator` 无条件信任 `X-User-Id`、`X-Tenant-Id`、`X-Permissions` 请求头；服务直接监听 `:8080` 时任何人可伪造身份与权限，绕过登录态（R01）和垂直权限（R02），并可伪造 `tenant_id`/`user_id` 跨租户写入（R05）。
- **P1**：
  1. **G9.2 / S3.3** `cmd/todo/main.go:67` — `http.ListenAndServe` 使用默认零值超时配置（无 `ReadHeaderTimeout`/`ReadTimeout`/`WriteTimeout`），存在慢速连接（Slowloris）拖垮连接与请求长期占用 DB 的风险；DB 调用仅继承请求 ctx，无显式查询超时。
  2. **G17.1 / design §7.2–§7.3** — 系分要求的按租户灰度与紧急关闭开关未落地（`impl.md:79` 已说明无 SDK 依赖）；上线前需补齐可秒级关闭的开关或明确由网关/部署层承载。
- **P1/P2（补充）**：
  1. **G8.4** `cmd/todo/main.go:47-70` — 无信号处理与 `http.Server.Shutdown` 优雅关机，发布/回滚时在途请求会被直接中断；`db.Close` 依赖 main 退出。
  2. **G16.2** `internal/todo/service.go:62-69` — 失败日志未带 `costMs`（系分 §6.5 要求失败日志记录错误码、原因、耗时）。
  3. **P2** `internal/todo/handler.go:47-50` — 405 响应无 JSON 响应体、无 `Content-Type`，与统一出参约定不一致。
  4. **P2** `internal/todo/handler.go:98` — `_ = json.NewEncoder(w).Encode(resp)` 丢弃写错误，无任何日志。
  5. **P2** `internal/todo/handler.go:64-66` — 所有 JSON 解码失败（含请求体超 16KB）统一映射为 `TODO_001`（事项名称不能为空），错误语义有误导；系分允许该映射，建议后续细化错误码。
  6. **P2** `internal/todo/handler_test.go:72` — `data["id"].(float64)` 未做 `ok` 判断，响应结构异常时测试 panic 而非给出清晰失败信息。
  7. **P2** `internal/todo/service.go:57-58` — `time.Now()` 本地时区写入 DATETIME（G14.3），跨时区/主从比较需确认应用与 DB 时区一致。
  8. **P2** `internal/todo/handler.go:90` — 出参 `Data` 用 `map[string]interface{}`，建议强类型结构体。
- **一句话**：`核心功能（F01/W01）与系分一致、单测与静态检查通过，但默认鉴权头可伪造构成 P0 鉴权绕过，需先改为可信登录态校验（网关签名/Token 校验或强制内网隔离）再合并。`

---

## 7.1 问题片段（必填）

> 本次变更为 Go 代码，以下为对应 Go 片段（非 Java 文件中问题，按等价方式提供带行号片段）。

- **P0** `S8.1` / `G14.2` `cmd/todo/main.go:22-38` — 身份与权限完全取自可伪造的客户端请求头，无签名/Token 校验，服务直接监听时构成鉴权绕过与跨租户写入。
  片段范围：`cmd/todo/main.go:22-38`

```go
L22|func (headerAuthenticator) Authenticate(r *http.Request) (todo.AuthContext, bool) {
L23|	userID, err := strconv.ParseInt(r.Header.Get("X-User-Id"), 10, 64)
L24|	if err != nil || userID <= 0 {
L25|		return todo.AuthContext{}, false
L26|	}
L27|	tenantID, err := strconv.ParseInt(r.Header.Get("X-Tenant-Id"), 10, 64)
L28|	if err != nil || tenantID < 0 {
L29|		return todo.AuthContext{}, false
L30|	}
L31|	permissions := make([]string, 0)
L32|	for _, p := range strings.Split(r.Header.Get("X-Permissions"), ",") {
L33|		if trimmed := strings.TrimSpace(p); trimmed != "" {
L34|			permissions = append(permissions, trimmed)
L35|		}
L36|	}
L37|	return todo.AuthContext{UserID: userID, TenantID: tenantID, Permissions: permissions}, true
L38|}
```

- **P1** `G9.2` `cmd/todo/main.go:66-70` — `http.ListenAndServe` 无任何超时与优雅关闭配置。
  片段范围：`cmd/todo/main.go:66-70`

```go
L66|	slog.Info("todo service listening", "addr", addr)
L67|	if err := http.ListenAndServe(addr, mux); err != nil {
L68|		slog.Error("todo service stopped", "error", err)
L69|		os.Exit(1)
L70|	}
```

- **P1** `G17.1` `cmd/todo/main.go:57-60` — 未提供系分 §7.3 要求的灰度/应急关闭开关。
  片段范围：`cmd/todo/main.go:57-60`

```go
L57|	mux := http.NewServeMux()
L58|	repo := todo.NewMySQLRepository(db)
L59|	svc := todo.NewTodoServiceImpl(repo)
L60|	mux.Handle("/api/todo/create", todo.NewHandler(svc, headerAuthenticator{}))
```

- **P2** `G16.2` `internal/todo/service.go:61-69` — 失败日志无耗时字段。
  片段范围：`internal/todo/service.go:61-69`

```go
L61|	id, err := s.repo.Insert(ctx, item)
L62|	if err != nil {
L63|		s.logger.Error("create todo failed: repository insert error",
L64|			"code", CodeInternalError,
L65|			"tenantId", item.TenantID,
L66|			"userId", item.UserID,
L67|			"error", err)
L68|		return CreateTodoResponse{}, newBizError(CodeInternalError, err)
L69|	}
```

- **P2** `A5` `internal/todo/handler.go:94-99` — 忽略响应写出错误。
  片段范围：`internal/todo/handler.go:94-99`

```go
L94|// writeResponse 输出 JSON 响应。
L95|func writeResponse(w http.ResponseWriter, status int, resp apiResponse) {
L96|	w.Header().Set("Content-Type", "application/json; charset=utf-8")
L97|	w.WriteHeader(status)
L98|	_ = json.NewEncoder(w).Encode(resp)
L99|}
```

- **P2** `handler.go:47-50` — 405 响应无统一出参。
  片段范围：`internal/todo/handler.go:47-50`

```go
L47|	if r.Method != http.MethodPost {
L48|		w.WriteHeader(http.StatusMethodNotAllowed)
L49|		return
L50|	}
```

- **P2** `handler_test.go:72-74` — 未校验类型断言结果。
  片段范围：`internal/todo/handler_test.go:72-74`

```go
L72|	if data["id"].(float64) != 1 {
L73|		t.Fatalf("expected data.id 1, got %v", data["id"])
L74|	}
```

- **P2** `handler.go:64-66` — 解码错误与名称为空复用同一错误码。
  片段范围：`internal/todo/handler.go:64-66`

```go
L64|	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
L65|		h.logger.Warn("create todo rejected: decode request body failed", "code", CodeTitleEmpty, "error", err)
L66|		writeResponse(w, http.StatusOK, apiResponse{Result: CodeTitleEmpty, Msg: errorMessages[CodeTitleEmpty]})
```

---

## 8. 修复任务列表

### P0

- [ ] **P0** `cmd/todo/main.go:22-38` — 将 `headerAuthenticator` 改为校验网关签发的可信登录态（如验签 Token/JWT 或读取经网关签名并验签透传的上下文），禁止无条件信任客户端自定义头；网关必须剥离外部同名请求头，或限定服务仅内网可达

### P1

- [ ] **P1** `cmd/todo/main.go:67` — 改用 `http.Server{ReadHeaderTimeout, ReadTimeout, WriteTimeout, IdleTimeout}` 并调用 `ListenAndServe`，DB 操作加显式超时（如 `context.WithTimeout`）
- [ ] **P1** `cmd/todo/main.go:57-60` — 按系分 §7.2/§7.3 增加灰度/应急开关（配置中心或环境变量控制关闭后返回统一"功能暂不可用"错误码）
- [ ] **P1** `cmd/todo/main.go:47-70` — 增加信号监听与 `server.Shutdown(ctx)` 优雅关闭及 `db.Close`

### P2（可选）

- [ ] **P2** `internal/todo/service.go:62-69` — 失败日志补充 `costMs` 字段
- [ ] **P2** `internal/todo/handler.go:47-50` — 405 返回统一出参 JSON 并设置 `Content-Type`
- [ ] **P2** `internal/todo/handler.go:90` — 出参 `Data` 改为强类型结构体
- [ ] **P2** `internal/todo/handler.go:98` — 处理 `Encode` 错误并记录日志
- [ ] **P2** `internal/todo/handler.go:64-66` — 区分请求体超限/非法 JSON 与事项名称为空的错误码
- [ ] **P2** `internal/todo/handler_test.go:72` — 类型断言增加 `ok` 判断
- [ ] **P2** `internal/todo/service.go:57-58` — 明确时区策略（统一 UTC 或与 DB 时区对齐）
