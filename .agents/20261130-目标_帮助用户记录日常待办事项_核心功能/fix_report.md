# 代码评审问题修复报告

> **变更** `20261130-目标_帮助用户记录日常待办事项_核心功能 / 新增待办事项（仅创建）`
> **阶段** review · 任务节点「问题修复」 · **依据** `.agents/20261130-目标_帮助用户记录日常待办事项_核心功能/cr_report.md`
> **技能** `dtazziboot-java-coding-standards` · **日期** 2026-11-30

---

## 1. 执行摘要

| 项 | 结果 |
|----|------|
| CR 问题数（P0/P1/P2） | 1 / 5 / 5 |
| 本次修复完成 | P0 **1/1**（拆 3 条任务全绿）、P1 **5/5**（6 条任务全绿）、P2 **3/5 完成 + 1 项按设计意图等价实现 + 2 项记录为不引入** |
| 编译 | `mvn -DskipTests compile` **BUILD SUCCESS**（4 模块） |
| 单测 | `mvn test` **BUILD SUCCESS**：10 个测试类 / **52 用例 / 0 失败 / 0 错误**（修复前 48 用例） |
| 新增测试 | `MetricTagValuesTest`(3)、`LoginContextFilterTest#should_bindAndClearTraceId_when_headerPresent`(1)、`TodoTaskControllerTest`/`TodoTaskServiceImplTest`/`OperateLogServiceImplTest`/`TodoTaskCreateIntegrationTest` 增加埋点断言 |
| 规范复核 | `>120 字节` 行宽：修复前 12 处 → **0 处**；`Clock.systemDefaultZone()` 全仓库 **0 处** |

---

## 2. P0 — 核心链路零埋点（G16.1）

**修复方式**：引入 Micrometer，按系分 §6.5/§7.1 逐点埋点；指标名与标签名统一收敛在
`platform-common`，用户维度用哈希脱敏，避免原始 ID 进入监控维度。

| 编号 | 埋点位置 | 指标 / 维度 | 证据 |
|------|----------|-------------|------|
| P0-1 | `TodoTaskServiceImpl#createTask` 出口 | `todo.task.create.result`(`code`)、`todo.task.create.rt`(`code`)；异常路径同样计数 | `TodoTaskServiceImpl.java:86-112`（`try/catch(BusinessException)/catch(RuntimeException)/finally` 结构，`finally` 统一上报） |
| P0-1 | 幂等 / 限流分支 | `todo.task.create.idempotent_hit`(`tenant_id`)、`todo.task.create.rate_limited`(`tenant_id`) | `TodoTaskServiceImpl.java:97-98,115-121` |
| P0-2 | `TodoTaskController#create` 入口 | `todo.task.create.total`(`scene`=`create_todo`,`tenant_id`,`user_id`=SHA-256 截断) | `TodoTaskController.java:56-60`、`MetricTagValues.java:36-56` |
| P0-2 | 依赖 | `platform-common` 增加 `io.micrometer:micrometer-core`；`todo-app` 增加 `spring-boot-starter-actuator`（提供运行时 `MeterRegistry`，`health` 端点保持不变） | `platform-common/pom.xml:26-29`、`todo-app/pom.xml:22-25` |
| P0-3 | `OperateLogServiceImpl#record` | `audit.write.total` / `audit.write.fail`(`biz_type`) | `OperateLogServiceImpl.java:93-106` |

**新增文件**

- `platform-common/src/main/java/com/antdigital/todo/common/metrics/MetricNames.java`
- `platform-common/src/main/java/com/antdigital/todo/common/metrics/MetricTagValues.java`
- `platform-common/src/test/java/com/antdigital/todo/common/metrics/MetricTagValuesTest.java`

**验证**：`TodoTaskCreateIntegrationTest` 通过真实 HTTP + MyBatis + H2 链路断言
`todo.task.create.total` 计数 ≥ 1；`TodoTaskServiceImplTest` 断言幂等命中计 1、限流计 1 且
`result{code=TODO_008}` 计 1；`OperateLogServiceImplTest` 断言失败时 `audit.write.fail` 计 1。

---

## 3. P1 — 可靠性缺陷

| 编号 | 问题 | 修复 | 证据 |
|------|------|------|------|
| G11.2 | `detail` 截断后 2049 字符，超出 `VARCHAR(2048)` | 保留长度改为 `DETAIL_MAX_LENGTH - TRUNCATED_SUFFIX.length()`，结果恒为 2048 | `OperateLogServiceImpl.java:131-141`；`OperateLogServiceImplTest#should_truncateDetail_when_detailTooLong` 期望值改为 `DETAIL_MAX_LENGTH` |
| G14.4 / M016 | 时区依赖 JVM 默认值 | `TodoTaskConverter`：`BIZ_ZONE = Asia/Shanghai`，`DateTimeFormatter.withZone` + `Clock.system(BIZ_ZONE)`；`OperateLogServiceImpl` 同样绑定东八区；`LocalRateLimitClient` 改用 `Clock.systemUTC()`（滑动窗口只需毫秒时间戳，显式时区避免依赖默认值） | `TodoTaskConverter.java:28-31,37-50`、`OperateLogServiceImpl.java:49-52,62-66`、`LocalRateLimitClient.java:34-41`；`CommonConstants.TIME_ZONE_ASIA_SHANGHAI` |
| G16.2 | `X-Trace-Id` 仅回显响应头，日志无 traceId | 过滤器把 traceId 写入 MDC 键 `traceId`（`finally` 移除），`application.yml` 日志级别列输出 `[traceId=…]`；业务日志补充 `rt` | `LoginContextFilter.java:48-84`、`application.yml:34-38`、`TodoTaskServiceImpl.java:101-102`；实测日志 `INFO [traceId=] … rt=225ms`，`LoginContextFilterTest#should_bindAndClearTraceId_when_headerPresent` 断言 MDC 绑定与清理 |
| G2.3 | 幂等唯一键 `(creator_id, request_id)` 与重查条件 `(tenant_id, creator_id, request_id)` 不一致 | 采纳 CR 的**第二方案**（不迁移 DDL）：重查 SQL 与唯一索引列严格对齐，去掉 `tenant_id` 过滤；`TodoTaskIdempotentGuard` 命中后校验归属，跨租户直接拒绝复用并抛 `TODO_006`，避免跨租户读取与「命中却报 500」的错报 | `TodoTaskMapper.xml:37-43`、`TodoTaskMapper.java:22-32`、`TodoTaskRepository.java:18-27`、`TodoTaskRepositoryImpl.java:32-35`、`TodoTaskIdempotentGuard.java:48-62` |
| REQ-6 | 仅捕获 `BusinessException`，其他运行时异常被映射成 `TODO_006`/`TODO_001` | 改捕 `RuntimeException`，统一转 `TODO_007`（`AUDIT_001` 不再外泄） | `TodoTaskPersister.java:78-95` |

> G2.3 选择说明：唯一索引加 `tenant_id` 会改动交付 DDL（`schema.sql`、`schema-test.sql`）并
> 连带修改 `docs/ARCHITECTURE.md`、模块 README 与系分 §5.1.1.1；而「查询列与索引列对齐 + 归属校验」
> 为纯代码改动，零 DDL 变更、零文档漂移，且不引入跨租户读取，故取后者。

---

## 4. P2 — 可读性与规范

| 编号 | 问题 | 处理 | 证据 |
|------|------|------|------|
| A3.4 | 12 处行宽 >120 | **12/12 修复**；全量正则复核（`LC_ALL=C` 按字节）`platform-common`/`todo-task`/`todo-audit`/`todo-app` 的 `.java` **0 处超标** | `GlobalExceptionHandler.java:53`、`TodoTaskServiceImpl.java`、`TodoTaskPersister.java`、`OperateLogServiceImpl.java`、`OperatorContextHolder.java:6`、`TodoTaskValidator.java`、`TodoTaskCreateProperties.java`、`TodoTaskControllerTest`/`TodoTaskCreateIntegrationTest` 文本块（拆为多行合法 JSON，载荷不变） |
| A7.1 | public 构造器缺 Javadoc | `BusinessException` 3 个构造器、`ApiResponse` 无参构造器补齐 | `BusinessException.java:18-46`、`ApiResponse.java:19-24` |
| REQ-2 | `@Valid` 为空操作，与系分 §5.1.4 选型 A（注解 + Validator）不一致 | 改为「注解声明 + Validator 编程触发」：`TodoTaskCreateCmd.taskName` 增加 `@NotBlank`，`TodoTaskValidator` 通过 `jakarta.validation.Validator` 执行注解并把违规字段映射为 `TODO_002`；控制器移除失效的 `@Valid` | `TodoTaskCreateCmd.java:8-22`、`TodoTaskValidator.java:24-30,52-58,86-100`、`TodoTaskController.java:16-24,52-59`；`TodoTaskValidatorTest` 12 个既有用例（含 null/空串/纯空白 → `TODO_002`）保持全绿 |
| REQ-7 | 仅本地限流，多副本阈值放大 | **按 CR 给出的第二选项落地**：在类注释、配置项注释与 `application.yml` 明确「`rate-limit` 为单副本阈值，多副本按副本数均分」，不引入 Redis（系分为弱依赖、本期未落地 Redis） | `LocalRateLimitClient.java:12-24`、`TodoTaskCreateProperties.java:10-18`、`application.yml:41` |
| S2.1 | 正则剔除作为唯一 XSS 防线 | **不引入第三方白名单库**（新增运行时依赖超出最小闭环）；已在风险章节记录：输出为 JSON 非 HTML 渲染，正则过滤为纵深防御，接入富文本或前端渲染前须替换为白名单库/输出侧转义 | 见 §6 残留风险 |

> REQ-2 说明：`@Size` 未加在 `taskName` 上是有意取舍——注解按 UTF-16 长度计数，而接口契约按
> **Unicode 码点**（`TodoTaskValidator#codePointLength`）计算；若用 `@Size(max=128)`，128 个
> emoji 会被误判为超长并返回 `TODO_003`。故必填下沉到注解、长度保留在 Validator，属于对选型 A
> 的等价实现（注解 + Validator 双层），并已在类注释中固化理由。

---

## 5. 验证记录

```bash
export JAVA_HOME=/tmp/toolchain/jdk-21.0.2
/tmp/toolchain/apache-maven-3.9.9/bin/mvn -B -DskipTests compile   # BUILD SUCCESS
/tmp/toolchain/apache-maven-3.9.9/bin/mvn -B test                  # BUILD SUCCESS
```

| 模块 | 测试类 | 用例 | 失败 | 错误 |
|------|--------|-----:|-----:|-----:|
| platform-common | GlobalExceptionHandlerTest(3)、LoginContextFilterTest(5)、RequestIdResolverTest(7)、MetricTagValuesTest(3) | 18 | 0 | 0 |
| todo-audit | OperateLogServiceImplTest | 5 | 0 | 0 |
| todo-task | TodoTaskControllerTest(3)、TodoTaskServiceImplTest(6)、TodoTaskPersisterTest(5)、TodoTaskValidatorTest(13) | 27 | 0 | 0 |
| todo-app | TodoTaskCreateIntegrationTest | 2 | 0 | 0 |
| **合计** | 10 个测试类 | **52** | **0** | **0** |

覆盖到的真实执行路径：`TodoTaskCreateIntegrationTest` 走 `MockMvc → LoginContextFilter →
Controller → Service → Persister(@Transactional) → MyBatis → H2`，并回查
`biz_todo_task` / `biz_operate_log`；同时断言 `todo.task.create.total` 已上报。
第二输入路径（同 `requestId` 重复提交）验证幂等未重复落库、未重复写审计。

静态复核命令与结果：

```bash
# 行宽（按字节）：0 处 >120
for f in $(find platform-common/src todo-task/src todo-audit/src todo-app/src -name '*.java'); do
  LC_ALL=C awk -v F="$f" 'length($0)>120 { print F":"FNR": "length($0) }' "$f"
done
# 默认时区依赖：0 处
grep -rn "systemDefaultZone" platform-common/src todo-task/src todo-audit/src todo-app/src
```

---

## 6. 残留风险与后续建议

1. **REQ-7 分布式限流**：当前仅本地滑动窗口，多副本下全局阈值为「配置值 × 副本数」。若需要
   精确全局阈值，应新增 Redis 实现并作为 `@Primary`，本地实现仅作降级（属跨迭代基础设施改造）。
2. **S2.1 内容过滤**：正则剔除对畸形标签变体不完备。本期输出为 JSON、无服务端渲染点，风险可控；
   一旦引入富文本或服务端渲染，必须替换为 HTML 白名单库，并在输出侧统一转义。
3. **指标导出**：应用已暴露 Actuator（仅 `health`）与 `MeterRegistry`；接入 Prometheus 等注册表
   与告警规则（§6.5 阈值）属运维侧配置，未在本期落库为代码。
4. **跨租户同幂等键**：同一 `creator_id + request_id` 出现在不同租户时，唯一键（不含租户）冲突后
   因归属校验被拒绝并返回 `TODO_006`。该场景属客户端复用 requestId 的异常用法，若后续确认需要
   租户级幂等，可将唯一索引调整为 `(tenant_id, creator_id, request_id)` 并同步系分 §5.1.1.1。
5. 埋点维度包含 `tenant_id`：内部 2000 用户规模下基数可控；若后续引入大量租户，需评估维度裁剪。

---

## 7. 变更文件清单

**新增（3）**

- `platform-common/src/main/java/com/antdigital/todo/common/metrics/MetricNames.java`
- `platform-common/src/main/java/com/antdigital/todo/common/metrics/MetricTagValues.java`
- `platform-common/src/test/java/com/antdigital/todo/common/metrics/MetricTagValuesTest.java`

**主代码修改（16）**

- `platform-common/pom.xml`、`todo-app/pom.xml`
- `platform-common/.../constant/CommonConstants.java`、`.../api/ApiResponse.java`、
  `.../exception/BusinessException.java`、`.../ratelimit/LocalRateLimitClient.java`、
  `.../web/LoginContextFilter.java`、`.../web/GlobalExceptionHandler.java`、
  `.../context/OperatorContextHolder.java`
- `todo-audit/.../service/impl/OperateLogServiceImpl.java`
- `todo-task/.../controller/TodoTaskController.java`、`.../service/impl/TodoTaskServiceImpl.java`、
  `.../service/impl/TodoTaskPersister.java`、`.../service/TodoTaskIdempotentGuard.java`、
  `.../service/TodoTaskValidator.java`、`.../converter/TodoTaskConverter.java`、
  `.../model/cmd/TodoTaskCreateCmd.java`、`.../config/TodoTaskCreateProperties.java`、
  `.../dao/mapper/TodoTaskMapper.java`、`.../dao/repository/TodoTaskRepository.java`、
  `.../dao/repository/impl/TodoTaskRepositoryImpl.java`、`.../resources/mapper/TodoTaskMapper.xml`
- `todo-app/src/main/resources/application.yml`

**测试修改（5）**

- `platform-common/.../web/LoginContextFilterTest.java`
- `todo-audit/.../OperateLogServiceImplTest.java`
- `todo-task/.../TodoTaskControllerTest.java`、`.../TodoTaskValidatorTest.java`、
  `.../TodoTaskServiceImplTest.java`
- `todo-app/.../TodoTaskCreateIntegrationTest.java`

**文档同步（4）**

- `docs/ARCHITECTURE.md`（技术栈、包结构、关键决策、运行态约束、新增 §8 可观测性）
- `docs/modules/platform-common/README.md`、`docs/modules/todo-task/README.md`、
  `docs/modules/todo-audit/README.md`
