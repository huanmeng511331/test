# 编码实现报告：新增待办事项（todo 模块）

## 模块进度追踪

| 序号 | 模块 | READ | TEST | IMPL | CHECK | DOCS | 状态 |
|:----:|------|:----:|:----:|:----:|:-----:|:----:|------|
| 1 | todo | ✅ | ✅ | ✅ | ✅ | ✅ | 已完成 |

## READ: todo

**模块职责**：待办事项创建（F01/W01/S01）：入参校验、业务规则校验、落库。

**关键类型**：
- `TodoItemDO` - 数据对象
- `CreateTodoRequest` / `CreateTodoResponse` / `Operator` - 服务层入出参
- `Repository` / `MySQLRepository` - 数据访问
- `Service` / `TodoServiceImpl` - 业务服务
- `Handler` - HTTP 控制器
- `AuthContext` / `Authenticator` - 登录态与权限

**依赖关系**：MySQL `todo_item` 表、登录态拦截器（接口注入）。

**已加载规范**：naming.md、exception-logging.md、unit-testing.md、mysql.md、security.md（输入校验/参数化查询部分）、constants.md。

## TEST: todo

| 测试文件 | 测试方法数 | 覆盖场景 |
|----------|:----:|----------|
| `internal/todo/service_test.go` | 8 | 正常创建、标题去空白、空标题 TODO_001、标题 128/129 边界、描述 1000/1001 边界、空描述落空串、仓储异常 TODO_999 |
| `internal/todo/handler_test.go` | 6 | 正常响应结构 OK/SUCCESS/data.id、未登录 TODO_002、无权限 TODO_005、忽略客户端 tenant_id/user_id、非法 JSON、缺失 title、非 POST 返回 405 |

- 被测类：`TodoServiceImpl`、`Handler`
- 覆盖场景：正常路径 ✓、参数校验 ✓、异常处理 ✓、边界值 ✓

## IMPL: todo

**已实现文件**：
- `internal/todo/model.go` - 数据对象、入出参、常量
- `internal/todo/errors.go` - 错误码与 `BizError`
- `internal/todo/auth.go` - 登录态上下文与权限点
- `internal/todo/repository.go` - 参数化 INSERT，校验影响行数=1
- `internal/todo/service.go` - R03–R06 校验与字段填充，slog 埋点
- `internal/todo/handler.go` - `POST /api/todo/create`，统一出参
- `cmd/todo/main.go` - 服务入口、默认请求头鉴权实现
- `db/migration/001_create_todo_item.sql` - `todo_item` 建表脚本
- `go.mod` / `go.sum` - Go 模块与 MySQL 驱动依赖

## CHECK: todo

### L1 静态检查

| 检查项 | 规范要求 | 符合情况 |
|--------|----------|:--------:|
| 命名规范 | 类型大驼峰、方法/变量小驼峰、常量全大写 | ✅ |
| 错误码/日志 | 错误码映射不直出、使用结构化日志占位参数、不打印描述正文 | ✅ |
| 安全规范 | SQL 参数化 `?` 占位、tenant_id/user_id 来自登录态、请求体限长 | ✅ |
| MySQL规范 | 小写表/字段名、含 id/gmt_create/gmt_modified、`pk_`/`idx_` 索引命名、无外键 | ✅ |
| 单元测试 | AAA 结构、表驱动边界、断言具体值 | ✅ |
| 代码格式 | gofmt 无差异 | ✅ |

### L2 动态验证

| 验证项 | 状态 | 说明 |
|--------|:----:|------|
| 编译验证 | ✅ | `go build ./internal/... ./cmd/...` 通过 |
| 静态检查 | ✅ | `go vet ./internal/... ./cmd/...` 通过 |
| 单测验证 | ✅ | `go test ./internal/... -count=1` 通过（14 个用例） |

## DOCS: todo

- 架构文档：新建 `docs/ARCHITECTURE.md`
- 模块文档：新建 `docs/modules/todo/README.md`
- 编码报告：已写入本文件

## 说明与遗留

- 系分方案中接口路径 `/api/todo/create`、错误码 TODO_001–TODO_999、响应结构 `result/msg/data.id` 均已对齐。
- 鉴权默认实现基于请求头（`X-User-Id`/`X-Tenant-Id`/`X-Permissions`），实际接入时可通过 `Authenticator` 接口替换为全局登录态拦截器。
- 灰度开关、监控埋点上报依赖公司平台能力，本项目未引入外部 SDK，仅保留结构化日志。
