# 待办模块（todo）

## 模块职责

实现「新增待办事项」最小闭环：校验事项名称与描述，按登录态上下文写入 `todo_item` 并返回新建记录主键。

## 关键类

| 类 | 文件 | 说明 |
|----|------|------|
| TodoItemEntity | `internal/todo/model.go` | `todo_item` 行映射 |
| CreateTodoRequest / CreateTodoResponse | `internal/todo/model.go` | 请求/响应模型 |
| TodoError | `internal/todo/errors.go` | 错误码与业务错误封装 |
| TodoRepository / MySQLTodoRepository | `internal/todo/repository.go` | 参数化 INSERT |
| TodoService | `internal/todo/service.go` | 业务规则 R01~R07 |
| TodoController | `internal/todo/controller.go` | HTTP 路由与统一出参 |

## 依赖关系

- `internal/common`（登录态上下文）
- MySQL `todo_item`（DDL：`internal/todo/schema/todo_item.sql`）
- 应急开关接口 `Switcher`（默认 `AlwaysEnabledSwitcher`）

## API 接口

### W01 新增待办事项

- `POST /api/todo/create`
- Header：`X-User-Id`（必填）、`X-Tenant-Id`（选填，默认 0）
- Body：`{"title": "提交周报", "description": "周五前提交"}`
- 成功：`{"code":"OK","msg":"SUCCESS","data":{"id":100001}}`
- 错误码：`TODO_001` 名称不合法 / `TODO_002` 描述超长 / `TODO_003` 未登录 / `TODO_004` 创建失败 / `TODO_005` 功能关闭

## 业务规则

- R01 应急开关关闭直接返回 `TODO_005`。
- R02/R03 `title` 去除首尾空白后 1~100 字符（按字符数）。
- R04 `description` 选填，最多 500 字符。
- R05 `creator_id`、`tenant_id` 来自登录态，`is_deleted` 固定 0，时间由服务端赋值。
- R06 仅返回新建主键 id。
- R07 不做去重。
