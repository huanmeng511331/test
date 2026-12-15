# todo 模块

## 模块职责
处理待办事项新增：入参校验（F02）、幂等控制（F03）、创建人归属与水平权限隔离（F04）、单表落库。

## 关键类/文件
- `todo/model.go`：`TodoItem` 实体、`CreateTodoRequest`、`TodoItemDTO`、`UserContext`、常量。
- `todo/errors.go`：错误码 `TODO_001`~`TODO_006`、`BizError`、`ErrDuplicateKey`。
- `todo/repository.go` / `todo/mysql_repository.go`：`TodoRepository` 接口及 MySQL 实现。
- `todo/service.go`：`TodoService.CreateTodo`、`FindByIdempotentKey`。
- `todo/handler.go`：`TodoHandler`，响应结构 `{code,msg,data}`，功能开关。
- `sql/biz_todo_item.sql`：建表 DDL。

## 依赖关系
- MySQL（`biz_todo_item`）；登录态上下文（网关透传请求头）。

## API 接口列表
| 编号 | 方法 | 路径 | 说明 |
|------|------|------|------|
| W01 | POST | /api/todo/create | 新增待办事项 |
