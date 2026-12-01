# 底座应用架构文档（todo-base）

> 版本：v1.0 ｜ 日期：2026/12/01 ｜ 依据系分：`.agents/20261201-底座变更_目标_帮助用户记录日常待办事项/design.md`

## 1. 系统概述

底座应用（`com.dtazziboot:todo-base`）是面向内部用户的业务底座，首个业务模块为「待办事项（todo）」，
最小闭环：**新增待办事项**（仅创建，不含列表/详情/更新/删除）。

- 技术栈：Spring Boot 3.2.5 / Java 17 / MyBatis 3.0.3 / MySQL（InnoDB + utf8mb4）
- 统一出参：`{code, msg, data}`，成功 `code="OK"`（oneapi 网关约定）
- 请求入口：`POST /api/todo/items`（W01）

## 2. 模块边界与分层

```
oneapi 网关（登录态：X-Tenant-Id / X-User-Id 请求头注入）
        │
        ▼
com.dtazziboot.base
├── TodoBaseApplication        应用入口
├── common                     应用级基础设施（跨模块复用，不依赖业务模块）
│   ├── constant               CommonConstants（CODE_OK/MSG_SUCCESS）
│   ├── model                  ApiResponse（统一出参）
│   ├── exception              ErrorCode / BizException / CommonErrorCodeEnum / GlobalExceptionHandler
│   └── web                    LoginUser / UserContextHolder / LoginStateInterceptor / WebMvcConfig
└── todo                       待办业务模块
    ├── api.controller         W01 对外 REST：TodoItemController
    ├── service                TodoService 接口 + TodoServiceImpl + dto
    ├── dao                    TodoItemMapper（接口）+ TodoItemDO（实体）
    └── constant               TodoErrorCodeEnum / TodoItemConsts
```

依赖方向：`todo → common`，`common` 不依赖任何业务模块；Web→Service→DAO 单向调用。

## 3. 请求处理链路（创建待办）

1. `LoginStateInterceptor`：解析网关注入的请求头，写入 `UserContextHolder`（ThreadLocal），
   `afterCompletion` 必清理防串号；解析失败不拒绝，由业务层兜底 TODO_004。
2. `TodoItemController`：R01/R02 基本参数校验（trim 后非空、长度上限），失败抛 TODO_001/002/003。
3. `TodoServiceImpl`：应急开关（`todo.create.enabled`，false→TODO_005）→ 登录态注入归属（R03/R04）→
   trim 规整落库（R05，描述空存 `''`）→ 维护 `gmt_create/gmt_modified` → insert。
4. 存储异常（`DataAccessException`）或影响行数 ≠1：快速失败透出 TODO_999，不自动重试（避免重复记录）。
5. `GlobalExceptionHandler`：BizException→200+模块错误码；参数绑定异常→400+COMMON_400；兜底→500。

## 4. 配置分层

| 层级 | 说明 |
| --- | --- |
| 环境变量 | `MYSQL_HOST/PORT/DATABASE/USERNAME/PASSWORD`（部署层注入，不落库到代码） |
| application.yml | 数据源连接池（hikari 20/5，获取超时 3s）、MyBatis（驼峰映射、语句超时 3s）、`todo.create.enabled`、日志级别 |
| 硬约束 | `gmt_*` 由代码维护；utf8mb4；SQL 全量 `#{}` 参数化，禁 `${}` |

## 5. 错误处理

| 错误码 | 含义 | 触发层 |
| --- | --- | --- |
| TODO_001 | 事项名称不能为空 | Controller |
| TODO_002 | 名称超 64 字符（trim 后） | Controller |
| TODO_003 | 描述超 512 字符（trim 后） | Controller |
| TODO_004 | 登录态缺失或无效 | Service |
| TODO_005 | 功能未开放（应急开关关闭） | Service |
| TODO_999 | 系统内部错误（存储失败兜底） | Service |
| COMMON_400/500 | 框架层参数绑定 / 未捕获异常 | GlobalExceptionHandler |

## 6. 安全约束

- 归属字段（tenantId/creatorId）仅从登录态注入，**不信任任何前端入参**（R03）。
- `/api/**` 全量拦截，无白名单；多租户隔离依赖 `tenant_id` 查询条件（后续查询能力演进时强制携带）。
- SQL 注入防护：MyBatis `#{}` 预编译参数化。
- 日志脱敏（系分 6.4.3.2）：日志只记记录维度 ID 与内容长度（nameLen/descLen），不落全量内容。

## 7. 测试策略

- 单测框架：JUnit 5 + Mockito + AssertJ + MockMvc（standalone）。
- `TodoServiceImplTest`（8 用例）：创建成功回填 ID、trim 语义、描述空串、同名允许（R06）、
  登录态缺失 TODO_004、存储异常 TODO_999、影响行数异常 TODO_999、开关关闭 TODO_005。
- `TodoItemControllerTest`：MockMvc 验证 W01 契约（200/OK、边界值 64/512 放行、
  各错误码映射、非法 JSON→400、业务异常透出）。
- 测试类与被测类同包、`*Test` 命名、AAA 结构，仅 mock 外部依赖（Mapper / Service）。

## 8. 演进预留

- 最小闭环仅创建；列表/详情/更新/删除沿 `TodoService` 接口与 `/api/todo/items` 资源语义演进。
- 灰度放量（按租户尾号）属网关层策略，应用内仅保留总开关 `todo.create.enabled` 可应急。
