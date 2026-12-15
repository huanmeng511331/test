# todo 模块

## 模块职责

待办事项管理。当前实现最小闭环：**新增待办事项**（录入事项名称与描述并持久化，返回主键）。

## 关键类

| 类型 | 位置 | 说明 |
|------|------|------|
| `TodoItemDO` | `internal/todo/model.go` | 对应 `todo_item` 表的数据对象 |
| `Operator` | `internal/todo/model.go` | 登录态操作人上下文（`TenantID`/`UserID`） |
| `CreateTodoRequest` / `CreateTodoResponse` | `internal/todo/model.go` | 服务层入参/出参 |
| `BizError` 及错误码常量 | `internal/todo/errors.go` | `OK`、`TODO_001`–`TODO_005`、`TODO_999` |
| `AuthContext` / `Authenticator` | `internal/todo/auth.go` | 登录态解析与 `todo:create` 权限判断 |
| `GatewayAuthenticator` | `internal/todo/gateway_auth.go` | 校验网关 HMAC-SHA256 签名与时间戳，拒绝伪造身份头 |
| `FeatureGate` | `internal/todo/feature.go` | 按总开关与租户尾号灰度放行，关闭返回 `TODO_006` |
| `Repository` / `MySQLRepository` | `internal/todo/repository.go` | `Insert` 参数化写入并返回自增主键 |
| `Service` / `TodoServiceImpl` | `internal/todo/service.go` | `CreateTodo` 业务规则 R03–R06 |
| `Handler` | `internal/todo/handler.go` | `POST /api/todo/create` |

## 依赖关系

- 依赖 MySQL 表 `todo_item`（DDL：`db/migration/001_create_todo_item.sql`）。
- 依赖全局登录态/权限拦截器（`Authenticator` 接口注入）。
- 不依赖其他业务模块、缓存或 MQ。

## API 接口

### POST /api/todo/create（W01）

请求体：

```json
{"title": "提交周报", "description": "整理本周项目进展与下周计划"}
```

响应体：

```json
{"result": "OK", "msg": "SUCCESS", "data": {"id": 10001}}
```

约束：

- `title` 必填，去除首尾空白后 1–128 字符（按字符计数）。
- `description` 选填，最长 1000 字符；为空时落库为空字符串。
- `tenant_id`、`user_id` 仅取登录态上下文，忽略客户端传入值。
- 权限点：`todo:create`。
- 错误码：`TODO_001` 名称空、`TODO_002` 未登录、`TODO_003` 名称超长、`TODO_004` 描述超长、`TODO_005` 无权限、`TODO_999` 系统内部错误。
- 灰度/应急：`TODO_FEATURE_ENABLED=false` 全量关闭，或 `TODO_GRAY_TENANT_TAILS=1,2` 仅放行指定租户尾号；关闭时返回 `TODO_006 功能暂不可用`。

## 数据模型

表 `todo_item`：`id`、`tenant_id`、`user_id`、`title`、`description`、`is_deleted`、`gmt_create`、`gmt_modified`；主键 `pk_todo_item(id)`，普通索引 `idx_todo_item_tenant_user(tenant_id, user_id, gmt_create)`。
