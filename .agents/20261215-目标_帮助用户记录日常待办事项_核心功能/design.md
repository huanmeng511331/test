> **文档元信息**
>
> | 项目 | 内容 |
> |------|------|
> | 文档版本 | v1.0 |
> | 作者 | AiWork |
> | 创建日期 | 2026-12-15 |
> | 需求来源 | 需求描述：帮助用户记录日常待办事项（最小闭环：仅创建） |
> | 评审状态 | 待评审 |

# 待办事项记录 系分设计

## 1. 需求与范围

- **背景与目标**：面向内部用户提供日常待办事项记录能力，最简闭环为「创建一条待办事项」，记录事项名称与事项描述，便于用户沉淀日常工作事项。
- **核心功能**：新增待办事项（输入事项名称、事项描述，持久化并返回待办标识）。
- **约束与非功能要求**：
  - 内部用户使用，需登录态校验；仅操作自有数据（水平权限隔离）。
  - 单条待办名称、描述长度受控，服务端强校验。
  - 写入接口需要幂等防重，避免重复提交产生重复待办。
  - 接口响应时间 P99 < 500ms（单条写入，无外部依赖）。
- **排除范围**：待办列表查询、修改、完成/关闭状态流转、删除、提醒通知、跨用户共享、外部系统集成、批量导入。以上均不在本次最小闭环内，后续迭代扩展。

### 需求功能清单与优先级

| 编号 | 功能点 | 优先级 | PRD 原始描述/章节 | 备注 |
|------|--------|--------|-------------------|------|
| F01 | 新增待办事项（含事项名称、事项描述） | P0 | 需求描述：「新增待办事项。任务信息：事项名称和描述」 | 最小闭环唯一功能点 |
| F02 | 待办事项入参合法性校验（名称必填、非空白、长度限制；描述长度限制） | P0 | 需求描述：「任务信息：事项名称和描述」 | F01 的前置校验，作为独立验收点 |
| F03 | 待办事项归属当前登录用户（记录归属人） | P0 | 需求描述：「目标用户：内部用户」 | 为后续查询/权限隔离提供数据基础 |
| F04 | 创建幂等控制（重复提交不产生重复记录） | P1 | 需求描述未显式描述，按写入接口通用要求补充 | 假设 A04 |

### 假设与待确认项

| 编号 | 假设/待确认内容 | 当前假设 | 确认状态 |
|------|-----------------|----------|----------|
| A01 | 技术栈 | 仓库当前仅包含示例 Go 文件（sort.go、review_test.go），无既有业务框架与架构文档；本设计按 Go + HTTP JSON 服务 + MySQL 设计，分层 Controller–Service–Repository | 待确认 |
| A02 | 是否提供前端页面 | 仓库无前端工程，本次仅设计后端 oneapi 接口，前端由调用方实现 | 待确认 |
| A03 | 待办初始状态 | 虽本次仅创建、无状态流转，实体仍预留 status 字段并固定初始值 0（待完成），便于后续扩展；本版本不暴露状态变更接口 | 待确认 |
| A04 | 幂等要求 | 以客户端传入的 requestId（幂等键）结合用户维度唯一约束实现幂等 | 待确认 |
| A05 | 登录态来源 | 由网关/统一认证透传用户身份（请求头 X-User-Id / 平台会话），本服务不实现登录 | 待确认 |
| A06 | 权限模型 | 内部用户均具备创建待办权限，无需角色细分；仅保证只操作自己的数据 | 待确认 |
| A07 | 数据保留 | 待办数据不删除（本次无删除功能），永久保留 | 待确认 |

## 2. 架构与模块

### 功能架构

```mermaid
graph TB
    subgraph todoApp[待办事项服务]
        subgraph interactionLayer[交互层]
            WebConsole[Web控制台 oneapi]
        end
        subgraph coreServiceLayer[核心服务层]
            subgraph todoModule[待办事项模块]
                FuncCreate[F01 新增待办事项]
                FuncValidate[F02 入参校验]
                FuncOwner[F03 归属用户记录]
                FuncIdem[F04 幂等控制]
            end
        end
        subgraph dataLayer[数据层]
            TodoTable[(todo_task 表)]
        end
    end
    WebConsole --> FuncCreate
    FuncCreate --> FuncValidate
    FuncCreate --> FuncOwner
    FuncCreate --> FuncIdem
    FuncCreate --> TodoTable
```

- 交互层说明：Web 控制台通过 HTTPS oneapi 调用待办创建接口。
- 核心服务层说明：仅「待办事项模块」一个模块，单一职责，覆盖校验、归属、幂等与落库；模块内无循环依赖。
- 扩展/集成层说明：本项不适用，原因：本次最小闭环无外部系统集成。

**模块清单**

| 模块 | 职责 | 依赖 |
|------|------|------|
| 待办事项模块（todo） | 待办事项的创建、参数校验、归属记录、幂等控制 | MySQL（todo_task）、统一认证透传的用户上下文 |

### 应用集成架构

```mermaid
flowchart TB
    user[内部用户浏览器/客户端]
    subgraph app[待办事项服务]
        Api[HTTP API 层 oneapi]
        Svc[待办事项核心服务]
        Repo[数据访问层]
    end
    subgraph middleware[中间件]
        DB[(MySQL)]
    end
    user -->|HTTPS oneapi REST| Api
    Api -->|进程内调用| Svc
    Svc -->|进程内调用| Repo
    Repo -->|JDBC/SQL| DB
```

**集成关系说明：**

| 调用方 | 被调用方 | 协议 | 接口类型 | 说明 |
|--------|----------|------|----------|------|
| 内部用户客户端 | 待办事项服务 | HTTPS | oneapi REST | 创建待办事项 |
| 待办事项服务 | MySQL | SQL | 内部数据存储 | 待办事项持久化 |
| 待办事项服务 | 统一认证/网关 | HTTP Header 透传 | 内部约定 | 获取当前用户身份，不发起下游调用 |

### 部署架构

```mermaid
graph TB
    LB[负载均衡 SLB/Nginx]
    subgraph appLayer[应用层]
        I1[应用实例 1]
        I2[应用实例 2]
    end
    subgraph dataLayer[数据层]
        DBM[(MySQL 主库)]
        DBS[(MySQL 从库)]
    end
    Client[内部用户客户端] --> LB
    LB --> I1
    LB --> I2
    I1 --> DBM
    I2 --> DBM
    DBM -.->|主从同步| DBS
```

**部署说明：**
- 负载均衡层：SLB/Nginx，健康检查，多可用区。
- 应用层：无状态服务，≥2 实例跨机房部署，滚动发布，无单点。
- 数据层：MySQL 主从高可用，主库承接写入；本功能仅写主库。

## 3. 数据模型与存储

### 实体清单

| 实体名称 | 实体说明 | 所属模块 | 与其他实体的关系 |
|----------|----------|----------|-----------------|
| TodoTask（待办事项） | 一条用户记录的待办事项，含事项名称与描述 | 待办事项模块 | 无关联实体（用户身份以 user_id 冗余存储，不做外键关联） |
| TodoIdempotentRecord（创建幂等记录） | 记录一次创建请求的幂等键与结果，用于重复提交去重 | 待办事项模块 | 与 TodoTask 一对零或一（幂等键对应唯一待办） |

### 实体关系图

```mermaid
erDiagram
    TodoTask ||--o| TodoIdempotentRecord : "创建请求幂等对应"
```

**模型说明：**
- 两实体均以 user_id 作为租户/归属隔离字段（tenant_id 场景以 user_id 承担隔离职责，含租户场景统一使用 tenant_id，本设计采用 tenant_id 字段预留并将 user_id 作为业务归属）。
- 待办事项不做物理删除，本次无状态流转，但保留 status 字段支撑后续扩展。
- 无缓存/MQ 使用：本功能为单条写入且无读放大，本项不适用，原因：无需缓存与异步消息。

## 4. 接口设计

### 4.1 oneapi（Web 控制台接口）

| 编号 | 接口名称 | 方法 | 路径 | 模块 |
|------|----------|------|------|------|
| W01 | 创建待办事项 | POST | /api/todo/task/create | 待办事项模块 |

### 4.2 OpenAPI（对外接口）

本项不适用，原因：目标用户为内部用户，仅通过 oneapi 访问，无开放平台调用方。

### 4.3 内部接口（Service 层）

| 编号 | 接口名称 | 类 | 方法签名 | 说明 |
|------|----------|------|----------|------|
| S01 | 创建待办事项 | TodoTaskService | CreateTask(ctx, CreateTaskRequest) (CreateTaskResponse, error) | 业务校验 + 幂等 + 落库 |
| S02 | 幂等记录查询 | TodoIdempotentRepository | GetByIdempotentKey(ctx, tenantId, userId, requestId) (*TodoIdempotentRecord, error) | 查询已存在幂等记录 |
| S03 | 待办事项落库 | TodoTaskRepository | Insert(ctx, *TodoTask) error | 写入 todo_task |
| S04 | 幂等记录落库 | TodoIdempotentRepository | Insert(ctx, *TodoIdempotentRecord) error | 写入 todo_idempotent |

### 4.4 集成接口（Integration 层）

本项不适用，原因：不调用外部系统，用户身份由网关头透传。

## 5. 功能模块设计

### 5.1 待办事项模块（todo）

全局约定：错误码格式 `TODO_{SEQ}`；通用出参结构 `{result, msg, data}`，其中 result 为结果码（成功为 "OK"），msg 为提示信息，data 为业务数据。

#### 5.1.1 表结构设计

##### 5.1.1.1 todo_task（待办事项表）

| 字段名 | 数据类型 | 约束 | 默认值 | 说明 |
|--------|----------|------|--------|------|
| id | bigint | PK, 自增 | - | 系统自增主键 |
| tenant_id | bigint | NOT NULL | 0 | 租户 ID（默认 0 表示单租户/内部场景） |
| user_id | bigint | NOT NULL | 0 | 待办归属用户 ID |
| task_title | varchar(128) | NOT NULL | '' | 事项名称 |
| task_desc | varchar(1024) | NOT NULL | '' | 事项描述 |
| status | tinyint | NOT NULL | 0 | 状态：0 待完成（预留） |
| request_id | varchar(64) | NOT NULL | '' | 创建请求幂等键 |
| is_deleted | tinyint | NOT NULL | 0 | 逻辑删除标识：0 未删除 |
| gmt_create | datetime | NOT NULL | CURRENT_TIMESTAMP | 创建时间 |
| gmt_modified | datetime | NOT NULL | CURRENT_TIMESTAMP | 修改时间 |

**索引：**
- PK: `pk_todo_task` (id)
- UK: `uk_todo_task_user_request` (tenant_id, user_id, request_id)
- IDX: `idx_todo_task_user_create` (tenant_id, user_id, gmt_create)

##### 5.1.1.2 todo_idempotent（创建幂等记录表）

| 字段名 | 数据类型 | 约束 | 默认值 | 说明 |
|--------|----------|------|--------|------|
| id | bigint | PK, 自增 | - | 系统自增主键 |
| tenant_id | bigint | NOT NULL | 0 | 租户 ID |
| user_id | bigint | NOT NULL | 0 | 用户 ID |
| request_id | varchar(64) | NOT NULL | '' | 幂等键 |
| task_id | bigint | NOT NULL | 0 | 幂等键对应的待办事项 ID |
| gmt_create | datetime | NOT NULL | CURRENT_TIMESTAMP | 创建时间 |
| gmt_modified | datetime | NOT NULL | CURRENT_TIMESTAMP | 修改时间 |

**索引：**
- PK: `pk_todo_idempotent` (id)
- UK: `uk_todo_idempotent_user_request` (tenant_id, user_id, request_id)

##### 5.1.1.3 枚举与常量定义

| 枚举名称 | 取值 | 含义 | 关联字段 |
|----------|------|------|----------|
| TodoStatus | 0 | 待完成（本次仅初始值，无流转） | todo_task.status |
| DeletedFlag | 0 / 1 | 0 未删除 / 1 已删除 | todo_task.is_deleted |
| ErrorCode | TODO_001 / TODO_002 / TODO_003 / TODO_004 / TODO_005 | 见 5.1.2 错误码表 | 接口响应 result |

#### 5.1.2 接口详细设计

##### W01 创建待办事项

- **URI**: POST /api/todo/task/create
- **描述**: 为当前登录用户新增一条待办事项，返回待办 ID。
- **鉴权**: 需登录态（网关校验并透传 X-User-Id / X-Tenant-Id）。
- **入参**:

| 参数名称 | 类型 | 是否必填 | 描述 |
|----------|------|----------|------|
| taskTitle | String | 是 | 事项名称，去首尾空白后 1–128 字符，不可全空白 |
| taskDesc | String | 否 | 事项描述，0–1024 字符，默认空串 |
| requestId | String | 是 | 客户端生成的幂等键，1–64 字符，仅字母数字下划线中划线 |

- **出参**:

| 参数名称 | 类型 | 描述 |
|----------|------|------|
| result | String | 结果码，成功为 OK，失败为 TODO_xxx |
| msg | String | 提示信息 |
| data | Object | 业务数据 |
| data.taskId | Long | 新建待办事项 ID（幂等重复提交时返回首次创建的 taskId） |

- **错误码**:

| 错误码 | 说明 |
|--------|------|
| OK | 成功 |
| TODO_001 | 事项名称为空或长度超限 |
| TODO_002 | 事项描述长度超限 |
| TODO_003 | 幂等键缺失或格式非法 |
| TODO_004 | 未获取到登录用户身份 |
| TODO_005 | 系统内部错误 / 写入失败 |

- **业务规则**: R01 名称必填且去空白后非空；R02 描述允许为空但长度受限；R03 幂等键必填且格式合法；R04 同一用户同一幂等键重复请求返回首次创建结果；R05 默认状态为 0（待完成）；R06 需登录态，记录 user_id。
- **请求示例**:
```json
{
  "taskTitle": "提交季度总结",
  "taskDesc": "整理 Q4 项目进展与下季度计划",
  "requestId": "req-20261215-0001"
}
```
- **响应示例**:
```json
{
  "result": "OK",
  "msg": "SUCCESS",
  "data": {
    "taskId": 10001
  }
}
```

#### 5.1.3 子功能详细设计

##### 5.1.3.1 新增待办事项（F01、F02、F03、F04）

- 处理时序图
```mermaid
sequenceDiagram
    participant C as 内部用户
    participant Ctrl as TodoTaskController
    participant Svc as TodoTaskService
    participant Repo as TodoTaskRepository
    participant IdemRepo as TodoIdempotentRepository
    participant DB as MySQL

    C->>+Ctrl: POST /api/todo/task/create
    Ctrl->>Ctrl: 解析请求 + 基础格式校验（R01–R03）
    Ctrl->>+Svc: CreateTask(ctx, req)
    Svc->>Svc: 读取用户上下文，校验登录态（R06）
    Svc->>+IdemRepo: GetByIdempotentKey(tenantId, userId, requestId)
    IdemRepo->>+DB: SELECT todo_idempotent
    DB-->>-IdemRepo: 记录/空
    IdemRepo-->>-Svc: 命中则返回 taskId（R04）
    Svc->>+Repo: Insert(todo_task)
    Repo->>+DB: INSERT todo_task
    DB-->>-Repo: 返回 id
    Repo-->>-Svc: taskId
    Svc->>+IdemRepo: Insert(todo_idempotent task_id=taskId)
    IdemRepo->>+DB: INSERT todo_idempotent
    DB-->>-IdemRepo: 成功（唯一键冲突则回查）
    IdemRepo-->>-Svc: ok
    Svc-->>-Ctrl: CreateTaskResponse{taskId}
    Ctrl-->>-C: {result:"OK", data:{taskId}}
```

**业务规则：**
| 规则编号 | 规则描述 | 校验时机 | 不满足时的处理 |
|----------|----------|----------|--------------|
| R01 | task_title 去首尾空白后长度 1–128 字符 | 创建时 | 返回 TODO_001，提示「事项名称为空或超长」 |
| R02 | task_desc 长度 0–1024 字符，可为空 | 创建时 | 返回 TODO_002，提示「事项描述超长」 |
| R03 | request_id 必填，长度 1–64，符合 `^[A-Za-z0-9_-]+$` | 创建时 | 返回 TODO_003，提示「幂等键缺失或格式非法」 |
| R04 | 同一 (tenant_id, user_id, request_id) 已存在有效待办时返回原 task_id，不新建 | 创建时 | 直接返回成功与原 taskId |
| R05 | 新建记录 status 固定 0、is_deleted 固定 0、user_id 取当前登录用户 | 创建时 | 系统内部错误 TODO_005 |
| R06 | 必须存在登录用户上下文 | 创建时 | 返回 TODO_004 |
| R07 | 请求体总大小 ≤ 8KB，JSON 格式合法 | 创建时 | 返回 TODO_005（参数解析失败） |

**异常场景：**
| 异常场景 | 处理方式 |
|----------|----------|
| 用户未登录/网关未透传身份 | 返回 TODO_004，不落库 |
| 同一幂等键并发提交 | 唯一索引冲突后回查 todo_idempotent，返回已存在 taskId（成功） |
| INSERT todo_task 失败 | 事务回滚，返回 TODO_005 |
| INSERT todo_idempotent 唯一键冲突 | 回查已存在记录返回 taskId；若与本次 taskId 不一致，逻辑删除本次 task 并返回原 taskId |
| 数据库连接异常/超时 | 返回 TODO_005，记录错误日志与指标，不重试（写路径由客户端重试+幂等键保证安全） |
| 请求体非法 JSON / 字段类型不匹配 | 返回 TODO_005，不落库 |

**并发控制：**
- 并发场景：同一用户携带相同 requestId 并发提交，或不同 requestId 并发创建。
- 控制策略：数据库唯一索引 `uk_todo_task_user_request` + `uk_todo_idempotent_user_request` 兜底幂等；创建待办与写幂等记录置于同一本地事务，冲突时回查返回既有结果。不同 requestId 的并发创建互不冲突，无需分布式锁。

**状态机设计：**
本版本仅创建、无状态流转，实体 status 字段恒为 0（待完成），不设状态机图。本项不适用，原因：最小闭环仅创建，无状态变更入口（预留 status 字段用于后续扩展）。

**技术选型对比（幂等实现）：**
| 方案 | 优点 | 缺点 | 结论 |
|------|------|------|------|
| 方案A 唯一索引 + 幂等表 | 实现简单、无外部依赖、强一致、天然支持并发 | 多一次写入 | 推荐 |
| 方案B Redis SETNX 幂等 | 性能高、可防重入 | 引入缓存依赖，缓存失效/丢数据导致幂等破坏，需额外补偿 | 不采用 |
| 方案C 无幂等，靠客户端防重复点击 | 零成本 | 重复提交不可控，产生脏数据 | 不采用 |

**模块自检：**
- 完备性对账：F01→W01/S01；F02→R01/R02/R03/R07；F03→R05/R06 及 user_id 字段；F04→R04、todo_idempotent 表。全部覆盖。
- 过度设计检查：未引入缓存、MQ、外部集成；status 字段为后续扩展预留且不暴露变更接口，无过度设计。

## 6. 非功能性需求设计

### 6.1 高可用性
- 服务无状态、多实例跨机房部署；MySQL 主从高可用。
- 无外部下游依赖，不存在第三方降级问题。
- 网关或认证服务异常时，接口返回 TODO_004，不影响其他功能。

### 6.2 可扩展性
- 无状态设计支持水平扩缩容；分层结构（Controller–Service–Repository）便于后续增加查询/编辑/删除接口。
- 数据表预留 status、is_deleted、tenant_id 字段，便于后续状态流转与多租户扩展。

### 6.3 稳定性/可靠性
- 写入使用本地事务保证 todo_task 与 todo_idempotent 一致性。
- 唯一索引兜底幂等，重复请求结果稳定。
- 数据库写失败返回 TODO_005，不产生半成品数据。

### 6.4 安全性设计
#### 6.4.1 账户系统方案
- 复用内部统一认证/网关鉴权，本服务不自建登录注册；用户身份通过网关透传（X-User-Id / X-Tenant-Id），假设待确认。

#### 6.4.2 授权&访问控制
##### 6.4.2.1 是否实现水平权限检查
- 创建接口强制以当前登录用户身份写入 user_id，不接受入参指定 user_id；幂等键唯一性按 (tenant_id, user_id, request_id) 维度隔离，防止跨用户读取他人幂等结果。
##### 6.4.2.2 是否实现垂直权限检查
- 本项不适用，原因：内部用户均具备创建待办权限，无角色细分需求。
##### 6.4.2.3 是否检查登录态
- 全局统一拦截器校验登录态，白名单不包含 /api/todo/**。

#### 6.4.3 数据防护方案
##### 6.4.3.1 是否对敏感数据加密存储
- 本项不适用，原因：待办名称与描述为普通业务文本，不含身份证、手机号、账密等敏感信息。仍按安全要求对输入做长度校验和内容转义防 XSS（展示侧转义）。
##### 6.4.3.2 是否对敏感数据展示进行脱敏
- 本项不适用，原因：无敏感字段；日志打印仅记录 taskId、userId（ID 类字段），不打印完整描述文本。

#### 6.5 监控/统计/日志/告警
- 指标：接口 QPS、成功率、P99 耗时、TODO_001~TODO_005 各错误码计数、幂等命中次数。
- 日志：记录请求 traceId、userId、taskId、结果码，不记录完整任务描述。
- 告警：错误率 > 5% 持续 5 分钟告警；MySQL 连接池耗尽告警。

## 7. 变更三板斧

### 7.1 可监控
- 关键埋点：创建接口调用量、成功/失败率、耗时分位、幂等命中率、数据库写入失败数；均通过应用指标上报与日志采集实现。
- 告警规则见 6.5。

### 7.2 可灰度
- 本功能为全新接口，无存量逻辑，无需按租户尾号灰度；采用分批发布（先单实例验证再全量）。如后续需要，可按 userId 尾号在网关层做路由灰度。

### 7.3 可应急
- 保留功能开关 `todo.task.create.enabled`，异常时关闭后接口快速返回 TODO_005（或降级提示），避免持续写入异常数据。
- 应用支持快速回滚到上一版本；本功能无数据兼容问题，回滚不影响既有数据（表为新增表，不删除）。回滚时需确认上下游无强依赖（本次无下游调用，风险低）。

---

## 附：方案检查（Step 9 Checklist）

| # | 检查项 | 结论 | 说明 |
|---|--------|------|------|
| 1 | 模块划分合理性 | 通过 | 单模块单一职责，无循环依赖 |
| 2 | 依赖关系合理性 | 通过 | 仅依赖 MySQL 与网关身份透传 |
| 3 | 部署单点检查 | 通过 | 应用多实例、数据库主从 |
| 4 | 表模型范式检查 | 通过 | 两表满足 1NF/2NF/3NF；无冗余字段 |
| 5 | 隐私安全检查 | 通过（不适用） | 无敏感字段 |
| 6 | 接口兼容性 | 通过（不适用） | 新增接口，无旧调用方 |
| 7 | 表兼容性 | 通过（不适用） | 新增表 |
| 8 | 数据迁移检查 | 通过 | 新表初始化，无需存量迁移；无需初始化数据 |
| 9 | 功能点一致性 | 通过 | F01–F04 均有对应设计 |
| 10 | 表-实体一致性 | 通过 | TodoTask、TodoIdempotentRecord 均有完整表结构 |
| 11 | 接口一致性 | 通过 | W01、S01–S04 均有定义 |
| 12 | 枚举一致性 | 通过 | 枚举取值与字段说明一致 |
| 13 | 状态机完整性 | 通过（不适用） | 仅创建，无状态流转；status 恒为 0 |
| 14 | 并发风险检查 | 通过 | 唯一索引 + 幂等表，方案对比后采用方案A |
| 15 | 定时任务单点检查 | 通过（不适用） | 无定时任务 |
| 16 | 非功能性设计可行性 | 通过 | 无缓存/MQ，指标与日志可落地 |
| 17 | 可监控可行性 | 通过 | 埋点可基于应用指标与日志 |
| 18 | 可灰度可行性 | 通过 | 新接口分批发布，无需租户灰度 |
| 19 | 可应急可行性 | 通过 | 功能开关 + 版本回滚，无下游依赖 |
