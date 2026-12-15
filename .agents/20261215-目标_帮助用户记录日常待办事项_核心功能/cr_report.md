# Code Review Report

> **Change** `20261215-目标_帮助用户记录日常待办事项_核心功能`（新增待办事项最小闭环） · **分支/Commit** `task/DEV-d885ee0d-78e2-11f1-8f3f-75954cb1c56f-6d076d68-f07d-4615-a767-c1bff5e3849d` / `ec8ea69` · **日期** `2026-12-15` · **审查者** AI
>
> **等级**：P0 / P1 / P2；G/S 以 checklist 行内定义为准；Bug 模式以 `bug-pattern-checklist.md` 表头为准（Blocker→P0、Major→P1、Info→P2）。
>
> **技术栈说明（技能适配）**：本次变更**不包含任何 `.java` 文件**（系分文档中虽出现 Java/Service 风格描述，但实际工程为 Go 项目 `module todoapp`，go 1.21，代码位于 `internal/todo/*.go`）。按 `dtazziboot-java-code-review` 的 Java 守卫，纯 Java 审查应终止；因本次任务明确要求输出评审报告，故**沿用同一套 checklist（A/G/S/B/M/I/自定义）对 Go 变更逐文件审查**，Java 语言专属条目（如 `@Override`、`@Transactional`、MyBatis `#{}`）标为 `N/A(非 Java)`，其余可靠性/安全/契约类条目按其语义等价核对 Go 实现。
>
> **自动化预扫**：已执行 `references/script/scan-all-rules.sh internal/todo docs/ARCHITECTURE.md docs/modules/todo/README.md sql/todo_item.sql go.mod`，输出 `=== No findings. 52/222 rules scanned ===`（脚本以 Java 规则为主，Go 代码命中率低，已按语义由 LLM 补扫）。
>
> **构建与单测**：`go vet ./internal/todo/` 通过；`go test ./internal/todo/ -v` 9 个用例全部 PASS（`todoapp/internal/todo ok`）。`go build ./...` 因仓库既有的根目录 `review_test.go` / `sort.go`（`package main` 无 `main` 函数）失败，属**本次变更范围之外**的既有环境问题，不作为本次评审结论。

---

## 1. 审查范围

| 项 | 值 |
|----|-----|
| `.java` 文件数 | `0`（变更语言为 Go，见顶部技能适配说明） |
| Go 文件数 | `6`（`internal/todo/*.go`） |
| 变更行数 | `+507 / -0`（commit `ec8ea69`，共 11 个文件） |
| SQL 文件数 | `1`（`sql/todo_item.sql`） |
| 文档文件数 | `3`（`design.md` 系分为基线，`impl.md`、`docs/*` 为产出） |

| 类/接口 | 路径 | 角色（可选） |
|---------|------|--------------|
| `TodoService` / `todoServiceImpl` | `internal/todo/service.go` | S01 业务服务 |
| `TodoController` / `APIResponse` / `CreateTodoData` | `internal/todo/controller.go` | W01 接口入口与统一响应 |
| `Repository` / `MemoryRepository` | `internal/todo/repository.go` | 持久层接口与实现 |
| `Todo` / `CreateTodoRequest` / `CreateTodoResponse` / `TenantContext` | `internal/todo/model.go` | 实体与模型 |
| `BizError` | `internal/todo/errors.go` | 业务错误码 |
| `TestCreateTodo*` / `TestControllerCreate` | `internal/todo/service_test.go` | 单元测试 |
| `todo_item` 建表 | `sql/todo_item.sql` | 数据模型 |
| `TodoController` | `docs/ARCHITECTURE.md`、`docs/modules/todo/README.md` | 文档 |
| `impl.md` | `.agents/20261215-目标_帮助用户记录日常待办事项_核心功能/impl.md` | 实现报告 |

执行队列（逐文件审查，无跳过）：
1. `internal/todo/model.go`
2. `internal/todo/errors.go`
3. `internal/todo/repository.go`
4. `internal/todo/service.go`
5. `internal/todo/controller.go`
6. `internal/todo/service_test.go`
7. `sql/todo_item.sql`
8. `docs/ARCHITECTURE.md`
9. `docs/modules/todo/README.md`
10. `.agents/20261215-目标_帮助用户记录日常待办事项_核心功能/impl.md`

---

## 2. 问题计数

| P0 | P1 | P2 |
|----|----|-----|
| 3 | 4 | 6 |

---

## 3. Step 2 — 功能（REQ）

### REQ-1: F01 新增待办事项（写入 `todo_item`）

Spec 来源：`design.md:35`「F01 新增待办事项｜P0｜核心功能：新增待办事项；任务信息：事项名称和描述｜写入 `todo_item`」；`design.md:105`「待办管理模块 → MySQL｜单条插入 `todo_item`」；`design.md:289` 时序图「Repo->>+DB: 参数化 INSERT」。

| Scenario | 结果 | Spec证据 | 代码证据 | 说明 |
|----------|------|----------|----------|------|
| title 去空白后非空（R01） | ✅ | `design.md:299` R01；`design.md:241` TODO_001 | `internal/todo/service.go:35-38`；`service_test.go:71-75` | 实现与单测一致 |
| title 长度 <= 128（R02） | ✅ | `design.md:300` R02 | `internal/todo/service.go:39-41`；`service_test.go:77-82` | 使用 `utf8.RuneCountInString`，与 varchar(128) 字符语义一致 |
| description 长度 <= 1024（R03） | ✅ | `design.md:301` R03 | `internal/todo/service.go:42-45`；`service_test.go:84-89` | 一致 |
| tenant_id 来自登录态且 > 0（R04） | ⚠️ | `design.md:302` R04；`design.md:244` TODO_004；`design.md:379`「需要登录态，由全局统一拦截器校验」 | `internal/todo/service.go:32-34`；`internal/todo/model.go:36-39` | 服务层校验 `TenantID > 0` 已实现，但未接入 HTTP 层/登录态拦截器绑定，`TenantContext` 完全由调用方传入，见 REQ-2 及 P0-2 |
| 允许同名待办（R05） | ✅ | `design.md:303` R05 | `internal/todo/service.go`（无唯一性校验）；`service_test.go:116-130` | 一致 |
| 写入 `todo_item`（MySQL，参数化 INSERT，1s 超时） | ❌ | `design.md:35`、`design.md:105`、`design.md:288-290`、`design.md:313`、`design.md:326` 技术选型 A（MySQL 推荐） | `internal/todo/repository.go:14-41` 仅有 `MemoryRepository`；注释 `repository.go:15`「生产环境替换为基于参数化 INSERT 的 MySQL 实现」 | **P0-1**：仅内存 map 存储，无 MySQL Repository 实现，重启丢失、多副本不一致，不满足系分「写入 `todo_item`」与「最小闭环：可落库」 |
| 写入失败返回 TODO_500 且有错误日志 | ⚠️ | `design.md:245` TODO_500；`design.md:313`「返回 TODO_500，记录错误日志，不落库」 | `internal/todo/service.go:55-58` | 错误码正确；但未记录任何错误日志（见 P1-1） |

### REQ-2: F02 创建结果反馈（W01 出参 `{code,msg,data}`）

Spec 来源：`design.md:36`「F02 创建结果反馈｜P0｜最小闭环：仅创建｜返回 id、title、description、gmtCreate」；`design.md:216-235` W01 接口详细设计；`design.md:258-269` 响应示例。

| Scenario | 结果 | Spec证据 | 代码证据 | 说明 |
|----------|------|----------|----------|------|
| 返回 id / title / description / gmtCreate | ✅ | `design.md:231-235` | `internal/todo/controller.go:16-21,45-54`；`service_test.go:43-69,132-147` | 字段齐全，JSON key 为 lowerCamelCase |
| gmtCreate 格式 `yyyy-MM-dd HH:mm:ss` | ✅ | `design.md:235` | `internal/todo/service.go:63` | 一致 |
| 成功 code=0，msg=SUCCESS | ✅ | `design.md:229-230`、`design.md:260-261` | `internal/todo/controller.go:6,46-47` | 一致 |
| 错误码映射 TODO_001~TODO_004 / TODO_500 | ⚠️ | `design.md:237-245`；`design.md:229`「code｜Integer｜结果码，0 表示成功」 | `internal/todo/errors.go:6-12`；`internal/todo/controller.go:10,36,41,43` | 错误码字符串值与系分一致，但响应 `code` 类型在成功时为 int 0、失败时为 string `TODO_001`，与系分「code 为 Integer」不一致（P1-2） |
| W01 HTTP 入口 `POST /api/todo/create` 与 JSON 入参解析 | ❌ | `design.md:166` W01 方法/路径；`design.md:216-223` URI 与 JSON Body 入参；`design.md:309`「请求体为空或 JSON 解析失败→返回参数错误」 | `internal/todo/controller.go:34` 仅提供 `Create(ctx, TenantContext, CreateTodoRequest)` 普通方法，仓库内无 `net/http` handler、无路由注册、无 JSON 解析 | **P0-2**：接口未对外暴露，无法通过 HTTP 调用；请求体解析/空 body 处理未实现 |

### REQ-3: 接口错误码与业务规则边界（系分 5.1.3.1 异常场景）

| Scenario | 结果 | Spec证据 | 代码证据 | 说明 |
|----------|------|----------|----------|------|
| 空/空白 title 返回 TODO_001 | ✅ | `design.md:310` | `internal/todo/controller.go:35-37`；`service.go:35-38` | 结果一致，但存在重复校验逻辑（P2-1） |
| description 未传视为空串 | ✅ | `design.md:311` | `internal/todo/model.go:25`；`service_test.go:104-114` | Go 零值天然满足 |
| 无效租户返回 TODO_004 | ⚠️ | `design.md:302,312` | `service.go:32-34`；`controller.go:35-37` | controller 空 body 预检优先级高于服务层租户校验，空请求+无效租户会返回 TODO_001 而非 TODO_004（P2-1） |
| 数据库超时 1s 快速失败 | ❌ | `design.md:313`、`design.md:364`「数据库访问设置 1s 超时」 | `internal/todo/service.go:55` 直接透传 `ctx`；`internal/todo/repository.go:28` `_ context.Context` 忽略超时 | **P1-3**：无超时控制；MySQL 实现缺失下当前以内存代替 |

### REQ-4: 表结构 `todo_item`（系分 5.1.1.1）

| Scenario | 结果 | Spec证据 | 代码证据 | 说明 |
|----------|------|----------|----------|------|
| 字段/类型/约束/默认值一致 | ✅ | `design.md:188-195` | `sql/todo_item.sql:2-9` | id/tenant_id/title/description/gmt_create/gmt_modified 全部匹配 |
| 索引 `idx_todo_item_tenant_gmt` | ✅ | `design.md:199` | `sql/todo_item.sql:10` | 一致 |
| 主键约束名 `pk_todo_item` | ⚠️ | `design.md:198`「PK: `pk_todo_item` (id)」 | `sql/todo_item.sql:9` `PRIMARY KEY (id)`（未命名） | P2-3，语义等价但约束名未对齐系分 |
| 无外键/触发器/枚举/timestamp/float | ✅ | `design.md:203` | `sql/todo_item.sql:1-11` | 符合 |

### REQ-5: 非功能要求（6.4 安全 / 6.5 监控 / 7.1-7.3 变更三板斧）

| Scenario | 结果 | Spec证据 | 代码证据 | 说明 |
|----------|------|----------|----------|------|
| 登录态/租户注入 | ⚠️ | `design.md:26`、`design.md:379` | 无 HTTP 层拦截器绑定代码 | 归入 P0-2 |
| 监控埋点（调用量/耗时/结果码） | ❌ | `design.md:389`、`design.md:396` | 代码中无 metrics/日志埋点 | **P1-4**（清单 G16.1 标 P0，评审按最小闭环内的观测增强降级为 P1 跟踪） |
| 日志（traceId、tenant_id、结果码、耗时、异常堆栈） | ❌ | `design.md:390`、`design.md:386`「日志仅打印租户标识与错误码」 | `service.go:56-58` 无任何日志 | **P1-1** |
| 应急开关 `todo.create.enabled` | ❌ | `design.md:405` | 代码中无开关判断 | **P0-3**（G17.1 清单等级 P0） |
| 可灰度（按 tenant_id 尾号） | N/A | `design.md:400-402` | — | 依赖服务入口与开关框架，当前阶段未落地，随 P0-2/P0-3 一并补齐 |

### REQ-6: 实现报告 `impl.md` 与实际一致性

| Scenario | 结果 | Spec证据 | 代码证据 | 说明 |
|----------|------|----------|----------|------|
| 声称「可落库 / 生产替换 MySQL」 | ⚠️ | `impl.md:40`、`impl.md:50`「MySQL规范 ✅」、`impl.md:53` 验证结论 | `internal/todo/repository.go:14-41` | 报告未披露「MySQL Repository 未实现、W01 HTTP 入口未实现」两项缺口，文档结论与实际交付存在偏差（P2-5） |

---

## 4. Step 3 — 可读性检查

> Go 工程，Java 风格规则（A1/A2/A3/A4 语法层）标 `N/A(非 Java)`；按 A4/A5 语义等价项核对 Go 命名与编码实践。

| ID | 结果 | 说明（违规写 Ax.x 与 `path:行`） |
|----|------|--------------------------------|
| A1.1-A1.3 | N/A(非 Java) | Go 源文件；`gofmt -l internal/todo/` 无输出，格式规范 |
| A2.1-A2.5 | N/A(非 Java) | — |
| A3.1-A3.8 | N/A(非 Java) | Go 使用 gofmt 约定；无 Tab 缩进 |
| A4.1-A4.7 | ✅ | Go 包名 `todo` 小写；导出类型 `TodoService`/`Todo` 大驼峰；常量 `MaxTitleLength`/`CodeEmptyTitle` 大驼峰 Go 惯例；测试 `TestCreateTodoXxx` |
| A5.1-A5.2 | ✅ | 接口注释完整，无空 catch（Go 无 catch；错误未吞但未日志见 P1-1） |
| A6（注释/命名清晰度） | ✅ | 注释引用系分章节与规则编号，便于追溯 |
| A7（一致性） | ⚠️ | `internal/todo/controller.go:35-37` 在 controller 重复实现 title 空校验，与 `service.go:35-38` 双份校验，职责边界模糊，见 P2-1 |

**P2-1** `controller.go:35-37` 重复校验，且优先级与服务层不同：空请求 + 无效租户返回 `TODO_001` 而非 `TODO_004`（系分 R01/R04 顺序在服务层先校验 R04，在 controller 先校验 R01，两处不一致）。
**P2-2** `controller.go:10` `APIResponse.Code interface{}`、`Data interface{}` 使用 `interface{}` 导致响应结构无类型约束，易在序列化/断言上出错（`service_test.go:141` 需类型断言即为例证）。
**P2-4** `model.go:13-20` `Todo` 实体未带 `json` tag，当前仅通过 `CreateTodoData` 出参使用；若后续直接序列化实体存在字段名不一致风险（低风险提示）。
**P2-5** `impl.md:42-53` 检查表均为 ✅，但 MySQL 实现、HTTP 入口、开关、监控均未落地，报告与交付不一致，建议补充「未实现清单」。

---

## 5. Step 4 — 可靠性检查

| 域 | 参考 | 结果 | 等级 | 说明（列命中 ID 或「已扫无命中」） |
|----|------|------|------|-------------------------------------|
| 可靠性 | `reliability-checklist.md` G1–G17 | ❌ | P0–P2 | 见下方明细 |
| 安全 | `security-checklist.md` S1–S10 | ⚠️ | P0–P1 | 见下方明细 |
| Bug 模式 | `bug-pattern-checklist.md` B/M/I（120） | ✅ | P0–P2 | 预扫 `scan-all-rules.sh`：`No findings. 52/222 rules scanned`；LLM 按语义补扫 Go 代码未见 B/M/I 命中 |

**可靠性明细**

- **G17.1**（P0，命中）：`internal/todo/service.go:31-65`、`controller.go:34-55` 无 `todo.create.enabled` 开关，系分 `design.md:405` 要求「开关：`todo.create.enabled`，关闭后 W01 返回 TODO_500，不写库」→ **P0-3**。
- **G16.2**（P1，命中）：`internal/todo/service.go:56-58` 仓储异常被丢弃，直接转 `TODO_500`，无日志/无 traceId/tenant_id，排障不可观测；系分 `design.md:390` 明确要求记录异常堆栈 → **P1-1**。
- **G16.1**（清单 P0，评审降为 P1 记录）：无调用量/耗时/成功失败指标埋点，`design.md:389`、`396` 要求 → **P1-4**。
- **G16.3**（P2）：无日志级别/内容规范落地（随 P1-1 一并修复）。
- **G16.4**（未命中）：无空 catch（Go），但错误被吞且无日志，见 P1-1。
- **G9.2**（P1，命中）：`internal/todo/service.go:55`、`repository.go:28` 无超时控制；系分 `design.md:313`、`364` 要求 1s 超时 → **P1-3**。
- **G9.1 / G9.3**（N/A）：本期无重试与外部网络调用编排。
- **G1/G2/G3/G4/G5/G6/G7**（N/A 或未命中）：纯 insert，无并发竞争（系分 `design.md:320` 明确不做幂等，重复提交可接受，G2.1 按设计豁免并记录）、无事务、MQ、缓存、定时任务；参数化 SQL 待 MySQL 实现落地后复核。
- **G8.1**（命中，P1）：仅处理 happy path 之外的错误也只返回通用错误且无日志，见 P1-1。
- **G8.2 / G8.3 / G8.4 / G8.5 / G8.6**：无连接/锁/线程池/ThreadLocal，N/A。
- **G11.1 / G11.2**（P2）：单测 9 个用例覆盖正常/校验/异常/重复提交；缺边界等值用例（title 恰好 128、description 恰好 1024、tenant 为负数）、缺 controller 层错误码透传断言（仅断言了 `CodeEmptyTitle`）→ **P2-6**。
- **G11.3**（未命中）：入参校验完整；`NewTodoService(repo, now)` 未对 `repo == nil` 防御（P2-4/低风险）。
- **G11.4**（N/A）：无金额/浮点运算。
- **G14.1**（N/A）：无金额。
- **G14.2**（未命中）：`tenant_id` 由 `TenantContext` 注入，未来自客户端入参（`service.go:49`），但 HTTP 层登录态绑定未落地，见 P0-2。
- **G14.3 / G14.4**（P2）：`service.go:63` 使用 `time.Local` 格式化，跨区部署时展示时区不固定；系分仅要求 `yyyy-MM-dd HH:mm:ss` 且内部单区部署，提示性记录。
- **G15.1**（未命中）：新增表，纯增量，向后兼容；无条件删改列。
- **G12/G13/G17.2/G17.3**：无资损、无告警配置、回滚依赖纯新增表（系分 `design.md:406` 已说明），N/A。

**安全明细**

- **S1.1 / S1.2 / S1.3**（N/A-待落地）：MySQL 实现缺失，无 SQL 可扫；需在 P0-1 补齐时强制参数化占位符，禁止字符串拼接。
- **S2.1**（未命中）：`CreateTodoData` JSON 输出由标准 `encoding/json` 转义；description 后续若渲染到前端需按场景转义（提示）。
- **S3-S7 / S9.1 / S9.4 / S10**：无外部请求、无 XML/反序列化多态、无文件操作、无硬编码凭证、无随机数、无跳转，N/A。
- **S8.1**（命中，P1）：接口鉴权与租户归属绑定尚未落地（无 HTTP handler 与全局拦截器挂载点），系分 `design.md:379` 要求 `/api/todo/create` 需要登录态且不加入白名单 → 与 **P0-2** 合并跟踪。
- **S9.2**（未命中）：当前无任何日志输出，不泄露敏感信息；补齐日志时仅打印 `tenant_id` 与错误码，不打印 description（系分 `design.md:386`）。

**Bug 模式**：`scan-all-rules.sh` 输出无命中（Java 规则 52/222 条扫描）；LLM 按 Go 语义复核：未发现并发 map 读写竞态（`MemoryRepository` 使用 `sync.Mutex` 保护 `nextID`/`items`）、无 nil 解引用、无错误的整数比较。

---

## 6. Step 5 — 自定义扩展检查

| 域 | 参考 | 结果 | 等级 | 说明（列命中 ID 或「未启用自定义规则」） |
|----|------|------|------|------------------------------------------|
| 自定义扩展 | `customized-checklist.md` U* | N/A | — | 未启用自定义规则（文件为示例项） |

---

## 7. 结论

- **合并建议**：**阻止合并**（存在 P0）
- **P0**：
  1. **P0-1** `internal/todo/repository.go:14-41` — MySQL 持久层（参数化 INSERT 到 `todo_item`）未实现，仅内存仓储，不满足系分「写入 `todo_item`」与可落库最小闭环。
  2. **P0-2** `internal/todo/controller.go:34` — W01 `POST /api/todo/create` 的 HTTP 入口、JSON 解析、登录态/租户注入均未实现，接口无法被调用。
  3. **P0-3** `internal/todo/service.go:31-65` — 缺少系分 7.3 要求的应急开关 `todo.create.enabled`，不满足可应急要求（G17.1）。
- **P1/P2**：
  - P1：P1-1 仓储异常无日志（G16.2）；P1-2 响应 `code` 类型 int/string 混用与系分 `Integer` 契约不一致（G10.1）；P1-3 DB 调用无 1s 超时控制（G9.2）；P1-4 无监控埋点（G16.1，清单 P0 降级跟踪）。
  - P2：P2-1 controller 重复校验且优先级与服务层不一致；P2-2 `interface{}` 响应类型无约束；P2-3 主键约束未命名 `pk_todo_item`；P2-4 实体无 json tag / `NewTodoService` 未防御 nil repo；P2-5 `impl.md` 检查项与实际交付不一致；P2-6 边界等值用例缺失、controller 错误分支断言不足。
- **一句话**：核心业务校验与响应组装实现正确、单测通过，但「可落库 + 可调用 + 可应急」三项关键闭环缺失，须补齐后方可合并。

---

## 7.1 问题片段（必填）

> 本次变更无 `.java` 文件，以下片段均来自 Go 源文件，按相同规则以 `path:startLine-endLine` + `Lxx|` 标注。

- **P0-1** `internal/todo/repository.go:14-41` — 仅有内存仓储，缺少系分要求的 MySQL 参数化 INSERT 实现。
  片段范围：`internal/todo/repository.go:14-25`

```go
L14|// MemoryRepository 进程内仓储实现，供无数据库环境与单测使用。
L15|// 生产环境替换为基于参数化 INSERT 的 MySQL 实现。
L16|type MemoryRepository struct {
L17|	mu     sync.Mutex
L18|	nextID int64
L19|	items  map[int64]Todo
L20|}
L21|
L22|// NewMemoryRepository 创建内存仓储。
L23|func NewMemoryRepository() *MemoryRepository {
L24|	return &MemoryRepository{nextID: 1, items: make(map[int64]Todo)}
L25|}
```

- **P0-2** `internal/todo/controller.go:33-37` — 无 HTTP handler / 路由 / JSON 解析 / 登录态注入，W01 接口不可调用。
  片段范围：`internal/todo/controller.go:33-38`

```go
L33|// Create 对应 POST /api/todo/create，接收请求体并返回统一响应。
L34|func (c *TodoController) Create(ctx context.Context, tenant TenantContext, req CreateTodoRequest) APIResponse {
L35|	if req.Title == "" && req.Description == "" {
L36|		return APIResponse{Code: CodeEmptyTitle, Msg: "事项名称不能为空"}
L37|	}
L38|	resp, err := c.service.CreateTodo(ctx, tenant, req)
```

- **P0-3** `internal/todo/service.go:47-55` — 缺 `todo.create.enabled` 开关判断（系分 7.3 要求关闭时返回 TODO_500 且不写库）。
  片段范围：`internal/todo/service.go:47-55`

```go
L47|	now := s.now()
L48|	item := &Todo{
L49|		TenantID:    tenant.TenantID,
L50|		Title:       title,
L51|		Description: description,
L52|		GmtCreate:   now,
L53|		GmtModified: now,
L54|	}
L55|	id, err := s.repo.Insert(ctx, item)
```

- **P1-1** `G16.2` `internal/todo/service.go:56-58` — 仓储异常信息被丢弃，无日志/无 tenant_id/traceId，排障不可观测。
  片段范围：`internal/todo/service.go:55-58`

```go
L55|	id, err := s.repo.Insert(ctx, item)
L56|	if err != nil {
L57|		return CreateTodoResponse{}, newBizError(CodeSystemError, "系统异常，请稍后重试")
L58|	}
```

- **P1-2** `G10.1` `internal/todo/controller.go:10-13` — `code` 字段成功为 int 0、失败为 string 错误码，与系分 `code` 为 Integer 的契约不一致。
  片段范围：`internal/todo/controller.go:8-13`

```go
L8|// APIResponse W01 统一响应结构：{code, msg, data}。
L9|type APIResponse struct {
L9|	Code interface{} `json:"code"`
L10|	Msg  string      `json:"msg"`
L11|	Data interface{} `json:"data"`
L12|}
```
（对应 `internal/todo/controller.go:41,43` 返回 `bizErr.Code`（string）与 `controller.go:46` 返回 `RespCodeSuccess`（int）；`internal/todo/errors.go:6-12` 错误码为字符串）

- **P1-3** `G9.2` `internal/todo/repository.go:27-33` — 持久层忽略 `ctx`，无 1s 超时保护，与系分 `design.md:313,364` 不一致。
  片段范围：`internal/todo/repository.go:27-33`

```go
L27|// Insert 写入一条待办记录并返回主键。
L28|func (r *MemoryRepository) Insert(_ context.Context, todo *Todo) (int64, error) {
L29|	if todo == nil {
L30|		return 0, fmt.Errorf("todo is nil")
L31|	}
L32|	r.mu.Lock()
L33|	defer r.mu.Unlock()
```

- **P1-4** `G16.1` `internal/todo/service.go:31-35` — 服务入口无调用量/耗时/成功失败指标埋点，系分 6.5/7.1 要求。
  片段范围：`internal/todo/service.go:31-35`

```go
L31|func (s *todoServiceImpl) CreateTodo(ctx context.Context, tenant TenantContext, req CreateTodoRequest) (CreateTodoResponse, error) {
L32|	if tenant.TenantID <= 0 {
L33|		return CreateTodoResponse{}, newBizError(CodeInvalidTenant, "租户信息无效")
L34|	}
L35|	title := strings.TrimSpace(req.Title)
```

- **P2-1** `internal/todo/controller.go:34-37` — controller 重复 title 空校验，且空 body 预检优先级高于服务层 R04 租户校验，`TODO_001`/`TODO_004` 返回不一致。
  片段范围：`internal/todo/controller.go:34-38`

```go
L34|func (c *TodoController) Create(ctx context.Context, tenant TenantContext, req CreateTodoRequest) APIResponse {
L35|	if req.Title == "" && req.Description == "" {
L36|		return APIResponse{Code: CodeEmptyTitle, Msg: "事项名称不能为空"}
L37|	}
L38|	resp, err := c.service.CreateTodo(ctx, tenant, req)
```

- **P2-2** `internal/todo/controller.go:10-12` — `Code`/`Data` 使用 `interface{}`，响应结构失去类型约束。
  片段范围：`internal/todo/controller.go:9-13`

```go
L9|type APIResponse struct {
L10|	Code interface{} `json:"code"`
L11|	Msg  string      `json:"msg"`
L12|	Data interface{} `json:"data"`
L13|}
```

- **P2-3** `sql/todo_item.sql:9` — 主键约束未命名 `pk_todo_item`，与系分 `design.md:198` 不一致（非 Java，N/A(非 Java) 规则片段以下为 SQL）。
  片段范围：`sql/todo_item.sql:9-11`

```sql
L9|    PRIMARY KEY (id),
L10|    KEY idx_todo_item_tenant_gmt (tenant_id, gmt_create)
L11|) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='待办事项表';
```

- **P2-6** `G11.2` `internal/todo/service_test.go:77-89` — 仅测超长（128+1/1024+1），缺恰好 128/1024 及 tenant 负值等边界等值用例。
  片段范围：`internal/todo/service_test.go:77-82`

```go
L77|func TestCreateTodoTitleTooLong(t *testing.T) {
L78|	svc := NewTodoService(&stubRepo{}, fixedNow)
L79|	_, err := svc.CreateTodo(context.Background(), TenantContext{TenantID: 7},
L80|		CreateTodoRequest{Title: strings.Repeat("a", MaxTitleLength+1)})
L81|	assertBizCode(t, err, CodeTitleTooLong)
L82|}
```

---

## 8. 修复任务列表

> 用途：供后续改代码时逐项执行与核销；须与 §3–§7 中 ❌/⚠️ 及结论中的可执行项对应。

### P0

- [x] **P0** `internal/todo/repository.go:14-41` — 实现 MySQL `Repository`（参数化 INSERT `todo_item`，返回自增主键，设置 1s 超时），保留 `MemoryRepository` 仅作测试替身。
- [x] **P0** `internal/todo/controller.go:34` — 提供 `POST /api/todo/create` HTTP handler：解析 JSON Body（空/非法返回参数错误）、从登录态注入 `TenantContext`、按统一响应输出；并注册路由与登录态拦截。
- [x] **P0** `internal/todo/service.go:31-65` — 增加 `todo.create.enabled` 开关判断，关闭时返回 `TODO_500` 且不写库（系分 7.3）。

### P1

- [x] **P1** `G16.2` `internal/todo/service.go:56-58` — 仓储异常补充 ERROR 日志（含 `tenant_id`、错误码、耗时、堆栈），不打印 description 原文。
- [x] **P1** `G10.1` `internal/todo/controller.go:10` — 统一响应 `code` 类型与系分契约一致（推荐 `int`，错误码映射表另行定义），消除 int/string 混用。
- [x] **P1** `G9.2` `internal/todo/service.go:55` — 为数据库调用施加 1s 超时（`context.WithTimeout` 或 DB 连接超时配置）。
- [x] **P1** `G16.1` `internal/todo/service.go:31` — 接入调用量/耗时/成功失败/错误码指标埋点与告警阈值配置。

### P2（可选）

- [x] **P2** `internal/todo/controller.go:35-37` — 移除 controller 重复的 title 空校验，统一由 service 按 R01→R02→R03→R04 顺序校验，保证错误码优先级一致。
- [x] **P2** `internal/todo/controller.go:10-12` — 收窄 `APIResponse` 字段类型（`Code int`、`Data interface{}` 保留或收紧为具体结构）。
- [x] **P2** `sql/todo_item.sql:9` — 将主键约束显式命名 `CONSTRAINT pk_todo_item PRIMARY KEY (id)` 以对齐系分 5.1.1.1。
- [x] **P2** `internal/todo/model.go:13-20` — 为实体补充 `json` tag 或明确禁止直接序列化；`NewTodoService` 增加 `repo == nil` 防御。
- [x] **P2** `.agents/20261215-目标_帮助用户记录日常待办事项_核心功能/impl.md:42-53` — 补充「未实现项清单」（MySQL 仓储、HTTP 入口、开关、监控），修正 CHECK 结论。
- [x] **P2** `G11.2` `internal/todo/service_test.go:77-89` — 补充边界等值用例（title=128、description=1024、tenant=-1）及全部错误码的 controller 透传断言。


---

## 9. 问题修复记录（review / 问题修复）

| 问题 | 修复内容 | 验证 |
|------|----------|------|
| P0-1 | `internal/todo/repository.go` 新增 `MySQLRepository`（参数化 `INSERT INTO todo_item`，`ExecContext` + `LastInsertId`），`MemoryRepository` 仅保留测试替身 | `go build` / `go test` 通过 |
| P0-2 | 新增 `internal/todo/handler.go`：`NewHTTPHandler` 注册 `POST /api/todo/create`，JSON 解析（空/非法→`10000`）、方法校验、`MaxBytesReader` 1MB 限制；新增 `context.go` 由拦截器注入 `TenantContext` | `handler_test.go` 5 个用例通过 |
| P0-3 | 新增 `internal/todo/switch.go`：`todo.create.enabled`（环境变量 `TODO_CREATE_ENABLED`，默认开启），关闭返回 `TODO_500` 且不写库 | `TestCreateTodoSwitchDisabled` 通过 |
| P1-1 | `service.go` 引入 `log/slog`，失败路径记录 `trace_id`、`tenant_id`、`code`、`elapsed_ms`、异常信息，不打印 description | `TestCreateTodoRepositoryFailure` 通过 |
| P1-2 | `errors.go` 增加 Integer 结果码映射（`respCodeOf`），`APIResponse.Code` 改为 `int` | `TestControllerCreateErrorCodeMapping` 通过 |
| P1-3 | `model.go` 增加 `DBTimeout=1s`，`service.go` 对仓储调用使用 `context.WithTimeout` | `TestCreateTodoRepositoryTimeout` 通过 |
| P1-4 | 新增 `internal/todo/metrics.go`（`MetricsRecorder`/`MemoryMetrics`），Service 记录结果码与耗时 | `TestCreateTodoSuccessRecordedInMetrics` 通过 |
| P2-1~P2-6 | 移除 controller 重复校验并统一 R01→R04 顺序；`APIResponse` 类型收窄；`sql/todo_item.sql` 主键命名 `pk_todo_item`；实体内补 JSON tag 与 nil repo 防御；`impl.md` 补充未接入项清单；测试补充边界等值/负租户/handler | `go vet`、`go test` 全通过 |

验证命令：
```bash
gofmt -l internal/todo            # 无输出
go vet ./internal/todo/           # 通过
go build ./internal/todo/         # 通过
go test ./internal/todo/ -count=1 # ok todoapp/internal/todo 1.008s（24 个用例）
```

遗留（需运行环境装配，非代码缺陷）：
- 仓库无 `main` 入口，需在应用启动时装配 `sql.DB`（并 import MySQL 驱动）、挂载 `NewHTTPHandler`、注册全局登录态拦截器调用 `WithTenantContext`。
- 监控/开关为接口契约，接入平台组件时注入对应实现。
