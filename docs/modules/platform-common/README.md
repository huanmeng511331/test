# platform-common 平台公共模块

## 模块职责

提供跨切面能力，不承载业务语义：登录态解析与操作人上下文、统一返回体与错误码、
限流组件、幂等键解析、埋点指标名与脱敏标签。

## 关键类

| 类 | 说明 |
|----|------|
| `common.api.ApiResponse` | 统一出参 `{code, msg, data}`，成功码 `OK` / 提示 `SUCCESS` |
| `common.api.ResultCodeEnum` | 结果码与 HTTP 状态映射（`TODO_001`~`TODO_009`、`AUDIT_001`） |
| `common.exception.BusinessException` | 业务异常，携带结果码，由全局异常处理统一转换 |
| `common.web.LoginContextFilter` | 拦截 `/api/**`，校验 `X-User-Id`/`X-Tenant-Id`，缺失返回 `TODO_005`；绑定并按请求清理上下文；`X-Trace-Id` 回传响应头并写入 MDC（键 `traceId`），请求结束清理 |
| `common.web.GlobalExceptionHandler` | 业务异常→对应状态码；报文不可解析/类型错误→`TODO_001`；未预期异常→`TODO_006` |
| `common.context.OperatorContext` | 请求级操作人上下文（record）：userId、userName、tenantId、clientIp |
| `common.context.OperatorContextHolder` | ThreadLocal 持有器，请求结束在 finally 中清理 |
| `common.context.OperatorContextResolver` | `current()` 获取操作人；缺失抛 `TODO_005` |
| `common.id.RequestIdResolver` | 校验/生成幂等标识（`^[A-Za-z0-9_-]{8,64}$`，缺省 32 位 UUID） |
| `common.ratelimit.RateLimitClient` | 限流抽象；`LocalRateLimitClient` 为本地滑动窗口降级实现 |
| `common.metrics.MetricNames` | 埋点指标名与标签名常量（`todo.task.create.*`、`audit.write.*`） |
| `common.metrics.MetricTagValues` | `maskIdentifier`：用户标识 SHA-256 截断为 16 位十六进制，供监控维度脱敏 |
| `common.constant.CommonConstants` | 请求头、`/api` 前缀、MDC 键 `traceId`、业务时区 `Asia/Shanghai` |

## 依赖关系

不依赖任何业务模块；被 `todo-task`、`todo-audit` 依赖。
仅使用 Spring Web / Validation / Jackson / Micrometer。

## 接口清单

| 方法 | 说明 |
|------|------|
| `OperatorContextResolver#current()` | 解析当前操作人 |
| `RequestIdResolver#resolve(String)` | 解析/生成幂等标识 |
| `RateLimitClient#tryAcquire(String, int, int)` | 窗口内限流计数 |
| `MetricTagValues#maskIdentifier(String)` | 用户标识脱敏为监控标签值 |
