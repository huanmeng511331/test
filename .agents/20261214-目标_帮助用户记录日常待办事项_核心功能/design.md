> **文档元信息**
>
> | 项目 | 内容 |
> |------|------|
> | 文档版本 | v1.0 |
> | 作者 | AiWork（系分生成） |
> | 创建日期 | 2026-12-14 |
> | 需求来源 | 任务需求描述：目标「帮助用户记录日常待办事项」，核心功能「新增待办事项」，任务信息「事项名称和描述」，目标用户「内部用户」，最小闭环「仅创建」 |
> | 评审状态 | 待评审 |

# 待办事项（新增待办）系分设计

## 1. 需求与范围

### 1.1 背景与目标

内部用户的待办信息目前散落在聊天工具与个人笔记中，难以统一记录与追溯。本次建设统一的待办事项记录能力：用户填写「事项名称 + 描述」即可登记一条待办，系统持久化并返回唯一标识，为后续查询、完成、统计能力奠定基础。

**本期目标（最小闭环）**：仅交付「新增待办事项」的创建闭环——可创建、可持久化、可回读、可归属到创建人。

### 1.2 核心功能

| 编号 | 功能点 | 说明 |
|------|--------|------|
| F01 | 新增待办事项 | 用户提交事项名称、描述，系统校验后落库并返回待办 ID |
| F02 | 待办事项字段校验 | 名称必填、长度限制；描述可选、长度限制；非法输入返回明确错误码 |
| F03 | 待办归属与租户隔离 | 记录创建人 owner_id 与 tenant_id，禁止跨租户/跨用户越权访问 |
| F04 | 创建幂等 | 客户端可传 request_id，重复提交不产生多条待办，返回首次创建结果 |
| F05 | 创建结果查询（回读校验） | 创建成功后可按待办 ID 查询本人待办详情，验证写入结果 |

### 1.3 约束与非功能要求

| 类别 | 要求 |
|------|------|
| 性能 | 创建接口 P99 ≤ 200ms（不含网络），单机 QPS ≥ 200 |
| 可用性 | 应用多副本、DB 主从；单实例故障不影响可用性；目标 99.9% |
| 一致性 | 单表写入 + 本地短事务，Read Committed 隔离级别，无需分布式事务 |
| 安全 | 登录态校验；水平权限（owner/tenant 隔离）；参数化查询防注入；日志脱敏 |
| 扩展性 | 表结构与接口为后续「列表/完成/取消/提醒」预留 status、version、is_deleted 字段 |
| 兼容性 | 全新接口、新增表，无旧版本兼容负担 |
| 容量 | 单表预计 2 年内 < 500 万行，本期不分表 |

### 1.4 排除范围

| 排除项 | 说明 |
|--------|------|
| 待办列表/分页查询、搜索 | 后续版本 |
| 修改、完成、取消、删除待办 | 后续版本，本期仅预置 status 字段 |
| 提醒/通知（站内信、IM、邮件） | 后续版本 |
| 优先级、截止时间、标签、附件 | 需求未提及，不纳入 |
| 多人协作/指派人/共享待办 | 需求未提及 |
| 外部系统集成 | 无 |
| 前端页面 | 本系统仅提供 API；控制台页面由前端另行建设 |

### 1.5 需求功能清单与优先级

| 编号 | 功能点 | 优先级 | 需求原始描述/章节 | 备注 |
|------|--------|--------|-------------------|------|
| F01 | 新增待办事项 | P0 | 「核心功能：新增待办事项」 | 最小闭环主链路 |
| F02 | 待办事项字段校验 | P0 | 「任务信息：事项名称和描述」 | 名称必填，描述选填 |
| F03 | 待办归属与租户隔离 | P0 | 「目标用户：内部用户」 | 内部多用户共享系统 |
| F04 | 创建幂等 | P1 | 「最小闭环：仅创建」 | 防网络重试重复创建，成本低 |
| F05 | 创建结果查询 | P1 | 「帮助用户记录日常待办事项」 | 验证记录已成功保存 |

### 1.6 假设与待确认项

| 编号 | 假设/待确认内容 | 当前假设 | 确认状态 |
|------|-----------------|----------|----------|
| A01 | 事项名称、描述是否必填 | 名称必填（trim 后 1~128 字符），描述选填（≤1024 字符） | 待确认 |
| A02 | 是否支持多人共享同一待办 | 不支持，待办归属创建人 | 待确认 |
| A03 | 是否多租户 | 需要，默认 tenant_id（单租户部署时为固定值），表结构预留 | 待确认 |
| A04 | 待办是否有状态 | 有，创建后 status=0（待办中），本期不提供状态流转接口 | 待确认 |
| A05 | 接口形态（oneapi / OpenAPI） | OpenAPI（/openapi），内部系统调用；控制台接口后续复用同一领域服务 | 待确认 |
| A06 | 是否允许同名待办重复创建 | 允许（同名不同事项属合法业务） | 待确认 |
| A07 | 认证体系 | 复用公司统一登录态（网关透传 userId/tenantId），本系统不实现注册登录 | 待确认 |
| A08 | 技术栈 | 按 dtazziboot Java 分层范式（Controller–Service–Repository）描述；仓库现有 Go 代码仅作现状参考 | 待确认 |
| A09 | 架构文档基线 | 仓库无 SSOT.md / ARCHITECTURE.md / 模块文档，按全新系统全量设计 | 待确认 |

## 2. 架构与模块

### 2.1 架构选型对比

| 方案 | 描述 | 优点 | 缺点 | 结论 |
|------|------|------|------|------|
| 方案A 单体分层 | 单应用，Controller–Service–Repository 分层，单 MySQL | 改动最小、部署简单、事务本地化、内部用户量级足够 | 后续规模扩大需拆分 | **推荐** |
| 方案B 微服务 | 待办服务独立部署 + 注册中心 + 配置中心 | 独立扩缩容 | 最小闭环收益不足，运维成本高 | 不采用 |
| 方案C 纯 Serverless 函数 | 函数 + 托管 DB | 无运维 | 团队无现成实践，登录态/观测能力需重搭 | 不采用 |

**推荐方案A，直接采用。** 理由：需求为「仅创建」最小闭环，功能单一；单体分层符合团队 Controller–Service–Repository 范式，风险最低、改动最小；模块边界按待办域划分，后续可平滑演进为独立服务。

### 2.2 功能架构

```mermaid
graph TB
    subgraph todoApp[待办事项应用]
        subgraph interactionLayer[交互层]
            OpenAPIGateway[OpenAPI网关 /openapi]
            WebConsole[Web控制台 /api（后续版本）]
        end

        subgraph coreServiceLayer[核心服务层]
            subgraph todoModule[待办模块 todo]
                F01[F01 新增待办事项]
                F02[F02 待办事项字段校验]
                F03[F03 待办归属与租户隔离]
                F04[F04 创建幂等]
                F05[F05 创建结果查询]
            end
        end

        subgraph commonLayer[公共支撑层]
            AuthInterceptor[登录态与上下文拦截器]
            ErrorHandler[全局异常与错误码处理]
            IdempotentSupport[幂等支撑组件]
        end
    end
    subgraph middleware[中间件]
        DB[(MySQL 主从)]
    end

    OpenAPIGateway --> F01
    WebConsole -.-> F01
    F01 --> F02
    F01 --> F03
    F01 --> F04
    F05 --> F03
    F01 --> AuthInterceptor
    F05 --> AuthInterceptor
    F01 --> ErrorHandler
    F01 --> DB
    F05 --> DB
```

- 交互层：对外仅提供 OpenAPI（`/openapi`）供内部系统调用；Web 控制台接口（`/api`）为后续版本规划，与 OpenAPI 共用领域服务。
- 核心服务层：仅「待办模块」，承担创建、校验、归属隔离、幂等与详情查询。
- 公共支撑层：登录态解析与上下文注入、统一出参与错误码、幂等支撑，无业务依赖。

**模块清单**

| 模块 | 职责 | 依赖 |
|------|------|------|
| 待办模块（todo） | 待办事项创建、字段校验、归属隔离、幂等、详情查询 | 公共支撑层、MySQL |
| 公共支撑层（common） | 登录态上下文解析、统一出参与错误码、幂等支撑 | 无业务依赖 |

模块依赖方向：交互层 → 待办模块 → 公共支撑层 → 中间件，单向、无循环依赖。待办模块承载本需求 100% 功能点（本期仅一个业务模块，属最小闭环合理划分，非「单模块过度集中」）。

### 2.3 应用集成架构

```mermaid
flowchart TB
    user[内部用户 / 内部系统]
    subgraph app[待办事项应用]
        OpenAPIGW[OpenAPI网关]
        CoreServices[待办模块 Core Services]
        Common[公共支撑层]
    end
    subgraph middleware[中间件服务]
        DB[(MySQL 主/从)]
        Redis[(Redis：后续版本缓存，本期不接入)]
    end
    user -->|HTTPS openapi| OpenAPIGW
    OpenAPIGW -->|JVM| CoreServices
    CoreServices -->|JVM| Common
    CoreServices -->|JDBC| DB
    CoreServices -.->|本期不接入| Redis
```

**集成关系说明：**

| 调用方 | 被调用方 | 协议 | 接口类型 | 说明 |
|--------|----------|------|----------|------|
| 内部用户/内部系统 | 待办应用 OpenAPI 网关 | HTTPS | openapi REST | 创建待办、查询待办详情 |
| 应用核心服务层 | MySQL | JDBC | SQL | 待办数据与幂等记录读写 |
| 应用核心服务层 | 统一登录/网关上下文 | Header 透传 | 认证上下文 | 获取 userId / tenantId，不新增外部调用 |
| 应用核心服务层 | Redis | Redis 协议 | - | 本期不适用，原因：创建为单库原子写入，无需缓存 |

外部系统集成点：无（本需求不涉及第三方系统）。

### 2.4 部署架构

```mermaid
graph TB
    Client[内部用户/内部系统] --> LB[负载均衡 SLB/Nginx]
    subgraph appLayer[应用层（容器化）]
        Instance1[待办应用实例A（可用区1）]
        Instance2[待办应用实例B（可用区2）]
    end
    LB --> Instance1
    LB --> Instance2
    Instance1 --> DBMaster[(MySQL 主库)]
    Instance2 --> DBMaster
    DBMaster -.->|主从同步| DBSlave[(MySQL 从库)]
```

**部署说明：**
- 负载均衡层：SLB/Nginx，健康检查探活，失败节点自动摘除。
- 应用层：容器化部署 ≥2 副本，跨可用区/同城双机房分布，应用无状态，滚动发布，无单点。
- 数据层：MySQL 主从（一主一备），主库单写；本期无缓存、无 MQ、无定时任务，不存在部署层面单点。
- 假设：公有云同城双机房；私有化场景按容器化 + 单机房主从部署并接受较低 SLA。

## 3. 数据模型与存储

### 3.1 实体清单

| 实体名称 | 实体说明 | 所属模块 | 与其他实体的关系 |
|----------|----------|----------|-----------------|
| todo_item（待办事项） | 一条待办事项，记录名称、描述、归属人、状态 | 待办模块 | 无强关联实体，通过 tenant_id + owner_id 逻辑归属用户 |
| todo_request_log（幂等请求记录） | 记录客户端幂等键与首次创建的待办 ID | 待办模块 | 与 todo_item 一对零/一 |

### 3.2 实体关系图

```mermaid
erDiagram
    TODO_REQUEST_LOG |o--o| TODO_ITEM : "幂等键映射到首次创建的待办"
```

**模型说明：**
- 系统内无用户表，用户身份来自统一登录态，用户与待办之间通过 owner_id 逻辑关联，不建物理外键（遵循 db.md 禁止外键）。
- 同一 (tenant_id, owner_id, request_id) 唯一，一个幂等键最多指向一条待办；一条待办最多被一个幂等键引用。
- 待办后续删除（下一版本）采用逻辑删除；幂等记录保留，避免幂等键复用产生歧义。
- tenant_id 为租户隔离键，owner_id 为数据归属人；所有查询必须同时携带两者（水平权限）。

### 3.3 缓存 / MQ / 存储选型

| 项 | 结论 |
|----|------|
| 缓存 | 本期不适用，原因：仅单条创建与按主键查询，直连主库成本最低 |
| MQ | 本期不适用，原因：无异步通知、削峰需求 |
| 存储引擎 | MySQL InnoDB（默认，不显式指定） |
| 隔离级别 | Read Committed |
| 字符集 | utf8mb4（库表字段一致，不单独指定） |
| 分库分表 | 本期不分；预计 2 年 < 500 万行；预留 tenant_id 便于后续水平拆分 |
| 命名规范 | 表/字段名小写+下划线、总长 < 26；pk_ / uk_ / idx_ 前缀；布尔 is_ 前缀 |

## 4. 接口设计

### 4.1 oneapi（Web 控制台接口）

| 编号 | 接口名称 | 方法 | 路径 | 模块 |
|------|----------|------|------|------|
| - | 本期不适用 | - | - | - |

说明：本期不交付控制台页面，控制台接口后续按 `/api/todo/item/create`、`/api/todo/item/get` 暴露，复用同一领域服务，无需变更领域层。

### 4.2 OpenAPI（对外接口）

| 编号 | 接口名称 | 方法 | 路径 | 模块 |
|------|----------|------|------|------|
| O01 | 新增待办事项 | POST | /openapi/todo/item/create | 待办模块 |
| O02 | 查询待办事项详情 | GET | /openapi/todo/item/get | 待办模块 |

### 4.3 内部接口（Service 层）

| 编号 | 接口名称 | 类 | 方法签名 |
|------|----------|------|----------|
| S01 | 创建待办 | TodoItemService | createTodoItem(CreateTodoItemRequest request, OperatorContext operator) : TodoItemVO |
| S02 | 查询待办详情 | TodoItemService | getTodoItemById(Long id, OperatorContext operator) : TodoItemVO |
| S03 | 幂等键查询 | TodoRequestLogService | queryByRequestId(Long tenantId, Long ownerId, String requestId) : TodoRequestLogDO |
| S04 | 幂等键登记 | TodoRequestLogService | register(Long tenantId, Long ownerId, String requestId, Long itemId) : boolean |

### 4.4 集成接口（Integration 层）

| 编号 | 接口名称 | 类 | 方法签名 | 说明 |
|------|----------|------|----------|------|
| - | 本期不适用 | - | - | 无第三方系统集成；身份来自网关透传的登录态上下文 |

### 4.5 接口通用约定

- 统一响应体 `{code, msg, data}`，成功 `code=OK`、`msg=SUCCESS`。
- 请求头：登录态票据（网关注入）、`X-Tenant-Id`（可选，缺省取登录态 tenantId）。
- URL 不携带敏感信息；`Content-Type: application/json`（查询除外）。
- 全局错误码：

| 错误码 | HTTP 状态 | 说明 |
|--------|-----------|------|
| OK | 200 | 成功 |
| SYSTEM_001 | 500 | 系统内部错误 |
| SYSTEM_002 | 503 | 依赖服务（数据库）不可用 / 功能维护中 |
| SYSTEM_003 | 429 | 请求过于频繁，被限流 |
| AUTH_001 | 401 | 未登录或登录态失效 |
| AUTH_002 | 403 | 无权限访问该资源 |

- 模块错误码（前缀 TODO）见 5.2.3。

## 5. 功能模块设计

### 5.1 全局约定

| 约定项 | 内容 |
|--------|------|
| 错误码格式 | `{MODULE}_{SEQ}`，模块前缀 `TODO`；全局通用错误 `SYSTEM_xxx`、`AUTH_xxx` |
| 成功标识 | `code="OK"`，`msg="SUCCESS"` |
| 失败标识 | `code=错误码`，`msg=用户可读中文提示`，`data=null` |
| 时间字段 | 对外 `yyyy-MM-dd HH:mm:ss`（东八区），库内 datetime |
| 分页约定 | 本期无分页接口，不适用 |
| 校验分层 | Controller 基础校验（必填/格式/长度）+ Service 业务校验 |
| 日志规范 | INFO 记入参摘要（描述截断 50 字符）与耗时；WARN 记校验失败；ERROR 记系统异常与 traceId |
| 操作人上下文 | `OperatorContext{userId, tenantId, traceId}` 由拦截器注入，业务代码不自行解析 Header |

### 5.2 待办模块（todo）

#### 5.2.0 技术选型

**主键生成**

| 方案 | 描述 | 优点 | 缺点 | 结论 |
|------|------|------|------|------|
| A 数据库自增 bigint | MySQL AUTO_INCREMENT | 符合 db.md、写入快、天然有序 | 分表需额外规划 | **推荐** |
| B 雪花 ID | 应用侧生成 64 位递增 ID | 可分片、无中心依赖 | 本期无分片需求，增加时钟回拨风险 | 不采用 |

**采用 A**：最小闭环下自增主键足够；后续若分表，可在入库前由号段服务统一分配。

**幂等实现**

| 方案 | 描述 | 优点 | 缺点 | 结论 |
|------|------|------|------|------|
| A 幂等键 + 唯一索引 | (tenant_id,owner_id,request_id) 唯一，先查后写、冲突回读 | 无外部组件、抗并发、可追溯 | 多一张表 | **推荐** |
| B Redis setnx 令牌 | 创建前抢锁 | 性能好 | 引入 Redis、锁失效仍可能重复 | 不采用 |
| C 不幂等 | 仅前端防抖 | 零成本 | 网络重试必然重复 | 不采用 |

**采用 A**：与 MySQL 单库事务天然一致，不新增中间件。

**描述字段类型**

| 方案 | 描述 | 结论 |
|------|------|------|
| A varchar(1024) | 限长 1024 字符，行内存储 | **推荐**：满足日常待办描述，避免 text 影响 buffer 命中 |
| B text | 不限长度 | 不采用：需控制行长度，需求无长文本诉求 |

#### 5.2.1 表结构设计

##### 5.2.1.1 todo_item（待办事项表）

| 字段名 | 数据类型 | 约束 | 默认值 | 说明 |
|--------|----------|------|--------|------|
| id | bigint unsigned | PK, AUTO_INCREMENT | - | 待办 ID |
| tenant_id | bigint unsigned | NOT NULL | 0 | 租户 ID |
| owner_id | bigint unsigned | NOT NULL | 0 | 创建人（归属人）用户 ID |
| title | varchar(128) | NOT NULL | '' | 事项名称 |
| description | varchar(1024) | NOT NULL | '' | 事项描述，可为空串 |
| status | tinyint unsigned | NOT NULL | 0 | 状态：0 待办中 / 1 已完成 / 2 已取消 |
| request_id | varchar(64) | NOT NULL | '' | 客户端幂等键，未传为空串 |
| version | int unsigned | NOT NULL | 0 | 乐观锁版本号，为后续更新预留 |
| is_deleted | tinyint unsigned | NOT NULL | 0 | 软删除标识：0 未删除 / 1 已删除 |
| gmt_create | datetime | NOT NULL | CURRENT_TIMESTAMP | 创建时间 |
| gmt_modified | datetime | NOT NULL | CURRENT_TIMESTAMP | 修改时间（代码维护） |

**索引：**
- PK: `pk_todo_item` (id)
- IDX: `idx_todo_owner_ctime` (tenant_id, owner_id, gmt_create) —— 为后续「我的待办列表」按时间倒序预留

**设计说明：**
- 索引列均 NOT NULL 且设默认值，满足 db.md 强制项；不使用外键、enum、timestamp；字符集跟随库（utf8mb4）。
- 字段数远小于 100 列上限；满足 1NF/2NF/3NF：无重复组、非主属性完全依赖主键、无传递依赖（tenant_id/owner_id 均为主键决定属性，无用户表信息冗余）。

##### 5.2.1.2 todo_request_log（幂等请求记录表）

| 字段名 | 数据类型 | 约束 | 默认值 | 说明 |
|--------|----------|------|--------|------|
| id | bigint unsigned | PK, AUTO_INCREMENT | - | 记录 ID |
| tenant_id | bigint unsigned | NOT NULL | 0 | 租户 ID |
| owner_id | bigint unsigned | NOT NULL | 0 | 创建人用户 ID |
| request_id | varchar(64) | NOT NULL | '' | 客户端幂等键 |
| item_id | bigint unsigned | NOT NULL | 0 | 首次创建成功的待办 ID |
| gmt_create | datetime | NOT NULL | CURRENT_TIMESTAMP | 创建时间 |
| gmt_modified | datetime | NOT NULL | CURRENT_TIMESTAMP | 修改时间 |

**索引：**
- PK: `pk_todo_request_log` (id)
- UK: `uk_todo_request_log_req` (tenant_id, owner_id, request_id) —— 幂等唯一键

**设计说明：** 仅登记非空 request_id 的请求，避免唯一键被空串占满导致误判重复。

##### 5.2.1.3 枚举与常量定义

| 枚举名称 | 取值 | 含义 | 关联字段 |
|----------|------|------|----------|
| TodoStatusEnum | 0 | 待办中（创建后初始态） | todo_item.status |
| TodoStatusEnum | 1 | 已完成（本期不可达，后续版本） | todo_item.status |
| TodoStatusEnum | 2 | 已取消（本期不可达，后续版本） | todo_item.status |
| DeletedEnum | 0 | 未删除 | todo_item.is_deleted |
| DeletedEnum | 1 | 已删除 | todo_item.is_deleted |
| TodoConst.TITLE_MAX_LEN | 128 | 事项名称最大字符数 | todo_item.title |
| TodoConst.DESC_MAX_LEN | 1024 | 事项描述最大字符数 | todo_item.description |
| TodoConst.REQUEST_ID_MAX_LEN | 64 | 幂等键最大长度 | todo_item.request_id / todo_request_log.request_id |
| TodoConst.DEFAULT_STATUS | 0 | 新建待办初始状态 | todo_item.status |

##### 5.2.1.4 模块错误码

| 错误码 | 说明 |
|--------|------|
| TODO_001 | 事项名称不能为空 |
| TODO_002 | 事项名称超长（>128 字符） |
| TODO_003 | 事项描述超长（>1024 字符） |
| TODO_004 | request_id 格式非法（长度 >64 或含非法字符） |
| TODO_005 | 待办事项不存在 |
| TODO_006 | 创建待办失败（数据库写入异常） |
| TODO_007 | 入参非法（通用字段校验失败） |

#### 5.2.2 接口详细设计

##### O01 新增待办事项

- **URI**: POST /openapi/todo/item/create
- **描述**: 创建一条归属当前登录用户的待办事项；支持幂等键，重复提交返回首次创建结果。
- **入参**:

| 参数名称 | 类型 | 是否必填 | 描述 |
|----------|------|----------|------|
| title | String | 是 | 事项名称，去首尾空格后 1~128 字符 |
| description | String | 否 | 事项描述，≤1024 字符，可为空 |
| requestId | String | 否 | 幂等键，≤64 字符，仅含字母/数字/`-`/`_`，建议 UUID；同一用户重复提交相同值只创建一次 |

- **出参**（统一响应体 `code/msg/data`，data 字段如下）:

| 参数名称 | 类型 | 描述 |
|----------|------|------|
| id | Long | 待办 ID |
| title | String | 事项名称 |
| description | String | 事项描述 |
| status | Integer | 状态，创建后为 0（待办中） |
| gmtCreate | String | 创建时间 yyyy-MM-dd HH:mm:ss |
| duplicated | Boolean | 是否命中幂等（true 表示返回历史创建结果） |

- **错误码**:

| 错误码 | 说明 |
|--------|------|
| TODO_001 | 事项名称不能为空 |
| TODO_002 | 事项名称超长（>128 字符） |
| TODO_003 | 事项描述超长（>1024 字符） |
| TODO_004 | request_id 格式非法 |
| TODO_006 | 创建待办失败（数据库写入异常） |
| TODO_007 | 入参非法（缺参/类型错误） |
| AUTH_001 | 未登录或登录态失效 |
| SYSTEM_002 | 功能维护中（应急开关关闭） |
| SYSTEM_003 | 请求过于频繁 |

- **业务规则**: 名称必填且 trim 后非空；描述可选、超长拒绝；幂等键命中时直接返回历史记录；owner_id/tenant_id 取自登录态，客户端不可指定。

- **请求示例**:
```json
{
  "title": "提交季度复盘材料",
  "description": "整理 Q4 数据并发送给组长",
  "requestId": "8f1c2b7e-4d3a-4f6e-9a11-2c0f5d7b1e33"
}
```

- **响应示例**:
```json
{
  "code": "OK",
  "msg": "SUCCESS",
  "data": {
    "id": 100231,
    "title": "提交季度复盘材料",
    "description": "整理 Q4 数据并发送给组长",
    "status": 0,
    "gmtCreate": "2026-12-14 10:21:35",
    "duplicated": false
  }
}
```

##### O02 查询待办事项详情（F05）

- **URI**: GET /openapi/todo/item/get
- **描述**: 按待办 ID 查询当前用户可见的待办详情，用于创建结果回读校验。
- **入参**:

| 参数名称 | 类型 | 是否必填 | 描述 |
|----------|------|----------|------|
| id | Long | 是 | 待办 ID，必须为正整数 |

- **出参**（统一响应体 `code/msg/data`，data 字段如下）:

| 参数名称 | 类型 | 描述 |
|----------|------|------|
| id | Long | 待办 ID |
| title | String | 事项名称 |
| description | String | 事项描述 |
| status | Integer | 状态 |
| gmtCreate | String | 创建时间 |
| gmtModified | String | 最近修改时间 |

- **错误码**:

| 错误码 | 说明 |
|--------|------|
| TODO_005 | 待办事项不存在（不存在或不属于当前用户/租户，统一提示避免探测） |
| TODO_007 | 入参非法（id 缺失或非正整数） |
| AUTH_001 | 未登录或登录态失效 |
| SYSTEM_002 | 依赖数据库不可用 |

- **业务规则**: 查询条件强制携带 tenant_id + owner_id + is_deleted=0；越权与不存在统一返回 TODO_005。

- **请求示例**:
```
GET /openapi/todo/item/get?id=100231
```

- **响应示例**:
```json
{
  "code": "OK",
  "msg": "SUCCESS",
  "data": {
    "id": 100231,
    "title": "提交季度复盘材料",
    "description": "整理 Q4 数据并发送给组长",
    "status": 0,
    "gmtCreate": "2026-12-14 10:21:35",
    "gmtModified": "2026-12-14 10:21:35"
  }
}
```

#### 5.2.3 子功能详细设计

##### 5.2.3.1 新增待办事项（F01/F02/F03/F04）

```mermaid
sequenceDiagram
    participant C as 内部用户
    participant GW as 网关/登录态拦截器
    participant Ctrl as TodoItemController
    participant Svc as TodoItemService
    participant LogSvc as TodoRequestLogService
    participant DB as MySQL

    C->>+GW: POST /openapi/todo/item/create
    GW->>GW: 解析登录态 → OperatorContext(userId, tenantId, traceId)
    GW->>+Ctrl: createTodoItem(request, operator)
    Ctrl->>Ctrl: 基础校验（title 必填/长度、requestId 格式）
    Ctrl->>+Svc: createTodoItem(request, operator)
    Svc->>Svc: 业务校验 R01~R05
    opt requestId 非空
        Svc->>+LogSvc: queryByRequestId(tenantId, ownerId, requestId)
        LogSvc->>+DB: SELECT todo_request_log
        DB-->>-LogSvc: 记录/空
        LogSvc-->>-Svc: 幂等记录
        alt 命中幂等
            Svc->>+DB: SELECT todo_item WHERE id = item_id
            DB-->>-Svc: 待办记录
            Svc-->>Ctrl: 返回历史结果（duplicated=true）
        end
    end
    Svc->>+DB: INSERT todo_item(status=0, version=0)
    DB-->>-Svc: 自增 id
    opt requestId 非空
        Svc->>+LogSvc: register(tenantId, ownerId, requestId, id)
        LogSvc->>+DB: INSERT todo_request_log
        DB-->>-LogSvc: 成功 / 唯一键冲突
        LogSvc-->>-Svc: 结果
    end
    Svc-->>-Ctrl: TodoItemVO
    Ctrl-->>-GW: {code:OK, data:...}
    GW-->>-C: 200 响应
```

**业务规则：**

| 规则编号 | 规则描述 | 校验时机 | 不满足时的处理 |
|----------|----------|----------|--------------|
| R01 | title 去首尾空格后不能为空 | 创建时 | 返回 TODO_001「事项名称不能为空」 |
| R02 | title 按字符计 ≤128（含中文/emoji） | 创建时 | 返回 TODO_002 |
| R03 | description 为空或 ≤1024 字符 | 创建时 | 返回 TODO_003 |
| R04 | requestId 为空，或 ≤64 且仅含字母/数字/`-`/`_` | 创建时 | 返回 TODO_004 |
| R05 | owner_id、tenant_id 必须来自登录态且 >0 | 创建时（前置） | AUTH_001 / SYSTEM_001 |
| R06 | 同一 (tenant_id, owner_id, requestId) 至多一条待办 | 创建时 | 命中返回历史结果，duplicated=true |
| R07 | 新待办初始 status=0、is_deleted=0、version=0 | 创建时 | 服务端强制赋值，忽略入参同名字段 |
| R08 | 允许同名待办重复创建（不同 requestId） | 创建时 | 不做唯一限制 |

**异常场景：**

| 异常场景 | 处理方式 |
|----------|----------|
| 请求体为空或 JSON 解析失败 | 返回 TODO_007 |
| title 为纯空格 | trim 后为空 → TODO_001 |
| 描述含 emoji / 4 字节字符 | 允许；按 utf8mb4 字符数校验 |
| 请求体超大（>32KB） | 网关拒绝，返回 TODO_007 / 413 |
| 数据库连接异常或超时 | 有幂等键时安全重试 1 次；仍失败返回 TODO_006，记录 ERROR + traceId |
| 幂等记录存在但待办缺失（数据不一致） | 按 item_id 重查；仍缺失记 ERROR 并返回 TODO_006，转人工修数 |
| 并发同 requestId 同时提交 | 一方插入待办，另一方唯一键冲突后回读其幂等记录与待办，返回 duplicated=true |
| 应急开关关闭 | 直接返回 SYSTEM_002「功能维护中」 |

**事务与回滚：** todo_item 与 todo_request_log 在同一本地事务内写入；任一步失败整体回滚，不产生悬挂幂等记录。唯一键冲突路径先回滚再以只读方式回读，避免脏写。

**并发控制：**
- 并发场景：同一用户网络重试/重复点击同时发起相同 requestId；不同用户同名待办并发创建。
- 控制策略对比：

| 方案 | 说明 | 结论 |
|------|------|------|
| A 先查后插 + 唯一索引兜底 | 常规路径先查；并发穿越由 uk 冲突捕获后回读历史结果 | **推荐**：实现简单、无锁开销、结果一致 |
| B 分布式锁（Redis） | 按 requestId 加锁串行 | 不采用：引入 Redis 依赖，本期无必要 |
| C 悲观锁 SELECT FOR UPDATE | 锁幂等行 | 不采用：对不存在行无效，需间隙锁，易死锁 |

**采用 A**；同名待办无唯一约束，不同用户并发创建无冲突。后续「完成/取消」接口将使用 version 乐观锁（UPDATE ... WHERE id=? AND version=?）。

**状态机设计：**

```mermaid
stateDiagram-v2
    [*] --> 待办中 : 创建成功（status=0）
    待办中 --> 已完成 : 完成操作（后续版本）
    待办中 --> 已取消 : 取消操作（后续版本）
    已完成 --> [*]
    已取消 --> [*]
```

**状态流转规则：**

| 当前状态 | 目标状态 | 流转条件 | 前置校验 | 触发动作 |
|----------|----------|----------|----------|----------|
| - | 待办中(0) | 创建接口校验通过并落库 | R01~R07 | 写入 todo_item，返回 id |
| 待办中(0) | 已完成(1) | 本期不提供（后续版本） | - | - |
| 待办中(0) | 已取消(2) | 本期不提供（后续版本） | - | - |

说明：本期仅「创建 → 待办中」一条可达流转，无孤岛状态；1/2 为后续版本预留且取值已固定，避免后续枚举漂移与数据迁移。

##### 5.2.3.2 待办字段校验（F02）

- 落地位置：Controller 注解校验（必填、长度）+ Service trim 与业务校验，双层防御。
- 错误提示统一为用户可读中文，不返回堆栈。
- 约束来源：R01~R04，错误码 TODO_001~TODO_004 与 5.2.1.3 常量一致。

##### 5.2.3.3 待办归属与租户隔离（F03）

```mermaid
sequenceDiagram
    participant GW as 网关
    participant Itc as AuthContextInterceptor
    participant Svc as TodoItemService
    participant DB as MySQL

    GW->>Itc: 透传登录态 Header + X-Tenant-Id
    Itc->>Itc: 校验票据，构建 OperatorContext
    alt 票据缺失/失效
        Itc-->>GW: 401 AUTH_001
    end
    Itc->>Svc: 调用业务方法（携带 OperatorContext）
    Svc->>DB: INSERT/SELECT ... WHERE tenant_id=? AND owner_id=?
    DB-->>Svc: 结果
    Svc-->>Itc: 成功
```

**业务规则：**

| 规则编号 | 规则描述 | 校验时机 | 不满足时的处理 |
|----------|----------|----------|--------------|
| R09 | 写操作强制注入 tenant_id、owner_id（不读取请求体字段） | 始终 | 上下文缺失 → AUTH_001 |
| R10 | 读操作按 tenant_id + owner_id 过滤 | 查询时 | 无匹配 → TODO_005 |
| R11 | 客户端传入的 ownerId/tenantId 一律忽略 | 始终 | - |

**异常场景：** 登录态过期 → AUTH_001；Header 租户与登录态租户不一致 → 以登录态为准并记 WARN。

##### 5.2.3.4 创建幂等（F04）

- 落地位置：TodoRequestLogService + 唯一索引 `uk_todo_request_log_req`。
- requestId 为空则跳过幂等（业务接受可能的重复创建）。
- 幂等窗口：永久保留幂等记录；后续若做清理任务，保留期 ≥7 天且需先确认待办记录存在。

##### 5.2.3.5 创建结果查询（F05）

```mermaid
sequenceDiagram
    participant C as 内部用户
    participant Ctrl as TodoItemController
    participant Svc as TodoItemService
    participant DB as MySQL

    C->>+Ctrl: GET /openapi/todo/item/get?id=100231
    Ctrl->>Ctrl: 校验 id 为正整数（R12）
    Ctrl->>+Svc: getTodoItemById(id, operator)
    Svc->>+DB: SELECT ... WHERE id=? AND tenant_id=? AND owner_id=? AND is_deleted=0
    DB-->>-Svc: 待办记录/空
    alt 空
        Svc-->>Ctrl: 业务异常 TODO_005
    end
    Svc-->>-Ctrl: TodoItemVO
    Ctrl-->>-C: {code:OK, data:...}
```

**业务规则：**

| 规则编号 | 规则描述 | 校验时机 | 不满足时的处理 |
|----------|----------|----------|--------------|
| R12 | id 必须为正整数 | 查询时 | TODO_007 |
| R13 | 仅返回本人且未删除的待办 | 查询时 | TODO_005 |

**异常场景：** id 不存在/越权 → TODO_005（统一提示，防 ID 探测）；DB 超时 → SYSTEM_002。

#### 5.2.4 跨模块调用链

本模块仅依赖公共支撑层（登录态拦截、统一异常、幂等支撑），调用链已在 5.2.3.1 与 5.2.3.3 时序图中体现，无跨业务模块调用。

#### 5.2.5 模块自检

**完备性对账**

| 功能点 | 设计落点 | 结论 |
|--------|----------|------|
| F01 新增待办事项 | O01 + 5.2.3.1 | 覆盖 |
| F02 字段校验 | O01 错误码 + 5.2.3.2 + R01~R04 | 覆盖 |
| F03 归属与租户隔离 | 5.2.3.3 + R09~R11 | 覆盖 |
| F04 创建幂等 | O01 + 5.2.3.4 + uk_todo_request_log_req | 覆盖 |
| F05 创建结果查询 | O02 + 5.2.3.5 + R12~R13 | 覆盖 |
| O01 接口 | 5.2.2 O01 | 覆盖 |
| O02 接口 | 5.2.2 O02 | 覆盖 |
| todo_item 实体 | 5.2.1.1 | 覆盖 |
| todo_request_log 实体 | 5.2.1.2 | 覆盖 |

**过度设计检查**

| 检查点 | 结论 |
|--------|------|
| version 字段是否必要 | 保留：后续更新接口乐观锁前置，避免后续变更已上线表 |
| todo_item.request_id 是否与幂等表冗余 | 保留：便于稽核与直接回读，写入成本可忽略 |
| 是否引入缓存/MQ | 未引入，最小闭环无必要 |
| 是否设计多于需求的接口 | 仅 O02 为回读校验必需（P1），最小化 |

## 6. 非功能性需求设计

### 6.1 高可用性

| 关键点 | 设计 |
|--------|------|
| 应用层 | 容器化 ≥2 副本、跨可用区、无状态；LB 健康检查失败自动摘除；单实例故障不影响可用性 |
| 数据库 | 主从架构，主库故障走主从切换（RTO ≤ 5 分钟），切换期间创建请求快速失败返回 TODO_006 / SYSTEM_002 |
| 登录态依赖 | 身份来自统一登录/网关；网关不可用时本系统无法鉴权故不对外服务，网关侧做多副本 |
| 外部系统 | 无第三方集成，不存在三方降级场景（本项不适用） |
| 降级策略 | DB 连接池耗尽时可开启功能开关，创建接口返回 SYSTEM_002 并提示维护中，避免雪崩 |
| 限流 | 网关按用户 ID 维度限流（默认 20 QPS/用户），超限返回 SYSTEM_003 |

### 6.2 可扩展性

- 应用无状态，支持水平扩容（增加副本线性扩容至 DB 瓶颈）。
- 模块按域划分（todo / common），后续「列表、完成、提醒」以新功能点加入，不破坏现有契约。
- 表结构预留 status/version/is_deleted/tenant_id，支撑后续状态流转、多租户与分库分表。
- 若后续引入 Redis 缓存，仅在 Service 层增加旁路缓存，不影响接口契约；OSS/MinIO 等存储插件式替换在本期不适用（无文件存储）。

### 6.3 稳定性/可靠性

| 边界场景 | 处理 |
|----------|------|
| title 含前后空格 | trim 后校验与入库，避免「看似为空」的脏数据 |
| 描述含 emoji（utf8mb4） | 允许存储，按字符数校验 |
| 超长入参 | 网关限制请求体 ≤32KB，字段长度校验兜底 |
| 大/非法 ID | 校验正整数，防溢出与注入 |
| 重复提交 | 幂等键 + 唯一索引，保证至多一条 |
| DB 慢查询 | 读操作均走主键或 (tenant_id, owner_id, gmt_create) 索引，无全表扫描 |
| 事务 | 仅本地短事务（2 条 INSERT），无长事务、无分布式事务 |
| 时间来源 | 服务端/数据库统一生成，不依赖客户端时间 |

### 6.4 安全性设计

#### 6.4.1 账户系统方案

复用公司统一登录体系（网关/统一认证透传登录态），本系统不实现注册、登录、找回密码，不新建账户体系，故本项不涉及新账户系统方案评审。

#### 6.4.2 授权与访问控制

##### 6.4.2.1 水平权限检查

- 通过 OperatorContext 获取 tenant_id / owner_id，所有 SQL 强制附带两条件；自实现水平权限检查，持久层统一封装查询条件，禁止私写裸 SQL 绕过。
- 创建接口不接受客户端指定的 ownerId/tenantId（R09、R11）。
- 越权读取统一返回 TODO_005，避免通过错误差异探测他人数据。

##### 6.4.2.2 垂直权限检查

- 本期功能面向所有内部用户，无角色区分 → 不涉及垂直权限。后续如需管理员视角再接入 IAM 角色校验。

##### 6.4.2.3 登录态检查

- `/openapi/todo/**` 全量经过全局登录态拦截器，无业务白名单。
- 仅健康检查路径（如 `/actuator/health`）白名单，且不返回业务数据。

#### 6.4.3 数据防护方案

##### 6.4.3.1 敏感数据加密存储

- 待办名称与描述为普通业务文本，不含身份证、手机号、银行卡等敏感字段 → 本项不适用加密存储。
- DB 账号密码由配置中心/密钥托管，不入仓库；如后续扩展字段涉及个人信息，按安全规范加密并单独评审。

##### 6.4.3.2 敏感数据展示脱敏

- 接口仅返回待办业务字段，不返回用户身份敏感信息。
- 日志脱敏：不打印完整描述（截断 50 字符）、不打印登录票据；异常堆栈不外抛调用方。

#### 6.4.4 注入与传输防护

- SQL 注入：全部参数化查询/ORM 绑定变量，禁止字符串拼接 SQL。
- 传输：全链路 HTTPS；响应 `Content-Type: application/json`。

### 6.5 监控/统计/日志/告警

| 类别 | 设计 |
|------|------|
| 指标埋点 | 创建接口 QPS、P99、成功率、错误码分布；幂等命中率；DB 连接池使用率 |
| 业务日志 | 创建成功记录 todoId、ownerId（脱敏）、tenantId、traceId、耗时；校验失败记录错误码 |
| 告警 | ① 5 分钟错误率 >5%；② P99 >500ms 持续 5 分钟；③ 连接池使用率 >80%；④ TODO_006 突增 |
| 统计 | 本期仅统计日创建量，无报表需求 |
| TraceId | 网关下发，全链路透传 |

## 7. 变更三板斧

### 7.1 可监控

| 监控点 | 埋点内容 | 目的 |
|--------|----------|------|
| 接口调用 | 接口名、调用服务/调用方、处理结果（OK/错误码）、处理耗时、traceId | 接口健康度 |
| 业务节点 | 创建成功（todoId 脱敏）、幂等命中计数、字段校验失败分类 | 业务流向与异常分布 |
| 数据库 | INSERT 耗时、慢 SQL 数、连接池使用率、主从延迟 | 存储瓶颈与故障 |
| 三方服务 | 本项不适用，原因：无第三方系统集成；登录态依赖由网关侧统一监控 | - |
| 日志 | 结构化日志，ERROR 含堆栈与 traceId，WARN 含校验失败原因 | 排障与稽核 |

### 7.2 可灰度

| 方案 | 说明 | 结论 |
|------|------|------|
| A 按用户 ID 尾号灰度 | 按 userId % 100 命中比例（1%/10%/50%/100%）逐步放量 | **推荐** |
| B 按租户灰度 | 按 tenant_id 白名单开放 | 可作补充，不单独采用（内部单租户收益低） |
| C 不做灰度 | 一次性全量 | 不采用：影响面不可控 |

本期为新增接口与新增表，无存量逻辑切换，灰度通过「发布分批 + 网关路由权重」实现：先 1 个实例/10% 流量观察 30 分钟核心指标，再逐步全量；如需按用户尾号控制，可通过功能开关内的灰度配置实现。

### 7.3 可应急

| 应急手段 | 设计 | 说明 |
|----------|------|------|
| 功能开关 | `todo.create.enabled=false` 时创建接口返回 SYSTEM_002（维护中） | 秒级生效，无需发版；仅影响新建，不影响存量数据 |
| 限流 | 网关动态下调单用户 QPS | 无需发布即可降级，防重试风暴 |
| 回滚 | 应用回滚至上一稳定版本 | 本期仅有新增接口与新增表；旧版本不含待办逻辑，回滚后新接口 404；两张新表保留、不回滚 DDL，避免数据丢失；回滚前需确认已有调用方具备错误兜底 |
| 数据修复 | 幂等记录与待办不一致时，按 item_id 人工校准 | 兜底，不依赖回滚 |

**应急优先级：① 开关降级 → ② 限流 → ③ 应用回滚；避免数据库回滚（已上线表禁止删除，回滚不涉及 DDL）。**

## 8. 数据迁移与上线

| 项 | 内容 |
|----|------|
| 新增表 | todo_item、todo_request_log，随应用首次发布执行 DDL（走标准变更单，低峰期执行） |
| 初始化数据 | 无（不需要字典数据；status/默认值在代码常量中维护） |
| 存量数据迁移 | 不适用，无存量待办数据 |
| 回滚策略 | 应用回滚不回滚表；如确定下架功能，表保留不删除（遵循 db.md） |

## 9. 方案检查（19 项）

| 检查项 | 结论 | 说明 / 修复动作 |
|--------|------|----------------|
| 模块划分合理性检查 | 通过 | 仅一个业务模块（todo）+ 公共支撑层，单一职责；依赖单向无循环；本期需求仅「创建」，单模块承载 5 个功能点属最小闭环合理划分，不存在「单模块功能超 50%」的失衡问题（无其他业务模块）。 |
| 依赖关系合理性 | 通过 | 唯一外部依赖为 MySQL；DB 不可用时创建接口快速失败（TODO_006/SYSTEM_002），并在 6.1 给出开关降级，不影响系统其他能力；登录态依赖由网关提供，不可用时无鉴权不对外服务。 |
| 单点问题检查（部署层面） | 通过 | 应用 ≥2 副本跨可用区；DB 主从；无缓存/MQ；LB 与网关心跳探活。 |
| 表模型设计范式检查 | 通过 | 两表均满足 1NF/2NF/3NF；无用户表信息冗余；均设整型单主键、无外键、无 enum/timestamp。 |
| 隐私安全检查 | 通过 | 接口无敏感身份字段返回；日志截断与脱敏（6.4.3.2）；无敏感数据加密存储需求（普通文本）。 |
| 兼容性检查（接口） | 通过 | 全新接口，无旧调用方；后续新增字段采用可选字段，保持向后兼容。 |
| 兼容性检查（表） | 通过 | 全部为新增表，无存量表变更；后续新增列必须带默认值（已在 5.2.1 预留 version/is_deleted）。 |
| 数据迁移检查 | 通过 | 新增表无初始化数据；无存量迁移；第 8 章已说明。 |
| 一致性检查（功能点） | 通过 | F01~F05 均在 5.2.5 对账表中有设计落点。 |
| 一致性检查（表） | 通过 | todo_item、todo_request_log 均有完整字段与索引定义（5.2.1.1、5.2.1.2）。 |
| 一致性检查（接口） | 通过 | O01、O02 与 S01~S04 均有详细定义（4.2、4.3、5.2.2）。 |
| 一致性检查（枚举） | 通过 | TodoStatusEnum 取值 0/1/2 与 status 字段注释一致；常量长度与 title/description/request_id 字段长度一致。 |
| 状态机完整性检查 | 通过 | status 含状态机图；本期仅 [*]→待办中可达，1/2 为后续版本已声明，无孤岛状态。 |
| 并发风险检查 | 通过 | 幂等并发：方案对比后采用「先查后插 + 唯一索引兜底」；同名待办无唯一约束无冲突；后续更新使用 version 乐观锁。 |
| 单点问题检查（定时任务层面） | 不适用 | 本期无定时任务（幂等记录永久保留，暂无清理任务）。 |
| 非功能性设计可行性检查 | 通过 | 限流、降级开关、主从切换均基于现有网关/中间件能力，无需新组件；P99 ≤200ms 在单主键写入场景可行。 |
| 变更三板斧（可监控） | 通过 | 接口/业务/DB 三层埋点与 4 条告警规则明确可实现。 |
| 变更三板斧（可灰度） | 通过 | 方案对比后推荐「发布分批 + 网关权重」，辅以用户尾号灰度配置，可实施。 |
| 变更三板斧（可应急） | 通过 | 开关降级优先、限流次之、应用回滚兜底；回滚不涉及 DDL，避免数据丢失。 |

## 10. 决策记录

| 决策项 | 决策结果 | 备选方案 | 决策原因 |
|------|------|------|------|
| 设计模式判定 | 全量模式 | 增量模式 | 无待办模块历史系分文档 |
| 架构形态 | 单体分层 | 微服务 / Serverless | 最小闭环、改动最小、符合团队分层范式 |
| 接口形式 | OpenAPI | oneapi | 需求未指定控制台，内部系统直接调用 OpenAPI |
| 按人隔离 | owner_id + tenant_id | 纯单用户 | 内部多用户共享，成本极低 |
| 主键 | 自增 bigint | 雪花 ID / UUID | 遵循 db.md，写入最优 |
| 幂等 | 幂等键 + 唯一索引 | Redis 锁 / 不幂等 | 无新增中间件，抗并发 |
| 描述类型 | varchar(1024) | text | 控制行长度，满足业务 |
| 状态字段 | status 0/1/2 | 不设状态 | 为后续完成/取消预留，固定枚举值 |
