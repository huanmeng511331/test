# 架构文档

## 模块列表

| 模块 | 路径 | 职责 |
|------|------|------|
| common | `internal/common` | 登录态拦截器、用户/租户上下文、统一未登录出参 |
| todo | `internal/todo` | 待办事项创建：参数校验、实体组装、持久化接口与 HTTP 控制器 |
| 入口 | `cmd/todoserver` | HTTP 服务装配与优雅停机 |

## 分层约束

- Controller `internal/todo/controller.go`：路由挂载、JSON 绑定、统一出参 `{code, msg, data}`。
- Service `internal/todo/service.go`：业务规则 R01~R07，不依赖 HTTP 细节。
- Repository `internal/todo/repository.go`：仅做 SQL 写入，使用参数化语句。
- 认证：所有 `/api/todo/**` 接口必须经过 `common.AuthInterceptor`，未登录返回 `TODO_003`。
- 存储：MySQL 表 `todo_item`，DDL 位于 `internal/todo/schema/todo_item.sql`。

## 依赖方向

`cmd/todoserver` → `internal/common`、`internal/todo` → `github.com/go-sql-driver/mysql`
