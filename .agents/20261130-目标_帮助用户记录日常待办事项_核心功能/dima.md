# 待办事项「新增」最小闭环 — 需求澄清与最小设计（dima）

## 0. 元信息

| 项 | 值 |
| --- | --- |
| 任务 ID | DEV-d885ee0d-78e2-11f1-8f3f-75954cb1c56f-7a9edf8a-6a2e-428e-bb5b-05867d80cbbc |
| 阶段 / 节点 | loop-1 / 需求澄清 |
| 采用技能 | `/brainstorming`（已加载完整正文并遵循其流程） |
| 文档日期 | 2026-11-30 |
| 仓库分支 | `task/DEV-d885ee0d-...cbbc`（HEAD `bf9bd60`） |
| 产物路径 | `.agents/20261130-目标_帮助用户记录日常待办事项_核心功能/dima.md` |
| 文档状态 | **v1.0 定稿 — 第 10 节 3 个问题已由用户答复确认（2026-11-30）** |

> 说明：`brainstorming` 技能默认要求把设计文档写入 `docs/superpowers/specs/` 并 `git commit`。
> 本任务上下文的产物路径约束优先级更高，故落盘到上述指定路径；同时本节点受「Git 只读」硬约束，
> **不执行任何 commit/push**，由流水线统一提交。

---

## 1. 需求原文与解读

### 1.1 原文要素

| 要素 | 原文 |
| --- | --- |
| 目标 | 帮助用户记录日常待办事项 |
| 核心功能 | 新增待办事项 |
| 任务信息 | 事项名称和描述 |
| 目标用户 | 内部用户 |
| 最小闭环 | 仅创建 |

### 1.2 解读（本节点的统一口径）

1. 交付物是**一个可用的「新增待办事项」能力**，不是完整待办产品。
2. 数据实体只有两个业务字段：**名称（title/name）** 与 **描述（description）**；其余字段（ID、创建时间）为系统字段。
3. 「最小闭环：仅创建」= 只有**写入路径**需要实现并可验证。读取/更新/删除/完成状态**不在本次范围**。
4. 「内部用户」= 无公网暴露要求、**无登录鉴权与多租户隔离**（单租户），可接受简化的部署与运维形态。
5. 需求**未指定**技术栈、交付形态（HTTP API / CLI / 页面）、持久化方式、部署环境 —— 这些分歧点已通过提问全部收口，结论见第 10 节：**Python 3 标准库 HTTP 服务 + SQLite 单文件持久化 + 仅交付后端接口**。

---

## 2. 仓库现状勘察（证据）

### 2.1 文件清单（根目录）

| 路径 | 实测内容 | 与本需求的关系 |
| --- | --- | --- |
| `README.md` | 3 行占位文本（`Hello World` / `511331` / `test`） | 无业务约定可继承 |
| `sort.go` | `package main`；快速排序 `Sort` / `quicksort` / `partition` / `IsSorted` | 与待办业务无关；提示仓库语言倾向 Go |
| `review_test.go` | `package main`，且内含 `func main()`（打印 + `x/0` 运行时 panic）；文件名带 `_test.go` 但**不是** Go 测试文件 | **冲突源**：若新增 Go `main` 包并定义 `main()`，会与其重复定义 |
| `test0817.md` / `test2.md` | 历史流水线占位文件 | 无关 |
| `.agents/` | 历史 auto-dev 产物：`.agents/20260817-.../cr_report.md`、`.agents/changes/task-DEV-72ed08cb-.../run_context.json`（内容为 `{"blocker_count": 0}`） | 沿用其 `run_context.json` 结构并追加 `step_review` |
| 其他 | **无 `go.mod`、无任何构建/测试脚手架、无 CI 配置、无既有测试** | 需要从零决定代码落位与验证方式 |

### 2.2 环境工具链实测（`command -v` 结果）

| 工具 | 结果 |
| --- | --- |
| `python3` | ✅ 可用，Python 3.12.3 |
| `go` / `gopls` | ❌ MISSING |
| `node` / `npm` | ❌ MISSING |
| `java` / `mvn` | ❌ MISSING |

**由此得到的硬事实**：仓库语言倾向 Go，但**当前环境无 Go 工具链**。
若选 Go 实现，本节点之后的「编码实现 / 验证」环节将**无法在本环境真实编译与运行测试**（除非批准安装 Go 工具链）；
若选 Python（标准库即可：`http.server`、`sqlite3`、`json`、`unittest`），可**零三方依赖、立即可运行可验证**。

### 2.3 勘察结论（影响设计的 3 条）

- C1：新增代码应放入**独立子目录**（如 `todo/`），避免与根目录 `package main` 的 `sort.go` / `review_test.go` 互相污染。
- C2：若坚持 Go，需额外处理 `review_test.go` 的 `main()` 重复定义与缺失的 `go.mod`（属于超出「仅创建」需求的附带改动，需用户授权）。
- C3：验证可行性是本方案比选的**第一权重**（最小闭环需求最怕「写完无法证明可用」）。

---

## 3. 已明确、无需再问的事项

| # | 结论 | 依据 |
| --- | --- | --- |
| S1 | 仅实现「新增待办事项」一个能力 | 需求「最小闭环：仅创建」 |
| S2 | 业务字段 = 名称 + 描述 | 需求「任务信息」 |
| S3 | 无鉴权、无用户体系、单租户 | 需求「内部用户」 |
| S4 | 不做前端页面、不做提醒/通知 | 「仅创建」+ YAGNI |
| S5 | 不修改 `sort.go`、`review_test.go` 等既有文件的业务逻辑 | 与本需求无关，避免无关重构 |

---

## 4. 澄清结论与默认假设（**A1/A2 已由用户确认；A3–A12 用户未提异议，按默认值定稿执行**）

| # | 议题 | 默认假设（推荐值） | 影响面 | 备选 |
| --- | --- | --- | --- | --- |
| A1 | 技术栈 / 交付形态 | ✅ **已确认：Python 3 标准库 HTTP 服务**（`POST /todos`，不引入三方依赖） | 决定能否本地验证、代码落位 | Go `net/http`；纯 CLI（均被否决） |
| A2 | 持久化 | ✅ **已确认：SQLite（标准库 `sqlite3`，单文件 `todo/todos.db`）**，重启后数据不丢 | 数据可靠性、部署复杂度 | JSON 文件追加；纯内存（均被否决） |
| A3 | 字段与校验 | `title`：必填，去空白后长度 1–100；`description`：选填，长度 0–1000，允许缺省为空串 | 接口契约、错误码 | 更严格/更宽松的长度限制 |
| A4 | ID 生成 | 服务端生成 **UUID4** 字符串，客户端不可指定 | 幂等与可追溯 | 自增整数 |
| A5 | 时间戳 | `created_at`：服务端生成，**UTC ISO-8601**（如 `2026-11-30T07:12:33Z`） | 时区一致性 | 本地时间 / Unix 秒 |
| A6 | 名称重复 | **允许重复**，不做唯一约束（记录待办重名是正常场景） | 数据模型 | 同名校验并报错 |
| A7 | 状态字段 | **不引入** `done/status/deadline/priority/tag`（超出最小闭环） | 范围控制 | 预留 `done=false` |
| A8 | 接口契约 | `POST /todos`，请求 `{"title": "...", "description": "..."}`；成功 **201** + 完整实体；校验失败 **400** + 错误明细；未知路径 **404**；非 POST 到 `/todos` **405**；存储异常 **500** | 前后端/联调 | REST 其他风格 |
| A9 | 并发 | 单进程内 SQLite 串行写入即可（内部用户、低并发）；**不做**分布式锁/多副本 | 复杂度 | 引入队列 |
| A10 | 部署形态 | 本地/内网单机 `python3 -m todo.app --port 8000` 启动；**不含**容器化、CI、监控 | 交付边界 | 提供 Dockerfile |
| A11 | 代码落位 | 新增独立目录 `todo/`（`app.py` / `api.py` / `domain.py` / `storage.py` / `test_todo.py`） | 与既有 Go 文件隔离 | 放在根目录 |
| A12 | 测试 | 新增单元测试 + HTTP 端到端测试（标准库 `unittest`），并附**真实启动 + curl 验证**步骤 | 「可验证」而非「看起来对」 | 仅手工验证 |

> A12 说明：仓库当前**无任何测试文件与测试框架**。按「不向无测试的代码库强加测试体系」原则，
> 本次只补**与本功能直接相关的最小测试**（与被测代码同目录、用标准库），不引入 pytest 等三方依赖、不建 CI。

---

## 5. 方案比选（2–3 个，含权衡与推荐）

### 方案 A（✅ **用户已选定**）：Python 3 标准库最小 HTTP 服务 + SQLite

- 形态：`POST /todos` 写入 SQLite，返回 201 与完整实体。
- 优点：① 本环境**唯一可真实编译/运行/测试**的栈（Python 3.12.3 实测可用）；② **零三方依赖**，无需 pip 安装与网络；③ 与既有 Go 文件天然隔离，**不触碰** `review_test.go` 的 `main()` 冲突；④ SQLite 让「新增」结果可持久、可事后核验，闭环真实成立。
- 缺点：与仓库既有语言（Go）不一致，未来若要统一技术栈需迁移；引入一个新目录/新语言栈。
- 工作量：小（约 150–200 行含测试）。
- 验证可行性：✅ 可端到端 `curl` 验证 + `unittest` 通过。

### 方案 B：Go `net/http` + SQLite/JSON（贴合仓库语言）

- 优点：与 `sort.go` 语言一致，长期技术栈统一；单二进制部署友好。
- 缺点：① **本环境无 Go 工具链（实测 MISSING）**，编码后无法本地编译与跑测试，除非批准安装 Go（额外下载/构建成本，且可能受网络限制）；② 无 `go.mod`，需新增模块定义；③ 根目录 `review_test.go` 已占用 `package main` 的 `func main()`，需决定「新建子模块隔离」还是「改动既有文件」，后者属于超出需求范围的破坏性改动；④ Go 侧 SQLite 通常需 cgo 或三方驱动（与零依赖目标冲突），退化方案是 JSON 文件持久化。
- 工作量：中（含环境准备与冲突处理）。
- 验证可行性：⚠️ 依赖「允许安装 Go」这一前置授权，否则只能做静态检查。

### 方案 C：纯 CLI（命令行新增，写入 JSON 文件）

- 形态：`python3 todo/cli.py add --title "..." --desc "..."`，追加写入 `todo/todos.json`。
- 优点：实现最小、最快、同样可真实运行验证；无端口/服务进程管理成本。
- 缺点：**不是「系统能力」而是单机脚本**，内部用户需登录到同一台机器才能用，难以被前端或其他服务集成；与「帮助用户记录日常待办事项」的产品化意图偏离。
- 工作量：很小（约 60–80 行）。
- 验证可行性：✅ 可直接运行验证。

### 推荐理由

需求强调「内部用户 + 最小闭环仅创建」，核心风险不是功能复杂度，而是**交付后无法证明可用**与**范围失控**。
方案 A 在「可真实验证 / 零依赖 / 不破坏既有代码 / 具备被集成的服务形态」四点上同时最优，
且实现量仍很小，符合 YAGNI。方案 B 的语言一致性收益，被「无工具链 + main 冲突 + 需改动无关文件」的成本抵消；
方案 C 更省，但牺牲了可集成性，建议仅作为 A 的降级备选（若你明确只要脚本）。

---

## 6. 设计定稿（基于用户选定的方案 A）

### 6.1 架构与数据流

```dot
digraph todo_create {
  rankdir=LR;
  client [label="内部用户 / curl / 前端(未来)"];
  app    [label="todo/app.py\n组装 + 启动入口"];
  api    [label="todo/api.py\nHTTP 路由与编解码"];
  domain [label="todo/domain.py\nTodo 实体 + 校验规则"];
  store  [label="todo/storage.py\nTodoStore(SQLite 实现)"];
  db     [label="todo/todos.db"];

  client -> api [label="POST /todos {title, description}"];
  app -> api [label="注入 store"];
  api -> domain [label="parse & validate(payload)"];
  domain -> api [label="Todo | ValidationError"];
  api -> store [label="store.save(todo)"];
  store -> db [label="INSERT"];
  api -> client [label="201 {id,title,description,created_at}\n或 400/404/405/500"];
}
```

数据流（单条新增）：
`HTTP 请求 → 读取 JSON body → domain.validate() →（失败即 400 返回，不落库）→ 生成 id/created_at → storage.save() → 201 返回完整实体`。

### 6.2 组件划分（单一职责 + 明确接口 + 可独立测试）

| 单元 | 职责（做什么） | 对外接口（怎么用） | 依赖 | 可独立验证方式 |
| --- | --- | --- | --- | --- |
| `domain.py` | 定义 `Todo` 数据结构；实现字段校验与规范化（trim、长度）；生成 `id`/`created_at` | `Todo`（dataclass，只读语义）；`validate(payload: dict) -> Todo`，非法时抛 `ValidationError(field, message)` | 仅标准库（`dataclasses`/`uuid`/`datetime`） | 纯函数单测：空 title、超长、缺字段、正常 |
| `storage.py` | 持久化新增结果；建表（首次自动建）；屏蔽 SQL 细节 | `TodoStore(db_path)`；`.init()`；`.save(todo) -> None`；抽象基类/Protocol 便于替换为内存实现 | `sqlite3` | 用临时文件库单测：save 后可从库中查到该行 |
| `api.py` | HTTP 层：路由分发、JSON 编解码、状态码与统一错误体；**不含业务规则** | `create_todo_handler(store) -> BaseHTTPRequestHandler` 子类；`POST /todos` 唯一业务路由 | `domain`、`storage`、`http.server` | 端到端测试：起真实服务 + `urllib` 发请求断言 201/400/404/405 |
| `app.py` | 组装依赖、解析 `--port/--db`、启动服务、优雅退出 | `main(argv)`；`python3 -m todo.app --port 8000` | 上述三者 | 手工/脚本启动 + curl 冒烟 |

边界自检：业务规则只存在于 `domain`，SQL 只存在于 `storage`，HTTP 语义只存在于 `api`；
替换持久化（SQLite→JSON/内存）不需改 `domain`/`api`；调整校验规则不需改 SQL 与 HTTP 层。

### 6.3 数据模型

```sql
CREATE TABLE IF NOT EXISTS todos (
  id          TEXT PRIMARY KEY,          -- UUID4
  title       TEXT NOT NULL,             -- 1..100 字符（已 trim）
  description TEXT NOT NULL DEFAULT '',  -- 0..1000 字符，缺省为空串
  created_at  TEXT NOT NULL              -- UTC ISO-8601
);
```

### 6.4 接口契约

请求：

```http
POST /todos HTTP/1.1
Content-Type: application/json

{"title": "写周报", "description": "汇总本周需求澄清进展"}
```

成功响应 `201 Created`：

```json
{
  "id": "6f1c2f6a-4c2b-4d6e-9b1a-2c3d4e5f6a7b",
  "title": "写周报",
  "description": "汇总本周需求澄清进展",
  "created_at": "2026-11-30T07:12:33Z"
}
```

错误响应统一结构：

```json
{"error": {"code": "VALIDATION_FAILED", "message": "title 不能为空", "fields": [{"field": "title", "message": "必填，长度 1-100"}]}}
```

| 场景 | 状态码 | `error.code` |
| --- | --- | --- |
| 校验失败（title 空/超长、description 超长、body 非合法 JSON、字段类型错误） | 400 | `VALIDATION_FAILED` / `INVALID_JSON` |
| 路径不存在（非 `/todos`） | 404 | `NOT_FOUND` |
| 方法不允许（如 `GET /todos`、`PUT /todos`） | 405 | `METHOD_NOT_ALLOWED` |
| 存储层异常（磁盘/DB 故障） | 500 | `STORAGE_ERROR`（日志含堆栈，响应不泄露内部细节） |

### 6.5 错误处理策略

- **先校验后落库**：任何校验失败都不产生数据库写入，保证无脏数据。
- **不静默吞异常**：`storage` 异常统一转 500 + 服务端日志；进程不因单个请求异常退出。
- **输入健壮性**：body 大小上限（如 64KB）防误用；`Content-Type` 非 JSON 按 400 处理；未知 JSON 字段**忽略**（向前兼容），缺失 `description` 按空串处理。
- **无重试语义**：客户端重复提交视为两条记录（A6 允许重名；最小闭环不引入幂等键）。

### 6.6 测试策略（与 A12 一致）

| 层级 | 用例 | 命令 |
| --- | --- | --- |
| 单元（domain） | title 为空/纯空白 → 400 语义异常；title 101 字符 → 异常；description 1001 字符 → 异常；正常入参 → 生成 UUID 与 UTC 时间戳 | `python3 -m unittest todo.test_todo -v` |
| 单元（storage） | `save()` 后从临时库读回字段一致；首次调用自动建表 | 同上 |
| 端到端（api） | 起真实服务：POST 正常 → 201 且响应体含 id/created_at；POST 非法 → 400；GET /todos → 405；GET /nope → 404 | 同上 |
| 手工冒烟 | `python3 -m todo.app --port 8000` + `curl -i -X POST .../todos -d '{...}'` | 记入交付说明 |

### 6.7 目录结构建议

```
todo/
├── __init__.py
├── app.py          # 启动入口
├── api.py          # HTTP 层
├── domain.py       # 实体与校验
├── storage.py      # SQLite 持久化
└── test_todo.py    # 单元 + 端到端测试
```

（既有 `sort.go` / `review_test.go` / `*.md` 一律不改动。）

---

## 7. 范围边界（YAGNI）

**本次交付（In Scope）**
1. `POST /todos` 新增待办（title + description）。
2. 字段校验与统一错误响应。
3. SQLite 单文件持久化（首次自动建表）。
4. 可运行的启动入口 + 最小测试 + curl 冒烟步骤。

**明确不做（Out of Scope，如需要请单独立项）**
- 列表查询 / 分页 / 搜索 / 详情读取（`GET`）
- 编辑、删除、完成/取消完成状态流转
- 截止时间、优先级、标签、附件、子任务、重复规则
- 登录鉴权、用户体系、多租户数据隔离、权限
- 前端页面 / UI 组件 / 静态资源（✅ 用户已确认本次仅交付后端接口）
- 提醒、通知、邮件、日历集成
- 容器化、K8s 编排、CI/CD、监控告警、日志采集
- 数据导入导出、批量新增、幂等键
- 性能压测、分布式部署、多副本一致性

---

## 8. 验收标准（每条均可客观验证）

| # | 验收项 | 验证方式 | 通过判据 |
| --- | --- | --- | --- |
| AC-1 | 新增成功 | `curl -i -X POST http://127.0.0.1:8000/todos -H 'Content-Type: application/json' -d '{"title":"写周报","description":"汇总进展"}'` | HTTP 201；响应体含非空 `id`、回显 `title`/`description`、`created_at` 为 UTC ISO-8601 |
| AC-2 | 数据已持久化 | 重启服务后用 `sqlite3` 或 `storage` 读取（或 `python3 -c` 查询） | 该记录仍存在，字段与 AC-1 响应一致 |
| AC-3 | 名称必填校验 | `-d '{"title":"  ","description":"x"}'` | HTTP 400；`error.code=VALIDATION_FAILED`；`fields` 指向 `title`；数据库无新增行 |
| AC-4 | 长度上限校验 | title 101 字符 / description 1001 字符 | HTTP 400；不落库 |
| AC-5 | 非法 JSON | `-d 'not-json'` | HTTP 400；`error.code=INVALID_JSON`；进程不崩溃 |
| AC-6 | 路由与方法约束 | `GET /todos`、`GET /nope` | 分别返回 405、404，且响应体为统一错误结构 |
| AC-7 | 自动化测试通过 | `python3 -m unittest todo.test_todo -v` | 全部用例通过，退出码 0 |
| AC-8 | 既有代码零影响 | `git status` / `git diff --stat` | 仅新增 `todo/` 与本产物文件；`sort.go`、`review_test.go` 未被修改 |

---

## 9. 风险与阻塞

| # | 风险 | 等级 | 说明与应对 |
| --- | --- | --- | --- |
| R1 | **Go 工具链缺失** | ✅ 已消除 | 实测 `go` MISSING。用户已选定方案 A（Python 3 标准库），不走 Go 路线，无需安装任何工具链；`python3 3.12.3` 实测可用，编码节点可真实运行与测试。 |
| R2 | `review_test.go` 已占用 `package main` 的 `func main()` | ✅ 已规避 | 代码落位于新增 `todo/` 目录且为 Python，不进入 Go `main` 包；既有文件一律不改动。 |
| R3 | 仓库无脚手架 / 无 CI | 🟢 已定 | Python 标准库无需 `go.mod` 与依赖安装；落位与验证命令已在第 10.1 节锁定。 |
| R4 | 需求未说明部署与运行环境 | ✅ 已收口 | 用户确认仅交付后端接口（Q3）；启动方式锁定 `python3 -m todo.app --port 8000`，默认监听 127.0.0.1/内网。 |
| R5 | SQLite 数据库文件入库与否 | 🟢 | `todo/todos.db` 为运行时产物。应对：建议加入 `.gitignore`（如仓库无该文件则新建，属最小必要配置改动，需你确认可接受）。 |
| R6 | 无鉴权下的误用风险 | 🟢 | 单租户、任意来源可写入。应对：仅限内网/本地监听 `127.0.0.1`，不对外暴露端口。 |

**当前阻塞项：0 个**。R1/R2 随用户决策消除或规避，R3/R4 已在第 10.1 节锁定，R5/R6 为交付时的轻量注意事项（`.gitignore` 忽略 db 文件、仅监听内网）。本节点澄清已收口，可直接进入编码实现节点。

---

## 10. 澄清结论（用户已于 2026-11-30 答复，全部收口）

| # | 问题 | 用户答复 | 对设计的影响 |
| --- | --- | --- | --- |
| Q1 | 技术栈与交付形态 | **Python 3 标准库 HTTP 服务** | 采用第 5 节方案 A / 第 6 节设计定稿；R1、R2 随之消除（不走 Go 路线、不触碰 `review_test.go`）；无需安装任何工具链或三方包 |
| Q2 | 持久化方式 | **SQLite 单文件** | 采用 `storage.py` + `todo/todos.db`，首次自动建表（DDL 见 6.3）；R5 应对为把该 db 文件加入 `.gitignore` |
| Q3 | 是否需要前端页面 | **不需要，仅交付接口** | 交付边界锁定为 `POST /todos` 后端接口 + curl/`unittest` 验收（第 8 节），不产出任何 HTML/静态资源 |

> 其余假设 A3–A12 用户未提出异议，按第 4 节默认值定稿执行；若后续编码节点发现默认值与实际冲突，应回到本节点补充澄清，而非自行变更接口契约。

### 10.1 交付边界锁定（供编码节点直接执行）

| 项 | 锁定值 |
| --- | --- |
| 语言 / 运行时 | Python 3（仅标准库，**禁止**引入三方依赖） |
| 代码落位 | 新增目录 `todo/`：`__init__.py`、`app.py`、`api.py`、`domain.py`、`storage.py`、`test_todo.py` |
| 接口 | `POST /todos`；201 + 完整实体；400 / 404 / 405 / 500 统一错误体（见 6.4） |
| 持久化 | SQLite `todo/todos.db`，表 `todos(id, title, description, created_at)`（见 6.3） |
| 校验规则 | `title` 必填、trim 后 1–100 字符；`description` 选填、0–1000 字符，缺省空串；非法 JSON → 400 |
| 系统字段 | `id` = UUID4（服务端生成）；`created_at` = UTC ISO-8601（服务端生成） |
| 启动方式 | `python3 -m todo.app --port 8000`（默认监听 127.0.0.1） |
| 验证方式 | `python3 -m unittest todo.test_todo -v` 全通过 + curl 冒烟，覆盖 AC-1..AC-8 |
| 禁止改动 | `sort.go`、`review_test.go`、`README.md`、既有 `test0817.md` / `test2.md` |

---

## 11. 变更记录

| 日期 | 版本 | 内容 |
| --- | --- | --- |
| 2026-11-30 | v0.1（草案） | 首次产出：完成仓库/环境勘察、需求解读、12 项默认假设、3 方案比选与推荐、设计草案、范围边界、8 条可验证验收标准、6 项风险；待第 10 节 3 个问题确认后升级为 v1.0 定稿。 |
| 2026-11-30 | **v1.0（定稿）** | 用户答复 Q1/Q2/Q3：**Python 3 标准库 HTTP 服务 + SQLite 单文件持久化 + 仅交付后端接口**。据此：方案 A 由「推荐」改为「已选定」，第 6 节由草案改为设计定稿，新增第 10.1 节交付边界锁定表，R1/R2/R4 风险关闭、R3 降级，阻塞项归零，A1/A2 标记为已确认，A3–A12 按默认值定稿。可进入编码实现节点。 |
