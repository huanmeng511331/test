# todo 模块

## 模块职责

待办事项管理，本期实现新增待办事项最小闭环：校验事项名称与描述，写入 `todo_item`，返回主键与创建时间。

## 关键类

- `Todo`（`internal/todo/model.go`）：待办实体，字段对应 `todo_item`。
- `TodoService` / `todoServiceImpl`（`internal/todo/service.go`）：创建待办业务逻辑。
- `TodoController`（`internal/todo/controller.go`）：W01 接口入口与统一响应组装。
- `Repository` / `MemoryRepository`（`internal/todo/repository.go`）：持久层接口与内存实现。
- `BizError`（`internal/todo/errors.go`）：业务错误码与异常。

## 依赖关系

- 数据库：`todo_item`（`sql/todo_item.sql`）。
- 登录态：全局拦截器提供 `TenantContext`。
- 无外部系统依赖。

## API 接口列表

| 编号 | 方法 | 路径 | 说明 |
|------|------|------|------|
| W01 | POST | /api/todo/create | 新增待办事项，入参 title、description；返回 id、title、description、gmtCreate |

错误码：TODO_001 名称为空、TODO_002 名称超长、TODO_003 描述超长、TODO_004 租户无效、TODO_500 系统异常。
