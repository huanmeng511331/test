# ARCHITECTURE.md

## 模块边界与依赖方向

`todo` 模块（单一模块，包结构 `com.dtazziboot.todo`）：

controller -> service -> mapper -> MySQL(`todo_item`)

| 层 | 职责 | 不得包含 |
|----|------|----------|
| controller | REST 入口、参数校验 | DB 操作、业务规则 |
| service | 登录态/归属校验、参数边界校验、短窗防重、落库编排 | HTTP 协议处理、直接 SQL |
| mapper | MyBatis SQL 访问 | 业务逻辑 |
| common/auth/config/exception | 统一响应、结果码、登录态拦截、配置、全局异常 | 业务编排 |

## 错误处理

业务异常统一抛出 `BizException`，由 `GlobalExceptionHandler` 转换为 `{code, msg, data}`。
结果码：`OK`、`TODO_001`(参数校验失败)、`TODO_002`(未登录)、`TODO_003`(无权限)、`TODO_004`(功能开关关闭)、`TODO_999`(系统异常)。

## 接口

| 编号 | 方法 | 路径 | 说明 |
|------|------|------|------|
| I01 | POST | /api/todo/item/create | 新增待办事项（事项名称、事项描述） |

## 安全约束

- 归属字段 `tenant_id`/`creator_id` 强制取登录上下文（`LoginInterceptor` 写入的 `LoginUserContext`），忽略请求体。
- 网关透传身份请求头需通过 `X-Gateway-Signature`（HMAC-SHA256，密钥 `todo.create.gateway-signature-secret` 由环境变量注入）校验，校验失败返回 `TODO_002`。
- `/api/**` 统一走登录态拦截器，无白名单。
- SQL 全部使用 MyBatis 参数绑定，无字符串拼接。
- 功能开关 `todo.create.enabled` 用于应急关闭新增入口。

## 配置

`application.yml`：数据源、MyBatis mapper 路径、`todo.create.enabled`、`todo.create.dedup-window-seconds`、
`todo.create.gateway-signature-secret`。
数据库密码通过环境变量注入，不写入配置文件。
