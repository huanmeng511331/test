# 架构文档

## 模块列表

| 模块 | 职责 | 代码路径 | 文档 |
|------|------|----------|------|
| todo | 待办事项：新增待办的参数校验、幂等判重、归属赋值、持久化 | `todo/` | `docs/modules/todo/README.md` |

## 分层约定

- 交互层：`todo/handler.go`（HTTP handler，路由 `POST /api/todo/create`）。
- 服务层：`todo/service.go`（业务校验与幂等编排）。
- 持久层：`todo/mysql_repository.go`（MySQL 参数化 SQL，唯一索引冲突映射为 `ErrDuplicateKey`）。
- 模型层：`todo/model.go`、`todo/errors.go`（实体、DTO、常量、错误码）。
- 启动入口：`cmd/todo-server/main.go`。
- 建表脚本：`sql/biz_todo_item.sql`。

## 依赖约束

- 仅依赖 MySQL 单库单表 `biz_todo_item`，无缓存/MQ/外部集成。
- 登录态由网关透传（`X-User-Id` / `X-Tenant-Id`），创建人只取自登录态。
