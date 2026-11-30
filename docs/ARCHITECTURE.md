# 待办事项应用 架构说明

> 对应系分方案：`.agents/20261130-目标_帮助用户记录日常待办事项_核心功能/design.md`
> 本期范围：新增待办事项（仅创建）最小闭环。

## 1. 技术栈

| 组件 | 选型 | 说明 |
|------|------|------|
| 语言/运行时 | Java 21 | 使用 record、文本块、模式匹配等现代语法 |
| 框架 | Spring Boot 3.3.5 | Web、Validation、配置绑定 |
| 持久层 | MyBatis 3.0.3 (mybatis-spring-boot-starter) | 显式 SQL、参数化预编译 |
| 数据库 | MySQL 8.0 | 库表见 `todo-app/src/main/resources/db/schema.sql` |
| 测试 | JUnit 5 + Mockito + AssertJ | Service 层纯单元测试，不启动 Spring 容器 |
| 可观测性 | Micrometer + Spring Boot Actuator | 业务埋点走 `MeterRegistry`，应用暴露 `health` 端点 |
| 构建 | Maven 多模块 | 父 POM 统一依赖版本 |

## 2. 模块划分

```
todo-parent
├── platform-common   平台公共能力：统一返回体、错误码、登录态上下文、限流、幂等键
├── todo-audit        操作审计：通用操作留痕（biz_operate_log）
├── todo-task         待办事项：创建编排、校验、幂等、持久化、结果回显
└── todo-app          启动模块：Spring Boot 应用、配置、建表参考脚本
```

依赖方向（单向、无环）：

```
todo-task ──► todo-audit ──► platform-common
    └──────────────────────► platform-common
todo-app ──► todo-task
```

| 模块 | 职责 | 依赖 | 承载功能点 |
|------|------|------|-----------|
| todo-task | 创建编排、入参校验与规范化、幂等判定、主记录落库、结果回显 | todo-audit、platform-common | F01–F05 |
| todo-audit | 操作日志落库，按「业务类型 + 业务 ID」泛化留痕 | platform-common | F06 |
| platform-common | 登录态解析与操作人上下文、统一出参与错误码、限流与幂等键 | 无业务依赖 | F05（归属来源） |
| todo-app | 装配与启动、外部配置 | todo-task | — |

约束：`platform-common` 不反向依赖任何业务模块；`todo-audit` 不引用 `todo-task` 的领域模型（审计命令对象为通用结构）。

## 3. 分层与包结构

```
com.antdigital.todo
├── common                     # platform-common
│   ├── api                    # ApiResponse / ResultCodeEnum
│   ├── constant               # 请求头与接口前缀常量
│   ├── context                # OperatorContext / Holder / Resolver
│   ├── exception              # BusinessException
│   ├── id                     # RequestIdResolver（幂等键）
│   ├── metrics                # MetricNames / MetricTagValues（埋点名与脱敏标签）
│   ├── ratelimit              # RateLimitClient / LocalRateLimitClient
│   └── web                    # LoginContextFilter / GlobalExceptionHandler
├── audit                      # todo-audit
│   ├── constant               # 审计常量（截断长度、保留天数）
│   ├── dao/mapper             # OperateLogMapper（+ resources/mapper/*.xml）
│   ├── dao/repository         # 仓储接口与实现
│   ├── enums                  # 业务类型 / 操作类型 / 操作结果
│   ├── model/cmd|entity       # 通用命令对象、数据对象
│   └── service                # OperateLogService 与实现
└── task                       # todo-task
    ├── config                 # TodoTaskCreateProperties（开关/灰度/限流）
    ├── constant               # 长度、状态、限流键等常量
    ├── controller             # TodoTaskController
    ├── converter              # DO/VO/审计命令转换
    ├── dao/mapper             # TodoTaskMapper（+ resources/mapper/*.xml）
    ├── dao/repository         # 仓储接口与实现
    ├── model/cmd|entity|enums|vo
    └── service                # TodoTaskService、Validator、Gate、RateLimiter、IdempotentGuard
```

分层调用：Controller → Service → Repository(→ Mapper) ；跨模块调用 Service 不新开事务（`REQUIRED` 传播）。

## 4. 对外接口

| 编号 | 方法 | 路径 | 说明 |
|------|------|------|------|
| W01 | POST | `/api/todo/task/create` | 新增待办事项，本期唯一对外接口 |

请求头（网关注入、应用只读）：`X-User-Id`、`X-Tenant-Id`、`X-User-Name`、`X-Client-Ip`、`X-Trace-Id`。

请求体：

| 字段 | 必填 | 规则 |
|------|:----:|------|
| taskName | 是 | 去首尾空白后 1–128 个 Unicode 码点；纯空白或过滤后为空 → `TODO_002` |
| taskDesc | 否 | 0–1024 码点；`null`/未传按空串 |
| requestId | 否 | 匹配 `^[A-Za-z0-9_-]{8,64}$`；未传生成 32 位 UUID |

出参：`{ code, msg, data }`，`data` 含 `id`（字符串）、`taskName`、`taskDesc`、`status`、`creatorId`、`creatorName`、`tenantId`、`gmtCreate`。

## 5. 错误码

| 错误码 | HTTP | 含义 |
|--------|------|------|
| OK | 200 | 成功 |
| TODO_001 | 400 | 入参格式非法（报文不可解析、字段类型错误、幂等键格式非法） |
| TODO_002 | 400 | 事项名称为空 |
| TODO_003 | 400 | 事项名称超长 |
| TODO_004 | 400 | 事项描述超长 |
| TODO_005 | 401 | 未登录或登录态失效 |
| TODO_006 | 500 | 创建失败（数据库异常/超时） |
| TODO_007 | 500 | 审计留痕失败，业务已回滚 |
| TODO_008 | 429 | 触发创建限流 |
| TODO_009 | 503 | 创建功能维护中（开关关闭或未命中灰度） |
| AUDIT_001 | 500 | 操作日志写入失败（内部码，对外转换为 TODO_007） |

## 6. 关键设计决策

| 决策点 | 结论 |
|--------|------|
| 幂等 | 唯一索引 `uk_biz_todo_task_req(creator_id, request_id)` 保证；前置探测仅减少无效写，冲突后重查返回已有记录；重查 SQL 的查询列与该索引完全一致（不带 `tenant_id`），命中记录归属其他租户时拒绝复用并返回 `TODO_006` |
| 归属 | `creatorId`/`tenantId` 只取登录态；请求体不反序列化受控字段 |
| 事务 | 事务边界收敛在 `TodoTaskPersister#persist`（`@Transactional`，3s 超时），事务内仅「主记录 insert + 操作日志 insert」两条写语句；开关、限流、校验、幂等前置探测与对象转换均在事务外完成 |
| 内容安全 | 剔除 script/style 块、HTML 标签、`javascript:`、`on*` 属性与控制字符；名称换行转空格、描述保留换行 |
| 入参校验 | 必填由 `TodoTaskCreateCmd` 上的约束注解声明，由 `TodoTaskValidator` 编程触发并映射为 `TODO_002`；长度按 Unicode 码点计算，保留在 Validator 中（注解无法表达码点语义） |
| 审计失败 | 审计写抛出的任何运行时异常（含 `AUDIT_001`）统一转换为 `TODO_007`，避免被兜底处理器映射为 `TODO_006` 或误判为参数错误 |
| 时间口径 | `Clock`/`DateTimeFormatter` 显式绑定 `Asia/Shanghai`，不依赖部署机 JVM 默认时区 |
| 限流 | 按「租户 + 用户」60 秒 10 次；实现为可替换 `RateLimitClient`，当前落地本地滑动窗口（Redis 实现可替换接入） |
| 开关/灰度 | `todo.task.create.enabled` + `gray-mode`(`FULL`/`WHITE_LIST`) + `gray-tenants`，异常时取本地默认值 |
| 出参 id | 统一字符串，避免前端大整数精度丢失 |

## 7. 运行态约束

- `LoginContextFilter` 拦截 `/api/**`，白名单为空；`/actuator/health` 不受拦截。
- `X-Trace-Id` 写入 MDC（键 `traceId`），日志级别列输出 `[traceId=<值>]`，请求结束即清理。
- 数据库为强依赖，异常快速失败（连接/校验超时 300ms、语句超时 3s），不做写重试。
- 建表脚本不随应用自动执行，由 DBA 按变更流程执行。

## 8. 可观测性

埋点通过 `MeterRegistry` 上报，指标名与标签统一定义在 `common.metrics.MetricNames`；
用户维度一律使用 `MetricTagValues#maskIdentifier` 脱敏后的哈希值。

| 指标 | 维度 | 上报位置 | 用途 |
|------|------|----------|------|
| `todo.task.create.total` | `scene`、`tenant_id`、`user_id` | `TodoTaskController#create` 入口 | 调用量与灰度范围 |
| `todo.task.create.result` | `code` | `TodoTaskServiceImpl#createTask` 出口（成功与异常均计） | 成功率与错误分布 |
| `todo.task.create.rt` | `code` | 同上 | P99 耗时 |
| `todo.task.create.idempotent_hit` | `tenant_id` | 幂等命中分支 | 前端重复提交比例 |
| `todo.task.create.rate_limited` | `tenant_id` | 限流失败分支 | 异常刷量识别 |
| `audit.write.total` | `biz_type` | `OperateLogServiceImpl#record` | 审计链路写入量 |
| `audit.write.fail` | `biz_type` | 审计写入异常分支 | 审计失败告警（业务已回滚） |
