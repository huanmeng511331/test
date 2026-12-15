# 架构说明

## 工程结构

```text
cmd/todo/            待办事项服务启动入口
internal/todo/       todo 业务模块（模型、错误码、鉴权、仓储、服务、控制器）
db/migration/        MySQL 建表脚本
```

## 分层约束

| 层 | 位置 | 职责 | 约束 |
|---|------|------|------|
| 交互层 | `internal/todo/handler.go` | HTTP 路由、登录态/权限校验、参数绑定、统一出参 | 不直接访问数据库；不信任客户端传入的 `tenant_id`/`user_id` |
| 业务层 | `internal/todo/service.go` | 业务规则校验（R03–R06）、上下文字段填充、日志埋点 | 校验失败返回带错误码的 `BizError` |
| 数据层 | `internal/todo/repository.go` | 参数化 SQL 写入 | 仅暴露 `Repository` 接口，便于单测替换 |

## 模块清单

| 模块 | 文档 | 说明 |
|------|------|------|
| todo | [docs/modules/todo/README.md](modules/todo/README.md) | 待办事项创建（当前仅包含新增待办事项） |

## 公共支撑

- 错误码与统一出参：`internal/todo/errors.go`（`result`/`msg`/`data`）。
- 登录态上下文：`internal/todo/auth.go` 的 `Authenticator` 接口，生产环境接入全局登录态拦截器，`cmd/todo/main.go` 提供基于请求头的默认实现。
- 日志：标准库 `log/slog`，不输出描述正文。
