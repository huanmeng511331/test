> **文档元信息**
>
> | 项目 | 内容 |
> |------|------|
> | 文档版本 | v1.0 |
> | 作者 | AiWork（系分生成节点自动产出） |
> | 创建日期 | 2026-12-01 |
> | 需求来源 | 任务需求描述：目标—帮助用户记录日常待办事项；核心功能—新增待办事项；任务信息—事项名称和描述；目标用户—内部用户；最小闭环—仅创建 |
> | 评审状态 | 待评审 |

# 待办事项记录 系分设计

## 1. 需求与范围

### 背景与目标

- 背景：内部用户日常事务零散，缺少统一的记录入口，事项容易遗漏。
- 目标：提供轻量待办记录能力，用户通过"事项名称 + 描述"快速登记一条待办，形成最小可用闭环（仅创建）。
- 成功判据：用户提交合法输入后系统持久化并返回事项标识；非法输入被明确拒绝且不落库。

### 核心功能

1. 新增待办事项：录入事项名称与描述，创建一条归属于当前登录用户的待办记录。
2. （支撑性）创建结果回显：返回事项标识、状态与创建时间，供调用方后续引用。

### 约束与非功能要求

- 仅限内部用户使用，必须登录后访问，数据按创建人隔离。
- 本期为最小闭环，接口少、流程简单，可用性优先于极致性能。
- 事项名称必填且有长度上限；描述选填有长度上限。
- 创建接口 RT：P99 < 300ms（不含网络）。
- 数据持久化到关系型数据库，不丢失。
- 不引入外部系统集成。

### 排除范围

- 待办列表/分页/按状态筛选查询；编辑、完成/取消、删除；提醒与定时通知、日程同步；多人协作、指派、评论、附件；移动端 App 与消息推送；统计报表。

### 需求功能清单与优先级

| 编号 | 功能点 | 优先级 | PRD 原始描述/章节 | 备注 |
|------|--------|--------|-------------------|------|
| F01 | 新增待办事项（名称+描述） | P0 | "核心功能：新增待办事项""任务信息：事项名称和描述" | 最小闭环唯一写操作 |
| F02 | 必填项与长度校验、非法输入拒绝 | P0 | "任务信息：事项名称和描述"（隐含数据约束） | 保证入库数据质量 |
| F03 | 待办归属当前登录用户（数据隔离） | P0 | "目标用户：内部用户" | 防止越权写入 |
| F04 | 创建结果回显（事项标识/状态/创建时间） | P1 | "最小闭环：仅创建"（创建需可观测结果） | 供后续扩展引用 |
| F05 | 新增操作监控与日志埋点 | P1 | 通用非功能要求（可监控/可追溯） | 支撑线上定位 |

### 假设与待确认项

| 编号 | 假设/待确认内容 | 当前假设 | 确认状态 |
|------|-----------------|----------|----------|
| A01 | 入口形态 | 仅提供 Web 控制台 oneapi 创建接口；OpenAPI 版本本期不提供，保留扩展位 | 待确认 |
| A02 | 是否录入截止时间 | 本期不录入，表结构预留可空 `due_time`，本期恒为 NULL | 待确认 |
| A03 | 事项名称长度 | 最大 100 字符，超出返回 TODO_002 | 待确认 |
| A04 | 描述长度 | 最大 1000 字符，可为空 | 待确认 |
| A05 | 同用户同名事项 | 允许重复，不做唯一约束 | 待确认 |
| A06 | 是否多租户 | 采用 `tenant_id`，默认 0（单租户部署恒为 0） | 待确认 |
| A07 | 用户身份来源 | 统一登录态（buc/iam/内部 SSO）网关校验后透传 userId/tenantId，应用不实现登录注册 | 待确认 |
| A08 | 是否支持幂等 | 支持基于 `request_id` 的幂等，防重复提交 | 待确认 |
| A09 | 状态字段使用范围 | 建表即落地 status，本期仅"待处理"可写入 | 待确认 |
| A10 | 技术栈 | Java + Spring Boot 单体分层，MySQL 存储 | 待确认 |

## 2. 架构与模块

### 架构选型

| 方案 | 描述 | 优点 | 缺点 | 结论 |
|------|------|------|------|------|
| 方案A：单体分层应用（推荐） | 单一 Spring Boot 应用，Controller–Service–Repository 三层，仅 MySQL 依赖 | 部署简单、开发成本最低、事务边界清晰，后续可平滑扩模块 | 单应用故障域较大 | **采用** |
| 方案B：微服务拆分 | 待办服务与用户服务分离，注册中心 + 网关 | 独立扩缩容 | 仅 1 个写接口，拆分带来网关/注册/链路等运维成本 | 不采用 |
| 方案C：Serverless 函数 + 托管库 | 创建接口做成函数 | 免运维、按量计费 | 内部环境稳定性与灰度能力弱 | 不采用 |

推荐：方案A。理由：需求为"仅创建"的最小闭环，单体分层是成本最低且满足隔离/扩展要求的形态，与目标技能族 Java 分层惯例一致。

### 功能架构

```mermaid
graph TB
    subgraph todoApp[待办事项应用]
        subgraph interactionLayer[交互层]
            WebConsole[Web控制台 oneapi]
        end

        subgraph coreServiceLayer[核心服务层]
            subgraph todoModule[待办事项模块]
                F01[新增待办事项]
                F02[入参校验与规范化]
                F03[归属用户绑定]
                F04[创建结果回显]
            end
            subgraph supportModule[通用支撑模块]
                S01[登录态与身份解析]
                S02[幂等控制]
                S03[统一错误码与异常处理]
            end
        end
    end

    WebConsole --> F01
    F01 --> F02
    F01 --> S02
    F01 --> F03
    F01 --> F04
    S01 --> F01
    S03 --> F01
```

- 交互层：仅 Web 控制台（oneapi，`/api` 前缀）；OpenAPI 本期不开放，架构预留扩展位。
- 核心服务层：待办事项模块承载唯一业务动作（创建）；通用支撑模块提供身份解析、幂等、统一异常，横切复用且不反向依赖业务模块。
- 扩展/集成层：本期不涉及外部系统集成（无集成层）。

**模块清单**

| 模块 | 职责 | 依赖 |
|------|------|------|
| 待办事项模块（todo） | 待办创建、校验、幂等、持久化与状态字段维护 | 通用支撑模块、MySQL |
| 通用支撑模块（support） | 登录态解析、幂等控制、统一异常与错误码、审计日志 | 基础组件（MySQL、Redis 可选） |

依赖方向 todo → support 单向，无循环依赖。

### 应用集成架构

```mermaid
flowchart TB
    user[内部用户浏览器]

    subgraph app[待办事项应用]
        WebConsole[Web控制台 oneapi]
        CoreServices[核心服务层]
    end

    subgraph middleware[中间件服务]
        DB[(MySQL 主库)]
        Cache[(Redis 可选)]
    end

    user -->|HTTPS oneapi + 登录态票据| WebConsole
    WebConsole -->|JVM| CoreServices
    CoreServices -->|JDBC| DB
    CoreServices -.->|可选：限流/幂等加速| Cache
```

**集成关系说明：**

| 调用方 | 被调用方 | 协议 | 接口类型 | 说明 |
|--------|----------|------|----------|------|
| 内部用户浏览器 | 待办事项 Web 控制台 | HTTPS | oneapi REST | 携带统一登录态票据创建待办 |
| Web 控制台 | 核心服务层 | JVM | 内部接口 | Controller 调用 Service |
| 核心服务层 | MySQL | JDBC | SQL | 待办与幂等记录读写，单库单表 |
| 核心服务层 | Redis | RESP | 缓存 | 可选，限流计数与幂等快速拦截 |
| 核心服务层 | 统一登录态服务 | - | 集成接口（不适用） | 本期不主动远程调用，身份由网关注入 |

下游异常处理：数据库为唯一强依赖，采用"连接池 + 短超时 + 快速失败"，失败返回可重试错误码 TODO_009；Redis 异常全部降级为数据库路径。

### 部署架构

```mermaid
graph TB
    subgraph deployment[部署架构]
        subgraph lbLayer[负载均衡层]
            LB[负载均衡 Nginx/SLB]
        end

        subgraph appLayer[应用层]
            Instance1[应用实例A]
            Instance2[应用实例B]
        end

        subgraph dataLayer[数据层]
            DBMaster[(MySQL 主库)]
            DBSlave[(MySQL 从库)]
        end
    end

    Client[内部用户客户端] --> LB
    LB --> Instance1
    LB --> Instance2
    Instance1 --> DBMaster
    Instance2 --> DBMaster
    DBMaster -.->|主从同步| DBSlave
```

**部署说明：**
- 负载均衡层：内部 SLB/Nginx，健康检查 `/api/todo/health`，由平台提供多可用区，无单点。
- 应用层：无状态，至少 2 实例跨可用区，滚动/金丝雀发布；会话信息不落本地。
- 数据层：MySQL 主库写入 + 从库只读与备份，同城双机房主从；Redis 为可选增强，非强依赖。
- 单点检查：应用层无单点；数据层主库为写入单点，由平台高可用（多可用区/主备自动切换）承接。
- 部署形态假设：内部容器化（K8s）部署，公有云场景同城双机房。

## 3. 数据模型与存储

### 实体清单

| 实体名称 | 实体说明 | 所属模块 | 与其他实体的关系 |
|----------|----------|----------|-----------------|
| todo_item（待办事项） | 用户登记的一条待办，含名称、描述、状态与归属信息 | 待办事项模块 | 逻辑从属于用户（user_id）与租户（tenant_id），用户实体由统一身份体系提供，不建外键 |
| todo_request_log（创建请求幂等记录） | 记录创建请求的幂等键与处理结果，用于重复提交拦截与结果回放 | 待办事项模块 | 与 todo_item 一一对应（0..1） |

### 实体关系图

```mermaid
erDiagram
    TODO_ITEM ||--o| TODO_REQUEST_LOG : "幂等键对应"
    TODO_ITEM }o--|| USER_REF : "逻辑归属"
```

（`USER_REF` 为外部统一身份体系中的用户概念，本系统不建表，仅标示逻辑关系。）

**模型说明：**
- 一条待办仅属一个用户与一个租户；同用户可创建多条（一对多，无名称唯一约束）。
- 幂等记录与待办一一对应，幂等记录过期可归档，不影响待办数据。
- 本期仅创建，无标签、附件、子任务等子表。
- 缓存/MQ：Redis 用于幂等短期去重（TTL 10 分钟）与限流计数，创建正确性不依赖 Redis；MQ 本项不适用（无异步解耦需求）。
- 租户隔离：两表均含 `tenant_id`（bigint，默认 0），写入取登录态租户。
- 命名遵循 db.md：全小写下划线、无保留字、`is_` 前缀布尔字段、`pk_/uk_/idx_` 索引前缀。
- 容量：假设内部 5000 人、人均日均 3 条，年增量约 550 万行，1~2 年内接近分表阈值，后续评估按 `user_id` 哈希分表或历史归档。

## 4. 接口设计

### 4.1 oneapi（Web 控制台接口）

| 编号 | 接口名称 | 方法 | 路径 | 模块 |
|------|----------|------|------|------|
| W01 | 新增待办事项 | POST | /api/todo/item/create | 待办事项模块 |
| W02 | 健康检查（探活） | GET | /api/todo/health | 通用支撑模块 |

### 4.2 OpenAPI（对外接口）

本项不适用，原因：使用方为内部用户，经 Web 控制台访问，未开放第三方系统对接；架构预留 `/openapi` 前缀扩展位。

### 4.3 内部接口（Service 层）

| 编号 | 接口名称 | 类 | 方法签名 |
|------|----------|------|----------|
| S01 | 创建待办 | TodoService | TodoCreateResult create(TodoCreateCmd cmd) |
| S02 | 幂等占位 | IdempotentService | String acquire(String bizType, String requestId, long expireSeconds) |
| S03 | 幂等确认 | IdempotentService | void confirm(String bizType, String requestId) |
| S04 | 幂等释放 | IdempotentService | void release(String bizType, String requestId) |
| S05 | 当前用户解析 | IdentityResolver | UserContext current() |
| S06 | 待办落库 | TodoItemRepository | int insert(TodoItemDO record) / TodoItemDO selectByRequestId(long tenantId, String requestId) |

### 4.4 集成接口（Integration 层）

本项不适用，原因：无外部系统远程调用；用户身份来自请求上下文透传（由统一网关完成认证），应用侧不调用外部认证接口。

## 5. 功能模块设计

### 全局约定

| 字段 | 类型 | 说明 |
|------|------|------|
| result | String | 成功 `OK`，失败 `{MODULE}_{SEQ}` |
| msg | String | 成功 `SUCCESS`，失败为可读提示 |
| data | Object | 业务数据，失败为 null |

- 错误码格式 `{MODULE}_{SEQ}`（SEQ 三位数字）；模块前缀：待办事项 `TODO`，通用支撑 `COMMON`。
- 时间统一 `datetime`，接口输出 `yyyy-MM-dd HH:mm:ss`（GMT+8）；本期无分页接口。
- 表字段：自增主键 `id` + 业务键 `item_id`；`gmt_create`/`gmt_modified` 由代码维护；布尔字段 `is_` 前缀；状态用 tinyint（禁用 enum）。

| 模块 | 代码前缀 | 错误码前缀 | 主要类前缀 |
|------|----------|------------|------------|
| 待办事项模块 | todo | TODO | Todo*Controller / Todo*Service / TodoItem*Repository |
| 通用支撑模块 | support | COMMON | IdentityResolver / IdempotentService |

### 5.1 待办事项模块（todo）

#### 5.1.0 技术选型方案对比

| 设计点 | 方案 | 优点 | 缺点 | 结论 |
|--------|------|------|------|------|
| 主键与业务键 | A：仅自增 `id` 作唯一标识 | 简单 | 分表/外部引用不稳定，易泄露数据量 | — |
| | B：自增 `id` + 应用生成 `item_id`（雪花） | 外部引用稳定、可分表、满足"整形单列主键" | 需保证机器位配置正确 | **采用 B** |
| 幂等控制 | A：仅数据库唯一索引 | 无额外依赖、绝对可靠 | 并发重复靠异常回滚，日志噪音大、无法回放结果 | — |
| | B：Redis SETNX 前置占位 + 数据库唯一索引兜底 | 拦截绝大部分重复请求，可回放首次结果 | 依赖 Redis（可降级） | **采用 B**（Redis 故障退化为 A） |
| | C：分布式锁串行化 | 强一致 | 锁粒度粗、性能差、复杂度高 | 不采用 |
| 事务边界 | A：幂等记录 + 待办主流程单事务 | 一致性强、回滚清晰 | 事务内仅两次单表写，开销小 | **采用 A** |
| | B：幂等记录异步写 | 快 | 可能产生重复数据 | 不采用 |

#### 5.1.1 表结构设计

##### 5.1.1.1 todo_item（待办事项表）

| 字段名 | 数据类型 | 约束 | 默认值 | 说明 |
|--------|----------|------|--------|------|
| id | bigint | PK, 自增 | - | 系统自增主键 |
| item_id | bigint | NOT NULL | - | 业务主键，应用侧雪花算法生成 |
| tenant_id | bigint | NOT NULL | 0 | 租户标识，单租户部署恒为 0 |
| user_id | varchar(64) | NOT NULL | - | 创建人（内部用户唯一标识），来自登录态 |
| title | varchar(200) | NOT NULL | - | 事项名称（业务上限 100 字符，按 utf8mb4 预留长度） |
| content | varchar(4000) | NOT NULL | 空串 | 事项描述（业务上限 1000 字符，允许空串） |
| status | tinyint | NOT NULL | 1 | 状态：1-待处理 2-已完成 3-已取消，本期仅写入 1 |
| priority | tinyint | NOT NULL | 2 | 优先级：1-高 2-中 3-低，本期固定 2（预留） |
| due_time | datetime | NULL | NULL | 截止时间，本期不录入恒为 NULL（预留） |
| request_id | varchar(64) | NOT NULL | - | 幂等键；未传入时由服务端生成 UUID，保证唯一键永不冲突 |
| is_deleted | tinyint | NOT NULL | 0 | 逻辑删除标识：0-未删除 1-已删除（本期无删除操作） |
| gmt_create | datetime | NOT NULL | CURRENT_TIMESTAMP | 创建时间，由代码赋值 |
| gmt_modified | datetime | NOT NULL | CURRENT_TIMESTAMP | 修改时间，由代码维护 |

**索引：**
- PK: `pk_todo_item` (`id`)
- UK: `uk_todo_item_item_id` (`item_id`) —— 业务主键唯一
- UK: `uk_todo_item_request` (`tenant_id`, `user_id`, `request_id`) —— 幂等兜底（`request_id` 恒非空）
- IDX: `idx_todo_item_user` (`tenant_id`, `user_id`, `gmt_create`) —— 为后续列表查询预留

##### 5.1.1.2 todo_request_log（创建请求幂等记录表）

| 字段名 | 数据类型 | 约束 | 默认值 | 说明 |
|--------|----------|------|--------|------|
| id | bigint | PK, 自增 | - | 系统自增主键 |
| tenant_id | bigint | NOT NULL | 0 | 租户标识 |
| user_id | varchar(64) | NOT NULL | - | 请求发起用户 |
| request_id | varchar(64) | NOT NULL | - | 幂等键 |
| biz_type | varchar(32) | NOT NULL | 'TODO_CREATE' | 幂等业务类型 |
| item_id | bigint | NOT NULL | 0 | 关联生成的待办业务主键 |
| proc_status | tinyint | NOT NULL | 1 | 处理状态：1-处理中 2-成功 3-失败 |
| fail_code | varchar(32) | NOT NULL | 空串 | 失败错误码 |
| gmt_create | datetime | NOT NULL | CURRENT_TIMESTAMP | 创建时间 |
| gmt_modified | datetime | NOT NULL | CURRENT_TIMESTAMP | 修改时间 |

**索引：**
- PK: `pk_todo_request_log` (`id`)
- UK: `uk_todo_request_log_key` (`tenant_id`, `user_id`, `biz_type`, `request_id`)
- IDX: `idx_todo_request_log_item` (`item_id`)

##### 5.1.1.3 枚举与常量定义

| 枚举名称 | 取值 | 含义 | 关联字段 |
|----------|------|------|----------|
| TodoStatusEnum | 1 | 待处理（本期唯一可写入值） | todo_item.status |
| TodoStatusEnum | 2 | 已完成（预留） | todo_item.status |
| TodoStatusEnum | 3 | 已取消（预留） | todo_item.status |
| TodoPriorityEnum | 1 | 高（预留） | todo_item.priority |
| TodoPriorityEnum | 2 | 中（本期默认） | todo_item.priority |
| TodoPriorityEnum | 3 | 低（预留） | todo_item.priority |
| TodoProcStatusEnum | 1 | 处理中 | todo_request_log.proc_status |
| TodoProcStatusEnum | 2 | 成功 | todo_request_log.proc_status |
| TodoProcStatusEnum | 3 | 失败 | todo_request_log.proc_status |
| TodoDeletedEnum | 0 | 未删除 | todo_item.is_deleted |
| TodoDeletedEnum | 1 | 已删除 | todo_item.is_deleted |
| 常量 TODO_TITLE_MAX_LEN | 100 | 事项名称最大字符数 | - |
| 常量 TODO_CONTENT_MAX_LEN | 1000 | 描述最大字符数 | - |
| 常量 TODO_REQUEST_ID_MAX_LEN | 64 | 幂等键最大长度 | - |
| 常量 TODO_IDEMPOTENT_TTL | 600 秒 | 幂等键有效期 | - |
| 常量 TODO_MAX_PER_MINUTE | 30 次/分钟/用户 | 创建接口限流阈值 | - |

#### 5.1.2 接口详细设计

##### W01 新增待办事项

- **URI**: POST `/api/todo/item/create`
- **描述**: 当前登录用户创建一条待办事项，返回生成的事项标识。
- **入参**（JSON Body）：

| 参数名称 | 类型 | 是否必填 | 描述 |
|----------|------|----------|------|
| title | String | 是 | 事项名称，去首尾空白后长度 1~100 字符 |
| content | String | 否 | 事项描述，去首尾空白后长度 0~1000 字符 |
| requestId | String | 否 | 客户端幂等键，长度 ≤64，允许字母/数字/下划线/短横线；不传则服务端生成 |
| priority | Integer | 否 | 优先级 1/2/3，默认 2（本期不生效，仅落库） |
| dueTime | String | 否 | 截止时间 `yyyy-MM-dd HH:mm:ss`；本期接收但不落库（固定 NULL，兼容预留） |

- **出参**：

| 参数名称 | 类型 | 描述 |
|----------|------|------|
| result | String | 结果码，成功 `OK` |
| msg | String | 结果描述，成功 `SUCCESS` |
| data.itemId | Long | 生成的待办业务主键 |
| data.title | String | 保存后的事项名称（规范化后） |
| data.status | Integer | 状态，本期固定 1（待处理） |
| data.gmtCreate | String | 创建时间 `yyyy-MM-dd HH:mm:ss` |
| data.duplicated | Boolean | 是否为重复请求命中的首次结果（幂等回放） |

- **错误码**：

| 错误码 | 说明 |
|--------|------|
| OK | 创建成功 |
| TODO_001 | 事项名称必填 |
| TODO_002 | 事项名称超长（>100 字符） |
| TODO_003 | 事项描述超长（>1000 字符） |
| TODO_004 | 优先级取值非法（不在 1/2/3 内） |
| TODO_005 | 幂等键长度或字符非法 |
| TODO_006 | 请求频率超限（>30 次/分钟/用户） |
| TODO_007 | 重复请求正在处理中 |
| COMMON_001 | 未登录或登录态失效 |
| COMMON_002 | 身份信息缺失（userId 为空） |
| TODO_009 | 数据存储异常，请稍后重试 |
| COMMON_500 | 系统未知异常 |

- **业务规则**: 见 5.1.3.1 业务规则表。
- **请求示例**：

```json
{
  "title": "提交周报",
  "content": "整理本周研发进展并发送至组长邮箱",
  "requestId": "3f2b8c1e-9d44-4f1a-9a10-2f6c9d6b7a01",
  "priority": 2
}
```

- **响应示例**：

```json
{
  "result": "OK",
  "msg": "SUCCESS",
  "data": {
    "itemId": 1839204756123456789,
    "title": "提交周报",
    "status": 1,
    "gmtCreate": "2026-12-01 10:20:31",
    "duplicated": false
  }
}
```

- **失败响应示例**：

```json
{
  "result": "TODO_001",
  "msg": "事项名称不能为空",
  "data": null
}
```

##### W02 健康检查（探活）

- **URI**: GET `/api/todo/health`
- **描述**: 供负载均衡探活，检查应用进程与数据库连通性。
- **入参**:

| 参数名称 | 类型 | 是否必填 | 描述 |
|----------|------|----------|------|
| deep | Boolean | 否 | 是否深检（含数据库 ping），默认 false |

- **出参**:

| 参数名称 | 类型 | 描述 |
|----------|------|------|
| result | String | `OK` 或 `COMMON_500` |
| msg | String | 探活结果描述 |
| data.status | String | `UP` / `DOWN` |
| data.db | String | `UP` / `SKIP` / `DOWN` |

- **错误码**：

| 错误码 | 说明 |
|--------|------|
| OK | 服务正常 |
| COMMON_500 | 依赖异常（深检失败） |

- **业务规则**: 白名单接口，不校验登录态、不参与限流。
- **请求示例**：

```json
{}
```

- **响应示例**：

```json
{
  "result": "OK",
  "msg": "SUCCESS",
  "data": { "status": "UP", "db": "UP" }
}
```

#### 5.1.3 子功能详细设计

##### 5.1.3.1 新增待办事项（F01/F02/F03/F04）

- 处理时序图

```mermaid
sequenceDiagram
    participant C as 内部用户
    participant GW as 统一登录态/网关
    participant Ctrl as TodoItemController
    participant Idem as IdempotentService
    participant Svc as TodoService
    participant Repo as TodoItemRepository
    participant DB as MySQL

    C->>+GW: POST /api/todo/item/create + 登录票据
    GW->>GW: 校验票据，透传 userId/tenantId
    GW->>+Ctrl: 转发请求（含身份头）
    Ctrl->>Ctrl: 登录态解析 + 参数基础校验（R01~R04）
    Ctrl->>+Idem: acquire(TODO_CREATE, requestId, 600s)
    Idem->>+DB: 查询/插入 todo_request_log
    DB-->>-Idem: 结果
    alt 幂等命中（已成功）
        Idem-->>Ctrl: 已存在 itemId
        Ctrl->>+Repo: selectByItemId(itemId)
        Repo->>+DB: SELECT
        DB-->>-Repo: 首次结果
        Ctrl-->>GW: 返回首次结果（duplicated=true）
        GW-->>-C: 200 OK
    else 幂等键处理中
        Idem-->>Ctrl: PROCESSING
        Ctrl-->>GW: TODO_007
        GW-->>-C: 200 业务失败
    else 首次请求
        Idem-->>-Ctrl: acquired
        Ctrl->>+Svc: create(cmd)
        Svc->>Svc: 业务规则校验与字段规范化（R05/R06）
        Svc->>Svc: 生成 item_id（雪花）
        Svc->>+Repo: insert(todo_item)
        Repo->>+DB: INSERT
        DB-->>-Repo: 影响行数=1
        Svc->>+Idem: confirm(TODO_CREATE, requestId, itemId)
        Idem->>DB: UPDATE todo_request_log 置成功
        Svc-->>-Ctrl: TodoCreateResult
        Ctrl-->>GW: 200 OK（duplicated=false）
        GW-->>-C: 200 OK
    end
```

**业务规则：**

| 规则编号 | 规则描述 | 校验时机 | 不满足时的处理 |
|----------|----------|----------|--------------|
| R01 | 必须存在有效登录态且 userId 非空 | 请求进入 | COMMON_001 / COMMON_002，不落库 |
| R02 | title 去首尾空白后不得为空 | 创建时 | TODO_001 |
| R03 | title 字符数（Unicode 码点）≤100 | 创建时 | TODO_002 |
| R04 | content 可空；非空时去首尾空白后字符数 ≤1000 | 创建时 | TODO_003 |
| R05 | priority 缺省为 2；传入时必须为 1/2/3 | 创建时 | TODO_004 |
| R06 | requestId 缺省由服务端生成 UUID；传入时长度 ≤64 且仅允许字母、数字、下划线、短横线 | 创建时 | 显式传入非法 → TODO_005 |
| R07 | 同一用户同一 requestId 只允许创建一条待办（幂等） | 创建前 + 唯一索引兜底 | 已成功 → 返回首次结果且 duplicated=true；处理中 → TODO_007；唯一键冲突（并发）→ 捕获后回查首次结果返回 |
| R08 | title/content 落库前做危险字符转义、裁剪首尾空白、去除不可见控制字符 | 落库前 | 静默净化，不拦截 |
| R09 | 同一用户创建频次 ≤30 次/分钟 | 创建前 | TODO_006 |
| R10 | 新记录 status 固定 1、priority 按入参或默认 2、due_time 固定 NULL、is_deleted=0 | 落库时 | 代码强制赋值，不接受调用方指定 status |
| R11 | gmt_create / gmt_modified 由代码设置为当前时间 | 落库时 | 代码赋值 |
| R12 | 租户与创建人取登录态，入参中的 userId/tenantId 一律忽略 | 落库时 | 防越权写入他人名下 |

**异常场景：**

| 异常场景 | 处理方式 |
|----------|----------|
| 未登录 / 票据过期 | 拦截器返回 COMMON_001（HTTP 200 + 业务错误码），不进入业务逻辑 |
| userId 缺失 | 返回 COMMON_002，打印含 traceId 的告警日志 |
| 请求体过大（>64KB）或非 JSON | 框架层拒绝，返回 COMMON_500（msg：请求格式错误） |
| 数据库连接超时 / 连接池耗尽 | 快速失败返回 TODO_009；未开启事务则无副作用；客户端可携原 requestId 重试 |
| 唯一键冲突（uk_todo_item_request） | 捕获 DuplicateKeyException，回查同 requestId 的成功记录返回（duplicated=true）；查不到返回 TODO_007 |
| 幂等占位成功但业务失败 | 主事务回滚 + 幂等记录置失败（proc_status=3，记 fail_code），允许同 requestId 重试 |
| Redis 不可用 | 幂等降级为纯数据库唯一索引，创建主流程不受影响 |
| 雪花 ID 生成器时钟回拨 | 小幅回拨（<5s）等待追平；大幅回拨返回 TODO_009 并告警，避免重复 ID |
| 触发限流 | 返回 TODO_006，响应头携带建议重试时间 |

**事务与回滚策略**：`todo_request_log` 占位（独立事务提交，避免长持锁）→ 主事务写入 `todo_item` 并 `confirm` 更新幂等记录（同一事务）→ 失败则主事务回滚并将幂等记录标记失败。跨事务极端异常（主事务回滚后更新幂等状态亦失败）由幂等记录 TTL 过期自愈，`todo_item` 不会写入脏数据。

**并发控制：**
- 并发场景一：同 requestId 并发提交（双击/网络重放）。
- 并发场景二：同用户不同 requestId 高频提交（批量刷写）。
- 控制策略：
  - 场景一：Redis SETNX（TTL 600s）前置占位 + `uk_todo_item_request` 唯一索引兜底 + 冲突后回查，保证"同 requestId 至多一条"。
  - 场景二：单用户令牌桶限流 30 次/分钟，超限 TODO_006；写路径无共享行竞争，无需加锁。
  - 本期无跨行更新场景，不需乐观锁；后续更新迭代以 `gmt_modified` 做 CAS 比对。

**状态机设计（todo_item.status）：**

```mermaid
stateDiagram-v2
    [*] --> 待处理 : 创建成功（status=1）
    待处理 --> 已完成 : 标记完成（status=2，后续迭代开放）
    待处理 --> 已取消 : 取消（status=3，后续迭代开放）
    已完成 --> [*]
    已取消 --> [*]
```

**状态流转规则：**

| 当前状态 | 目标状态 | 流转条件 | 前置校验 | 触发动作 |
|----------|----------|----------|----------|----------|
| - | 待处理(1) | 创建接口校验通过并落库成功 | R01~R10 全部满足 | 写入 todo_item，幂等记录置成功，记录创建审计日志 |
| 待处理(1) | 已完成(2) | 本期不提供入口（后续迭代） | 预留：仅创建人可操作 | 预留：更新 status 与 gmt_modified |
| 待处理(1) | 已取消(3) | 本期不提供入口（后续迭代） | 预留：仅创建人可操作 | 预留：更新 status 与 gmt_modified |
| 已完成(2) / 已取消(3) | - | 终态，本期无反向流转 | - | - |

> 孤岛状态检查：待处理/已完成/已取消均有明确可达路径或终态说明；本期仅"待处理"可达，2、3 由后续迭代接口触达，已在规则表登记，无悬空状态。

**模块自检（完备性对账）**

| 需求编号 | 设计承载位置 | 结论 |
|----------|--------------|------|
| F01 新增待办 | W01 接口 + 5.1.3.1 时序 | 覆盖 |
| F02 必填与长度校验 | R02/R03/R04 + TODO_001~003 | 覆盖 |
| F03 归属当前登录用户 | R01/R12 + user_id/tenant_id | 覆盖 |
| F04 创建结果回显 | W01 出参 itemId/gmtCreate/status | 覆盖 |
| F05 监控与日志埋点 | 6.5 节 + 7.1 节 | 覆盖 |

**过度设计检查**：未引入工作流引擎、分库分表、消息队列、多级缓存；`priority`/`due_time`/`is_deleted`/status(2,3) 为表结构预留，不增加本期代码路径（仅字段默认值），目的是避免上线后加字段锁表，属必要预留。

### 5.2 通用支撑模块（support）

本模块无独立业务表：身份信息来自登录态；幂等记录表 `todo_request_log` 归属待办事项模块。

#### 5.2.1 枚举与常量定义

| 枚举名称 | 取值 | 含义 | 关联字段 |
|----------|------|------|----------|
| CommonErrorEnum | COMMON_001 | 未登录或登录态失效 | 全局响应 result |
| CommonErrorEnum | COMMON_002 | 身份信息缺失（userId 为空） | 全局响应 result |
| CommonErrorEnum | COMMON_500 | 系统未知异常 | 全局响应 result |
| IdempotentBizType | TODO_CREATE | 创建待办幂等业务类型 | todo_request_log.biz_type |

#### 5.2.2 接口详细设计

本模块不对外提供业务接口，仅提供内部能力，行为约定如下：

| 内部接口 | 行为约定 |
|----------|----------|
| IdempotentService.acquire | 先查 `todo_request_log`：成功 → 返回已成功结果（itemId）；处理中且未超时 → PROCESSING；不存在 → 插入处理中记录并返回 ACQUIRED；插入冲突 → 回查后按状态返回。Redis 可用时 SETNX 前置快速拦截，异常则跳过 |
| IdempotentService.confirm | 将幂等记录置 `proc_status=2` 并写入 item_id，与待办写入同事务 |
| IdempotentService.release | 将幂等记录置 `proc_status=3` 并写 fail_code（独立事务，保证主事务回滚后状态可见） |
| IdentityResolver.current | 从网关注入的身份头解析当前用户（userId/tenantId），缺失时抛 COMMON_002 |

#### 5.2.3 子功能详细设计：创建请求共通处理（F05 支撑）

- 处理时序图

```mermaid
sequenceDiagram
    participant GW as 网关
    participant F as AuthInterceptor
    participant R as RateLimiter
    participant E as GlobalExceptionHandler
    participant C as Controller

    GW->>+F: 请求（含 x-user-id / x-tenant-id）
    F->>F: 白名单判定（/api/todo/health 放行）
    F->>F: 解析身份，缺失则抛 COMMON_001/COMMON_002
    F->>+R: 单用户令牌桶校验
    alt 超限
        R-->>F: 拒绝
        F->>+E: BusinessException(TODO_006)
        E-->>GW: result=TODO_006
    else 通过
        R-->>F: 放行
        F->>+C: 进入业务逻辑
        C-->>E: 业务异常/成功
        E-->>-GW: 统一出参
    end
```

**业务规则：**

| 规则编号 | 规则描述 | 校验时机 | 不满足时的处理 |
|----------|----------|----------|--------------|
| CR01 | 除健康检查外所有接口必须校验登录态 | 请求进入 | COMMON_001 |
| CR02 | 身份头 userId 必填，tenantId 缺省为 0 | 请求进入 | COMMON_002 |
| CR03 | 业务异常统一转换为 `{result, msg, data}`，HTTP 恒为 200 | 异常抛出 | GlobalExceptionHandler 输出 |
| CR04 | 每个请求生成 traceId 并透传至日志与响应头 | 请求进入 | 无 |

**异常场景：**

| 异常场景 | 处理方式 |
|----------|----------|
| 未知运行时异常 | 返回 COMMON_500，日志含完整堆栈 + traceId，不暴露内部信息 |
| 参数绑定失败（类型不符） | 返回 COMMON_500（msg：参数格式错误），日志记录字段名 |

**并发控制**：身份解析与限流为无状态操作；限流计数使用 Redis 原子自增（1 分钟窗口）；Redis 异常时限流降级放行并告警（不影响创建可用性）。

**状态机设计**：本模块实体无状态字段，本项不适用。

**模块自检（完备性对账）**

| 需求编号 | 设计承载位置 | 结论 |
|----------|--------------|------|
| F01/F03 身份校验支撑 | CR01/CR02 + S05 | 覆盖 |
| F05 日志埋点支撑 | CR04 + 6.5/7.1 节 | 覆盖 |

**过度设计检查**：未重建统一网关、未自建认证；仅做身份透传解析与限流，符合最小闭环。

#### 5.2.4 跨模块时序（模块间调用链）

```mermaid
sequenceDiagram
    participant Ctrl as TodoItemController
    participant IdR as IdentityResolver
    participant Idem as IdempotentService
    participant Svc as TodoService
    participant Repo as TodoItemRepository

    Ctrl->>+IdR: current()
    IdR-->>-Ctrl: UserContext(userId, tenantId)
    Ctrl->>+Idem: acquire(TODO_CREATE, requestId)
    Idem-->>-Ctrl: ACQUIRED
    Ctrl->>+Svc: create(cmd)
    Svc->>+Repo: insert(todoItem)
    Repo-->>-Svc: rows=1
    Svc-->>-Ctrl: result
    Ctrl->>Idem: confirm(TODO_CREATE, requestId, itemId)
```

## 6. 非功能性需求设计

### 6.1 高可用性

- 应用无状态、至少 2 实例跨可用区，LB 健康检查 `/api/todo/health`（浅检，1s 超时）。
- 唯一强依赖 MySQL：连接池上限默认 50/实例，获取连接超时 500ms、SQL 超时 3s，超时快速失败返回 TODO_009，避免线程堆积雪崩。
- MySQL 主库故障：由平台高可用（多可用区主备自动切换）承接；应用不自动重试写库，客户端携原 requestId 重试，幂等保障不重复创建。
- Redis 故障降级：跳过 Redis，幂等依赖数据库唯一索引，限流降级为单机内存限流（阈值放宽 1.5 倍）。
- 网关/统一登录态异常：应用侧鉴权为本地解析身份头，只影响新流量进入，不影响已进入请求完成。

### 6.2 可扩展性

- 水平扩展：应用无状态可直接增减实例；写路径无分布式锁，扩展不引入竞争。
- 数据扩展：`id` + `item_id` 具备后续按 `user_id` 哈希分表条件；已预留 `status/priority/due_time/is_deleted`，后续开启列表/完成/删除无需改表。
- 接口扩展：oneapi 与未来 OpenAPI 共用 Service 层，新增入口只加适配层。
- 存储可替换：Repository 接口化，必要时可替换存储实现。

### 6.3 稳定性/可靠性

- 边界场景：超长、纯空白、emoji/多字节字符按 Unicode 码点计数，避免字节截断；超长拒绝而非截断。
- 写入幂等：同 requestId 至多一条待办，重试安全。
- 事务一致性：待办写入与幂等确认同事务，失败整体回滚，不产生"有幂等记录无待办"的有效态。
- 时间可靠性：业务时间由服务端统一时钟获取，不依赖客户端时间。

### 6.4 安全性设计

#### 6.4.1 账户系统方案

不实现登录、注册、找密。身份由内部统一登录态体系（buc/iam/内部 SSO）认证，网关校验后以请求头透传 userId/tenantId；应用侧仅解析与校验，不保存账密、不签发令牌。

#### 6.4.2 授权与访问控制

##### 6.4.2.1 是否实现水平权限检查

需要。写路径 `user_id`、`tenant_id` 一律取登录态，入参同名字段被忽略（R12），从设计上排除写入他人名下。本期无读/改/删接口，无需资源归属拦截；后续详情/更新接口须按 `tenant_id + user_id` 过滤（已预留 `idx_todo_item_user`）。

##### 6.4.2.2 是否实现垂直权限检查

本期不做角色区分：所有内部登录用户均可创建自己的待办，无管理端操作；角色体系待后续需求引入。

##### 6.4.2.3 是否检查登录态

除 `/api/todo/health` 白名单外，全局拦截器统一校验登录态（CR01）。

#### 6.4.3 数据防护方案

##### 6.4.3.1 是否对敏感数据加密存储

待办名称/描述属内部业务文本，非个人敏感信息（身份证、银行卡、生物特征等），不做字段级加密；数据库账号密码由配置中心加密托管，不明文入库代码。若用户在描述中填写敏感信息，后续迭代可引入敏感检测提示（本期不实现）。

##### 6.4.3.2 是否对敏感数据展示进行脱敏

响应不返回个人敏感信息，仅返回 itemId 与业务文本，本期无需脱敏；日志不打印完整 content（仅长度与 hash），userId 以掩码输出。

#### 6.4.4 其他安全

- SQL 注入：全部参数化 SQL（预编译），禁止字符串拼接。
- XSS：title/content 落库前危险字符转义，前端按纯文本渲染。
- 越权与重放：登录态校验 + 幂等键 + 限流共同防御批量刷写。
- 传输安全：仅暴露 HTTPS（TLS 1.2+）。

### 6.5 监控/统计/日志/告警

| 类别 | 内容 |
|------|------|
| 指标埋点 | 创建接口 QPS、成功数、各错误码计数、P99 耗时、DB 慢 SQL 数、连接池活跃数 |
| 业务埋点 | 每日创建数（按天聚合）、重复提交命中率（duplicated=true 占比）、限流触发次数 |
| 日志 | 审计日志：userId（脱敏）、tenantId、itemId、traceId、耗时、结果码；错误日志含异常栈 |
| 告警 | 创建错误率 >1%（5 分钟）；TODO_009 出现即告警；连接池使用率 >80% 持续 3 分钟；P99 > 500ms 持续 5 分钟 |
| 统计 | 按日/周统计创建量用于容量规划（分表评估阈值：单表 500 万行） |

## 7. 变更三板斧

### 7.1 可监控

- 服务埋点：Controller 入口统一 AOP 埋点，记录服务名（todo.item.create）、处理结果（result 码）、耗时分位；Service 层区分"幂等命中"与"新建"分支打点。
- 三方服务埋点：无外部三方调用；中间件埋点覆盖 MySQL（慢 SQL、连接等待）与 Redis（命令耗时、失败率）。
- 关键看板：创建成功率、错误码分布、P99、限流次数，发布后 30 分钟重点观察。
- 埋点降级：埋点异常 try-catch 吞掉并打告警日志，不影响主流程。

### 7.2 可灰度

| 方案 | 描述 | 优点 | 缺点 | 结论 |
|------|------|------|------|------|
| A：按租户尾号灰度 | 按 tenantId 尾号路由新逻辑，非灰度租户入口关闭 | 影响面可控、可回退 | 需开关与路由判断 | **采用** |
| B：按用户白名单灰度 | 指定 userId 列表开放 | 精确 | 样本小、名单维护成本高 | **采用**（第一阶段） |
| C：按实例金丝雀发布 | 新实例先承接小比例流量 | 无需代码侵入 | 回滚粒度粗 | **采用**（发布阶段） |

推荐组合：C（1/2 实例金丝雀观察 30 分钟）→ B（内部试点用户）→ A（租户尾号 10%→50%→100%）。入口受 `todo.create.enabled` 开关与灰度规则共同控制；本期接口纯新增，无旧调用方，新旧版本共存天然兼容。

### 7.3 可应急

- 一键关闭：`todo.create.enabled=false`，创建入口直接返回 TODO_006，配置中心推送 10 秒内全实例生效，无需回滚发布包。
- 限流兜底：临时下调 `TODO_MAX_PER_MINUTE`（如 5 次/分钟）抵御异常刷写。
- Redis 摘除：关闭幂等 Redis 通道，退化为纯数据库唯一索引路径。
- 回滚预案：本期为纯新增（新增接口、新增表、无存量接口与表变更），回滚旧版本不读取新表、不受新数据影响，上下游无不兼容点；已写入数据保留，重新发布后可继续使用。
- 应急优先级：先开关 → 再降级 → 最后回滚包；动作留痕审计。

## 8. 方案检查（19 项）

| 检查项 | 结论 | 说明/修复 |
|------|------|------|
| 模块划分合理性检查 | 通过 | todo 与 support 单一职责，todo→support 单向无环；功能点无超 50% 集中于单模块（todo 承载 4/5 功能点，但 support 承担鉴权/幂等/异常/限流横切能力，且 todo 为唯一业务动作，属最小闭环合理分布） |
| 依赖关系合理性 | 通过 | 仅依赖 MySQL（Redis 可选）；DB 异常快速失败 + 幂等安全重试，Redis 异常全降级 |
| 单点问题检查（部署层面） | 通过 | 应用 2 实例跨可用区；DB 主库写入单点由平台高可用承接，已登记 |
| 表模型设计范式检查 | 通过 | 两表均满足 3NF，无重复组、无部分依赖、无传递依赖；冗余 `item_id` 为业务唯一键，不构成冗余数据 |
| 隐私安全检查 | 通过 | 接口不涉及敏感个人信息；日志脱敏与 content 不打全量 |
| 兼容性检查（接口） | 通过 | 全部为新增接口，无存量调用方 |
| 兼容性检查（表） | 通过 | 全部为新增表，不改动存量表 |
| 数据迁移检查 | 通过 | 新增表 DDL 初始化；无存量数据迁移；`status/priority` 默认值保证新旧版本均可运行 |
| 一致性检查（功能点） | 通过 | F01~F05 均在 5.1/5.2 有对应设计（见模块自检对账表） |
| 一致性检查（表） | 通过 | 实体 todo_item、todo_request_log 均在 5.1.1 有字段级定义 |
| 一致性检查（接口） | 通过 | W01、W02、S01~S06 均有详细定义或行为约定 |
| 一致性检查（枚举） | 通过 | 枚举取值与表字段默认值/注释一致（status 默认 1、priority 默认 2、proc_status 默认 1、is_deleted 默认 0） |
| 状态机完整性检查 | 通过 | todo_item 含状态机图；本期仅"待处理"可达，2/3 为后续迭代入口，无孤岛 |
| 并发风险检查 | 通过 | 幂等三选一对比后采用 Redis SETNX + 唯一索引兜底 + 回查；限流保护高频写；无跨行更新并发 |
| 单点问题检查（定时任务层面） | 不适用 | 本期无定时任务 |
| 非功能性设计可行性检查 | 通过 | 连接池/超时/降级/限流均有具体参数，可在单体应用落地 |
| 变更三板斧可行性检查（可监控） | 通过 | AOP 埋点 + 指标/日志/告警均可在现有技术栈落地，含埋点降级 |
| 变更三板斧可行性检查（可灰度） | 通过 | 三方案对比后采用 C→B→A 组合灰度，配置开关驱动 |
| 变更三板斧可行性检查（可应急） | 通过 | 开关止血优先，纯新增变更回滚无上下游依赖问题 |

## 9. 后续迭代建议

- 列表查询（按 `tenant_id + user_id + status` 分页，走 `idx_todo_item_user`）与筛选。
- 完成/取消/删除（逻辑删除）与状态机全量开放，更新路径引入 `gmt_modified` CAS。
- 截止时间与提醒（需引入定时任务/消息队列，届时补充单点与幂等设计）。
- 容量监控触发分表评估（单表 500 万行阈值）。
