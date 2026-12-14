# 待办模块（todo）

## 模块职责

统一记录内部用户的待办事项。本期交付「新增待办事项」最小闭环：创建、持久化、回读、归属到创建人；并预置状态/版本/软删字段，支持后续「列表、完成、取消、提醒」平滑演进。

## 关键类

| 类 | 路径 | 说明 |
|----|------|------|
| `TodoItemController` | `api/controller` | OpenAPI 入口：O01 创建、O02 详情；控制应急开关 |
| `CreateTodoItemRequest` | `api/request` | 创建请求（title/description/requestId） |
| `TodoItemService` / `TodoItemServiceImpl` | `service` / `service.impl` | 领域逻辑：校验、幂等、事务写入、详情查询 |
| `TodoRequestLogService` / `TodoRequestLogServiceImpl` | `service` / `service.impl` | 幂等键查询与登记，唯一键冲突转 false |
| `TodoItemMapper` / `TodoRequestLogMapper` | `dao/mapper` | MyBatis 数据访问 |
| `TodoItemDO` / `TodoRequestLogDO` | `dao/entity` | 数据对象 |
| `TodoItemVO` | `model/vo` | 出参视图对象 |
| `TodoStatusEnum` / `DeletedEnum` / `TodoConst` | `common/constant` | 状态、软删、长度常量 |

## 依赖关系

- 下游：`common`（上下文、错误码、异常）、MySQL（`todo_item`、`todo_request_log`）。
- 上游：无（本模块为叶子业务模块）。无跨业务模块调用，无第三方集成。

## API 接口列表

| 编号 | 方法 | 路径 | 说明 |
|------|------|------|------|
| O01 | POST | `/openapi/todo/item/create` | 新增待办事项（支持 `requestId` 幂等） |
| O02 | GET | `/openapi/todo/item/get?id={id}` | 查询本人待办详情（回读校验） |

请求头（网关注入）：`X-User-Id`（必填）、`X-Tenant-Id`（可选，缺省默认租户）、`X-Trace-Id`。

## 业务规则

| 规则 | 内容 | 失败错误码 |
|------|------|-----------|
| R01 | title trim 后非空 | TODO_001 |
| R02 | title ≤128 字符（按 code point 计） | TODO_002 |
| R03 | description ≤1024 字符，未传归一化为空串 | TODO_003 |
| R04 | requestId 为空或匹配 `^[A-Za-z0-9_-]{1,64}$` | TODO_004 |
| R05 | owner/tenant 必须来自登录态且 >0 | AUTH_001 / SYSTEM_001 |
| R06 | 同 (tenant, owner, requestId) 至多一条待办，命中返回历史结果且 `duplicated=true` | — |
| R07 | 新待办强制 `status=0, is_deleted=0, version=0`，忽略请求体同名字段 | — |
| R12/R13 | 详情查询 id 须为正整数；仅返回本人未删除待办 | TODO_007 / TODO_005 |

## 事务与并发

- `todo_item` 与 `todo_request_log` 在同一本地事务（`@Transactional(rollbackFor = Exception.class)`）内写入，失败整体回滚，不产生悬挂幂等记录。
- 并发同 `requestId`：先查后插，唯一索引兜底；`register` 冲突返回 false 时抛内部异常触发回滚，交由调用方以只读方式回读首次结果。
- 后续「完成/取消」使用 `version` 乐观锁（本期无状态流转接口）。

## 测试

| 测试类 | 覆盖 |
|--------|------|
| `TodoItemServiceImplTest` | 正常创建、服务端字段赋值、幂等命中、幂等空值跳过、title 空/超长/边界、描述超长、requestId 非法、上下文缺失、写库异常、幂等记录缺待办、并发冲突、详情查询正常/ID 非法/不存在 |
| `TodoRequestLogServiceImplTest` | 查询命中/未命中、登记成功参数校验、唯一键冲突返回 false |
