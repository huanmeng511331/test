# todo-item 模块

## 1. 模块职责

承接「新增待办事项」全流程：入参清洗与校验、功能开关与灰度判定、幂等判定、落库、结果返回与埋点。
本期不包含列表、详情、编辑、删除与状态流转。

## 2. 关键类

| 类 | 层 | 说明 |
|----|----|------|
| `TodoItemController` | 交互层 | `POST /api/todo/item/create`；`@Valid` 基础校验 → 限流 → 调用 Service |
| `CreateTodoItemCmd` | 交互层 | 入参：`itemName`（必填）、`description`（选填）、`requestId`（必填） |
| `TodoItemService` / `TodoItemServiceImpl` | 服务层 | 业务规则 R01~R10：清洗、校验、开关、幂等、落库、埋点 |
| `TodoItemRepository` / `TodoItemRepositoryImpl` | 数据层 | `queryByRequestId`、`insert` |
| `TodoItemMapper` + `TodoItemMapper.xml` | 数据层 | 单表 SQL，`#{}` 参数化，`resultMap` 显式映射 |
| `TodoItemDO` | 数据对象 | 对应表 `todo_item` |
| `TodoItemVO` | 视图对象 | 出参：`itemId`（String）、`itemName`、`description`、`creator`、`gmtCreate` |
| `TodoCreateProperties` | 配置 | `todo.create.enabled`、`gray-tenants`、`user-qps-limit`、`cluster-qps-limit` |
| `TodoCreateRateLimiter` / `FixedWindowCounter` | 支撑 | 先单用户、后集群的两级固定窗口限流（R08）；集群额度为单实例口径 |
| `TodoCreateMetrics` | 支撑 | 结果码 / 耗时 / 幂等命中埋点（R10），写入 Micrometer 并由 `/actuator/prometheus` 暴露 |
| `LoginInterceptor` / `InvokerContextHolder` | 公共 | 登录态解析与 ThreadLocal 上下文（R06） |
| `TraceIdFilter` / `TraceContextHolder` | 公共 | 链路标识透传与 MDC 日志上下文（traceId、tenantId、creator） |

## 3. 依赖关系

- 上游：Web 控制台（oneapi，内部登录用户）。
- 下游：MySQL `todo_item` 单表。
- 复用公共支撑层：统一响应 / 错误码 / 全局异常 / 登录态上下文 / 文本清洗工具。
- 无缓存、无消息队列、无分布式锁。

## 4. API 接口

| 编号 | 方法 | 路径 | 说明 |
|------|------|------|------|
| W01 | POST | `/api/todo/item/create` | 新增待办事项（需登录态） |
| - | GET | `/api/health` | 运维探针，免登录态 |

请求示例：

```json
{
  "itemName": "提交季度复盘材料",
  "description": "整理 Q4 关键项目复盘，周五 18:00 前发送给团队",
  "requestId": "3f1c9a6e-6b9e-4d0e-9a1b-2f7c5d8e4a10"
}
```

响应示例：

```json
{
  "result": "OK",
  "msg": "SUCCESS",
  "data": {
    "itemId": "1000231",
    "itemName": "提交季度复盘材料",
    "description": "整理 Q4 关键项目复盘，周五 18:00 前发送给团队",
    "creator": "021337",
    "gmtCreate": "2026-11-30 10:21:36"
  }
}
```

错误码：

| 错误码 | HTTP | 说明 |
|--------|------|------|
| `TODO_001` | 400 | 参数校验失败（名称为空/超长、描述超长、幂等键缺失或格式非法） |
| `TODO_002` | 409 | 同一 requestId 已存在且入参内容不一致 |
| `TODO_003` | 429 | 创建频率超限（响应头带 `Retry-After: 1`） |
| `TODO_004` | 503 | 创建功能已关闭（开关关闭或租户不在灰度范围），语义为「服务暂不可用」而非权限不足 |
| `TODO_500` | 500 | 系统异常（数据库超时/不可用等） |
| `UNAUTHORIZED` | 401 | 登录态缺失或过期 |

> 协议层调用方错误保留真实 HTTP 状态并沿用 `TODO_001` 错误码（不新增错误码）：
> 方法不支持 → 405、Content-Type 不支持 → 415、资源不存在 → 404。

## 5. 业务规则映射

| 规则 | 落点 |
|------|------|
| R01 / R02 / R03 名称与描述长度 | `TodoItemServiceImpl#validateItemName`、`#validateDescription`，清洗后按码点长度校验 |
| R04 幂等键格式 | `TodoItemServiceImpl#validateRequestId`（服务端 trim 后校验长度、字符集、非全占位），DTO 仅保留 `@NotBlank` |
| R05 幂等命中 | `#doCreateTodoItem` 先查后插，内容一致返回已有记录，不一致 `TODO_002` |
| R06 租户/创建人来源 | `LoginInterceptor` → `InvokerContext`，Controller 不接受前端传参 |
| R07 控制字符清洗 | `TextUtil#cleanText`（0x00~0x1F、0x7F、零宽字符） |
| R08 限流 | `TodoCreateRateLimiter#acquire`，Controller 进入后执行 |
| R09 功能开关与灰度 | `TodoCreateProperties` + `TodoItemServiceImpl#checkFeatureEnabled` |
| R10 埋点 | `TodoCreateMetrics#record`（结果码、耗时、幂等命中），日志不含描述原文 |

## 6. 并发与一致性

- 并发场景：双击提交、前端超时重试、多标签页重复提交。
- 控制策略：应用层先查 + 数据库唯一索引 `uk_todo_item_tenant_req` 兜底 + `DuplicateKeyException` 冲突回查。
- 幂等查询过滤 `is_deleted = 0`，唯一键为 `(tenant_id, request_id, is_deleted)`：逻辑删除后同一 `requestId` 可重新创建；同一 `requestId` 仅保留一条已删除记录，后续若支持二次删除需改写 `request_id`。
- 单表单条 INSERT，无跨表写，无显式事务；一致性由唯一索引保障。

## 7. 表结构

见 `src/main/resources/db/todo_item.sql`：9 个字段（`id` / `tenant_id` / `request_id` / `item_name` /
`description` / `creator` / `is_deleted` / `gmt_create` / `gmt_modified`），
唯一键 `uk_todo_item_tenant_req (tenant_id, request_id, is_deleted)`，
预留索引 `idx_todo_item_tenant_creator (tenant_id, creator, gmt_create)`。

## 8. 监控与日志

- 指标：`todo_create_total{result}`（创建量/结果分布）、`todo_create_cost_ms`（含百分位直方图，支撑 P95）、
  `todo_create_idempotent_hit_total`（幂等命中），经 `/actuator/prometheus` 抓取。
- 日志：MDC 注入 `traceId` / `tenantId` / `creator`，成功与异常日志均输出；不记录事项名称与描述原文。
- 链路：优先复用网关注入的 `X-Trace-Id`（8~64 位字母/数字/下划线/中划线），缺失或非法时应用生成。
