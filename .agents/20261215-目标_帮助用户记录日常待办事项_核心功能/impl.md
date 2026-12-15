# 待办事项记录 编码报告

## 模块进度追踪

| 序号 | 模块 | READ | TEST | IMPL | CHECK | DOCS | 状态 |
|:----:|------|:----:|:----:|:----:|:-----:|:----:|------|
| 1 | todo | ✅ | ✅ | ✅ | ✅ | ✅ | 已完成 |

## READ

**模块职责**：待办事项创建、参数校验、归属记录、幂等控制。

**关键类列表**：`TodoTask` / `TodoIdempotentRecord`（model）、`TodoTaskRepository` / `TodoIdempotentRepository` / `Transactor`（repo）、`TodoTaskService`（service）、`TodoTaskHandler`（handler）。

**依赖关系**：MySQL（go-sql-driver/mysql）、网关透传用户请求头。

**注意**：设计文档假定以 Go + HTTP JSON 实现，故代码为 Go（非 Java），规范中适用的命名（大驼峰/小驼峰/常量全大写）、参数化 SQL、显式错误处理、单测覆盖等条款均遵循。

## TEST

- `todo/internal/service/todo_task_service_test.go`：成功创建、标题去空白与默认值、6 组参数校验、未登录、幂等命中、并发唯一键冲突回查、写入失败、幂等查询失败。
- `todo/internal/handler/todo_task_handler_test.go`：成功响应结构、未登录、非法 JSON、功能开关关闭。

## IMPL

- `todo/go.mod`
- `todo/internal/model/todo.go`、`todo/internal/model/errors.go`
- `todo/internal/repo/repository.go`
- `todo/internal/repo/mysql/todo_task_repo.go`、`todo/internal/repo/mysql/tx_context.go`
- `todo/internal/service/service.go`、`todo/internal/service/context.go`、`todo/internal/service/todo_task_service.go`
- `todo/internal/handler/todo_task_handler.go`
- `todo/cmd/server/main.go`
- `todo/migrations/001_init_todo.sql`

## CHECK

- L1 静态检查：命名、统一响应结构、错误码、参数化 SQL、表命名/必备字段/索引命名、单测存在 —— 符合。
- L2 动态验证：`go build ./...` ✅、`go test ./...` ✅（handler/service 全通过）。
- 冒烟：启动服务后验证未登录返回 TODO_004、非法 JSON 返回 TODO_005、数据库不可达返回 TODO_005 并记录错误日志。
- 未执行：真实 MySQL 端到端写入（环境无 MySQL 实例），幂等与事务分支由单测覆盖。

## DOCS

- 新建 `docs/ARCHITECTURE.md`
- 新建 `docs/modules/todo/README.md`
- 本报告：`.agents/20261215-目标_帮助用户记录日常待办事项_核心功能/impl.md`
