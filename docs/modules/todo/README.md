# todo 模块

## 模块职责

待办事项创建：参数校验、幂等控制、持久化与 HTTP 接口暴露（对应系分 `design.md` 5.1）。

## 关键类

| 类型 | 文件 | 说明 |
|------|------|------|
| 模型 | `internal/todo/model/todo.go` | `TodoItem` 数据对象、`CreateTodoRequest`、`CreateTodoResponse`、`APIResponse` |
| 错误码 | `internal/todo/errcode/errcode.go` | `BizError` 与 `TODO_001`~`TODO_006` |
| 仓储接口 | `internal/todo/repository/repository.go` | `TodoRepository`、`ErrDuplicateKey` |
| 仓储实现 | `internal/todo/repository/mysql_repository.go` | MySQL 查询/插入，唯一键冲突识别（1062） |
| 服务接口 | `internal/todo/service/service.go` | `TodoService.CreateTodo`（S01） |
| 服务实现 | `internal/todo/service/todo_service_impl.go` | 规则 R01~R06、幂等、冲突回查、requestId 生成 |
| 控制器 | `internal/todo/controller/todo_controller.go` | `POST /api/todo/create` 入口 |

## 依赖关系

- 依赖 MySQL（`github.com/go-sql-driver/mysql`），表结构见 `migrations/todo_item.sql`。
- 无外部下游、无缓存/MQ。

## API 接口

| 编号 | 方法 | 路径 | 说明 |
|------|------|------|------|
| W01 | POST | `/api/todo/create` | 新增待办事项 |

登录态请求头：`X-User-Id`（用户 ID）、`X-Tenant-Id`（租户 ID，正整数），由统一网关/拦截器注入。

错误码：`TODO_001` 未登录、`TODO_002` 参数非法、`TODO_003` 名称超长、`TODO_004` 描述超长、`TODO_005` 幂等标识非法、`TODO_006` 系统繁忙。
