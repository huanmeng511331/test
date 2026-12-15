# Code Review Report

> **Change** 内部待办事项记录（最小闭环：新增待办） · **分支/Commit** `task/DEV-d885ee0d-78e2-11f1-8f3f-75954cb1c56f-46e129b2-f0ca-41eb-981c-d46c774235f2` / `c1e5026` · **日期** `2026-12-15` · **审查者** AI（技能 `dtazziboot-java-code-review` v1.1.0，SDD 结构化审查）
>
> **AI**：等级 **P0 / P1 / P2**；G/S 以 checklist 行内定义为准；Bug 模式 Blocker→P0、Major→P1、Info→P2。`scan-all-rules.sh` 已在 LLM 审查前执行（输出 `No findings. 52/222 rules scanned`，规则均为 Java 语法模式，对 Go 无匹配），脚本未覆盖项全部由 LLM 逐条人工核对并写入 [2026-12-15-cr-checklist.md](./2026-12-15-cr-checklist.md)。
>
> **⚠️ Java 守卫与语言适配声明（重要）**：本次变更 **0 个 `.java` 文件**（26 个变更文件全部为 Go/SQL/HTML/Markdown），触发技能 Java 守卫。依据本任务最高优先级约束（产物强制输出、全流水线禁止阻塞），按技能 SDD 结构化方法论**适配到 Go** 完成审查——与系分第 2 章选型（方案 A：Go 标准库，明确否决 Java Spring Boot）及 impl.md 决策 D1 一脉相承。Java 专属条目以 `N/A(语言不适用)` 核销，语言无关条目按概念等价核对。§7.1 问题片段为 `.go`/`.html`（对应模板 `.java` 片段要求的语言适配）。

---

## 1. 审查范围

| 项 | 值 |
|----|-----|
| `.java` 文件数 | **0**（全部为 Go 17 / 测试 8 / SQL 1 / HTML 1 / 配置 2 / 文档 2，按 26 个 git 变更文件计） |
| 变更行数 | `+2076 / -0`（commit `c1e5026`，26 files changed） |
| 审查驱动源 | `.agents/20261215-目标_.../2026-12-15-cr-checklist.md`（Step 1 队列 27 项，跳过 3 项文档/生成物，24 项完成核销，`⬜` 归零） |

| 类/接口（Go） | 路径 | 角色 |
|---------------|------|------|
| `main` / `run` / `openDB` | `cmd/todo-server/main.go` | 进程入口：DB 装配/连接池/优雅退出 |
| `TodoItem` | `internal/todo/model.go` | 实体（表 todo_item 六字段） |
| `BizError` + `CodeXxx` | `internal/todo/errors.go` | 错误码 TODO_001~999 与业务错误 |
| `normalizeTitle` / `validateDescription` | `internal/todo/validate.go` | R01/R02 校验（UTF-8 字符计数） |
| `TodoItemRepository` | `internal/todo/repository.go` | DAO 接口 |
| `MySQLTodoItemRepository.Insert` | `internal/todo/mysql_repository.go` | 参数化 INSERT（R04） |
| `todoItemServiceImpl.AddItem` | `internal/todo/service.go` | S01：组装/creator 防御/2s 写超时 |
| `TodoHandler.AddItem` / `writeJSON` | `internal/todo/handler.go` | W01 入口 + 统一出参 |
| `RequireLogin` | `internal/todo/auth.go` | 登录拦截 + creator 注入（R03） |
| `CreateEnabled` | `internal/todo/switch.go` | 7.3 开关 |
| `AccessLog` / `respRecorder` | `internal/todo/access_log.go` | 访问日志/traceId 中间件 |
| `NewServer` | `internal/todo/server.go` | 路由与中间件装配 |
| `webconsole.Handler` + `index.html` | `internal/webconsole/` | 交互层表单页 |
| `todo_item` DDL | `db/todo_item.sql` | 建表语句 |
| 测试 ×8（32 方法/55 RUN） | `internal/todo/*_test.go` | 单测（离线、AAA、表驱动） |

**验证证据（本次审查实际执行，go1.23.4 临时工具链 /tmp）**：
- `go build ./internal/... ./cmd/...` → **通过**；`go vet` → **通过**；`gofmt -l internal cmd` → **无输出**
- `go test ./internal/... -count=1` → **ok（0.006s），55 个 RUN 全过、0 FAIL**
- 真实二进制冒烟（无 MySQL 环境）：启动连通性检查快速失败，结构化 ERROR `ping mysql ... connection refused`，退出码 1 —— 与 impl.md §6.2 声明一致

---

## 2. 问题计数

| P0 | P1 | P2 |
|----|----|-----|
| 0 | 1 | 6 |

> **blocker_count = 0**（P0 数量；已写入 `.agents/changes/task-DEV-d885ee0d-78e2-11f1-8f3f-75954cb1c56f-46e129b2-f0ca-41eb-981c-d46c774235f2/run_context.json`）

---

## 3. Step 2 — 功能（REQ）

> 完整 17 条 REQ 及证据见 checklist Step 2（每条含 spec 原文摘录 + 关联文件 + `path:line`/测试证据）。摘要：

| REQ | 结果 | 证据摘要 |
|-----|------|----------|
| REQ-01 F01/W01/S01 创建链路 | ✅ | handler.go:68-127 → service.go:45-67 → mysql_repository.go:24-34；server_test.go:125-166 真实 TCP 往返 |
| REQ-02 R01 名称必填 1~128 | ✅ | validate.go:17-23 + validate_test.go:27-74（0/空白/128/129） |
| REQ-03 R02 描述 ≤2048 | ✅ | validate.go:26-31 + validate_test.go:91-112 |
| REQ-04 R03 creator 取登录态、伪造无效 | ✅ | auth.go:18-29 + handler_test.go:69-85（body 携带 creator_id/creator/userId 全被忽略） |
| REQ-05 R04 SQL 参数化 | ✅ | mysql_repository.go:10,25-26 + 守卫测试 mysql_repository_test.go:10-26 |
| REQ-06 R05 允许重复 | ✅ | DDL 无唯一约束、无去重逻辑 |
| REQ-07 统一出参/错误码 TODO_{SEQ} | ✅ | errors.go:7-35 + handler.go:36-40,139-149（TODO_004/998 为编码补充，格式一致、场景正当，见 impl.md 附录 A） |
| REQ-08 表结构 | ✅ | DDL 与 5.1.1.1 逐字段一致（类型/约束/索引/引擎/字符集） |
| REQ-09 边界防护（64KB/2s/池/优雅退出） | ✅ | handler.go:81-91、service.go:61、main.go:35-48,92-105 |
| REQ-10 /api/** 登录拦截 401 | ✅ | server.go:22 + server_test.go:47-69,88-102 |
| REQ-11 日志脱敏 | ✅ | handler.go:114-119 + handler_test.go:281-311（断言 description 不落日志） |
| REQ-12 访问日志+traceId | ✅ | access_log.go:35-58 + access_log_test.go:18-91 |
| REQ-13 开关止血 503/维护中 | ⚠️ | 功能达成（handler.go:70-73 + handler_test.go:195-217），但 env 承载不可热更 → R2 |
| REQ-14 Web 表单页（防抖/401 提示） | ✅ | index.html:49-87 + server_test.go:104-123 |
| REQ-15 可监控（metrics 平台） | ⚠️ | 指标数据在访问日志；平台导出未接 → R3 |
| REQ-16 可灰度（用户白名单） | ⚠️ | 全局开关替代 → R4 |
| REQ-17 HTTPS/SSO（部署层） | N/A | 部署配置层承接，代码无反证 |

**功能结论**：F01 最小闭环完整落地，R01~R05 业务规则全部满足且有测试佐证；3 个 ⚠️ 均为「系分非功能项的实现通道折衷」，不构成功能性不符（无 P0）。

---

## 4. Step 3 — 可读性检查

| 结果 | 说明 |
|------|------|
| ✅ | `gofmt -l` 零差异；import 分组有序无通配；命名遵循 Go 惯例（导出 PascalCase/包内 camelCase/常量语义化）；全部导出符号均有 doc comment；无空错误分支。A6/A7 及 Tab 缩进禁令为 Java 专属规约，按语言适配核销 N/A（偏差已在 impl.md 附录 A 声明）。 |

---

## 5. Step 4 — 可靠性检查

| 域 | 参考 | 结果 | 等级 | 说明 |
|----|------|------|------|------|
| 可靠性 | `reliability-checklist.md` G1–G17（+G18 未定义） | ⚠️ | P2 | 51 条逐条核销：48 ✅/N/A；命中 G17.1（R2 开关 env 热更）、G16.1（R3 metrics 导出）、G15.3（R4 白名单灰度）。G2.1 无幂等键为系分 A07 明示豁免（spec 优先，非缺陷） |
| 安全 | `security-checklist.md` S1–S10 | ⚠️ | **P1**+P2 | 31 条逐条核销：28 ✅/N/A；命中 S10.1（R1 CSRF，P1）、S9.1（R5 默认 DSN，P2）。SQL 参数化/鉴权/日志脱敏/crypto/rand 均通过并有测试 |
| Bug 模式 | `bug-pattern-checklist.md` B/M/I（120） | ✅/N/A | — | 预扫 `No findings. 52/222 rules scanned`（Java 语法模式对 Go 无匹配）；LLM 逐条人工核销：12 条语言无关等价物 ✅（B008/B022/B030/B031/B041/B046/B050/B075/B080/M004/M007/M016），其余 108 条 N/A(Java 特定) |

---

## 6. Step 5 — 自定义扩展检查

| 域 | 参考 | 结果 | 等级 | 说明 |
|----|------|------|------|------|
| 自定义扩展 | `customized-checklist.md` U* | N/A | — | N/A(未启用自定义规则)（清单仅含示例项 U1.1，U2 节为空） |

---

## 7. 结论

- **合并建议**：**修复后合并**（无 P0 阻塞；P1×1 建议合并前修复，成本低）
- **P0**：无
- **P1**：
  1. **R1 / S10.1** `internal/todo/handler.go:83` — W01 写接口无 CSRF 防护：JSON 解码不校验 Content-Type/Origin。系分 6.2 明示「登录态在网关/Cookie 侧」，若网关以浏览器 Cookie 会话认证（A02 待确认），攻击者页面可经 `enctype="text/plain"` 简单跨站表单携带 JSON 文本提交（不触发 CORS 预检），浏览器自动携带会话 Cookie → 网关注入 X-User-Id → 以受害者身份创建待办。建议：解码前校验 `Content-Type: application/json`，或校验 Origin/Referer 同源，或由网关统一注入 CSRF token。
- **P2**：
  1. **R2 / G17.1** `internal/todo/switch.go:15` — 开关仅环境变量承载，进程运行期环境不可外部热更，「秒级生效」需接入配置中心（impl.md 附录 B-2 已记录单点替换路径；系分 7.3 本身允许「配置中心/环境变量」通道）。
  2. **R3 / G16.1** `internal/todo/access_log.go:49` — 可监控指标以结构化访问日志承载（code/status/duration_ms，符合系分 6.5「统计基于访问日志」口径），但 metrics 平台直接导出未实现（假设 A10 环境不可用）。
  3. **R4 / G15.3** `internal/todo/handler.go:70` — 用户白名单灰度（系分 7.2 方案②）未实现，以全局开关 TODO_CREATE_ENABLED 承接（impl.md 附录 B-2 已记录）。
  4. **R5 / S9.1** `cmd/todo-server/main.go:30` — 默认 DSN 内置开发态凭证 `todo:todo@tcp(127.0.0.1:3306)/todo`；生产建议强制显式 TODO_DB_DSN（缺失即启动失败），避免缺省凭证进入生产配置。
  5. **R6 / G13.3（G16.3）** `cmd/todo-server/main.go:53` — 进程退出错误日志走 `slog.Default()`（text 格式、stderr），与 `main.go:61` 创建的 JSON logger（stdout、采集约定）通道不一致，影响日志采集归一。
  6. **R7 / 可观测性小项** `internal/todo/access_log.go:51` — `user_id` 直接取原始请求头（未 trim，且非 /api 路径未经校验），与中间件注入的规范化值不一致；建议改读 ctx 值。
- **一句话**：功能与测试质量高（R01–R05 全过、32 测试/真实 TCP 往返、参数化 SQL 与日志脱敏有守卫测试），无阻塞缺陷；主要风险集中在部署形态依赖项（CSRF 加固、开关热更、metrics 导出），均为低成本可收敛项。

---

## 7.1 问题片段（必填）

> 语言适配：本次无 `.java` 文件，片段为 `.go`/`.html`（非 Java 场景按模板以实际语言呈现，行号真实）。

### R1 — **P1** `S10.1` `internal/todo/handler.go:74-91` — 写接口未校验 Content-Type/Origin，Cookie 会话场景可被跨站简单请求伪造写入

```go
L74|	// 登录态（R03）：creator_id 一律取中间件注入的登录用户标识；此处为防御兜底。
L75|	creatorID, ok := creatorIDFromContext(r.Context())
L76|	if !ok {
L77|		writeJSON(w, http.StatusUnauthorized, CodeUnauthorized, msgUnauthorized, nil)
L78|		return
L79|	}
L80|	// 请求体上限（系分 6.3：64KB）。
L81|	r.Body = http.MaxBytesReader(w, r.Body, maxRequestBodyBytes)
L82|	var req AddItemHTTPRequest
L83|	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {   // ← 不区分 Content-Type/Origin，
L84|		var maxErr *http.MaxBytesError                                  //    text/plain 跨站表单亦可解析成功
L85|		if errors.As(err, &maxErr) {
L86|			writeJSON(w, http.StatusBadRequest, CodeBadRequest, msgBodyTooLarge, nil)
L87|		} else {
L88|			writeJSON(w, http.StatusBadRequest, CodeBadRequest, msgBodyMalformed, nil)
L89|		}
L90|		return
L91|	}
```

关联前端（同源调用本身无防护诉求，风险在网关 Cookie 会话 + 跨站伪造）：`internal/webconsole/index.html:60-64`

```html
L60|    fetch('/api/todo/item', {
L61|      method: 'POST',
L62|      headers: { 'Content-Type': 'application/json' },
L63|      body: JSON.stringify({ title: title, description: description })
L64|    })
```

### R2 — **P2** `G17.1` `internal/todo/switch.go:14-21` — 开关每请求读 env，但运行中进程环境不可外部热更，「秒级生效」依赖配置中心

```go
L14|// CreateEnabled 读取创建入口开关：环境变量缺省视为开启；显式配置 false/0 时关闭。
L15|// 每次调用实时读取环境变量（或配置中心下发值），支持开关免发版、秒级止血（系分 7.3 可应急）。
L16|func CreateEnabled() bool {
L17|	value := strings.TrimSpace(os.Getenv(createEnabledEnv))
L18|	if value == "" {
L19|		return true
L20|	}
L21|	enabled, err := strconv.ParseBool(value)
L22|	return err == nil && enabled
L23|}
```

### R3 — **P2** `G16.1` `internal/todo/access_log.go:49-57` — 指标以访问日志承载，未接 metrics 平台导出（A10）

```go
L49|		logger.Info("http access",
L50|			"trace_id", traceID,
L51|			"user_id", r.Header.Get(creatorIDHeader),
L52|			"method", r.Method,
L53|			"path", r.URL.Path,
L54|			"status", recorder.status,
L55|			"code", recorder.bizCode,
L56|			"duration_ms", float64(time.Since(start))/float64(time.Millisecond),
L57|		)
```

（L51 同为 R7：user_id 取原始头而非 ctx 规范化值。）

### R4 — **P2** `G15.3` `internal/todo/handler.go:69-73` — 止血开关达成，但用户白名单灰度（系分 7.2 方案②）未实现

```go
L69|	// 可应急开关（系分 7.3）：关闭时创建入口返回“系统维护中”，页面只读提示，不影响进程健康。
L70|	if !h.enabled() {
L71|		writeJSON(w, http.StatusServiceUnavailable, CodeMaintenance, msgMaintenance, nil)
L72|		return
L73|	}
```

### R5 — **P2** `S9.1` `cmd/todo-server/main.go:27-31` — 默认 DSN 内置开发态凭证

```go
L27|// 服务配置默认值。
L28|const (
L29|	defaultServerAddr = ":8080"
L30|	defaultDBDSN      = "todo:todo@tcp(127.0.0.1:3306)/todo?charset=utf8mb4&parseTime=true&loc=Local"
L31|)
```

### R6 — **P2** `G13.3/G16.3` `cmd/todo-server/main.go:51-61` — 退出错误日志走 slog.Default()（text/stderr），与 JSON logger（stdout）通道不一致

```go
L51|func main() {
L52|	if err := run(); err != nil {
L53|		slog.Error("todo-server exited with error", "err", err)   // ← slog.Default()：text 格式、stderr
L54|		os.Exit(1)
L55|	}
L56|}
...
L60|	// 结构化 JSON 日志输出到 stdout（内部日志采集约定）。
L61|	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
```

---

## 8. 修复任务列表

### P0

- 无待修复项（blocker_count = 0）。

### P1

- [ ] **P1** `internal/todo/handler.go:83` — 在 JSON 解码前校验 `Content-Type: application/json`（或校验 Origin/Referer 同源 / 由网关注入 CSRF token），阻断 text/plain 跨站表单伪造 W01 写入（S10.1）。
- [ ] **P1** `internal/webconsole/index.html:60` — （与上一条配套）按网关最终认证形态确认是否需携带 CSRF token 或 SameSite 属性要求，并在网关侧落实。

### P2（可选）

- [ ] **P2** `internal/todo/switch.go:15` — 接入配置中心实现开关热更（秒级生效），保留 env 作为兜底通道（G17.1，impl.md 附录 B-2）。
- [ ] **P2** `internal/todo/access_log.go:49` — 增加 metrics 平台导出（QPS/P99/错误率、连接池指标），当前以访问日志承载（G16.1，假设 A10）。
- [ ] **P2** `internal/todo/handler.go:70` — 实现用户白名单灰度（系分 7.2 方案②），替换全局开关承载（G15.3）。
- [ ] **P2** `cmd/todo-server/main.go:30` — 生产部署强制显式 TODO_DB_DSN（缺省时启动失败），开发态缺省仅保留在本地（S9.1）。
- [ ] **P2** `cmd/todo-server/main.go:53` — 将 main 的退出错误日志统一走 JSON logger（stdout 采集通道）（G13.3/G16.3）。
- [ ] **P2** `internal/todo/access_log.go:51` — user_id 改读中间件注入的 ctx 规范化值，保持日志字段一致性。

---

## 附：审查方法与证据说明

| 项 | 说明 |
|----|------|
| 审查方法 | 技能 `dtazziboot-java-code-review` v1.1.0 SDD 流程（Step 1 队列 → 预扫 → Step 2–5 逐条核销 → 收口），因变更无 `.java` 文件按任务硬性约束适配到 Go（详见文首声明）；驱动源 [2026-12-15-cr-checklist.md](./2026-12-15-cr-checklist.md)（202 个规则 ID + 17 REQ + 7 可读性条目全部核销，`⬜` 归零） |
| 自动化预扫 | `scan-all-rules.sh cmd/todo-server internal/todo internal/webconsole db` → `No findings. 52/222 rules scanned`（Java 语法模式，对 Go 无匹配；未覆盖项全部人工核销） |
| 动态验证（本次实跑） | go1.23.4（/tmp 临时工具链）：`go build` ✅ / `go vet` ✅ / `gofmt -l` 无输出 ✅ / `go test ./internal/... -count=1` 全过（55 RUN/0 FAIL）✅ / 真实二进制冒烟（无 DB → 启动 ping 快速失败，ERROR 结构化日志，退出码 1）✅ |
| 未验证项（环境限制） | MySQL 真实 INSERT 路径（无 MySQL 实例，impl.md §6.3 已列人工验证清单）；浏览器端表单交互（静态页） |
