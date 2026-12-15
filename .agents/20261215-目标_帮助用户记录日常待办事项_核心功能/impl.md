# 编码实现报告：日常待办记录（新增待办事项）

## 模块进度追踪

| 序号 | 模块 | READ | TEST | IMPL | CHECK | DOCS | 状态 |
|:----:|------|:----:|:----:|:----:|:-----:|:----:|------|
| 1 | todo | ✅ | ✅ | ✅ | ✅ | ✅ | 已完成 |

### READ: todo
- 模块职责：待办创建、参数校验、写入数据库、返回创建结果。
- 关键类：`Todo`、`CreateTodoRequest`、`CreateTodoResponse`、`TenantContext`、`Repository`、`MemoryRepository`、`TodoService`、`todoServiceImpl`、`TodoController`、`BizError`。
- 依赖：MySQL `todo_item`、登录态（`TenantContext`）。
- 已加载规范：naming、exception-logging、mysql、unit-testing、project-structure、frontend-backend。

### TEST: todo
测试文件：`internal/todo/service_test.go`

| 方法 | 测试场景 | 状态 |
|------|----------|:----:|
| TestCreateTodoSuccess | 正常创建、title 去空白、返回字段 | ✅ |
| TestCreateTodoEmptyTitle | 空白名称返回 TODO_001 | ✅ |
| TestCreateTodoTitleTooLong | 名称超 128 字符返回 TODO_002 | ✅ |
| TestCreateTodoDescriptionTooLong | 描述超 1024 字符返回 TODO_003 | ✅ |
| TestCreateTodoInvalidTenant | 租户无效返回 TODO_004 | ✅ |
| TestCreateTodoRepositoryFailure | 存储异常返回 TODO_500 | ✅ |
| TestCreateTodoEmptyDescriptionAllowed | 描述可为空 | ✅ |
| TestCreateTodoDuplicateTitleAllowed | 允许同名待办 | ✅ |
| TestControllerCreate | W01 响应组装与空请求校验 | ✅ |

### IMPL: todo
- `internal/todo/model.go`
- `internal/todo/errors.go`
- `internal/todo/context.go`（评审修复新增：登录态/追踪标识上下文）
- `internal/todo/switch.go`（评审修复新增：应急开关 `todo.create.enabled`）
- `internal/todo/metrics.go`（评审修复新增：埋点契约与内存实现）
- `internal/todo/repository.go`（评审修复：新增 `MySQLRepository` 参数化 INSERT + 1s 超时）
- `internal/todo/service.go`（评审修复：开关、超时、日志、埋点、校验顺序 R01→R04）
- `internal/todo/controller.go`（评审修复：`code` 统一为 Integer、移除重复校验）
- `internal/todo/handler.go`（评审修复新增：W01 HTTP 入口 `POST /api/todo/create`）
- `internal/todo/service_test.go`
- `internal/todo/handler_test.go`（评审修复新增：HTTP handler 测试）
- `sql/todo_item.sql`（评审修复：主键约束命名 `pk_todo_item`）
- `go.mod`

编译验证：✅ `gofmt -l internal/todo` 无差异、`go vet ./internal/todo/`、`go build ./internal/todo/`、`go test ./internal/todo/ -count=1`（24 个测试全部 PASS，含 1 个 1s 超时用例）。

评审修复说明（对应 `cr_report.md` §8）：
- P0-1：新增 `MySQLRepository`，参数化 `INSERT INTO todo_item (...) VALUES (?,?,?,?,?)`，返回 `LastInsertId`；`MemoryRepository` 仅作测试替身。
- P0-2：新增 `handler.go`，注册 `POST /api/todo/create`，解析 JSON Body（空/非法返回参数错误 `10000`），经由 `context.go` 读取全局登录态拦截器注入的 `TenantContext`。
- P0-3：新增 `switch.go`，`todo.create.enabled`（环境变量 `TODO_CREATE_ENABLED`，默认开启，关闭返回 `TODO_500` 且不写库）。
- P1-1：仓储异常记录 ERROR 日志（`trace_id`、`tenant_id`、错误码、耗时、错误信息），不打印描述原文。
- P1-2：响应 `code` 统一为 Integer（0 成功，错误码整数映射见 `errors.go`）。
- P1-3：数据库调用统一施加 `DBTimeout=1s` 上下文超时。
- P1-4：新增 `MetricsRecorder` 埋点接口与 `MemoryMetrics` 实现，Service 记录结果码与耗时。
- P2-1~P2-6：移除 controller 重复校验并统一 R01→R04 顺序；`APIResponse` 收窄类型；主键约束 `pk_todo_item`；实体补 JSON tag 且 `NewTodoService` 防御 nil repo；补充边界等值、负租户、超时、开关、handler 等测试。

### 当前未接入项（需在运行环境中装配）
- 未提供 `main` 入口：需在应用启动时将 `sql.Open` 得到的 `*sql.DB` 注入 `NewMySQLRepository`、用平台登录态拦截器通过 `WithTenantContext` 注入租户、并将 `NewHTTPHandler` 挂载到 HTTP 路由；仓库根目录既有 `review_test.go`/`sort.go`（`package main` 无 `main` 函数）属任务范围外。
- 未引入第三方 MySQL 驱动（当前无外网依赖，需在部署工程中 `import _ "github.com/go-sql-driver/mysql"` 后使用）。
- 监控埋点为接口契约 + 内存实现，接入 Prometheus 等组件需注入对应 `MetricsRecorder` 实现；应急开关默认基于环境变量，接入平台开关框架需注入对应 `FeatureSwitch` 实现。

### CHECK: todo

| 检查项 | 规范要求 | 符合情况 |
|--------|----------|:--------:|
| 命名规范 | 大驼峰类名、小驼峰方法、常量全大写 | ✅ |
| 前后端 | JSON key lowerCamelCase，统一响应 | ✅ |
| 异常日志 | 错误码分类，业务异常枚举与处理；异常日志含 trace_id/tenant_id/耗时 | ✅ |
| 安全规范 | 参数化 SQL、tenant_id 仅取自登录态、请求体大小限制 | ✅ |
| MySQL规范 | 表名小写、必备字段、索引命名 pk_/idx_、默认值 | ✅ |
| 单元测试 | 测试类存在、覆盖正常/校验/异常/边界/超时/开关/handler | ✅ |

L2 动态验证：`gofmt` 无差异、`go vet` 通过、`go build ./internal/todo/` 通过、`go test ./internal/todo/ -count=1` 24 个用例全部 PASS。当前环境无 Maven/JDK，项目为 Go 工程，按实际技术栈验证。

### DOCS: todo
- 架构文档：新建 `docs/ARCHITECTURE.md`
- 模块文档：新建 `docs/modules/todo/README.md`
- 编码报告：`.agents/20261215-目标_帮助用户记录日常待办事项_核心功能/impl.md`
