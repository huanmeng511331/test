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

## 运行配置

| 环境变量 | 说明 |
|----------|------|
| `TODO_DB_DSN` | MySQL DSN（默认必填；未设置且 `TODO_REPO!=memory` 时启动失败） |
| `TODO_REPO` | 设为 `memory` 时显式启用内存仓储（仅本地/测试） |
| `TODO_LOGIN_SECRET` | 登录态签名校验共享密钥，缺失时所有请求返回 TODO_004 |
| `TODO_CREATE_ENABLED` | 创建功能开关，`false` 时返回 TODO_006 |
| `TODO_ADDR` | 监听地址，默认 `:8080` |

## 登录态校验

请求需携带 `X-Login-User`、`X-Tenant-Id`、`X-Login-Sign`，其中 `X-Login-Sign = hex(HMAC-SHA256(TODO_LOGIN_SECRET, creatorID + "|" + tenantID))`，由统一登录态网关/拦截器注入；客户端直接伪造无效。
