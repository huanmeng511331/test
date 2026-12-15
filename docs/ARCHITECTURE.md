# 架构文档

## 模块列表

| 模块 | 路径 | 职责 |
|------|------|------|
| todo | internal/todo | 待办事项创建：参数校验、登录态校验、持久化 |

## 分层

- Controller：`internal/todo/controller.go`（POST /api/todo/items）
- Service：`internal/todo/service.go`（业务规则 R01~R08）
- Repository：`internal/todo/repository.go`（MySQL 事务写入 / 内存实现）
- Identity：`internal/todo/identity.go`（全局登录态拦截器）
- 启动入口：`cmd/server/main.go`
