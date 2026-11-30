> **文档元信息**
>
> | 项目 | 内容 |
> |------|------|
> | 文档版本 | v1.0 |
> | 作者 | AiWork（系分自动生成） |
> | 创建日期 | 2026-11-30 |
> | 需求来源 | 任务 DEV-d885ee0d-78e2-11f1-8f3f-75954cb1c56f；需求描述：目标：帮助用户记录日常待办事项；核心功能：新增待办事项；任务信息：事项名称和描述；目标用户：内部用户；最小闭环：仅创建 |
> | 设计范围 | 新增待办事项（仅创建），全量模式 |
> | 评审状态 | 待评审 |

# 待办事项（新增待办）系分设计

## 1. 需求与范围

### 1.1 背景与目标

内部用户在日常工作中需要临时记录「待办事项」，当前没有系统承载，事项散落在聊天记录、便签中，容易遗漏且无法追溯。本期建设待办事项能力的**最小可用闭环**：用户录入一条待办的**事项名称**与**描述**，系统完成校验、归属识别与持久化，并回显创建结果。

目标：

| 序号 | 目标 | 可度量结果 |
|------|------|-----------|
| G1 | 内部用户可在系统内创建一条待办事项 | 创建接口成功率 ≥ 99.9%（不含参数错误） |
| G2 | 待办事项可持久化并可追溯到创建人 | 每条记录含创建人、租户、创建时间 |
| G3 | 创建过程可重复提交而不产生重复数据 | 同一 `requestId` 重复提交返回同一记录 |

### 1.2 核心功能

| 功能 | 说明 |
|------|------|
| 新增待办事项 | 提交事项名称 + 事项描述，创建一条待办记录，初始状态为「待处理」 |
| 入参校验 | 事项名称必填且限长；事项描述选填且限长；非法字符与控制字符过滤 |
| 创建结果回显 | 创建成功后返回记录标识、名称、描述、状态、创建人、创建时间 |
| 重复提交幂等 | 同一用户同一请求标识重复提交，返回首次创建结果，不产生重复记录 |
| 操作人识别与数据归属 | 创建人、租户取自登录态，不接受请求体传入，防止越权伪造 |
| 操作审计留痕 | 每次创建写入一条操作日志，便于变更追溯 |

### 1.3 约束与非功能要求

| 类别 | 约束/指标 | 来源 |
|------|-----------|------|
| 用户范围 | 仅内部用户，必须处于登录态；不面向外部第三方开放 | 需求「目标用户：内部用户」 |
| 功能范围 | 仅创建，不提供查询、编辑、删除、状态流转 | 需求「最小闭环：仅创建」 |
| 接口形态 | oneapi（`/api` 前缀）RESTful；本期不开放 OpenAPI | 假设 A05 |
| 性能 | 创建接口 P99 ≤ 200ms，单实例 ≥ 200 QPS | 假设 A07 |
| 可用性 | 月度可用性 ≥ 99.9%，无单点 | 假设 A07 |
| 数据规模 | 按 2000 内部用户 × 10 条/日估算，年增约 730 万行，需在 500 万行前规划归档或分表 | 假设 A08 |
| 安全 | 水平权限按登录态归属；事项内容做脚本注入过滤；日志不打印全文 | 第 6.4 节 |
| 合规 | 操作留痕保留 ≥ 180 天 | 假设 A03 |
| 兼容性 | 本期为纯新增表与新增接口，不改动任何存量表/接口 | 仓库勘察结论 |

### 1.4 排除范围

| 排除项 | 原因 |
|--------|------|
| 待办列表查询、条件检索、分页 | 需求限定「仅创建」 |
| 待办详情查询接口 | 创建响应已回显完整记录，本期无需独立查询 |
| 待办编辑、删除（含逻辑删除） | 需求限定「仅创建」 |
| 状态流转（标记完成 / 取消 / 重新打开） | 需求限定「仅创建」；`status` 字段仅预留 |
| 提醒、通知、到期时间、优先级、标签、附件 | 需求未提及 |
| 待办指派、协作、共享、@提醒 | 需求未提及，内部用户个人记录场景 |
| 批量导入 / 导出 / 批量创建 | 需求为单条创建 |
| OpenAPI 对外开放接口 | 需求仅面向内部用户 |
| 移动端独立应用 | 需求未提及，Web 控制台覆盖 |
| 数据看板与统计报表 | 需求未提及 |

### 1.5 需求功能清单与优先级

| 编号 | 功能点 | 优先级 | PRD 原始描述/章节 | 备注 |
|------|--------|--------|-------------------|------|
| F01 | 新增待办事项 | P0 | 「核心功能：新增待办事项。任务信息：事项名称和描述。」 | 单条同步创建，落库并返回记录 |
| F02 | 创建入参校验 | P0 | 「任务信息：事项名称和描述」 | 名称必填 1–128 字符；描述选填 0–1024 字符；校验失败不落库 |
| F03 | 创建结果回显 | P0 | 「最小闭环：仅创建」 | 创建接口响应返回完整记录，形成闭环 |
| F04 | 重复提交幂等 | P1 | 「目标用户：内部用户」 | 内部系统存在重复点击/网络重试场景（假设 A02） |
| F05 | 操作人身份识别与数据归属 | P0 | 「目标用户：内部用户」 | 创建人/租户取自登录态，拒绝请求体伪造 |
| F06 | 创建操作审计留痕 | P1 | 内部系统变更可追溯要求 | 假设 A03；保留 ≥ 180 天 |

### 1.6 假设与待确认项

| 编号 | 假设/待确认内容 | 当前假设 | 确认状态 |
|------|-----------------|----------|----------|
| A01 | 事项名称是否允许重名 | 允许重名，名称不设唯一约束（待办是个人记录，同名合理） | 待确认 |
| A02 | 是否需要幂等 | 需要；幂等键由客户端可选传入 `requestId`，缺省由服务端生成 UUID | 待确认 |
| A03 | 审计留痕要求 | 需留痕，保留 ≥ 180 天，仅记录创建动作 | 待确认 |
| A04 | 垂直权限 | 所有已登录内部用户均可创建，不做角色限制；不提供管理端代建 | 待确认 |
| A05 | 是否对外提供 OpenAPI | 本期不提供；如后续需要系统间集成，按 OpenAPI 规范另立变更 | 待确认 |
| A06 | 事项描述是否可为空 | 可为空；为空时按空串落库，接口出参返回空串 | 待确认 |
| A07 | 非功能指标基线 | P99 ≤ 200ms、200 QPS、可用性 99.9%（单实例基准 100 QPS） | 待确认 |
| A08 | 数据规模与保留 | 内部用户约 2000 人，人均 10 条/日；数据永久保留，超 500 万行评估归档 | 待确认 |
| A09 | 登录体系 | 复用公司统一登录（办公网 BUC / 公网 IAM），应用不自建账密登录 | 待确认 |
| A10 | 是否支持富文本 / 附件 | 不支持，纯文本；不做 Markdown 渲染 | 待确认 |
| A11 | 时区 | 统一按东八区展示，库内 `datetime` 存本地时间 | 待确认 |
| A12 | 是否需要租户隔离 | 需要，落库携带 `tenant_id`，默认单租户 | 待确认 |

## 2. 架构与模块

### 2.1 功能架构

```mermaid
graph TB
    subgraph todoApp[待办事项应用 todo-app]
        subgraph interactionLayer[交互层]
            WebConsole[Web控制台 oneapi]
            OpenAPIGateway[OpenAPI网关 本期未启用]
        end

        subgraph coreServiceLayer[核心服务层]
            subgraph todoTaskModule[待办事项模块 todo-task]
                FuncCreate[F01 新增待办事项]
                FuncValidate[F02 创建入参校验]
                FuncEcho[F03 创建结果回显]
                FuncIdem[F04 重复提交幂等]
            end

            subgraph todoAuditModule[操作审计模块 todo-audit]
                FuncAudit[F06 创建操作审计留痕]
            end

            subgraph platformCommonModule[平台公共模块 platform-common]
                FuncIdentity[F05 操作人身份识别与归属]
                FuncCommon[统一返回体 错误码 限流组件]
            end
        end

        subgraph dataAccessLayer[数据访问层]
            TodoRepo[待办事项仓储]
            AuditRepo[操作日志仓储]
        end
    end

    WebConsole -->|POST /api/todo/task/create| FuncCreate
    OpenAPIGateway -.->|本期未开放| FuncCreate
    FuncCreate --> FuncValidate
    FuncValidate --> FuncIdem
    FuncIdem --> FuncEcho
    FuncCreate --> FuncAudit
    FuncCreate --> FuncIdentity
    FuncValidate --> FuncCommon
    FuncIdentity --> FuncCommon
    FuncCreate --> TodoRepo
    FuncAudit --> AuditRepo
```

- **交互层**：仅 Web 控制台（内部用户浏览器）通过 oneapi 调用；OpenAPI 网关本期不开放，图中以虚线标注。交互层只做协议接入与登录态透传，不含业务规则。
- **核心服务层**：
  - `todo-task`：待办事项聚合的唯一写入入口，负责创建编排、入参校验、幂等控制与结果回显装配。
  - `todo-audit`：通用操作留痕能力，本期仅服务待办的创建动作，接口按「业务类型 + 业务 ID」泛化设计，后续其他模块可直接复用。
  - `platform-common`：跨切面能力，包括登录态解析与操作人上下文、统一返回体与错误码、限流与幂等基础组件。不承载业务语义。
- **数据访问层**：两个仓储分别对应 `biz_todo_task`、`biz_operate_log`，仓储之间不互相调用。

**模块清单**

| 模块 | 职责 | 依赖 | 承载功能点 |
|------|------|------|-----------|
| todo-task | 待办事项创建编排、参数校验、幂等判定、结果回显装配 | todo-audit、platform-common、MySQL | F01、F02、F03、F04 |
| todo-audit | 操作日志落库，提供通用留痕能力 | platform-common、MySQL | F06 |
| platform-common | 登录态解析与操作人上下文、统一响应与错误码、限流/幂等基础组件 | 统一登录网关（只读解析） | F05 |

依赖方向：`todo-task → todo-audit → platform-common`，`todo-task → platform-common`。**无循环依赖**（platform-common 不反向依赖任何业务模块，审计模块不回调待办模块）。

> 说明：本期业务功能点（F01–F04）集中于单一聚合根 `todo-task`，是因为「仅创建」用例本身只有一个聚合；模块划分以内聚职责为准而非功能点数量均衡，身份、审计、公共组件已按跨切面职责拆出，不存在职责混杂。

### 2.2 应用集成架构

```mermaid
flowchart TB
    user[内部用户浏览器]

    subgraph app[待办事项应用 todo-app]
        WebConsole[Web控制台 oneapi]
        CoreServices[核心服务层 todo-task / todo-audit / platform-common]
    end

    subgraph middleware[中间件服务]
        DB[(MySQL 8.0 主从)]
        Cache[(Redis 7 集群)]
        Config[配置中心]
        LogSink[日志采集 与 监控]
    end

    subgraph extDependency[外部依赖]
        AuthGateway[统一认证网关 BUC IAM]
    end

    user -->|HTTPS oneapi| WebConsole
    WebConsole -->|JVM 本地调用| CoreServices
    CoreServices -->|JDBC| DB
    CoreServices -->|RESP 可选幂等加速| Cache
    CoreServices -->|订阅开关| Config
    CoreServices -->|日志 指标| LogSink
    AuthGateway -->|网关注入登录态 Header| WebConsole
```

**集成关系说明：**

| 调用方 | 被调用方 | 协议 | 接口类型 | 说明 |
|--------|----------|------|----------|------|
| 内部用户浏览器 | 应用 Web 控制台 | HTTPS | oneapi REST | 唯一用户入口，仅创建接口 |
| Web 控制台 | 核心服务层 | JVM | 内部方法调用 | 同进程分层调用 |
| 核心服务层 | MySQL | JDBC | SQL | 待办记录与操作日志读写，唯一强依赖 |
| 核心服务层 | Redis | RESP | KV | **可选**：幂等前置加速、限流计数；不可用时降级为仅数据库幂等 |
| 核心服务层 | 配置中心 | HTTP 长轮询 | 配置订阅 | 功能开关、灰度白名单、限流阈值 |
| 核心服务层 | 日志采集/监控 | 本地文件 + Agent | 日志/指标 | 埋点与审计无关的运行日志 |
| 统一认证网关 | Web 控制台 | HTTPS 反向代理 | 登录态注入 | 网关校验登录态并注入用户/租户标识，应用侧只解析不回调，认证网关不可用时请求不进入应用 |

**下游异常降级说明**：MySQL 为强依赖，异常时创建接口快速失败（返回 `TODO_006`，超时 300ms，不重试写）；Redis、配置中心为弱依赖，异常时分别降级为「纯数据库幂等」与「取本地兜底默认值（开关默认关闭灰度、阈值取本地默认）」，不影响创建主流程。

### 2.3 部署架构

```mermaid
graph TB
    subgraph lbLayer[负载均衡层]
        LB[Nginx SLB 双活]
    end

    subgraph appLayer[应用层]
        InstanceA[应用实例 A 可用区1]
        InstanceB[应用实例 B 可用区2]
    end

    subgraph dataLayer[数据层]
        DBMaster[(MySQL 主库 可用区1)]
        DBSlave[(MySQL 从库 可用区2)]
        RedisCluster[(Redis 集群 3主3从)]
    end

    subgraph supportLayer[支撑层]
        ConfigCenter[配置中心 集群]
        Monitor[监控与日志平台]
    end

    Client[内部用户] --> LB
    LB --> InstanceA
    LB --> InstanceB
    InstanceA --> DBMaster
    InstanceB --> DBMaster
    DBMaster -.->|半同步复制| DBSlave
    InstanceA --> RedisCluster
    InstanceB --> RedisCluster
    InstanceA -.->|订阅| ConfigCenter
    InstanceB -.->|订阅| ConfigCenter
    InstanceA --> Monitor
    InstanceB --> Monitor
```

**部署说明：**

- **负载均衡层**：Nginx / SLB 双活部署，会话无状态，不绑定粘性会话。
- **应用层**：容器化部署，最小 2 副本、跨可用区分布，滚动发布（先起后停），单副本故障不影响服务；实例无状态，可水平扩容。
- **数据层**：MySQL 主从（主库写入、从库读），开启半同步复制，主库故障由 DBA 侧 HA 切换；Redis 3 主 3 从集群，仅承载可选加速能力，故障时应用降级不阻断。
- **支撑层**：配置中心与监控平台均为集群部署，属共享基础设施。
- **单点结论**：应用层、接入层、数据层均无单点；Redis 与配置中心虽为弱依赖，仍按集群部署以避免降级路径上的二次故障。

## 3. 数据模型与存储

### 3.1 实体清单

| 实体名称 | 实体说明 | 所属模块 | 与其他实体的关系 |
|----------|----------|----------|-----------------|
| 待办事项 TodoTask | 内部用户创建的一条待办记录，含名称、描述、状态、创建人、租户 | todo-task | 一条待办对应零到多条操作日志（一对多）；与操作日志通过业务类型 + 业务 ID 逻辑关联 |
| 操作日志 OperateLog | 一次业务操作的留痕记录，含业务类型、业务 ID、操作类型、操作人、结果 | todo-audit | 多条操作日志归属一条待办（多对一）；逻辑关联，不建外键 |
| 操作人上下文 OperatorContext | 从登录态解析出的操作人身份（用户 ID、用户名、租户 ID），请求级内存对象 | platform-common | 非持久化，作为待办与操作日志的创建人来源 |

### 3.2 实体关系图

```mermaid
erDiagram
    TODO_TASK ||--o{ OPERATE_LOG : "创建动作留痕 逻辑关联 无外键"
```

**模型说明：**

- **逻辑关联而非物理外键**：遵循 `references/db.md`「禁止使用外键」规范，`biz_operate_log` 通过 `biz_type='TODO_TASK'` + `biz_id = biz_todo_task.id` 建立逻辑关联；删除隔离由应用层保证（本期无删除操作）。
- **操作人冗余**：待办与日志均冗余 `creator_id` / `operator_id` 与名称，避免联表查询与跨模块强耦合；名称属低频变更字段，冗余一致性风险可接受。
- **租户隔离**：两张表均含 `tenant_id`，为后续多租户隔离的强制过滤字段；本期单租户，默认值由登录态注入。
- **无缓存实体**：待办为单次写入、无高频读，本期不设计缓存；Redis 仅用于可选的幂等键与限流计数，数据形态为 `SETNX` 短生命周期字符串键（TTL 与幂等窗口一致）。
- **无消息队列**：审计与主记录在同一本地事务内写入，不引入 MQ，避免异步丢失导致的追溯缺口；本期无跨服务异步场景。
- **枚举不落库为枚举类型**：`status` 用 `tinyint` 数值码、`biz_type` / `operate_type` 用 `varchar` 字符串码，规避 `references/db.md`「禁止使用 enum 类型」。

**范式检查：**

- `biz_todo_task` 满足第三范式：非主属性均完全依赖于主键 `id`，无传递依赖；`creator_id` 与 `creator_name` 之间虽存在函数依赖，但 `creator_name` 为刻意的反范式冗余（避免创建时回查用户中心，且姓名属低频变更字段），该冗余不影响写入一致性（创建时一次性写入快照）。
- `biz_operate_log` 满足第二范式（单一自增主键，不存在部分依赖）；`detail` 以 JSON 文本存放操作摘要，形式上属第一范式的降级（同一列内含多值结构），**不提升的原因**：审计摘要的字段形态随业务类型变化，若展开为列会产生大量稀疏列并迫使每次新增业务类型都改表，违反「已上线表避免频繁变更」的稳定性要求；该字段仅用于追溯阅读，不参与条件查询与统计，因此不接受为查询性能而做的列拆分。
- 为查询效率而保留的冗余仅限于 `operator_name`（日志展示不需要回查用户中心），无多值列、无重复组，整体不违反第一范式。

### 3.3 数据迁移与初始化

| 项目 | 说明 |
|------|------|
| 表结构变更 | 仅**新增** 2 张表（`biz_todo_task`、`biz_operate_log`），不改动任何存量表，因此不存在存量字段/索引迁移 |
| 存量数据迁移 | 本项不适用，原因：为新功能，历史无待办数据来源，无需搬运 |
| 初始化数据 | 无字典表、无配置表，状态与操作类型以代码枚举表达，**无初始化数据脚本需求** |
| 建表执行方式 | 由 DBA 按变更流程在预发/生产执行建表（含 `pk_`/`uk_`/`idx_` 索引），应用发布不自动建表 |
| 主题/开关初始化 | 发布前在配置中心预置 `todo.task.create.enabled=true`、`todo.task.create.gray-mode=WHITE_LIST`（首发灰度）、`todo.task.create.rate-limit=10` |
| 回滚数据影响 | 旧版本应用不访问新表，回滚发布包无需删表；已写入数据保留，后续版本可直接复用 |
| 数据订正 | 若需订正，按主键定向更新并先导出备份，走 DBA 变更流程；禁止全表更新 |

## 4. 接口设计

### 4.1 oneapi（Web 控制台接口）

| 编号 | 接口名称 | 方法 | 路径 | 模块 |
|------|----------|------|------|------|
| W01 | 新增待办事项 | POST | `/api/todo/task/create` | todo-task |

> 本期面向内部用户仅开放 1 个 oneapi 接口；列表、详情、编辑、删除、状态流转接口均在排除范围内（见 1.4），新增时需另立变更。

### 4.2 OpenAPI（对外接口）

| 编号 | 接口名称 | 方法 | 路径 | 模块 |
|------|----------|------|------|------|
| — | 本项不适用 | — | — | — |

本项不适用，原因：需求目标用户为内部用户，无外部系统集成诉求（假设 A05）；后续如需系统间集成，按 OpenAPI 规范（`/openapi` 前缀 + 应用 AK/SK 签名）另立变更。

### 4.3 内部接口（Service 层）

| 编号 | 接口名称 | 类 | 方法签名 |
|------|----------|------|----------|
| S01 | 创建待办事项（编排入口） | `TodoTaskService` | `TodoTaskVO createTask(TodoTaskCreateCmd cmd, OperatorContext operator)` |
| S02 | 创建入参校验 | `TodoTaskValidator` | `void validate(TodoTaskCreateCmd cmd)` |
| S03 | 幂等前置探测 | `TodoTaskIdempotentGuard` | `Optional<TodoTaskVO> findReplay(String tenantId, String creatorId, String requestId)` |
| S04 | 待办记录持久化 | `TodoTaskRepository` | `Long insert(TodoTaskDO task)` / `TodoTaskDO selectByRequestId(String tenantId, String creatorId, String requestId)` |
| S05 | 操作日志留痕 | `OperateLogService` | `void record(OperateLogCmd cmd)` |
| S06 | 解析当前操作人 | `OperatorContextResolver` | `OperatorContext current()` |
| S07 | 请求标识解析与兜底生成 | `RequestIdResolver` | `String resolve(String requestIdFromBody)` |

### 4.4 集成接口（Integration 层）

| 编号 | 接口名称 | 类 | 方法签名 | 说明 |
|------|----------|------|----------|------|
| I01 | 登录态信息解析 | `GatewayIdentityParser` | `OperatorContext parse(Map<String, String> headers)` | 解析统一认证网关反向代理注入的用户/租户 Header，本地解析不发起远程调用；Header 缺失即视为未登录 |
| I02 | 功能开关与灰度读取 | `ConfigClient` | `boolean getBoolean(String key, boolean defaultValue)` / `List<String> getList(String key)` | 读取 Spring Cloud / 配置中心配置，本地缓存 + 变更订阅；配置中心不可用时取本地默认值 |
| I03 | 分布式限流计数 | `RateLimitClient` | `boolean tryAcquire(String key, int limit, int windowSeconds)` | 基于 Redis 的滑动窗口计数；Redis 不可用时降级为本地单机限流 |

> 除上述三项外无其他外部系统集成（本项不适用：无第三方业务系统对接）。

## 5. 功能模块设计

本章先给出全局约定与错误码（5.0），再按「待办事项 → 操作审计 → 平台公共能力」的调用顺序展开模块设计（5.1–5.3），最后给出跨模块调用链（5.4）。所有表结构、接口定义、业务规则、异常场景与状态机均在本章给出可实施细节。

### 5.0 全局约定与错误码

以下约定对本期所有模块生效，模块设计不再重复说明。

**统一出参结构**

| 字段 | 类型 | 说明 |
|------|------|------|
| code | String | 结果码。成功固定为 `OK`；业务/系统异常为错误码，格式 `{MODULE}_{SEQ}` |
| msg | String | 面向用户的中文提示；成功固定为 `SUCCESS` |
| data | Object | 业务数据；失败时为 `null` |

**HTTP 状态码与结果码映射**

| 场景 | HTTP 状态码 | code |
|------|-------------|------|
| 成功 | 200 | `OK` |
| 入参非法 | 400 | `TODO_001` ~ `TODO_004` |
| 未登录 / 登录态失效 | 401 | `TODO_005` |
| 触发限流 | 429 | `TODO_008` |
| 系统或强依赖异常 | 500 | `TODO_006`、`TODO_007` |
| 功能开关关闭（维护态） | 503 | `TODO_009` |

**其他全局约定**

| 约定项 | 内容 |
|--------|------|
| 错误码格式 | `{MODULE}_{SEQ}`，模块码大写、序号三位递增；本期模块码为 `TODO`（待办事项）、`AUDIT`（操作审计） |
| 时间格式 | 出参统一 `yyyy-MM-dd HH:mm:ss`，东八区；库内 `datetime` 存本地时间 |
| 主键出参 | `id` 以 **String** 返回，避免前端 JavaScript 大整数精度丢失 |
| 链路追踪 | 请求头 `X-Trace-Id` 透传，缺失由网关生成；响应头回传同一 `X-Trace-Id` |
| 幂等键 | 客户端可选传 `requestId`；缺失由服务端生成，落库唯一，不做客户端强制 |
| 分页 | 本期无分页接口（不适用） |
| 鉴权 | 所有 `/api/**` 接口默认要求登录态，白名单为空 |
| 命名 | 表名、字段名遵循 `references/db.md`：小写 + 下划线、主键 `pk_`、唯一索引 `uk_`、普通索引 `idx_`、布尔字段 `is_` 前缀 |

**全局错误码清单**

| 错误码 | HTTP | 说明 | 用户提示 | 产生模块 |
|--------|------|------|----------|----------|
| `OK` | 200 | 成功 | SUCCESS | 全局 |
| `TODO_001` | 400 | 入参格式非法（缺字段类型错误、`requestId` 格式非法、报文解析失败） | 请求参数有误，请检查后重试 | todo-task |
| `TODO_002` | 400 | 事项名称为空（含纯空白） | 请填写事项名称 | todo-task |
| `TODO_003` | 400 | 事项名称超过 128 字符 | 事项名称不能超过 128 个字符 | todo-task |
| `TODO_004` | 400 | 事项描述超过 1024 字符 | 事项描述不能超过 1024 个字符 | todo-task |
| `TODO_005` | 401 | 未登录或登录态失效 | 登录已失效，请重新登录 | platform-common |
| `TODO_006` | 500 | 创建失败（数据库不可用、超时、写入异常） | 创建失败，请稍后重试 | todo-task |
| `TODO_007` | 500 | 审计留痕失败，业务已回滚 | 创建失败，请稍后重试 | todo-task |
| `TODO_008` | 429 | 触发创建限流 | 操作过于频繁，请稍后再试 | platform-common |
| `TODO_009` | 503 | 创建功能开关关闭（维护态 / 未进入灰度） | 功能维护中，暂停创建 | platform-common |
| `AUDIT_001` | 500 | 操作日志写入失败（内部码，对外统一转换为 `TODO_007`） | 创建失败，请稍后重试 | todo-audit |

**模块与错误码映射**

| 模块 | 错误码前缀 | 本期占用 |
|------|-----------|----------|
| todo-task | `TODO` | 001–004、006–007 |
| todo-audit | `AUDIT` | 001 |
| platform-common | `TODO` | 005、008、009 |

### 5.1 待办事项模块（todo-task）

模块职责：承接内部用户的「新增待办事项」请求，完成登录态归属绑定、入参校验、幂等判定、持久化编排与结果回显，并在同一事务内触发审计留痕。

#### 5.1.1 表结构设计

##### 5.1.1.1 biz_todo_task（待办事项表）

| 字段名 | 数据类型 | 约束 | 默认值 | 说明 |
|--------|----------|------|--------|------|
| id | bigint unsigned | PK, 自增 | — | 系统自增主键，对外以字符串返回 |
| task_name | varchar(128) | NOT NULL | '' | 事项名称，去除首尾空白后落库，1–128 字符 |
| task_desc | varchar(1024) | NOT NULL | '' | 事项描述，纯文本；未填写时为空串 |
| status | tinyint | NOT NULL | 0 | 待办状态，见 5.1.1.2；本期只写入 0 |
| creator_id | varchar(64) | NOT NULL | '' | 创建人用户 ID，取自登录态 |
| creator_name | varchar(64) | NOT NULL | '' | 创建人显示名，冗余存储，取自登录态 |
| tenant_id | varchar(64) | NOT NULL | '' | 租户 ID，取自登录态；本期单租户 |
| request_id | varchar(64) | NOT NULL | '' | 请求幂等标识；客户端传入或服务端生成，落库唯一 |
| is_deleted | tinyint | NOT NULL | 0 | 逻辑删除标记：0 未删除、1 已删除；本期无删除操作 |
| gmt_create | datetime | NOT NULL | CURRENT_TIMESTAMP | 创建时间，由应用层维护 |
| gmt_modified | datetime | NOT NULL | CURRENT_TIMESTAMP | 修改时间，由应用层维护（本期创建后不再变更） |

- 表字符集：utf8mb4（事项名称/描述可能含 emoji 四字节字符），与库字符集一致。
- 存储引擎：InnoDB，事务隔离级别 Read Committed，不显式指定引擎。
- 单行长度：最长 `128×4 + 1024×4 + 64×4×3` 约 5.4KB，远低于行长度上限。

**索引：**

| 索引名 | 类型 | 字段 | 用途 |
|--------|------|------|------|
| `pk_biz_todo_task` | 主键 | id | 主键查询 |
| `uk_biz_todo_task_req` | 唯一索引 | creator_id, request_id | 幂等落库约束：同一创建人同一请求标识仅一条；由数据库保证并发下不重复 |

> 索引说明：本期仅有创建写入与按幂等键的单条查询，故只建主键与幂等唯一键；「按创建人 + 时间」的列表索引随列表查询功能一并评估新增（至少 500 万行前完成归档策略评估，见 6.3）。

##### 5.1.1.2 枚举与常量定义

| 枚举名称 | 取值 | 含义 | 关联字段 |
|----------|------|------|----------|
| TodoTaskStatusEnum | 0 | PENDING 待处理（本期唯一可达状态） | biz_todo_task.status |
| TodoTaskStatusEnum | 1 | DONE 已完成（本期不可达，预留） | biz_todo_task.status |
| TodoTaskStatusEnum | 2 | CANCELED 已取消（本期不可达，预留） | biz_todo_task.status |
| OperateBizTypeEnum※ | TODO_TASK | 待办事项业务类型 | biz_operate_log.biz_type |
| OperateTypeEnum※ | CREATE | 创建动作 | biz_operate_log.operate_type |
| OperateResultEnum※ | 1 | 成功 | biz_operate_log.operate_result |
| OperateResultEnum※ | 0 | 失败 | biz_operate_log.operate_result |

> ※ 标记的枚举归属审计模块（todo-audit），定义见 5.2.1.2；此处仅为调用方引用，**取值以 5.2.1.2 为唯一来源**，两处不得出现取值差异。

| 常量名称 | 取值 | 说明 |
|----------|------|------|
| TASK_NAME_MAX_LENGTH | 128 | 事项名称最大字符数（按 Unicode 码点计，非字节） |
| TASK_DESC_MAX_LENGTH | 1024 | 事项描述最大字符数 |
| REQUEST_ID_MAX_LENGTH | 64 | 请求幂等标识最大长度 |
| REQUEST_ID_PATTERN | `^[A-Za-z0-9_-]{8,64}$` | 客户端传入 `requestId` 的合法格式 |
| DEFAULT_TASK_STATUS | 0 | 创建时初始状态 |
| CREATE_RATE_LIMIT | 10 次 / 60 秒 / 创建人 | 单用户创建限流阈值（配置项可调） |
| SWITCH_TASK_CREATE | `todo.task.create.enabled` | 创建功能总开关，默认 `true` |
| GRAY_TENANT_LIST | `todo.task.create.gray-tenants` | 灰度租户白名单，默认空；仅 `gray-mode=WHITE_LIST` 时生效 |
| GRAY_MODE | `todo.task.create.gray-mode` | 灰度模式：`FULL` 全量开放（默认）/ `WHITE_LIST` 仅白名单租户；首发置 `WHITE_LIST` |

#### 5.1.2 接口详细设计

##### W01 新增待办事项

- **URI**: POST `/api/todo/task/create`
- **描述**: 内部用户创建一条待办事项。服务端从登录态绑定创建人与租户，校验事项名称与描述后落库，并在同一事务内写入操作日志；幂等命中时返回首次创建结果。
- **入参**（JSON Body）:

| 参数名称 | 类型 | 是否必填 | 描述 |
|----------|------|----------|------|
| taskName | String | 是 | 事项名称。去首尾空白后长度 1–128 字符；不允许仅空白 |
| taskDesc | String | 否 | 事项描述。纯文本，长度 0–1024 字符；`null` 或未传按空串处理 |
| requestId | String | 否 | 请求幂等标识。传入时须匹配 `^[A-Za-z0-9_-]{8,64}$`；未传由服务端生成 UUID（去连字符，32 位） |

- **出参**（`data` 字段内容）:

| 参数名称 | 类型 | 描述 |
|----------|------|------|
| code | String | 结果码，成功为 `OK` |
| msg | String | 提示信息，成功为 `SUCCESS` |
| data.id | String | 待办记录 ID（字符串形式，避免前端精度丢失） |
| data.taskName | String | 事项名称（落库后的规范化结果） |
| data.taskDesc | String | 事项描述（未填写时为空串） |
| data.status | Integer | 状态码，创建后固定为 0（待处理） |
| data.creatorId | String | 创建人用户 ID |
| data.creatorName | String | 创建人显示名 |
| data.tenantId | String | 租户 ID |
| data.gmtCreate | String | 创建时间，格式 `yyyy-MM-dd HH:mm:ss` |

- **错误码**:

| 错误码 | 说明 |
|--------|------|
| `TODO_001` | 入参格式非法（类型错误、`requestId` 格式非法、报文不可解析） |
| `TODO_002` | 事项名称为空 |
| `TODO_003` | 事项名称超过 128 字符 |
| `TODO_004` | 事项描述超过 1024 字符 |
| `TODO_005` | 未登录或登录态失效 |
| `TODO_006` | 创建失败（数据库异常/超时） |
| `TODO_007` | 审计留痕失败，操作已回滚 |
| `TODO_008` | 触发限流 |
| `TODO_009` | 创建功能处于维护态（开关关闭或未命中灰度） |

- **业务规则**: 详见 5.1.3.1 的 R01–R14；其中 R01/R02/R03/R05 为接口层可见的入参规则，R06 为幂等规则，R12 为限流规则。

- **请求示例**:

```json
{
  "taskName": "整理季度预算初稿",
  "taskDesc": "汇总三个业务线的费用明细，周四前发给财务接口人",
  "requestId": "9f2c1b7a4e6d4d0f9a3c5e7b1d2f4a68"
}
```

- **响应示例**（成功）:

```json
{
  "code": "OK",
  "msg": "SUCCESS",
  "data": {
    "id": "1024",
    "taskName": "整理季度预算初稿",
    "taskDesc": "汇总三个业务线的费用明细，周四前发给财务接口人",
    "status": 0,
    "creatorId": "U10086",
    "creatorName": "张三",
    "tenantId": "T0001",
    "gmtCreate": "2026-11-30 10:21:35"
  }
}
```

- **响应示例**（事项名称为空）:

```json
{
  "code": "TODO_002",
  "msg": "请填写事项名称",
  "data": null
}
```

#### 5.1.3 子功能详细设计

##### 5.1.3.1 新增待办事项（F01 / F02 / F03 / F04 / F05）

- 处理时序图

```mermaid
sequenceDiagram
    participant U as 内部用户
    participant GW as 统一认证网关
    participant Ctrl as TodoTaskController
    participant Res as OperatorContextResolver
    participant Svc as TodoTaskService
    participant Val as TodoTaskValidator
    participant Idem as TodoTaskIdempotentGuard
    participant Repo as TodoTaskRepository
    participant Audit as OperateLogService
    participant DB as MySQL

    U->>GW: POST /api/todo/task/create
    GW->>GW: 校验登录态并注入 用户ID 租户ID 用户名
    GW->>+Ctrl: 转发请求 附带登录态请求头
    Ctrl->>Ctrl: 报文解析与基础类型校验
    Ctrl->>+Res: current()
    Res-->>-Ctrl: OperatorContext
    Ctrl->>+Svc: createTask(cmd, operator)
    Svc->>Svc: 开关与灰度判定 R13
    Svc->>Svc: requestId 兜底生成 R05
    Svc->>+Val: validate(cmd)
    Val-->>-Svc: 校验通过
    Svc->>+Idem: findReplay(tenantId, creatorId, requestId)
    Idem-->>-Svc: 命中则直接返回已有记录 R06
    Svc->>Svc: 组装待办实体 状态置 0 R07
    Svc->>+Repo: insert(task)
    Repo->>+DB: INSERT biz_todo_task
    DB-->>-Repo: 自增主键
    Note over Repo,DB: 唯一键冲突时按幂等键重查并返回已有记录
    Repo-->>-Svc: id
    Svc->>+Audit: record(创建操作日志)
    Audit->>+DB: INSERT biz_operate_log 同本地事务
    DB-->>-Audit: 写入成功
    Audit-->>-Svc: 成功
    Svc-->>-Ctrl: TodoTaskVO
    Ctrl-->>-U: HTTP 200 code=OK 完整记录
```

**业务规则：**

| 规则编号 | 规则描述 | 校验时机 | 不满足时的处理 |
|----------|----------|----------|--------------|
| R01 | 必须存在有效登录态（网关注入的用户 ID、租户 ID 非空）；创建人与租户一律取登录态，忽略请求体中任何创建人字段 | 请求进入业务层前 | 返回 `TODO_005`（401），提示「登录已失效，请重新登录」 |
| R02 | 事项名称必填：`taskName` 去首尾空白（含全角空格、换行、制表符）后长度须为 1–128 个 Unicode 码点 | 创建时 | 空 → `TODO_002`；超长 → `TODO_003` |
| R03 | 事项描述选填：`taskDesc` 为 `null`/未传/纯空白时按空串处理；非空时长度 0–1024 个 Unicode 码点 | 创建时 | 超长 → `TODO_004` |
| R04 | 内容安全：事项名称与描述剔除 HTML 标签、`javascript:` 协议串、`on*` 事件属性残留与控制字符（除换行与制表符）；不做富文本解析 | 创建时（落库前） | 过滤后落库，不报错；过滤后名称为空则按 R02 处理 |
| R05 | 幂等标识：`requestId` 未传或为空时由服务端生成 32 位 UUID（去连字符）；传入时须匹配 `^[A-Za-z0-9_-]{8,64}$` | 创建时 | 格式非法 → `TODO_001` |
| R06 | 幂等重放：同一 `creator_id` + `request_id` 已存在记录时，不重复落库，直接返回已有记录（`code=OK`，返回体与首次一致）；并发场景由唯一键冲突兜底，冲突后重查并返回已有记录 | 创建时 | 正常返回已有记录，不报错 |
| R07 | 初始状态固定为 0（待处理）；状态不接受外部传入 | 创建时 | 请求体中的 `status` 字段忽略 |
| R08 | 单次请求仅创建 1 条待办；不提供批量创建入口 | 创建时 | 请求体为数组 → `TODO_001` |
| R09 | 待办主记录与操作日志在同一本地事务内写入，任一失败整体回滚 | 创建时 | 审计失败 → `AUDIT_001` 内部记录，对外 `TODO_007`；主表失败 → `TODO_006` |
| R10 | 创建成功必须回显完整记录（id、名称、描述、状态、创建人、租户、创建时间），保证「仅创建」闭环 | 创建完成后 | 出参缺字段视为实现缺陷（自检项） |
| R11 | 时区统一东八区，`gmt_create` 由应用层写入，不使用数据库函数生成业务时间 | 创建时 | 异常由单测/巡检发现 |
| R12 | 限流：同一创建人 60 秒内最多 10 次创建请求（配置项可调）；Redis 不可用时降级为单机本地计数 | 业务层入口 | 超限 → `TODO_008`（429） |
| R13 | 灰度与开关：`todo.task.create.enabled=false` 时直接拒绝；灰度白名单非空时仅白名单内租户可用 | 业务层入口 | `TODO_009`（503） |
| R14 | 名称允许重复（不做唯一校验），同一用户可创建同名待办 | 创建时 | 不校验，正常创建 |

**异常场景：**

| 异常场景 | 处理方式 |
|----------|----------|
| 网关未注入登录态 / 登录态过期 | 拦截器统一返回 `TODO_005`（401），不进入业务层 |
| 请求体 JSON 解析失败、字段类型不匹配 | 全局异常处理返回 `TODO_001`（400），记录 warn 日志（不打全文） |
| 事项名称为空或纯空白 | 返回 `TODO_002`（400），不落库 |
| 事项名称或描述超长 | 返回 `TODO_003` / `TODO_004`（400），不落库 |
| `requestId` 格式非法 | 返回 `TODO_001`（400） |
| 同 `creator_id` + `request_id` 重复提交 | 命中幂等：返回首次创建记录；Redis 探测失效时由唯一键冲突兜底重查 |
| 数据库唯一键冲突（并发同请求） | 捕获唯一键冲突异常 → 按幂等键重查 → 返回已有记录；重查为空则返回 `TODO_006` |
| 数据库连接不可用 / 写超时（>300ms） | 快速失败返回 `TODO_006`（500），**不做写重试**（写操作重试可能放大重复风险），记录 error 日志与指标 |
| 审计日志写入失败 | 事务回滚，返回 `TODO_007`（500），并打点审计失败指标；对外不暴露内部 `AUDIT_001` |
| 触发限流 | 返回 `TODO_008`（429），响应头带 `Retry-After: 60` |
| 功能开关关闭或租户未命中灰度 | 返回 `TODO_009`（503） |
| Redis 不可用（限流/幂等加速） | 限流降级为单机本地计数；幂等依赖数据库唯一键，功能不受影响 |
| 事项内容含 HTML 脚本片段 | 按 R04 过滤后落库，正常返回；若过滤后名称为空则 `TODO_002` |

> 事务与回滚策略：`TodoTaskService.createTask` 标注为本地事务（`@Transactional`，超时 3s），事务内依次执行「插入待办 → 插入操作日志」，任一失败抛异常触发整体回滚。事务内不包含远程调用（限流/幂等探测均在事务外完成），避免长事务占用连接。

**并发控制：**

- **并发场景**：
  1. 同一用户重复点击提交 / 前端网络重试 / 网关重放，产生多条内容相同的创建请求；
  2. 同一 `requestId` 的请求在多个应用实例上同时到达。
- **控制策略（多方案对比）**：

| 方案 | 说明 | 优点 | 缺点 | 结论 |
|------|------|------|------|------|
| A. 数据库唯一键幂等 + 冲突重查 | `uk_biz_todo_task_req(creator_id, request_id)` 保证唯一；冲突后重查返回已有记录 | 正确性由数据库保证、无额外组件依赖、实现最简、故障下不失效 | 冲突时多一次重查；依赖同库事务 | **推荐采用** |
| B. Redis `SETNX` 幂等键 | 先抢锁写幂等键，再落库 | 提前拦截，减少无效写 | Redis 抖动/过期会漏判；需处理「抢锁成功但落库失败」的补偿；不保证最终唯一 | 作为可选前置加速（非正确性依赖） |
| C. 分布式锁（按用户维度） | 加锁串行化同用户创建 | 可同时防止重复点击 | 锁粒度粗、吞吐下降、锁超时与续期复杂；对单条插入属过度设计 | 不采用 |
| D. 不做并发控制 | 依赖前端防抖 | 无实现成本 | 无法防止网络重试与多实例重放，必然产生重复数据 | 不采用 |

- **落地方案**：采用方案 A。Redis `SETNX`（方案 B）仅作为可选前置探测，TTL 与幂等窗口一致（默认 24 小时），未命中或 Redis 异常时直接走数据库路径，不影响正确性。
- 本期无更新类操作，故不引入 `version` 乐观锁字段；后续编辑功能需要时再评估新增。

**状态机设计：**

```mermaid
stateDiagram-v2
    [*] --> PENDING : 创建成功 状态置 0
    PENDING --> DONE : 标记完成 本期不可达
    PENDING --> CANCELED : 取消待办 本期不可达
    DONE --> [*]
    CANCELED --> [*]
```

**状态流转规则：**

| 当前状态 | 目标状态 | 流转条件 | 前置校验 | 触发动作 |
|----------|----------|----------|----------|----------|
| （无） | PENDING 待处理 | 创建成功 | R01–R09 全部通过 | 写入待办记录 + 审计日志，返回记录 |
| PENDING | DONE 已完成 | 本期不实现（排除范围） | — | — |
| PENDING | CANCELED 已取消 | 本期不实现（排除范围） | — | — |
| DONE | — | 终态，本期无后续流转 | — | — |
| CANCELED | — | 终态，本期无后续流转 | — | — |

> 状态机完整性说明：本期只有一个入向流转（创建 → 待处理），`DONE` / `CANCELED` 已显式标注为「本期不可达」的预留状态，不存在无入边或不可达即孤岛的隐式状态；后续实现完成/取消时需补齐对应流转规则与权限校验。

#### 5.1.4 技术选型对比

**选型一：持久层框架**

| 方案 | 说明 | 优点 | 缺点 | 结论 |
|------|------|------|------|------|
| A. MyBatis（+ 手写 Mapper XML/注解） | 显式 SQL，参数化预编译 | SQL 可控、易做索引优化与审计、团队既有规范（`references/db.md` 面向 MySQL 手写 DDL） | 需手写 SQL | **推荐采用** |
| B. Spring Data JPA / Hibernate | 对象关系映射，自动生成 SQL | 开发快、单表 CRUD 少写 SQL | 生成 SQL 不可控、易产生隐式更新与 N+1；对新增表的小写入场景收益低 | 不采用 |
| C. JdbcTemplate | 原生 JDBC 封装 | 最轻量、无框架依赖 | 映射与分页需手写，可维护性差 | 不采用 |

推荐理由：本期仅 2 条 insert 与 1 条按幂等键查询，SQL 极简但要求执行计划可预期（唯一索引命中），MyBatis 的参数化查询同时满足注入防护与索引可控要求。

**选型二：入参校验实现**

| 方案 | 说明 | 优点 | 缺点 | 结论 |
|------|------|------|------|------|
| A. Bean Validation 注解 + 独立 `TodoTaskValidator` 业务校验 | 注解负责长度/必填，Validator 负责去空白、字符过滤、幂等键格式 | 分层清晰、错误码可统一映射、易单测 | 需维护两处校验 | **推荐采用** |
| B. 全部手写校验器 | 所有规则集中在 Validator | 规则集中，错误码直观 | 重复样板代码多 | 不采用 |
| C. 规则引擎（Drools 等） | 外部规则配置 | 规则可热更新 | 为 4 条静态规则引入重组件，明显过度设计 | 不采用 |

推荐理由：校验规则数量少且稳定，注解 + 轻量 Validator 足以覆盖，同时保留统一错误码映射能力（`TODO_001`~`TODO_004`）。

#### 5.1.5 模块自检

**完备性对账表**

| 功能点 | 设计承载位置 | 是否覆盖 |
|--------|-------------|----------|
| F01 新增待办事项 | 5.1.2 W01 + 5.1.3.1 时序图与 R01–R14 | 是 |
| F02 创建入参校验 | 5.1.3.1 R02/R03/R04/R05 + 异常场景表 | 是 |
| F03 创建结果回显 | 5.1.2 出参定义 + R10 + 响应示例 | 是 |
| F04 重复提交幂等 | R06 + 并发控制方案 A + 唯一索引 `uk_biz_todo_task_req` | 是 |
| F05 操作人身份识别与归属 | R01 + 5.3 平台公共模块设计 | 是（跨模块引用） |

**过度设计检查**

| 检查项 | 结论 |
|--------|------|
| 是否引入本期不需要的字段 | `status`、`is_deleted`、`tenant_id`、`request_id` 均为本期实际写入或幂等/隔离所必需；无 `version`、无 `task_no`、无优先级/标签/到期时间等未需求字段 |
| 是否引入本期不需要的中间件 | Redis 仅为可选加速，方案 A 不依赖它；未引入 MQ、ES、定时任务 |
| 是否引入多余接口 | 仅 1 个 oneapi 接口；未提供查询/详情/批量接口 |
| 索引是否过量 | 仅主键 + 1 个唯一索引，符合「仅创建写入」的访问特征 |
| 抽象层级是否合理 | Validator / IdempotentGuard / Repository 三个职责边界清晰，未做无意义的通用框架抽象 |

### 5.2 操作审计模块（todo-audit）

模块职责：提供通用操作留痕能力。本期仅被 todo-task 的创建动作调用，按「业务类型 + 业务 ID」泛化建模，供后续其他模块复用。

#### 5.2.1 表结构设计

##### 5.2.1.1 biz_operate_log（操作日志表）

| 字段名 | 数据类型 | 约束 | 默认值 | 说明 |
|--------|----------|------|--------|------|
| id | bigint unsigned | PK, 自增 | — | 系统自增主键 |
| biz_type | varchar(32) | NOT NULL | '' | 业务类型码，见 5.2.1.2；本期固定 `TODO_TASK` |
| biz_id | varchar(64) | NOT NULL | '' | 业务主键，取 `biz_todo_task.id` 的字符串形式 |
| operate_type | varchar(32) | NOT NULL | '' | 操作类型码；本期固定 `CREATE` |
| operator_id | varchar(64) | NOT NULL | '' | 操作人用户 ID，取自登录态 |
| operator_name | varchar(64) | NOT NULL | '' | 操作人显示名，冗余存储 |
| tenant_id | varchar(64) | NOT NULL | '' | 租户 ID，取自登录态 |
| request_id | varchar(64) | NOT NULL | '' | 关联请求幂等标识，便于按请求追溯 |
| operate_result | tinyint | NOT NULL | 1 | 操作结果：1 成功、0 失败 |
| detail | varchar(2048) | NOT NULL | '' | 操作详情摘要（JSON 文本）。仅记录变更后关键字段，超长按 2048 字符截断 |
| client_ip | varchar(64) | NOT NULL | '' | 客户端 IP，优先取网关透传的真实 IP |
| is_deleted | tinyint | NOT NULL | 0 | 逻辑删除标记；审计数据不删除，固定 0 |
| gmt_create | datetime | NOT NULL | CURRENT_TIMESTAMP | 创建时间，由应用层维护 |
| gmt_modified | datetime | NOT NULL | CURRENT_TIMESTAMP | 修改时间，由应用层维护 |

- 表字符集：utf8mb4，与库一致；存储引擎 InnoDB。
- 数据形态：仅追加写入，不做更新（`gmt_modified` 与 `gmt_create` 同值）。

**索引：**

| 索引名 | 类型 | 字段 | 用途 |
|--------|------|------|------|
| `pk_biz_operate_log` | 主键 | id | 主键查询 |
| `idx_biz_operate_log_biz` | 普通索引 | biz_id, biz_type | 按业务 ID 追溯某条待办的操作历史（`biz_id` 筛选性高，置于最左） |
| `idx_biz_operate_log_opt` | 普通索引 | tenant_id, operator_id, gmt_create | 按操作人 + 时间范围做审计巡检 |

##### 5.2.1.2 枚举与常量定义

| 枚举名称 | 取值 | 含义 | 关联字段 |
|----------|------|------|----------|
| OperateBizTypeEnum | TODO_TASK | 待办事项 | biz_operate_log.biz_type |
| OperateTypeEnum | CREATE | 创建 | biz_operate_log.operate_type |
| OperateResultEnum | 1 | 成功 | biz_operate_log.operate_result |
| OperateResultEnum | 0 | 失败 | biz_operate_log.operate_result |

| 常量名称 | 取值 | 说明 |
|----------|------|------|
| DETAIL_MAX_LENGTH | 2048 | detail 字段最大字符数，超出截断并追加省略标记 |
| DETAIL_PREVIEW_LENGTH | 64 | 应用日志中打印事项名称的最大字符数（脱敏展示） |
| AUDIT_RETENTION_DAYS | 180 | 审计数据保留天数下限（归档策略见 6.3） |

#### 5.2.2 接口详细设计

##### S05 记录操作日志（内部接口）

- **方法签名**: `void OperateLogService.record(OperateLogCmd cmd)`
- **描述**: 在调用方事务内写入一条操作日志；写入失败抛出内部异常 `AUDIT_001`，由调用方事务回滚。不提供独立的 HTTP 入口（本期无审计查询接口）。

- **入参**:

| 参数名称 | 类型 | 是否必填 | 描述 |
|----------|------|----------|------|
| bizType | String | 是 | 业务类型码，本期 `TODO_TASK` |
| bizId | String | 是 | 业务主键，取待办记录 ID |
| operateType | String | 是 | 操作类型码，本期 `CREATE` |
| operatorId | String | 是 | 操作人 ID，取自 `OperatorContext` |
| operatorName | String | 是 | 操作人显示名 |
| tenantId | String | 是 | 租户 ID |
| requestId | String | 否 | 关联幂等标识，未传按空串 |
| operateResult | Integer | 是 | 1 成功、0 失败 |
| detail | Object | 否 | 详情摘要对象，序列化后截断存储；禁止包含敏感字段 |
| clientIp | String | 否 | 客户端 IP |

- **出参**: 无返回值；异常时抛出 `AUDIT_001`。

- **错误码**:

| 错误码 | 说明 |
|--------|------|
| `AUDIT_001` | 操作日志写入失败（主键冲突、字段超长、数据库异常）；对外统一转换为 `TODO_007` |

- **业务规则**: 见 5.2.3.1 的 A01–A08。

- **调用示例**（`detail` 内容形态）:

```json
{
  "taskName": "整理季度预算初稿",
  "status": 0,
  "source": "oneapi"
}
```

#### 5.2.3 子功能详细设计

##### 5.2.3.1 记录创建操作日志（F06）

- 处理时序图

```mermaid
sequenceDiagram
    participant Svc as TodoTaskService
    participant Audit as OperateLogService
    participant Repo as OperateLogRepository
    participant DB as MySQL

    Svc->>+Audit: record(OperateLogCmd)
    Audit->>Audit: 字段兜底与长度校验 A02
    Audit->>Audit: detail 序列化并截断 A03
    Audit->>+Repo: insert(OperateLogDO)
    Repo->>+DB: INSERT biz_operate_log
    DB-->>-Repo: 影响行数
    Repo-->>-Audit: 成功
    Audit-->>-Svc: 返回
    Note over Audit,DB: 写入失败抛出 AUDIT_001 由调用方事务回滚
```

**业务规则：**

| 规则编号 | 规则描述 | 校验时机 | 不满足时的处理 |
|----------|----------|----------|--------------|
| A01 | 审计写入与业务主记录在同一本地事务内，传播行为 REQUIRED（加入调用方事务） | 调用时 | 无独立事务，随调用方一起提交/回滚 |
| A02 | 各字段为空时按空串兜底落库，避免 NOT NULL 约束报错；`operateResult` 缺省视为 1 | 写入前 | 兜底后正常写入 |
| A03 | `detail` 仅保存变更后关键字段（名称、状态、来源），不保存完整请求体；序列化后超 2048 字符按 2048 截断并追加「…」标记 | 写入前 | 截断后写入 |
| A04 | `detail` 与运行日志均不得包含完整事项描述、身份凭证、Cookie 等敏感内容；日志中事项名称最多打印 64 字符 | 写入前 | 违反属实现缺陷，代码评审与自检拦截 |
| A05 | 写入失败必须抛出异常，禁止吞异常降级为「审计丢失但业务成功」 | 写入时 | 抛 `AUDIT_001`，调用方回滚并返回 `TODO_007` |
| A06 | 审计记录只追加不修改，`is_deleted` 固定为 0，保留期 ≥ 180 天 | 始终 | 不允许物理删除，超期按归档策略处理 |
| A07 | 审计写入不做重试，避免事务内重复写入与耗时放大 | 写入失败时 | 直接失败回滚，由用户重试创建 |
| A08 | 模块不反向依赖 todo-task：入参为通用命令对象，不引用待办领域模型 | 编译期 | 依赖方向违反即视为设计缺陷 |

**异常场景：**

| 异常场景 | 处理方式 |
|----------|----------|
| `detail` 序列化失败（对象含不可序列化字段） | 记录 warn 日志，`detail` 置为空串后继续写入（不阻断主流程，因摘要非业务关键数据） |
| `detail` 超长 | 按 A03 截断后写入 |
| 数据库写入异常 / 连接超时 | 抛 `AUDIT_001`，调用方事务回滚，对外 `TODO_007`（500） |
| 主键或索引冲突（自增主键理论不发生） | 视为系统异常，抛 `AUDIT_001` 回滚 |
| 调用方事务已回滚后再次调用 | 事务已结束，插入会独立提交并产生「无对应业务记录」的日志；由 A01 的传播约束（必须在业务事务内调用）与创建流程顺序（先主表后审计）规避 |

**并发控制：**

- 并发场景：同一待办不会被并发写审计（本期一条待办只产生一条创建日志）；不同待办的审计写入互不影响。
- 控制策略：无并发风险，原因：审计表为纯追加写入、自增主键、无唯一业务约束，且每条日志隶属于各自独立事务；不需要锁或版本控制。

**状态机设计：** 本项不适用，原因：`biz_operate_log` 为只追加记录，`operate_result` 表示写入时的结果快照而非可流转状态。

#### 5.2.4 模块自检

**完备性对账表**

| 功能点 | 设计承载位置 | 是否覆盖 |
|--------|-------------|----------|
| F06 创建操作审计留痕 | 5.2.1 表结构 + 5.2.2 S05 + 5.2.3.1 时序与 A01–A08 | 是 |

**过度设计检查**

| 检查项 | 结论 |
|--------|------|
| 是否引入审计查询/导出接口 | 未引入；本期无审计查看需求，仅保证数据可查（表 + 索引） |
| 是否引入异步消息/日志平台 | 未引入；同事务插入 1 行成本可接受 |
| 是否引入变更前后 diff 存储 | 未引入；创建动作没有「变更前」快照 |
| 字段是否冗余过度 | `operator_name`、`request_id`、`client_ip` 均为追溯必需；无自定义扩展字段 |

### 5.3 平台公共模块（platform-common）

模块职责：提供登录态解析与操作人上下文、统一返回体与错误码、限流与幂等基础组件。不承载业务语义，被 todo-task 与 todo-audit 依赖。

#### 5.3.1 表结构设计

本项不适用，原因：本模块不产生持久化实体，操作人上下文为请求级内存对象，限流计数存放于 Redis 短期键（`SETNX`/滑动窗口计数键，TTL ≤ 60 秒），无需建表。

#### 5.3.2 接口详细设计

##### S06 解析当前操作人

- **方法签名**: `OperatorContext OperatorContextResolver.current()`
- **描述**: 从当前请求上下文中读取网关注入的登录态信息，构造操作人上下文；不发起远程调用。
- **入参**: 无（从请求上下文取 `X-User-Id`、`X-User-Name`、`X-Tenant-Id`、`X-Client-Ip`）。
- **出参**:

| 参数名称 | 类型 | 描述 |
|----------|------|------|
| userId | String | 用户 ID，缺失时为空 |
| userName | String | 用户显示名，缺失时为空 |
| tenantId | String | 租户 ID，缺失时为空 |
| clientIp | String | 客户端真实 IP，缺失时为空 |

- **错误码**:

| 错误码 | 说明 |
|--------|------|
| `TODO_005` | 未登录或登录态失效（由登录态拦截器统一抛出，不由本方法返回） |

- **业务规则**: 见 5.3.3.1 的 P01–P06。

##### S07 解析请求幂等标识

- **方法签名**: `String RequestIdResolver.resolve(String requestIdFromBody)`
- **描述**: 校验客户端传入的幂等标识，未传则生成 32 位 UUID。
- **入参**:

| 参数名称 | 类型 | 是否必填 | 描述 |
|----------|------|----------|------|
| requestIdFromBody | String | 否 | 请求体中的 `requestId` |

- **出参**: `String`，合法或新生成的幂等标识（8–64 位）。
- **错误码**: `TODO_001`（格式非法）。
- **业务规则**: 见 P04。

##### I03 分布式限流计数

- **方法签名**: `boolean RateLimitClient.tryAcquire(String key, int limit, int windowSeconds)`
- **描述**: 基于 Redis 的滑动窗口计数；Redis 不可用时降级为本地令牌桶（单实例阈值 = 总阈值 / 实例数，向上取整）。

#### 5.3.3 子功能详细设计

##### 5.3.3.1 操作人身份识别与归属（F05）

- 处理时序图

```mermaid
sequenceDiagram
    participant GW as 统一认证网关
    participant Filter as LoginContextFilter
    participant Res as OperatorContextResolver
    participant Svc as TodoTaskService

    GW->>+Filter: 请求 + 登录态请求头
    Filter->>Filter: 校验 用户ID 与 租户ID 非空 P01
    Filter->>+Res: 解析请求头
    Res-->>-Filter: OperatorContext
    Filter->>Filter: 绑定到请求上下文 请求结束清理 P02
    Filter->>+Svc: 放行至业务层
    Svc->>Svc: 以上下文中的 userId 作为 creator_id P03
    Svc-->>-Filter: 处理结果
    Filter-->>-GW: 响应
```

**业务规则：**

| 规则编号 | 规则描述 | 校验时机 | 不满足时的处理 |
|----------|----------|----------|--------------|
| P01 | 所有 `/api/**` 接口默认要求登录态：`X-User-Id` 与 `X-Tenant-Id` 均非空才视为已登录；白名单为空 | 请求进入时 | 拦截返回 `TODO_005`（401），不进入业务层 |
| P02 | 操作人上下文绑定在请求级 ThreadLocal，请求结束（含异常）在 finally 中清理，防止线程复用串号 | 请求生命周期 | 上下文残留属实现缺陷，由自检与单测拦截 |
| P03 | 创建人、租户一律取上下文值；请求体中若出现 `creatorId`、`tenantId`、`status` 等受控字段一律忽略，不参与反序列化到业务命令对象 | 创建时 | 静默忽略（不报错），保证外部不可伪造归属 |
| P04 | 幂等标识校验与生成：空 → 生成 32 位 UUID（去连字符）；非空 → 必须匹配 `^[A-Za-z0-9_-]{8,64}$` | 创建时 | 格式非法 → `TODO_001` |
| P05 | 只信任内网网关注入的固定 Header 名；应用不直接暴露于公网，Header 名不可由前端自定义覆盖（网关侧剔除同名非法头） | 始终 | 若检测到外部直连流量，由网络层阻断 |
| P06 | 限流按 `tenant_id + userId` 维度计数，60 秒窗口 10 次，超限返回 `TODO_008` 并带 `Retry-After` | 业务层入口 | 超限拒绝 |

**异常场景：**

| 异常场景 | 处理方式 |
|----------|----------|
| 登录态 Header 缺失 | 拦截器返回 `TODO_005`（401） |
| 租户 ID 缺失但用户 ID 存在 | 视为登录态不完整，返回 `TODO_005`（401） |
| 用户名 Header 缺失 | 允许通过，`creator_name` 落库空串；不影响归属正确性 |
| 请求头被外部伪造（绕过网关直连） | 依赖网络层与网关 Header 覆盖策略；应用侧不提供公网入口，属部署约束 |
| Redis 限流不可用 | 降级本地限流，阈值按实例数均分；记录降级指标 |
| 同一线程复用导致上下文残留 | finally 清理 + 单测覆盖；生产通过统一过滤器保证 |

**并发控制：**

- 并发场景：同一用户多端并发创建；多实例下限流计数分散。
- 控制策略：用户归属由请求级上下文保证无共享状态；限流计数使用 Redis 原子计数（INCR + TTL），降级时使用本地令牌桶（无跨实例精确性，可接受，因限流为保护性措施而非正确性约束）。

#### 5.3.4 模块自检

**完备性对账表**

| 功能点 | 设计承载位置 | 是否覆盖 |
|--------|-------------|----------|
| F05 操作人身份识别与数据归属 | 5.3.2 S06/S07 + 5.3.3.1 P01–P06 | 是 |

**过度设计检查**

| 检查项 | 结论 |
|--------|------|
| 是否自建账号体系 | 未自建，复用统一认证网关（见 6.4.1） |
| 是否引入网关二次校验远程调用 | 未引入，仅解析透传 Header，避免创建链路增加一次 RPC |
| 限流是否过度设计 | 单用户 10 次/分钟属保护性配置，实现为通用组件，可被后续接口复用 |

### 5.4 跨模块调用链

```mermaid
sequenceDiagram
    participant U as 内部用户
    participant GW as 统一认证网关
    participant Filter as LoginContextFilter platform-common
    participant Ctrl as TodoTaskController todo-task
    participant Svc as TodoTaskService todo-task
    participant Idem as TodoTaskIdempotentGuard todo-task
    participant Audit as OperateLogService todo-audit
    participant DB as MySQL

    U->>GW: POST /api/todo/task/create
    GW->>+Filter: 转发并注入登录态
    Filter->>Filter: 登录态校验 TODO_005
    Filter->>Filter: 限流判定 TODO_008
    Filter->>+Ctrl: 放行
    Ctrl->>+Svc: createTask
    Svc->>+Idem: 幂等探测
    Idem-->>-Svc: 未命中
    Svc->>DB: 开启事务 写入 biz_todo_task
    Svc->>+Audit: record 同事务
    Audit->>DB: 写入 biz_operate_log
    Audit-->>-Svc: 成功
    Svc->>DB: 提交事务
    Svc-->>-Ctrl: 记录
    Ctrl-->>-Filter: 200 OK
    Filter-->>-GW: 200 OK
    GW-->>-U: 返回创建结果
```

调用链约束：`todo-task → todo-audit` 为单向依赖；`platform-common` 仅被依赖；事务边界只在 `TodoTaskService` 内，跨模块调用不新开事务（`REQUIRED` 传播）。

### 5.5 接口与设计映射（一致性核对）

| 接口编号 | 接口 | 设计位置 | 备注 |
|----------|------|----------|------|
| W01 | 新增待办事项 | 5.1.2 详设 + 5.1.3.1 时序与 R01–R14 | 本期唯一对外接口 |
| S01 | `TodoTaskService#createTask` | 5.1.3.1 时序图、R01–R14、事务与回滚说明 | 唯一事务边界所在 |
| S02 | `TodoTaskValidator#validate` | 5.1.3.1 R02–R04、5.1.4 选型二 | 校验规则与错误码映射 |
| S03 | `TodoTaskIdempotentGuard#findReplay` | 5.1.3.1 R06、并发控制方案 A/B | 幂等探测，非正确性依赖 |
| S04 | `TodoTaskRepository#insert` / `#selectByRequestId` | 5.1.1.1 `uk_biz_todo_task_req`、5.1.3.1 异常场景（唯一键冲突重查） | 幂等正确性由唯一键保证 |
| S05 | `OperateLogService#record` | 5.2.2 详设 + 5.2.3.1 A01–A08 | 同事务写入 |
| S06 | `OperatorContextResolver#current` | 5.3.2 详设 + 5.3.3.1 P01–P03 | 归属来源 |
| S07 | `RequestIdResolver#resolve` | 5.3.2 详设 + 5.3.3.1 P04 | 幂等键生成/校验 |
| I01 | `GatewayIdentityParser#parse` | 5.3.3.1 P01/P05 + 6.4.1 | 只解析 Header，不远程调用 |
| I02 | `ConfigClient` | 6.1 降级、7.2 灰度、7.3 应急 | 本地默认值兜底 |
| I03 | `RateLimitClient#tryAcquire` | 5.3.2 详设 + 5.3.3.1 P06 + R12 | Redis 不可用降级本地计数 |
| F01–F06 | 功能点 → 模块 | 2.1 模块清单、5.1.5 / 5.2.4 / 5.3.4 自检表 | 全覆盖，无遗漏 |

核对结论：Step 4 列出的 1 个 oneapi 接口、7 个内部接口、3 个集成接口均在 Step 5 中有对应实现描述或明确引用，无「只列不设计」的接口；反向亦无超范围新增接口（Step 5 中出现的 `OperateLogRepository` 为 S04 同类仓储的内部实现细节，不构成新对外约定）。

## 6. 非功能性需求设计

### 6.1 高可用性

| 关注点 | 设计 |
|--------|------|
| 应用层 | 容器化 2 副本起步、跨可用区部署，无状态；滚动发布先起后停，单副本故障由负载均衡摘除，服务不中断 |
| 数据库 | MySQL 主从半同步复制，主库故障由 DBA 侧 HA 切换（RTO ≤ 60s，RPO = 0 依赖半同步生效）；应用配置连接池快速失败（连接超时 300ms、写超时 300ms） |
| 强依赖异常（MySQL） | 创建接口快速失败返回 `TODO_006`（500），**不做写重试**；线程池隔离，避免数据库故障时请求堆积拖垮整个应用（Tomcat 线程池 + 业务信号量 200 并发上限，超限快速拒绝） |
| 弱依赖异常（Redis） | 幂等降级为数据库唯一键（正确性不受影响）；限流降级为本地令牌桶；记录 `redis_degraded` 指标 |
| 弱依赖异常（配置中心） | 读取本地缓存/本地默认值（开关默认 `true`、灰度名单默认空、限流阈值默认 10/60s），功能可用 |
| 上游异常（统一认证网关） | 网关不可用时请求不进入应用，表现为 502/504；应用侧不做二次认证远程调用，不额外放大故障面 |
| 自动降级 | Redis、配置中心异常自动降级（代码内 try-catch + 超时熔断，不依赖人工）；数据库异常无法降级，直接快速失败 |
| 容错切换影响面 | 最坏情况为「创建功能不可用」，不影响其他任何业务（本期应用仅此功能）；数据不丢，用户重试即可 |

### 6.2 可扩展性

| 维度 | 设计 |
|--------|------|
| 水平扩展 | 应用完全无状态（上下文为请求级 ThreadLocal、无本地缓存业务数据），可直接增加副本；创建接口写压力由 MySQL 主库承载，扩容瓶颈在数据库而非应用 |
| 垂直扩展 | 单实例可按 CPU/内存调整容器规格；数据库按 DBA 规范升配 |
| 业务扩展 | 状态机已预留 `DONE`/`CANCELED`；表已含 `tenant_id`、`is_deleted`，后续列表/编辑/删除功能无需改表结构（删除复用 `is_deleted`） |
| 数据层扩展 | 表含整型自增主键，满足后续分库分表要求；数据量超 500 万行时可按 `creator_id` 取模分表或按 `gmt_create` 归档 |
| 集成扩展 | 统一返回体与错误码为通用结构；后续开放 OpenAPI 时复用同一 Service，仅增加 `/openapi` 接入层与 AK/SK 签名校验 |
| 插件式依赖切换 | 限流、幂等、配置读取均以接口（`RateLimitClient`、`ConfigClient`）收敛，可替换为其他实现而不改业务代码 |

### 6.3 稳定性/可靠性

| 边界场景 | 处理 |
|----------|------|
| 事项名称仅空白字符 | 去空白后为空 → `TODO_002`，不落库 |
| 事项名称恰好 128 / 129 字符 | 128 通过；129 → `TODO_003`（按 Unicode 码点计，emoji 按 1 个字符计） |
| 事项描述恰好 1024 / 1025 字符 | 1024 通过；1025 → `TODO_004` |
| 四字节字符（emoji） | 表与连接均使用 utf8mb4，正常存取；长度按码点计算，不按字节 |
| 名称含换行/制表符 | 名称内换行替换为空格后落库；描述保留换行 |
| 超大请求体 | 网关与 Web 容器限制请求体 ≤ 64KB，超限返回 413 |
| 重复提交（弱网重试） | 幂等键命中返回首次结果，用户视角「只创建一条」 |
| 数据库主从延迟 | 本期创建后无读请求，主从延迟不影响功能；后续列表查询若走从库需接受秒级延迟或强制走主库 |
| 时间边界（跨天/时区） | 统一东八区，`gmt_create` 由应用层写入，不受数据库时区配置影响 |
| 长事务 | 事务内仅 2 条 insert，且限流/幂等/远程调用均在事务外，事务超时 3s，避免行锁与连接长期占用 |
| 数据保留与归档 | 待办与审计数据保留 ≥ 180 天（审计）与长期保留（待办）；单表超 500 万行前完成归档或分表评估，由容量巡检任务季度触发 |

### 6.4 安全性设计

#### 6.4.1 账户系统方案

复用公司统一登录：办公网环境使用 BUC / antbuservice，公网环境使用 IAM。应用**不自建登录、注册、找密、改密能力**，也不存储用户密码（假设 A09）。认证由统一认证网关在反向代理层完成，应用只消费网关注入的登录态 Header。若后续需在公网暴露且无现成 IAM 接入，则登录相关能力需单独走安全评审后新增。

#### 6.4.2 授权&访问控制

##### 6.4.2.1 是否实现水平权限检查

**实现。** 本期唯一写接口的水平权限通过「归属由服务端强制赋值」实现：

- 创建人 `creator_id` 与 `tenant_id` 只取登录态上下文（`OperatorContext`），请求体中的同名字段在反序列化阶段即被忽略（P03），外部无法为他人创建数据；
- 本期无查询/编辑/删除类接口，不存在读取他人数据的路径；后续新增读接口时必须按 `tenant_id = 当前租户 AND creator_id = 当前用户` 过滤，否则视为越权缺陷。

##### 6.4.2.2 是否实现垂直权限检查

**本期不实现角色级限制**（假设 A04）：所有已登录内部用户均具备创建待办的能力，不区分角色；不提供管理员代建、批量代建入口。若后续引入「管理端查看全租户待办」，需新增角色（如 `TODO_ADMIN`）并在接口层做垂直权限校验。

##### 6.4.2.3 是否检查登录态

**实现。** 全局 `LoginContextFilter` 统一拦截 `/api/**`，白名单为空；`X-User-Id` 或 `X-Tenant-Id` 缺失即返回 `TODO_005`（401）。健康检查、监控探针路径（`/actuator/health`）不在此列，由运维侧单独限制内网访问。

#### 6.4.3 数据防护方案

##### 6.4.3.1 是否对敏感数据加密存储

**本期无需加密存储**：待办事项名称与描述为普通办公待办内容，不含身份证、银行卡、人脸、声纹、账密等敏感个人信息（假设 A10 限定为纯文本、无附件）。约束如下：

- 不存储任何凭证类数据（无密码、无 AK/SK、无 Token）；
- 若用户自行在描述中填写敏感信息，属用户行为，系统按普通文本存储；接口与文档中明确提示「请勿填写个人敏感信息」；
- SQL 注入防护：全部使用参数化查询（MyBatis `#{}` 预编译），禁止字符串拼接 SQL；入参长度与类型强约束。

##### 6.4.3.2 是否对敏感数据展示进行脱敏

- 接口响应仅返回当前用户本人创建的记录字段，不含他人数据，不含内部审计字段（如 `request_id`、`is_deleted`）；
- 运行日志与审计 `detail` 不打印完整描述，事项名称最多打印 64 字符，用户标识只打印 `creator_id`（不打印姓名以外的额外身份信息）；
- 异常堆栈对外不透出（统一转换为标准错误码 + 用户提示），仅在内网日志中保留 `X-Trace-Id` 关联；
- XSS 防护：入参按 R04 过滤 HTML 标签与脚本片段；后续展示端须对输出做转义，前端不做 `v-html` 直接渲染。

### 6.5 监控/统计/日志/告警

| 类别 | 指标/事件 | 阈值与告警 |
|------|-----------|-----------|
| 调用量 | `todo.task.create.qps`、`todo.task.create.total` | 用于容量观测，无固定告警 |
| 成功率 | `todo.task.create.success_rate`（按 code=OK 计） | < 99% 持续 5 分钟 → P3 告警；< 95% → P2 |
| 耗时 | `todo.task.create.rt.p99` | > 200ms 持续 5 分钟 → P3 告警 |
| 错误分布 | 按错误码计数（`TODO_002`~`TODO_009`） | `TODO_006`/`TODO_007` 5 分钟内 > 10 次 → P2 告警 |
| 依赖健康 | MySQL 连接池活跃数/等待数、慢 SQL（>100ms） | 连接池使用率 > 80% 或慢 SQL 突增 → P3 |
| 降级事件 | `redis_degraded`、`config_fallback` | 出现即记录，持续 10 分钟 → P3 |
| 审计 | `audit.write.total`、`audit.write.fail` | 失败 ≥ 1 次 → P2 告警（可能意味着业务被回滚） |
| 限流 | `todo.task.create.rate_limited` | 突增（> 基线 3 倍）→ P3，提示可能遇刷或前端异常重试 |
| 运行日志 | 请求入口/出口 INFO（含 traceId、userId、耗时）、异常 ERROR（含堆栈、traceId） | 保留 7 天，接入日志平台检索 |
| 数据容量 | 待办表行数、审计表行数 | 单表 > 500 万行 → 容量预警，触发归档/分表评估 |

日志规范：请求入口打印 `traceId`、`userId`、`tenantId`、`path`；出口打印 `code`、`rt`；**不打印**完整请求体与完整事项描述。所有日志通过统一日志组件输出 JSON 结构，便于检索与统计。

## 7. 变更三板斧

### 7.1 可监控

服务埋点（统一通过埋点组件上报，标签维度：`scene=create_todo`）：

| 埋点位置 | 指标 | 维度 | 用途 |
|----------|------|------|------|
| `TodoTaskController#create` 入口 | 调用量 `todo.task.create.total` | `tenant_id`、`user_id`（脱敏后哈希） | 观测真实使用量与灰度范围 |
| `TodoTaskService#createTask` 出口 | 处理结果 `todo.task.create.result`（`code`） | `code` | 成功率与错误分布 |
| `TodoTaskService#createTask` 出口 | 处理耗时 `todo.task.create.rt` | `code` | P99 观测 |
| 幂等分支 | 幂等命中次数 `todo.task.create.idempotent_hit` | `tenant_id` | 判断前端重复提交比例 |
| 限流分支 | 限流次数 `todo.task.create.rate_limited` | `tenant_id` | 发现异常刷量 |
| `OperateLogService#record` | 审计写入次数/失败数 | `biz_type` | 审计链路健康 |
| 外部依赖调用 | MySQL 调用次数/耗时/失败率，Redis 调用次数/失败率 | 依赖名 | 三方埋点，定位依赖异常 |

三方服务（统一认证网关）本身不主动调用，仅消费其注入信息；若网关侧出现 401 比例突增，以网关侧监控为主、应用侧 `TODO_005` 计数为辅交叉定位。

### 7.2 可灰度

**方案对比：**

| 方案 | 说明 | 优点 | 缺点 | 结论 |
|------|------|------|------|------|
| A. 不做灰度，直接全量 | 新功能直接开放 | 无需额外开发 | 出现问题影响全部内部用户；无回退缓冲 | 不作为首选 |
| B. 配置中心开关 + 租户/用户白名单灰度 | `todo.task.create.gray-tenants` 配置白名单，按 `tenant_id` 末位或指定用户 ID 逐步放量（1% → 10% → 50% → 100%） | 成本极低（读配置即可）、可动态调整、同时充当应急开关 | 需保证配置读取的降级默认值正确 | **推荐采用** |
| C. 独立部署灰度环境 / 按副本权重引流 | 单独部署灰度实例，网关注入流量比例 | 隔离彻底 | 部署与运维成本高；本期单功能不值得 | 不采用 |

**落地设计：**

- 灰度维度：优先 `tenant_id`（内部单租户场景下降级为「用户 ID 尾号白名单」），由配置项 `todo.task.create.gray-mode`（`FULL` 全量开放 / `WHITE_LIST` 仅白名单）控制；总开关 `todo.task.create.enabled` 默认 `true`，两者为「与」关系；
- 默认值与首发配置：配置默认 `FULL`（不限制，保证功能默认可用）；**发布首日置 `WHITE_LIST` 并填入试点租户**，验证通过后切 `FULL`。`WHITE_LIST` 阶段未命中的租户返回 `TODO_009`（503，提示「功能维护中」），不产生脏数据；
- 观测：灰度期间以 `todo.task.create.result` 的 `TODO_006`/`TODO_007` 比例作为放量门禁，异常即停止放量；
- 因属**纯新增功能**（不改存量表、不改存量接口、无旧逻辑分支），灰度非强制项，但保留该能力以同时服务应急。

### 7.3 可应急

| 应急手段 | 触发场景 | 操作 | 生效时间 | 影响与依赖 |
|----------|----------|------|----------|-----------|
| ① 关闭功能开关（首选） | 创建接口错误率飙升、产生脏数据、依赖抖动 | 配置中心将 `todo.task.create.enabled` 置为 `false` | ≤ 30 秒（配置推送） | 创建接口返回 `TODO_009`，前端提示维护中；**无需回滚数据库、无需回滚发布包**；已创建数据保留，不产生不一致 |
| ② 灰度收窄 | 仅个别租户异常 | 将 `gray-mode` 收窄为白名单并移出问题租户 | ≤ 30 秒 | 仅影响灰度名单内用户 |
| ③ 调低限流阈值 | 遭遇异常刷量/前端死循环重试 | 下调 `todo.task.create.rate-limit` | ≤ 30 秒 | 正常用户可能被限流，需同步排查前端 |
| ④ 发布包回滚 | 代码缺陷（如过滤逻辑错误导致数据错误）且开关无法规避 | 回滚至上一稳定版本 | 5–10 分钟 | 本期为纯新增：旧版本不存在该接口，回滚后前端调用将 404，**必须同步关闭前端入口**（前端开关 `todo.create.entry.enabled`），否则用户看到报错；数据库无需回滚（新增表对旧版本无影响） |

**回滚依赖关系说明：**

- 数据库层：仅新增 2 张表，未改动任何存量表，旧版本应用不访问新表，回滚无兼容问题；已写入数据保留可查（后续版本可继续使用）。
- 上下游：下游只有 MySQL/Redis/配置中心，均为标准中间件，无版本耦合；上游为 Web 前端，回滚发布包时需同步下线前端入口（版本不匹配时前端应容错提示，而非白屏）。
- 应急优先级：优先「关开关」（①），其次「收窄灰度」（②），仅在代码缺陷无法通过配置规避时才回滚发布包（④），以避免前后端版本错配的二次故障。
- 数据修复：若因缺陷产生脏数据，仅允许通过数据订正脚本按 `id` 定向修复，禁止全表更新；订正前先导出备份并走 DBA 变更流程。

## 8. 方案检查结论（Step 9）

### 8.1 19 项 checklist

| # | 检查项 | 结论 | 依据与修复说明 |
|---|--------|------|----------------|
| 1 | 模块划分合理性检查 | 通过 | 3 个模块职责单一、依赖单向无环。todo-task 承载 F01–F04（4/6），系「仅创建」用例只有单一聚合根所致，非职责混杂；身份（F05）、审计（F06）已按跨切面职责独立成模块，符合内聚原则 |
| 2 | 依赖关系合理性 | 通过 | 仅 MySQL 为强依赖且已设计快速失败（`TODO_006`，不写重试）；Redis、配置中心为弱依赖并有明确降级路径（2.2、6.1）；认证网关不可用时流量不进入应用，不放大故障面 |
| 3 | 单点问题检查（部署层面） | 通过 | LB 双活、应用 2 副本跨可用区、MySQL 主从、Redis 3 主 3 从，无单点（2.3） |
| 4 | 表模型设计范式检查 | 通过（本次修复） | `biz_todo_task` 满足 3NF；`biz_operate_log.detail` 的 JSON 形态属刻意反范式，不提升原因已在 3.1「范式检查」补充：审计摘要形态随业务类型变化，展开列会导致稀疏表与频繁改表 |
| 5 | 隐私安全检查 | 通过 | 归属字段服务端强制赋值（P03）、响应不含 `request_id`/`is_deleted`、日志与审计摘要限长脱敏（6.4.3.2）；本期无敏感个人信息字段，明确不加密存储的理由 |
| 6 | 兼容性检查（接口） | 通过 | 本期仅新增 `POST /api/todo/task/create`，无存量调用方，无出参字段变更，属纯增量 |
| 7 | 兼容性检查（表） | 通过 | 仅新建 2 张表，旧版本不访问；索引列均 NOT NULL 且有默认值，符合 `references/db.md` |
| 8 | 数据迁移检查 | 通过（本次修复） | 已补充 3.3：无存量数据迁移、无初始化数据脚本、建表走 DBA 流程、预置开关配置，回滚不删表 |
| 9 | 一致性检查（功能点） | 通过 | F01–F06 均映射到 5.1–5.3 自检表与 5.5 映射表，无功能点缺失 |
| 10 | 一致性检查（表） | 通过 | `TodoTask` → 5.1.1.1、`OperateLog` → 5.2.1.1 均有完整字段与索引；`OperatorContext` 为请求级非持久化对象已在 3.1 显式说明，无需建表 |
| 11 | 一致性检查（接口） | 通过（本次修复） | 新增 5.5 映射表，W01、S01–S07、I01–I03 均可定位到 Step 5 的详设或规则编号，无「只列不设计」 |
| 12 | 一致性检查（枚举） | 通过（本次修复） | Operate* 三组枚举在 5.1.1.2 标注为引用，唯一来源锁定 5.2.1.2，消除双份定义取值分歧风险；`TodoTaskStatusEnum` 与 `status` 字段注释一致（0/1/2） |
| 13 | 状态机完整性检查 | 通过 | 唯一入边为「创建 → PENDING」，`DONE`/`CANCELED` 显式标注本期不可达并给出后续补齐要求，无隐式孤岛状态；两个终态均有有效入边 |
| 14 | 并发风险检查 | 通过 | 已给出 4 方案对比（DB 唯一键 / Redis SETNX / 分布式锁 / 不控制），采用方案 A 并以 Redis 作可选加速；本期无更新操作，故不引入乐观锁 |
| 15 | 单点问题检查（定时任务层面） | 不适用 | 本期无定时任务；容量巡检由运维侧承担。后续若引入归档任务，需分布式调度 + 分片执行，不得在单实例内以本地 cron 触发 |
| 16 | 非功能性设计可行性检查 | 通过 | 限流、降级、埋点、容量预警均基于现有标准组件（拦截器、Redis、配置中心、监控平台）可实现，无未落地的自研能力（第 6 章） |
| 17 | 变更三板斧可行性（可监控） | 通过 | 6 类指标含调用量/结果/耗时/幂等命中/限流/审计失败，均可在现有埋点组件落地，并给出告警阈值（6.5、7.1） |
| 18 | 变更三板斧可行性（可灰度） | 通过 | 3 方案对比后选「配置开关 + 租户白名单」；纯新增功能可不强制灰度，但保留灰度能力；默认值语义已统一为 `FULL`/`WHITE_LIST`，与总开关为「与」关系 |
| 19 | 变更三板斧可行性（可应急） | 通过 | 首选关闭功能开关（≤30 秒，不改数据），其次收窄灰度、下调限流；仅在配置无法规避时才回滚发布包，并明确要求同步下线前端入口，避免前后端版本错配（7.3） |

### 8.2 本轮修复记录

| 修复项 | 涉及章节 | 说明 |
|--------|----------|------|
| 补充范式检查说明 | 3.1 模型说明 | 明确 3NF 结论与 `detail` 反范式原因、`creator_name`/`operator_name` 冗余边界 |
| 新增数据迁移与初始化 | 3.3 | 建表方式、无存量迁移、无初始化数据、开关预置、回滚数据影响、数据订正约束 |
| 统一枚举唯一来源 | 5.1.1.2 | Operate* 枚举标注为引用，避免与 5.2.1.2 出现两份权威定义 |
| 统一灰度默认值语义 | 5.1.1.2、7.2 | `gray-mode` 由含混的 `OFF/WHITE_LIST/ALL` 改为 `FULL/WHITE_LIST`，明确与总开关的「与」关系及首发配置 |
| 新增接口-设计映射 | 5.5 | 支撑「接口一致性」检查，正向/反向均可追溯 |
| 调整小节顺序 | 5.1.4 / 5.1.5 | 按 skill 输出顺序将「技术选型对比」置于「模块自检」之前 |

### 8.3 关键假设汇总

设计全过程共登记 12 项假设（A01–A12，见 1.6），全部为「待确认」状态，不阻塞方案落地。其中对实现影响最大、建议评审优先确认的三项：

| 假设 | 内容 | 若假设不成立的影响 |
|------|------|-------------------|
| A02 | 需要重复提交幂等，`requestId` 客户端可选传 | 若明确不需要幂等，可去掉 `request_id` 字段与唯一索引，并发控制章节同步简化 |
| A03 | 需审计留痕、保留 ≥ 180 天 | 若无需审计，可移除 todo-audit 模块与 `biz_operate_log` 表，事务边界同步简化 |
| A04 | 所有已登录内部用户均可创建，不做角色限制 | 若需按角色/组织限制，需在 6.4.2.2 增加垂直权限校验与角色配置 |

### 8.4 交付物与残留风险

- 本设计为方案级文档，不含任何代码与 DDL 语句；表结构以字段表形式给出，由 DBA 按流程建表。
- 残留风险：① 内部用户身份 Header 名称需与统一认证网关实际约定对齐（P05 已标注依赖网关侧剔除伪造头的策略）；② 非功能指标（200 QPS、P99 200ms）为假设基线，联调后需以实测校准；③ 单表超 500 万行后的归档/分表方案未在本次细化，需在容量达到预警阈值前另立变更。
- 验证方式：本文档为只读设计产物，无编译/测试可执行对象；已通过结构自检（章节完整性、9 个 Mermaid 图围栏闭合、表头与表体列数一致、无代码片段泄漏、无模板占位符残留）。
