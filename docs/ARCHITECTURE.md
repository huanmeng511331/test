# 架构文档

## 模块列表

| 模块 | 职责 | 路径 |
|------|------|------|
| todo | 待办管理：新增待办、参数校验、持久化、返回创建结果 | `internal/todo` |

## 分层约定

- Controller（`controller.go`、`handler.go`）：接收 HTTP 请求、解析 JSON、组装统一响应。
- Service（`service.go`）：业务规则校验、租户注入、超时控制、日志与埋点、结果组装。
- Repository（`repository.go`）：持久层接口与实现（`MySQLRepository` 参数化 INSERT、`MemoryRepository` 仅作测试替身）。
- 组件：`context.go`（登录态/追踪标识上下文）、`switch.go`（应急开关 `todo.create.enabled`）、`metrics.go`（埋点）。
- 模型与错误码：`model.go`、`errors.go`。

## 约束

- `tenant_id` 仅取自登录态上下文（`WithTenantContext` 由全局拦截器注入），不接受客户端传入。
- 应急开关 `todo.create.enabled` 默认开启，环境变量 `TODO_CREATE_ENABLED=false|0|off|no` 时关闭并返回 `TODO_500`，不写库。
- 数据库访问统一设置 1s 超时；响应 `code` 为 Integer（0 成功，错误码映射见 `errors.go`）。
- 数据访问参数化，禁止拼接 SQL。
- 接口为纯新增，不修改已有接口与表。
