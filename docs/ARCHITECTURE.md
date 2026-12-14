# 架构文档

> 由 `dtazziboot-java-coding-standards` 按系分方案 `.agents/20261214-目标_帮助用户记录日常待办事项_核心功能/design.md` 落地后生成。

## 1. 总体形态

单体分层应用（方案A）：`Controller（OpenAPI） → Service → DAO（MyBatis Mapper → MySQL）`，按业务域划分包结构，公共支撑能力下沉到 `common` 包。

- 构建：Maven，Java 21，Spring Boot 3.3.x，MyBatis，MySQL 8。
- 部署：容器化 ≥2 副本、无状态；MySQL 主从，单库单表。
- 中间件：不引入 Redis / MQ / 定时任务（最小闭环无必要）。

## 2. 分层与包结构

```
com.dtazziboot.todo
├── TodoApplication            # 启动类（@MapperScan）
├── api                        # Web/开放接口层
│   ├── controller             # TodoItemController
│   └── request                # CreateTodoItemRequest
├── service                    # 领域服务层（接口 + 实现分离）
│   ├── TodoItemService
│   ├── TodoRequestLogService
│   └── impl                   # TodoItemServiceImpl / TodoRequestLogServiceImpl
├── dao                        # 数据访问层
│   ├── mapper                 # TodoItemMapper / TodoRequestLogMapper
│   └── entity                 # TodoItemDO / TodoRequestLogDO
├── model
│   └── vo                     # TodoItemVO
└── common                     # 公共支撑层
    ├── config                 # WebMvcConfig（拦截器注册）
    ├── constant               # ErrorCode / TodoConst / TodoStatusEnum / DeletedEnum
    ├── context                # OperatorContext / OperatorContextHolder
    ├── exception              # BusinessException / GlobalExceptionHandler
    ├── interceptor            # AuthContextInterceptor
    ├── model                  # ApiResponse
    └── util                   # RequestUtil
```

依赖方向单向：`api → service → dao → entity`、`各层 → common`，无循环依赖。

## 3. 模块清单

| 模块 | 职责 | 依赖 |
|------|------|------|
| 待办模块（todo） | 新增待办、字段校验、归属与租户隔离、创建幂等、详情查询 | common、MySQL |
| 公共支撑层（common） | 登录态上下文拦截、统一出参与错误码、全局异常处理、常量与枚举 | 无业务依赖 |

## 4. 关键横切能力

| 能力 | 落点 | 说明 |
|------|------|------|
| 统一响应 | `common.model.ApiResponse` | `{code, msg, data}`，成功 `code=OK, msg=SUCCESS` |
| 统一错误码 | `common.constant.ErrorCode` | 全局 `OK/SYSTEM_00x/AUTH_00x` + 模块 `TODO_001~TODO_007`，携带 HTTP 状态 |
| 异常处理 | `common.exception.GlobalExceptionHandler` | 业务异常按错误码映射 HTTP；校验/解析失败 → `TODO_007`；DB 异常 → `SYSTEM_002`；兜底 `SYSTEM_001`，不外抛堆栈 |
| 登录态与水平权限 | `AuthContextInterceptor` + `OperatorContextHolder` | 解析网关透传 `X-User-Id/X-Tenant-Id/X-Trace-Id`，构建 `OperatorContext`，请求结束清理 ThreadLocal；客户端传入的 ownerId/tenantId 一律忽略 |
| 应急开关 | `todo.create.enabled` | 关闭时创建接口返回 `SYSTEM_002`，秒级生效 |

## 5. 数据访问约束

- 全部 SQL 使用 `#{}` 参数绑定，无字符串拼接、无 `SELECT *`。
- 读操作强制携带 `tenant_id + owner_id + is_deleted = 0`，越权与不存在统一返回 `TODO_005`。
- 写操作 owner/tenant 仅取自 `OperatorContext`。

## 6. 数据表

| 表 | 说明 | 关键索引 |
|----|------|----------|
| `todo_item` | 待办事项 | PK `id`；IDX `idx_todo_owner_ctime (tenant_id, owner_id, gmt_create)` |
| `todo_request_log` | 幂等请求记录 | PK `id`；UK `uk_todo_request_log_req (tenant_id, owner_id, request_id)` |

DDL 见 `src/main/resources/db/ddl.sql`。
