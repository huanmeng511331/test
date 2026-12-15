# 架构文档

## 项目概览

`todo-service`：内部用户日常待办记录服务（Go 1.21 + 标准库 net/http + MySQL）。

## 模块清单

| 模块 | 路径 | 职责 |
|------|------|------|
| todo | `internal/todo` | 新增待办事项：参数校验、幂等控制、持久化、HTTP 入口 |
| cmd | `cmd/todo-server` | 服务启动与依赖装配 |

## 分层结构

```
cmd/todo-server           启动与装配（DB 连接池、路由）
internal/todo/controller  HTTP 入口、登录态解析、JSON 编解码
internal/todo/service     业务规则 R01~R06：校验、幂等、冲突回查
internal/todo/repository  MySQL 数据访问（参数化 SQL）
internal/todo/model       数据对象与传输对象
internal/todo/errcode     错误码 TODO_001~TODO_006 与业务异常
```

## 约束

- 身份信息（tenant_id、create_by）只从登录态请求头读取，忽略入参字段。
- 幂等依赖 `todo_item` 唯一键 `uk_todo_item_tenant_req (tenant_id, request_id)` 与冲突回查。
- 统一出参 `{code, msg, data}`，成功 `code=OK`。
- 编译/测试命令：`go build ./cmd/... ./internal/...`、`go test ./internal/...`。
