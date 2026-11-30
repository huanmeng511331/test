# Code Review Report

> **Change** `20261130-目标_帮助用户记录日常待办事项_核心功能 / 新增待办事项（仅创建）` · **分支/Commit** `task/DEV-d885ee0d-78e2-11f1-8f3f-75954cb1c56f-d51a047e-3cbc-4781-be6f-f0de00be1aad` / `ccbb3ad` · **日期** `2026-11-30` · **审查者** AI
>
> **AI**：等级 **P0 / P1 / P2**；G/S 以 checklist 行内定义为准；Bug 模式以 `bug-pattern-checklist.md` 表头为准（Blocker→P0、Major→P1、Info→P2）。已**先**运行 `scan-all-rules.sh` 并将要点并入 §5，**再**写 LLM 结论。
>
> **关联产物**：`.agents/20261130-目标_帮助用户记录日常待办事项_核心功能/2026-11-30-todo-task-create-cr-checklist.md`（Step 1–5 逐 ID 核销，唯一进度源）

---

## 1. 审查范围

| 项 | 值 |
|----|-----|
| `.java` 文件数 | `52`（main 43 / test 9） |
| 变更行数 | `+3535 / -0`（整个 commit `169 files changed, 5801 insertions(+), 0 deletions`） |
| 自动化预扫 | `scan-all-rules.sh` → 5 条 `[P0] G16.2 CatchWithoutLogging`，人工复核**全部误报**（catch 内均有日志） |

| 类/接口 | 路径 | 角色（可选） |
|---------|------|--------------|
| `TodoTaskController` | `todo-task/src/main/java/com/antdigital/todo/task/controller/TodoTaskController.java` | W01 唯一门面 |
| `TodoTaskServiceImpl` | `todo-task/src/main/java/com/antdigital/todo/task/service/impl/TodoTaskServiceImpl.java` | 事务外编排：开关/限流/幂等/校验 |
| `TodoTaskPersister` | `todo-task/src/main/java/com/antdigital/todo/task/service/impl/TodoTaskPersister.java` | 事务边界：主记录 + 审计 |
| `TodoTaskValidator` | `todo-task/src/main/java/com/antdigital/todo/task/service/TodoTaskValidator.java` | R02–R04 入参规范化与长度校验 |
| `TodoTaskIdempotentGuard` / `TodoTaskRateLimiter` / `TaskCreateGate` | `todo-task/.../service/` | 幂等探测 / 限流 / 开关与灰度 |
| `TodoTaskConverter` / `TodoTaskVO` / `TodoTaskDO` / `TodoTaskCreateCmd` | `todo-task/.../converter`、`model/` | 模型与出参装配 |
| `TodoTaskMapper(.xml)` / `TodoTaskRepositoryImpl` | `todo-task/.../dao/`、`resources/mapper/` | MyBatis 预编译 SQL |
| `OperateLogServiceImpl` / `OperateLogDO` / `OperateLogCmd` / `OperateLogRepositoryImpl` | `todo-audit/...` | 审计留痕（F06） |
| `LoginContextFilter` / `OperatorContext*` / `GlobalExceptionHandler` / `ApiResponse` / `ResultCodeEnum` / `BusinessException` / `RequestIdResolver` / `LocalRateLimitClient` | `platform-common/...` | 登录态、统一出参与错误码、限流 |
| 9 个测试类（48 个用例） | `platform-common` / `todo-task` / `todo-audit` / `todo-app` 的 `src/test` | 既有 surefire 报告 48 run / 0 failure / 0 error（coding 阶段产物，本次评审**未**重新执行 `mvn test`） |

---

## 2. 问题计数

| P0 | P1 | P2 |
|----|----|-----|
| 1 | 5 | 5 |

> P0 = 阻止合并；P1 = 合并前应修复；P2 = 可选改进。

---

## 3. Step 2 — 功能（REQ）

> REQ 全部取自 `design.md`（§1.5 功能清单、§5.1.2/§5.1.3.1、§5.2、§7.1），未引入设计外功能点。

| REQ | Scenario | 结果 | Spec证据 | 代码证据 |
|-----|----------|------|----------|----------|
| REQ-1 新增待办 F01 | Given 已登录内部用户；When `POST /api/todo/task/create` 提交名称+描述；Then 落库 `status=0` 并返回 200/`OK` | ✅ | §1.5 F01「单条同步创建，落库并返回记录」；§4.1 W01 | `todo-task/src/main/java/com/antdigital/todo/task/controller/TodoTaskController.java:40-44`、`todo-task/src/main/java/com/antdigital/todo/task/service/impl/TodoTaskServiceImpl.java:62-79`、`todo-app/src/test/java/com/antdigital/todo/TodoTaskCreateIntegrationTest.java:50-88`（回查 DB） |
| REQ-2 入参校验 F02 | Given 名称空/超长、描述超长；Then `TODO_002/003/004` 且不落库；名称/描述剔除 HTML、脚本、控制字符 | ⚠️ | §1.5 F02；§5.1.3.1 R02–R04；§5.1.4 选型 A「Bean Validation 注解 + Validator」 | `TodoTaskValidator.java:40-52,72-79` ✓；**`TodoTaskCreateCmd` 无约束注解、`TodoTaskController.java:41` 的 `@Valid` 为空操作**（P2） |
| REQ-3 创建结果回显 F03 | Given 创建成功；Then data 含 id(String)/名称/描述/status/creator/tenant/gmtCreate | ✅ | §1.5 F03；§5.1.2 出参表；R10 | `TodoTaskConverter.java:72-84`、`TodoTaskVO.java:9-30`（不含 request_id/is_deleted，符合 §6.4.3.2） |
| REQ-4 重复提交幂等 F04 | Given 同 creator_id+requestId 重复提交；Then 返回首次记录、不产生重复；并发由唯一键兜底 | ⚠️ | §1.5 F04；R06；并发控制方案 A | `TodoTaskIdempotentGuard.java:37-40`、`TodoTaskPersister.java:63-67`、`schema.sql:25`；集成测试 `should_returnSameTask_when_sameRequestIdSubmittedTwice`。**唯一键不含 tenant_id 而重查含 tenant_id**（P1） |
| REQ-5 操作人识别与归属 F05 | Given 网关注入登录态；Then 创建人/租户只取登录态；缺失返回 `TODO_005` | ✅ | §1.5 F05；R01；§6.4.2.1/§6.4.2.3 | `LoginContextFilter.java:44-63`、`OperatorContextResolver.java:21-27`、`TodoTaskCreateCmd`（无 creator/tenant/status 字段） |
| REQ-6 操作审计留痕 F06 | Given 创建成功；Then 同事务写一条 `biz_operate_log`；审计失败整体回滚并返回 `TODO_007` | ⚠️ | §1.5 F06；§5.2.3.1 A01–A08；§5.0 | `TodoTaskPersister.java:58,77-84`、`OperateLogServiceImpl.java:59`（REQUIRED）；**仅捕获 `BusinessException`**（P1） |
| REQ-7 创建限流 R12 | Given 同创建人 60s 内 >10 次；Then `TODO_008`(429) + `Retry-After: 60` | ⚠️ | §5.1.3.1 R12；§5.0 | `TodoTaskRateLimiter.java:34-41`、`GlobalExceptionHandler.java:37-40`；**仅本地单机窗口，无 Redis 实现**（P2） |
| REQ-8 开关与灰度 R13 | Given 开关关闭或租户不在白名单；Then `TODO_009`(503) 且不产生脏数据 | ✅ | §5.1.3.1 R13；§7.2/§7.3 | `TaskCreateGate.java:32-43`、`TodoTaskCreateProperties.java:20-32`、`application.yml:34-42` |
| REQ-9 可监控（三板斧） | Given §6.5/§7.1 要求埋点；Then 调用量/成功率/耗时/幂等命中/限流/审计失败均有指标 | ❌ | §6.5 指标表；§7.1 埋点表（`todo.task.create.total/result/rt/idempotent_hit/rate_limited`、`audit.write.fail`） | 全仓库 `MeterRegistry` / `Counter` / `Micrometer` / `metrics` **零命中**；仅 `TodoTaskServiceImpl.java:71-77` 两条 INFO（P0） |

---

## 4. Step 3 — 可读性检查

| 结果 | 说明（违规写 Ax.x 与 `path:行`） |
|------|--------------------------------|
| ⚠️ | **A1 ✅**：UTF-8、文件名=类名、无 Tab（全量脚本核查）。**A2 ✅**：无 `import *`，静态 import 独立成组，组内 ASCII 升序。**A3 ⚠️ —— A3.4 行宽 >120 共 12 处**（6 处代码行：`GlobalExceptionHandler.java:53`(125)、`TodoTaskServiceImpl.java:77`(124)、`TodoTaskPersister.java:69`(122)、`TodoTaskPersister.java:81`(133)、`OperateLogServiceImpl.java:65`(126)、`TodoTaskControllerTest.java:32`(148,文本块)；6 处注释/文本块：`OperatorContextHolder.java:6`(136)、`TodoTaskServiceImpl.java:23`(121)、`TodoTaskPersister.java:23`(121)、`TodoTaskValidator.java:16`(121)、`TodoTaskCreateProperties.java:13`(125)、`TodoTaskCreateIntegrationTest.java:35`(148)）→ **P2**。**A4 ✅** 命名规范。**A5 ✅** `@Override` 齐备、无空 catch。**A6 ✅** 无 switch/无小写 `l`。**A7 ⚠️ —— A7.1** `BusinessException.java:18/24/30`、`ApiResponse.java:19` public 构造器缺 Javadoc → **P2** |

---

## 5. Step 4 — 可靠性检查

| 域 | 参考 | 结果 | 等级 | 说明（列命中 ID 或「已扫无命中」） |
|----|------|------|------|-------------------------------------|
| 可靠性 | `reliability-checklist.md` G1–G17 | ❌ | P0/P1 | 命中 `G16.1`(P0)、`G16.2`(P1)、`G14.4`(P1)、`G11.2`(P1)、`G2.3`(P1)；`G3.2/G8.2/G8.5/G9.2/G15.1/G17.1` 等均达标；`G5/G6/G7/G12` 为 N/A（无 MQ/缓存/调度/资金） |
| 安全 | `security-checklist.md` S1–S10 | ✅ | P2 | 命中 `S2.1`(P2 建议)；`S1.1` 全 `#{}` 预编译、`S8.1` 全量登录态校验、`S9.2` 日志不落全文、`S9.4` SecureRandom 均达标；`S3/S4/S5/S7/S10` N/A |
| Bug 模式 | `bug-pattern-checklist.md` B/M/I（120） | ❌ | P1 | 预扫 0 条 B/M/I；人工核销命中 `M016`(Major→P1，3 处 `Clock.systemDefaultZone()`)，其余 119 条无命中 |

### 5.1 P0 — G16.1 核心链路无任何指标埋点（`reliability-checklist.md` G16.1，P0）

设计 §6.5 列出 `todo.task.create.qps/total/success_rate/rt.p99`、错误码分布、`audit.write.fail`、`rate_limited`；§7.1 明确 6 个埋点位置。实现侧**完全没有埋点组件**：无 Micrometer 依赖、无 `MeterRegistry`/`Counter`，只有 2 条 INFO 日志。后果：灰度放量门禁（§7.2「以 `todo.task.create.result` 的 TODO_006/007 比例作为放量门禁」）与 §6.5 告警阈值全部不可执行，`TODO_007`（审计失败导致业务回滚）无法被感知。

证据：`TodoTaskServiceImpl.java:61-79`（无任何计数/耗时上报）、`TodoTaskController.java:40-44`（入口无埋点）、`OperateLogServiceImpl.java:58-69`（审计成功/失败无计数）、`pom.xml`/`todo-*/pom.xml` 无 `micrometer` 依赖。

### 5.2 P1 — M016 / G14.4 时区依赖 JVM 默认值（`bug-pattern-checklist.md` M016 Major）

`TodoTaskConverter.java:35`、`OperateLogServiceImpl.java:49`、`LocalRateLimitClient.java:27` 使用 `Clock.systemDefaultZone()`，`TodoTaskConverter.java:27-28` 的 `DateTimeFormatter` 未绑定 `ZoneId`。设计 A11/§5.0 要求「统一东八区 → `yyyy-MM-dd HH:mm:ss`」，而 `LocalDateTime.now(clock)` 的时基取决于部署机 `TZ`：容器时区为 UTC 时 `gmtCreate` 回显与落库时间将比业务预期早 8 小时，且与 JDBC `serverTimezone=Asia/Shanghai`（`application.yml:13`）不一致，形成库内/出参错位。

### 5.3 P1 — G11.2 `detail` 截断后超出列宽（边界缺陷）

`OperateLogServiceImpl.java:106-111`：`detail.length() > 2048` 时返回 `substring(0, 2048) + "…"` = **2049 字符**，而 `schema.sql:41` 为 `detail VARCHAR(2048)`（`schema_test.sql:32` 同）。真实 MySQL 严格模式下抛 `Data too long for column 'detail'` → `DataAccessException` → `AUDIT_001` → `TODO_007`，整笔创建回滚。当前调用方 `TodoTaskConverter.java:109-118` 只写 64 字符预览，故本期不可达；但审计是通用能力（设计 §5.2「供后续其他模块复用」），且 `OperateLogServiceImplTest.java:109` 把 2049 当预期值，问题被测试固化。

### 5.4 P1 — G2.3 幂等键粒度与重查条件不一致

唯一索引 `schema.sql:25` `uk_biz_todo_task_req(creator_id, request_id)`；重查条件 `TodoTaskMapper.xml:37-45` 为 `tenant_id AND creator_id AND request_id`。同一 `creator_id + request_id` 出现在不同 `tenant_id` 下时：INSERT 命中唯一键 → `TodoTaskPersister.java:63-67` 重查（带 tenant 过滤）为空 → 抛 `TODO_006`（500「创建失败」）。设计 §5.1.1.1 的索引同此（未含 tenant_id），属设计遗留，但代码层应以「索引列 = 查询列」对齐（二选一：索引加 `tenant_id`，或重查去掉 `tenant_id` 并补归属校验）。

### 5.5 P1 — G16.2 日志缺少 `traceId` 与耗时上下文

`LoginContextFilter.java:66-71` 仅把 `X-Trace-Id` 回显到响应头，未写入 MDC/日志上下文；`TodoTaskServiceImpl.java:71-77` 的业务日志只有 `id/creatorId/requestId`，无 `traceId`、无结果码、无 `rt`。设计 §6.5 日志规范要求「入口打印 traceId/userId/tenantId/path，出口打印 code/rt」，`G16.2`（异常路径须含可追溯上下文）不达标；与 5.1 的 P0 同源，修复时一并处理。

### 5.6 P1 — REQ-6 审计异常映射不完整（接口契约）

`TodoTaskPersister.java:77-84` 只 `catch (BusinessException)`。若审计侧抛出非业务异常（如 `NullPointerException`、`IllegalStateException`），会落到 `GlobalExceptionHandler.java:64-69` → `TODO_006`；若抛出 `IllegalArgumentException` 则被 `GlobalExceptionHandler.java:50-56` 映射成 **400 `TODO_001`**，与设计 R09「审计失败 → `TODO_007`（500）」不符，且把系统故障伪装成参数错误。建议 `catch (RuntimeException)` 统一转换 `TODO_007`（`BusinessException` 透传）。

### 5.7 P2 清单

| ID | 说明 | 证据 |
|----|------|------|
| A3.4 | 12 处行宽 >120（见 §4） | `TodoTaskPersister.java:81` 等 |
| A7.1 | public 构造器缺 Javadoc | `BusinessException.java:18/24/30`、`ApiResponse.java:19` |
| REQ-2 | `@Valid` 空操作，与设计 §5.1.4 选型 A（注解 + Validator 双层）不一致 | `TodoTaskController.java:41`、`TodoTaskCreateCmd.java:8-17` |
| REQ-7 | 仅 `@Primary LocalRateLimitClient`，无 Redis 滑动窗口实现，多副本阈值放大为 N×10 | `LocalRateLimitClient.java:18-20`、`RateLimitClient.java:6` |
| S2.1 | 正则剔除 HTML/`javascript:`/`on*=` 作为唯一防线，对畸形标签变体不完备（建议改白名单库或输出侧转义） | `TodoTaskValidator.java:21-31,72-79` |

> **误报复核**：脚本报 `[P0] G16.2 CatchWithoutLogging` 于 `OperateLogServiceImpl.java:64/100`、`TodoTaskPersister.java:63/68/80` —— 5 处 catch 内均有 `LOGGER.warn/error`（含异常对象），**非缺陷**，不计入问题数。

---

## 6. Step 5 — 自定义扩展检查

| 域 | 参考 | 结果 | 等级 | 说明 |
|----|------|------|------|------|
| 自定义扩展 | `customized-checklist.md` U* | N/A | — | `N/A(未启用自定义规则)`：清单仅含示例项（U1.1），U2 业务红线为空。参考核查：`TodoTaskController.java:41` 已使用 `@Valid`，实际校验在 `TodoTaskValidator` |

---

## 7. 结论

- **合并建议**：**阻止合并**（存在 1 项 P0；P1 需在合并前一并修复）
- **P0**：1. `G16.1` 核心链路零指标埋点，设计 §6.5/§7.1 的可监控与灰度门禁无法执行（`TodoTaskServiceImpl.java:61-79`）。
- **P1/P2**：P1 — 时区依赖 JVM 默认值（`M016`/`G14.4`）、`detail` 截断溢出（`G11.2`）、幂等键粒度不一致（`G2.3`）、日志缺 `traceId`/`rt`（`G16.2`）、审计异常映射不完整（REQ-6）；P2 — A3.4 行宽、A7.1 Javadoc、`@Valid` 空操作、仅本地限流、正则过滤为唯一 XSS 防线。
- **一句话**：主流程（创建/校验/回显/幂等/审计/限流/灰度/错误码）与设计高度一致、48 个用例全绿（既有 surefire 报告），但**可监控体系完全缺失**（P0），叠加时区与审计截断两处可靠性隐患，必须先修 P0/P1 再合入。

---

## 7.1 问题片段（必填）

### P0 `G16.1` — `todo-task/src/main/java/com/antdigital/todo/task/service/impl/TodoTaskServiceImpl.java:61-79`

入口/出口无任何计数与耗时上报，只有 2 条 INFO；设计 §7.1 要求的 `total/result/rt/idempotent_hit/rate_limited` 均无实现。

```java
L61|    @Override
L62|    public TodoTaskVO createTask(TodoTaskCreateCmd cmd, OperatorContext operator) {
L63|        taskCreateGate.check(operator);
L64|        todoTaskRateLimiter.acquire(operator);
L65|        String requestId = requestIdResolver.resolve(cmd.getRequestId());
L66|        cmd.setRequestId(requestId);
L67|        todoTaskValidator.validate(cmd);
L68|        Optional<TodoTaskVO> replay = todoTaskIdempotentGuard.findReplay(operator.tenantId(), operator.userId(),
L69|                requestId);
L70|        if (replay.isPresent()) {
L71|            LOGGER.info("命中幂等，返回已有记录, tenantId={}, creatorId={}, requestId={}",
L72|                    operator.tenantId(), operator.userId(), requestId);
L73|            return replay.get();      // 问题：无 idempotent_hit 指标
L74|        }
L75|        TodoTaskDO todoTaskDO = todoTaskConverter.toDO(cmd, operator, requestId);
L76|        TodoTaskVO created = todoTaskPersister.persist(todoTaskDO, operator, requestId);
L77|        LOGGER.info("创建待办成功, id={}, creatorId={}, requestId={}", created.getId(), operator.userId(), requestId);
L78|        return created;               // 问题：无 result/rt 指标，无 traceId
L79|    }
```

### P1 `M016` / `G14.4` — `todo-task/src/main/java/com/antdigital/todo/task/converter/TodoTaskConverter.java:27-40`

```java
L27|    private static final DateTimeFormatter DATE_TIME_FORMATTER =
L28|            DateTimeFormatter.ofPattern(TodoTaskConstants.DATE_TIME_PATTERN);
L29|
L30|    private static final int DETAIL_NAME_PREVIEW_LENGTH = 64;
L31|
L32|    private final Clock clock;
L33|
L34|    public TodoTaskConverter() {
L35|        this(Clock.systemDefaultZone());
L36|    }
L37|
L38|    public TodoTaskConverter(Clock clock) {
L39|        this.clock = clock;
L40|    }
```

### P1 `G11.2` — `todo-audit/src/main/java/com/antdigital/todo/audit/service/impl/OperateLogServiceImpl.java:106-111`

```java
L106|    private String truncate(String detail) {
L107|        if (detail.length() <= DETAIL_MAX_LENGTH) {
L108|            return detail;
L109|        }
L110|        return detail.substring(0, DETAIL_MAX_LENGTH) + TRUNCATED_SUFFIX;
L111|    }
```

对照 DDL：`todo-app/src/main/resources/db/schema.sql:41`

```sql
L41|    `detail`         VARCHAR(2048)   NOT NULL DEFAULT '' COMMENT '操作详情摘要（JSON 文本），超长截断',
```

### P1 `G2.3` — `todo-task/src/main/resources/mapper/TodoTaskMapper.xml:37-45`（配合 `db/schema.sql:25`）

```xml
L37|    <select id="selectByRequestId" resultMap="TodoTaskResultMap">
L38|        SELECT <include refid="BaseColumns"/>
L39|        FROM biz_todo_task
L40|        WHERE tenant_id = #{tenantId}
L41|          AND creator_id = #{creatorId}
L42|          AND request_id = #{requestId}
L43|          AND is_deleted = 0
L44|        LIMIT 1
L45|    </select>
```

```sql
L25|    UNIQUE KEY `uk_biz_todo_task_req` (`creator_id`, `request_id`)
```

### P1 `G16.2` — `platform-common/src/main/java/com/antdigital/todo/common/web/LoginContextFilter.java:66-71`

```java
L66|    private void echoTraceId(HttpServletRequest request, HttpServletResponse response) {
L67|        String traceId = request.getHeader(CommonConstants.HEADER_TRACE_ID);
L68|        if (StringUtils.hasText(traceId)) {
L69|            response.setHeader(CommonConstants.HEADER_TRACE_ID, traceId);
L70|        }
L71|    }
```

### P1 REQ-6 — `todo-task/src/main/java/com/antdigital/todo/task/service/impl/TodoTaskPersister.java:77-84`

```java
L77|    private void recordAudit(TodoTaskDO todoTaskDO, OperatorContext operator, String requestId) {
L78|        try {
L79|            operateLogService.record(todoTaskConverter.toAuditCmd(todoTaskDO, operator, requestId));
L80|        } catch (BusinessException exception) {
L81|            LOGGER.error("审计留痕失败，事务回滚, id={}, creatorId={}", todoTaskDO.getId(), operator.userId(), exception);
L82|            throw new BusinessException(ResultCodeEnum.TODO_007, exception);
L83|        }
L84|    }
```

### P2 `A3.4` — `todo-task/src/main/java/com/antdigital/todo/task/service/impl/TodoTaskPersister.java:81`（133 字符）

```java
L80|        } catch (BusinessException exception) {
L81|            LOGGER.error("审计留痕失败，事务回滚, id={}, creatorId={}", todoTaskDO.getId(), operator.userId(), exception);
L82|            throw new BusinessException(ResultCodeEnum.TODO_007, exception);
```

### P2 `A7.1` — `platform-common/src/main/java/com/antdigital/todo/common/exception/BusinessException.java:18-28`

```java
L18|    public BusinessException(ResultCodeEnum resultCode) {
L19|        super(resultCode.getMessage());
L20|        this.resultCode = resultCode;
L21|        this.retryAfterSeconds = null;
L22|    }
L23|
L24|    public BusinessException(ResultCodeEnum resultCode, String message) {
L25|        super(message);
L26|        this.resultCode = resultCode;
L27|        this.retryAfterSeconds = null;
L28|    }
```

### P2 REQ-2 — `todo-task/src/main/java/com/antdigital/todo/task/controller/TodoTaskController.java:40-44`

```java
L40|    @PostMapping("/create")
L41|    public ApiResponse<TodoTaskVO> create(@Valid @RequestBody TodoTaskCreateCmd cmd) {
L42|        OperatorContext operator = operatorContextResolver.current();
L43|        return ApiResponse.ok(todoTaskService.createTask(cmd, operator));
L44|    }
```

### P2 S2.1 — `todo-task/src/main/java/com/antdigital/todo/task/service/TodoTaskValidator.java:72-79`

```java
L72|    private String stripMarkup(String rawText) {
L73|        String text = SCRIPT_BLOCK.matcher(rawText).replaceAll("");
L74|        text = STYLE_BLOCK.matcher(text).replaceAll("");
L75|        text = HTML_TAG.matcher(text).replaceAll("");
L76|        text = JAVASCRIPT_PROTOCOL.matcher(text).replaceAll("");
L77|        text = EVENT_ATTRIBUTE.matcher(text).replaceAll("");
L78|        return CONTROL_CHARS.matcher(text).replaceAll("");
L79|    }
```

---

## 8. 修复任务列表

> 供后续改代码逐项执行与核销；与 §3–§7 的 ❌/⚠️ 一致。
>
> **计数对账**：blocker（P0）= **1 项**（`G16.1` 埋点缺失，拆为 3 条可执行任务）；P1 = 5 项问题 / 6 条任务（时区问题覆盖 `TodoTaskConverter` 与 `OperateLogServiceImpl` 两个文件）；P2 = 5 项问题 / 6 条任务（`A7.1` 覆盖 2 个文件）。

### P0

- [ ] **P0** `todo-task/src/main/java/com/antdigital/todo/task/service/impl/TodoTaskServiceImpl.java:61` — 接入指标埋点，按设计 §7.1 上报 `todo.task.create.total`、`.result`（按 code）、`.rt`（耗时）、`.idempotent_hit`，并在 `TodoTaskRateLimiter.acquire` 失败分支上报 `.rate_limited`
- [ ] **P0** `todo-task/src/main/java/com/antdigital/todo/task/controller/TodoTaskController.java:40` — 在接口入口增加调用量计数（维度：脱敏 tenant/user），并补充 `pom.xml` 的 micrometer 依赖
- [ ] **P0** `todo-audit/src/main/java/com/antdigital/todo/audit/service/impl/OperateLogServiceImpl.java:58` — 在 `record` 的成功/失败分支分别累加 `audit.write.total` / `audit.write.fail`（对应设计 §6.5「失败 ≥1 次 → P2 告警」）

### P1

- [ ] **P1** `G11.2` `todo-audit/src/main/java/com/antdigital/todo/audit/service/impl/OperateLogServiceImpl.java:110` — 截断长度改为 `DETAIL_MAX_LENGTH - TRUNCATED_SUFFIX.length()`，并同步修正 `OperateLogServiceImplTest.java:109` 的期望值
- [ ] **P1** `G14.4` `todo-task/src/main/java/com/antdigital/todo/task/converter/TodoTaskConverter.java:27` — `DateTimeFormatter` 增加 `.withZone(ZoneId.of("Asia/Shanghai"))`，`Clock` 默认改为 `Clock.system(ZoneId.of("Asia/Shanghai"))`
- [ ] **P1** `G16.2` `platform-common/src/main/java/com/antdigital/todo/common/web/LoginContextFilter.java:66` — 将 `X-Trace-Id` 写入 MDC（并在 finally 清理），业务日志改用带 traceId 的格式
- [ ] **P1** `G2.3` `todo-task/src/main/resources/mapper/TodoTaskMapper.xml:40` — 对齐幂等键与重查列：唯一索引改为 `(tenant_id, creator_id, request_id)`（`schema.sql:25`、`schema-test.sql:18` 同步），或重查去掉 `tenant_id` 并在返回前校验归属
- [ ] **P1** `M016` `todo-audit/src/main/java/com/antdigital/todo/audit/service/impl/OperateLogServiceImpl.java:49` — 默认 `Clock` 显式指定 `Asia/Shanghai`
- [ ] **P1** `todo-task/src/main/java/com/antdigital/todo/task/service/impl/TodoTaskPersister.java:80` — 审计异常改为 `catch (RuntimeException)`，`BusinessException` 原样透传，其余统一转 `ResultCodeEnum.TODO_007`

### P2（可选）

- [ ] **P2** `A3.4` `todo-task/src/main/java/com/antdigital/todo/task/service/impl/TodoTaskPersister.java:69` — 折行消除 >120 字符行（其余见 §4 清单，共 12 处）
- [ ] **P2** `A7.1` `platform-common/src/main/java/com/antdigital/todo/common/exception/BusinessException.java:18` — 为 4 个 public 构造器补 Javadoc
- [ ] **P2** `A7.1` `platform-common/src/main/java/com/antdigital/todo/common/api/ApiResponse.java:19` — 为 public 无参构造器补 Javadoc
- [ ] **P2** `REQ-2` `todo-task/src/main/java/com/antdigital/todo/task/model/cmd/TodoTaskCreateCmd.java:11` — 为 `taskName` 增加 `@NotBlank/@Size(max=128)`、`taskDesc` 增加 `@Size(max=1024)`，使 `@Valid` 生效（与设计 §5.1.4 选型 A 一致）
- [ ] **P2** `REQ-7` `platform-common/src/main/java/com/antdigital/todo/common/ratelimit/LocalRateLimitClient.java:18` — 补充 Redis 滑动窗口实现并作为 `@Primary`（本地实现仅作降级），或明确多副本下限流阈值需除以实例数
- [ ] **P2** `S2.1` `todo-task/src/main/java/com/antdigital/todo/task/service/TodoTaskValidator.java:72` — 以 HTML 白名单/转义工具替换正则剔除作为主防线，并在文档中固化「输出侧必须转义」
