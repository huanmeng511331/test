# todo 模块

## 模块职责

待办事项的创建、参数校验、归属记录与幂等控制（最小闭环仅创建）。

## 关键类

- `internal/model/todo.go`：`TodoTask`（todo_task 数据对象）、`TodoIdempotentRecord`（todo_idempotent 数据对象）、状态/删除标识枚举
- `internal/model/errors.go`：结果码常量与 `AppError`
- `internal/repo/repository.go`：`TodoTaskRepository`、`TodoIdempotentRepository`、`Transactor` 接口
- `internal/repo/mysql/todo_task_repo.go`：MySQL 实现（参数化 SQL、唯一键冲突识别）
- `internal/service/todo_task_service.go`：`TodoTaskService` 实现，校验 R01–R06、幂等与事务
- `internal/handler/todo_task_handler.go`：HTTP 处理器，解析 X-User-Id 并组装统一响应
- `cmd/server/main.go`：服务启动入口与装配
- `migrations/001_init_todo.sql`：todo_task、todo_idempotent 建表脚本

## 依赖关系

- MySQL（`github.com/go-sql-driver/mysql`）
- 网关透传用户身份请求头 `X-User-Id` / `X-Tenant-Id`

## API 接口列表

| 编号 | 方法 | 路径 | 说明 |
|------|------|------|------|
| W01 | POST | /api/todo/task/create | 创建待办事项，返回 taskId |

响应结构：`{"result":"OK","msg":"SUCCESS","data":{"taskId":10001}}`。错误码：TODO_001–TODO_005。
