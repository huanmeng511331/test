# 编码实现报告：待办事项（todo）

## 模块进度追踪

| 序号 | 模块 | READ | TEST | IMPL | CHECK | DOCS | 状态 |
|:----:|------|:----:|:----:|:----:|:-----:|:----:|------|
| 1 | todo | ✅ | ✅ | ✅ | ✅ | ✅ | 已完成 |

## READ
- 模块职责：新增待办事项的参数校验、归属填充与落库
- 关键类：TodoItem、CreateTodoRequest、TodoService、TodoRepository、TodoController、IdentityProvider
- 已加载规范：naming.md、exception-logging.md、mysql.md、unit-testing.md

## TEST
- 测试文件：`todo/internal/todo/service_test.go`、`todo/internal/todo/controller_test.go`
- 覆盖场景：正常创建、参数校验（名称空/超长、描述超长、requestId 超长）、身份缺失、仓储失败、非法 Content-Type、非法 JSON、方法不支持、开关关闭、HTML 转义

## IMPL 已实现文件
- `todo/go.mod` / `todo/go.sum`
- `todo/internal/todo/model.go`
- `todo/internal/todo/identity.go`
- `todo/internal/todo/repository.go`
- `todo/internal/todo/service.go`
- `todo/internal/todo/controller.go`
- `todo/cmd/todo/main.go`
- `todo/migrations/V1__create_todo_item.sql`

## CHECK
- L1 静态检查：命名、异常日志（slog + 占位）、SQL 参数化、输入校验、表结构/索引命名、单测均符合
- L2 动态验证：`go vet ./...` 通过；`go build ./...` 通过；`go test ./... -count=1` 13 项全部通过（Go 1.21）
- 说明：按系分 5.1.0 选型采用 Go 实现（仓库现状为 Go，无 Java 工程），规范条款逐项映射应用

## DOCS
- 架构文档：`docs/ARCHITECTURE.md`
- 模块文档：`docs/modules/todo/README.md`
