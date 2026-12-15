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

## 运行配置（cmd/todo-server）

| 环境变量 | 必填 | 默认值 | 说明 |
|----------|:----:|--------|------|
| `TODO_DSN` | 是 | 无 | MySQL DSN。启动时会自动补全 `parseTime=true`、`loc=UTC` 及连接/读写超时 `1s` |
| `TODO_GATEWAY_SECRET` | 建议 | 空 | 网关共享密钥，请求需携带 `X-Gateway-Secret` 头；为空时不校验（仅限本地开发） |
| `TODO_CREATE_ENABLED` | 否 | `true` | 功能开关 `todo.create.enabled`，设为 `false` 可一键关闭创建入口 |
| `TODO_ADDR` | 否 | `:8080` | HTTP 监听地址 |

## 安全约束

- 服务启动时校验 `X-Gateway-Secret`（常量时间比较），拒绝绕过网关直连伪造 `X-User-Id` / `X-Tenant-Id`；部署须限制仅网关可达。
- HTTP Server 配置 `ReadHeaderTimeout`/`ReadTimeout`/`WriteTimeout`/`IdleTimeout`，并支持 SIGINT/SIGTERM 优雅停机。
- 数据库单次调用超时 1s，失败重试 1 次（共 2 次尝试），仍失败返回 `TODO_006`。
