# 问题修复报告（Code Review 修复轮次）

> **Change** `20261214-目标_帮助用户记录日常待办事项_核心功能` · **分支** `task/DEV-d885ee0d-…-d700a1641ff6`
> **依据** `cr_report.md` §8 修复任务列表 + `design.md`（O01/O02、§5.2.3.1、§6.1、§7.3） · **日期** 2026-12-14 · **执行者** AiWork
> **规范** `/dtazziboot-java-coding-standards`（naming / exception-logging / security / mysql / unit-testing）

## 1. 修复清单

### P0

| # | 问题 | 修复方式 | 文件 |
|---|------|----------|------|
| P0-1 | 并发同 `requestId` 唯一键冲突后未回读，直接 500 | ① `TodoRequestLogService.register` 改为 `void`，不再吞 `DuplicateKeyException`；② `TodoItemServiceImpl` 内层 `@Transactional` 方法捕获冲突后抛内部信号异常，事务整体回滚（不产生重复待办）；③ 新增 `createTodoItemWithConflictRetry`：外层非事务方法捕获信号后，用 `PROPAGATION_REQUIRES_NEW + readOnly` 的 `TransactionTemplate` 在**新事务**中回读首次结果（最多 3 次 × 50ms，应对首次请求尚未提交的窗口），命中返回 `duplicated=true`，仍不可见则返回 TODO_006 供客户端携同幂等键重试 | `TodoRequestLogService`、`TodoRequestLogServiceImpl`、`TodoItemServiceImpl`、`TodoItemService`、`TodoItemController`、`TodoConst` |
| P0-2 | 全局 `DataAccessException → 503 SYSTEM_002` 与设计不符，且波及 O02 | 移除固定映射，按接口语义分流：`/openapi/todo/item/create` → TODO_006（500「创建待办失败」），其余 → SYSTEM_002（503「依赖数据库不可用」），与 O01/O02 错误码表一致；Service 写路径仍显式转 TODO_006 兜底 | `GlobalExceptionHandler`、`TodoConst.CREATE_PATH_SUFFIX` |
| P0-3 | 创建响应 `gmtCreate` 为 null、`duplicated=false` 被 NON_NULL 过滤 | ① `buildNewItem` 服务端显式赋 `gmtCreate/gmtModified`，Mapper `insert` 显式写入两列；② `TodoItemVO.duplicated` 加 `@JsonInclude(ALWAYS)`（字段级），保证创建响应输出 `duplicated:false`，查询接口因值为 null 仍按 `ALWAYS` 输出 null——见「残留风险」说明 | `TodoItemServiceImpl`、`TodoItemMapper.xml`、`TodoItemVO` |

### P1

| # | 问题 | 修复方式 | 文件 |
|---|------|----------|------|
| P1-1 | `@Valid` 失败统一 TODO_007 | 按字段映射：`title` 长度类 → TODO_002、`description` → TODO_003、`requestId` → TODO_004、绑定失败（类型错）与其余 → TODO_007；`title` 空白由 Service trim 后统一 TODO_001 | `GlobalExceptionHandler.resolveParamErrorCode` |
| P1-2 | 系统异常/校验失败日志缺 traceId | 业务异常 ERROR/WARN、入参非法 WARN、方法不支持 WARN、DB 异常 ERROR、兜底 ERROR 均补 `traceId`（取 `OperatorContextHolder`，缺失用 `TodoConst.UNKNOWN_TRACE_ID` 占位） | `GlobalExceptionHandler` |
| P1-3 | 应急开关构造期绑定，改配置需重启 | 去掉 `@Value final` 字段，改为注入 `Environment` 并在**每次请求**调用 `getProperty(TodoConst.CREATE_ENABLED_KEY, Boolean.class, TRUE)`，满足 §7.3 秒级生效 | `TodoItemController` |

### P2（本次同步处理）

| # | 问题 | 修复方式 |
|---|------|----------|
| P2-1 | Javadoc/代码行宽超 120 | `TodoItemServiceImpl` 类注释与正则拆行；测试文件全部方法调用链折行 |
| P2-2 | 并发用例只断言抛异常，反向固化缺陷 | 删除 `should_abortNewItem_when_concurrentRequestIdConflict`，新增 `should_returnFirstResult_when_concurrentRequestIdConflict`（断言回读首次 itemId + `duplicated=true` + 未把本轮新 id 返回）与 `should_throwException_when_readBackStillMissingAfterConflict`；`TodoRequestLogServiceImplTest` 同步改为断言 `DuplicateKeyException` 上抛 |
| P2-3 | `REQUEST_ID_MAX_LEN`/`DEFAULT_STATUS` 未用于实现 | 正则改为引用 `TodoConst.REQUEST_ID_MAX_LEN`；`CreateTodoItemRequest` 的 `@Size` 引用 `TITLE_MAX_LEN/DESC_MAX_LEN/REQUEST_ID_MAX_LEN`；状态仍统一取 `TodoStatusEnum.PENDING`（与 `TodoConst.DEFAULT_STATUS` 同值 0，保留枚举语义） |
| P2-4 | `ErrorCode.of(String)` 无调用方 | 保留（错误码反查为通用预留能力，删除会破坏错误码集中管理约定），不属缺陷 |

## 2. 关键设计说明（P0-1 事务模型）

```
Controller.createTodoItem
└─ TodoItemService.createTodoItemWithConflictRetry     // 无事务边界
   ├─ this.createTodoItem(...)                        // @Transactional(REQUIRES default)
   │    ├─ insert todo_item
   │    ├─ register todo_request_log（uk 冲突 → DuplicateKeyException）
   │    └─ 捕获 DuplicateKeyException → ConcurrentDuplicateException（事务整体回滚）
   └─ catch ConcurrentDuplicateException
        └─ readBackTemplate.execute(...)              // REQUIRES_NEW + readOnly
             └─ query todo_request_log + select todo_item → duplicated=true
```

不变量：同一 `(tenant_id, owner_id, request_id)` 至多一条待办（uk 兜底）；冲突方不返回自己写入的重复 id；冲突方不在 rollback-only 事务内继续读写。

## 3. 验证

| 验证项 | 状态 | 说明 |
|--------|:----:|------|
| 工具链探测 | ⚠️ 不可用 | `command -v java` / `mvn` → not found；`apt-get update` 因容器权限（setgroups/seteuid 失败）无法执行，`openjdk-21-jdk-headless`/`maven` 包不可定位 |
| 编译验证 | ⏭️ 跳过 | 环境无 JDK/Maven，按降级协议转静态代码审查 |
| 单测验证 | ⏭️ 跳过 | 同上，需在有 JDK21 的环境执行 |

**[降级说明]** 同模块编译/测试无法执行（环境缺 JDK 与 Maven，且 apt 源在该容器内不可用），切换为静态代码审查：已逐行复核调用点与签名一致性、异常继承关系（`DuplicateKeyException extends DataIntegrityViolationException extends NonTransientDataAccessException extends DataAccessException`）、`TransactionTemplate` 传播行为常量、所有 `register` 调用点与测试 stub 匹配、无残留未使用 import。

**待人工验证命令：**

```bash
mvn -q compile -DskipTests
mvn -q test -Dtest=TodoItemServiceImplTest+TodoRequestLogServiceImplTest
```

## 4. 残留风险

1. **O02 出参 `duplicated:null`**：`@JsonInclude(ALWAYS)` 会让查询接口输出 `"duplicated": null`，与 O02 出参表（未列该字段）存在轻微差异，属“宁可显式不隐藏”的取舍；如需彻底消除，可拆两个 VO 或改用 `@JsonInclude(CUSTOM)` 过滤器按接口区分（需额外 Controller 层标记，本次未引入以免扩大改动面）。
2. **回读窗口**：`REQUIRES_NEW` 只读事务在 MySQL 默认 REPEATABLE READ 下每次重试都新建事务，可读到首次请求已提交数据；极端情况下首次请求事务超过约 150ms 未提交，冲突方返回 TODO_006，客户端携同幂等键重试即可命中幂等，不产生重复数据。
3. **`readBackTemplate` 实例被 Service 复用并设置传播行为**：`TransactionTemplate` 线程安全，构造期一次性设置 `readOnly/REQUIRES_NEW` 不会影响其他使用方。
