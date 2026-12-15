# todo 模块

## 模块职责

新增待办事项：接收事项名称与描述，完成参数校验与持久化，返回事项 ID。

## 关键类

| 文件 | 说明 |
|------|------|
| internal/todo/model.go | TodoItem 数据对象、请求/响应结构 |
| internal/todo/errors.go | TODO_000~TODO_006 错误码与 BizError |
| internal/todo/identity.go | 登录态解析与拦截器 |
| internal/todo/repository.go | TodoItemRepository 接口、MySQL 与内存实现 |
| internal/todo/service.go | TodoItemService 业务规则实现 |
| internal/todo/controller.go | HTTP 控制器与路由装配 |
| migrations/todo_item.sql | todo_item 表结构 |

## 依赖关系

仅依赖 MySQL（`todo_item` 表），无模块间依赖。

## API 接口列表

| 接口 | 方法 | 路径 | 说明 |
|------|------|------|------|
| 新增待办事项 | POST | /api/todo/items | 入参 `{itemName, itemDesc}`，出参 `{code, msg, data}` |
