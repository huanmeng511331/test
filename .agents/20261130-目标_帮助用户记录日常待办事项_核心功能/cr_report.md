# Code Review Report

> **Change** `todo-item-create` · **分支/Commit** `task/DEV-d885ee0d-78e2-11f1-8f3f-75954cb1c56f-9561993d-e88b-4d7d-9c20-4b665304be5a` / `049a02b` · **日期** `2026-11-30` · **审查者** AI
>
> **AI**：等级 **P0 / P1 / P2**；G/S 以 checklist 行内定义为准；Bug 模式以 `bug-pattern-checklist.md` 表头为准（Blocker→P0、Major→P1、Info→P2）。已**先**运行 `scan-all-rules.sh` 并将要点并入 §5，**再**写 LLM 结论。问题均含 `path:line` 或清单 ID。
>
> **配套产物**：`.agents/20261130-目标_帮助用户记录日常待办事项_核心功能/2026-11-30-cr-checklist.md`（执行队列 + 222 条 ID 逐条核销）。
> **预扫结果**：5 条命中（P0=3 / P2=2），其中 3 条 `G16.2 CatchWithoutLogging` 经复核为**误报**（catch 内均有日志），2 条 `A3.4` 成立。

---

## 1. 审查范围

| 项 | 值 |
|----|-----|
| `.java` 文件数 | `32`（主代码 27 + 测试 5） |
| 变更行数 | `+3045 / -0`（41 个文件，全部新增） |
| 变更来源 | `git diff HEAD~1 HEAD`（`[auto-dev] 编码实现 (stage: coding, round: 1)`） |
| 构建/测试执行 | **未执行**：审查环境 `java`/`mvn` 不在 PATH（`/tmp` 便携工具链已不在），按技能要求改为静态审查；`mvn test` 45 用例通过性引用 `impl.md:163-166` 记录，未经本次复核 |

| 类/接口 | 路径 | 角色 |
|---------|------|------|
| `TodoApplication` | `src/main/java/com/antdigital/todo/TodoApplication.java` | 启动类 |
| `ApiResult` | `src/main/java/com/antdigital/todo/common/api/ApiResult.java` | 统一出参 |
| `ClockConfig` | `src/main/java/com/antdigital/todo/common/config/ClockConfig.java` | 时钟（Asia/Shanghai） |
| `WebMvcConfig` | `src/main/java/com/antdigital/todo/common/config/WebMvcConfig.java` | 拦截器注册 |
| `TodoConstants` / `WebConstants` | `src/main/java/com/antdigital/todo/common/constant/` | 业务/Web 常量 |
| `InvokerContext` / `InvokerContextHolder` | `src/main/java/com/antdigital/todo/common/context/` | 调用者上下文（ThreadLocal） |
| `BizException` / `TodoErrorEnum` / `GlobalExceptionHandler` | `src/main/java/com/antdigital/todo/common/exception/` | 错误码与异常映射 |
| `TextUtil` | `src/main/java/com/antdigital/todo/common/util/TextUtil.java` | 清洗/长度工具 |
| `LoginInterceptor` | `src/main/java/com/antdigital/todo/common/web/LoginInterceptor.java` | 登录态拦截 |
| `TodoCreateProperties` | `src/main/java/com/antdigital/todo/todo/config/TodoCreateProperties.java` | `todo.create.*` 配置 |
| `HealthController` / `TodoItemController` | `src/main/java/com/antdigital/todo/todo/controller/` | 探针 / W01 入口 |
| `CreateTodoItemCmd` / `TodoItemVO` / `TodoItemDO` | `src/main/java/com/antdigital/todo/todo/model/` | DTO/VO/DO |
| `TodoItemService` / `TodoItemServiceImpl` | `src/main/java/com/antdigital/todo/todo/service/` | F01–F05 主逻辑 |
| `TodoItemRepository` / `TodoItemRepositoryImpl` / `TodoItemMapper` | `src/main/java/com/antdigital/todo/todo/{repository,dao}` | 数据访问 |
| `FixedWindowCounter` / `TodoCreateRateLimiter` / `TodoCreateMetrics` | `src/main/java/com/antdigital/todo/todo/support/` | 限流 / 埋点 |
| 5 个测试类 | `src/test/java/com/antdigital/todo/**` | `impl.md:163-166` 记录 45 用例（单测 42 + 集成 3），本次未复跑 |

---

## 2. 问题计数

| P0 | P1 | P2 |
|----|----|-----|
| 0 | 5 | 9 |

---

## 3. Step 2 — 功能（REQ）

### REQ-1: `F01 新增待办事项（名称 + 描述）`

| Scenario | 结果 | Spec证据 | 代码证据 | 说明 |
|----------|------|----------|----------|------|
| 合法入参 → 落库并返回 itemId | ✅ | `design.md:27`「录入事项名称（必填）与事项描述（选填），提交后落库并返回事项标识」；`design.md:51` | `TodoItemController.java:42-47`、`TodoItemServiceImpl.java:63-109`；`TodoItemCreateIntegrationTest.java:60-79` | 单测 + H2 集成测试双覆盖，落库字段与回显一致 |
| 名称首尾空格/控制字符/零宽字符被清洗后入库 | ✅ | `design.md:409` R07 | `TextUtil.java:35-48`；`TodoItemServiceImplTest.java:120-135` | 清洗在长度校验之前，符合 R01/R07 |

### REQ-2: `F02 入参校验与清洗（R01–R04）`

| Scenario | 结果 | Spec证据 | 代码证据 | 说明 |
|----------|------|----------|----------|------|
| 名称空/超 128 → TODO_001 | ✅ | `design.md:403` R01 | `TodoItemServiceImpl.java:138-143`；`TodoItemServiceImplTest.java:244-273` | 按码点计长，与 MySQL `varchar` 语义一致 |
| 描述 null/超 1024 → 空串/ TODO_001 | ✅ | `design.md:404-405` R02/R03 | `TodoItemServiceImpl.java:145-149`、`TextUtil.java:35-38` | — |
| requestId 长度/字符/全占位非法 → TODO_001 | ⚠️ | `design.md:406` R04 | `CreateTodoItemCmd.java:23-26`、`TodoItemServiceImpl.java:151-162` | 规则本身正确；但 `@Pattern` 在服务端 trim **之前**生效，带首尾空白的 requestId 直接 400，与 `design.md:242`「服务端统一 trim」不一致（见 P2-8） |

### REQ-3: `F03 重复提交防护（R05）`

| Scenario | 结果 | Spec证据 | 代码证据 | 说明 |
|----------|------|----------|----------|------|
| 同 tenant+requestId 且内容一致 → 返回首次记录 | ✅ | `design.md:407` R05 | `TodoItemServiceImpl.java:83-86,111-119`；`TodoItemCreateIntegrationTest.java:81-93` | 集成测试断言仅 1 条记录、itemId 相同 |
| 同键但内容不一致 → TODO_002 | ✅ | `design.md:407`、`design.md:421` | `TodoItemServiceImpl.java:131-136`；`TodoItemCreateIntegrationTest.java:95-105` | HTTP 409 由 `TodoErrorEnum:19` 保证 |
| 并发同键 → 唯一键冲突后回查返回，不暴露 500 | ✅ | `design.md:422` | `TodoItemServiceImpl.java:90-100,121-129`；`TodoItemServiceImplTest.java:208-223` | 回查仍为空时降级 TODO_500（极端竞态，可接受） |

### REQ-4: `F04 创建结果返回`

| Scenario | 结果 | Spec证据 | 代码证据 | 说明 |
|----------|------|----------|----------|------|
| data 含 itemId(字符串)/itemName/description/creator/gmtCreate | ✅ | `design.md:307-317` | `TodoItemServiceImpl.java:192-202`、`TodoItemVO.java:10-69`；`TodoItemControllerTest.java:90-100` | 主键转字符串避免精度丢失；时间格式 `yyyy-MM-dd HH:mm:ss` |

### REQ-5: `F05 埋点与日志（R10 / 6.5）`

| Scenario | 结果 | Spec证据 | 代码证据 | 说明 |
|----------|------|----------|----------|------|
| 每次创建上报结果码/耗时/幂等命中 | ⚠️ | `design.md:412` R10 | `TodoCreateMetrics.java:35-46`、`TodoItemServiceImpl.java:64-108` | 逻辑覆盖成功/幂等/失败三态；但指标仅进程内 `LongAdder` + 日志，未接入监控系统（P1-4） |
| 日志含 traceId/tenantId/creator/itemId，不含描述原文 | ⚠️ | `design.md:533` | `TodoItemServiceImpl.java:104-107,116-117` | 成功日志含 tenantId/creator/itemId/cost，**无 traceId**；异常日志（`GlobalExceptionHandler.java:34-68`）不含任何业务上下文（P1-3）。描述原文确实未落日志 ✅ |

### REQ-6: `R06 身份与租户来源`

| Scenario | 结果 | Spec证据 | 代码证据 | 说明 |
|----------|------|----------|----------|------|
| tenantId/creator 只取登录态，忽略入参 | ⚠️ | `design.md:408` R06；`design.md:62` A02；`design.md:305` | `LoginInterceptor.java:34-44`、`CreateTodoItemCmd.java:14-26` | Body 同名入参被 Jackson 忽略 ✅；但身份取自客户端可写请求头且无签名/来源校验（P1-1） |
| 登录态缺失 → 401，不进业务逻辑 | ✅ | `design.md:419` | `LoginInterceptor.java:36-45`；`TodoItemControllerTest.java:117-127` | 断言未调用限流与 Service |

### REQ-7: `R08 限流`

| Scenario | 结果 | Spec证据 | 代码证据 | 说明 |
|----------|------|----------|----------|------|
| 单用户 > 20 QPS → TODO_003 + 429 + `Retry-After: 1` | ✅ | `design.md:410`、`design.md:425` | `TodoCreateRateLimiter.java:70-80`、`GlobalExceptionHandler.java:38-42`；`TodoItemControllerTest.java:145-161` | 单用户维度生效 |
| 集群 > 200 QPS → TODO_003 | ⚠️ | `design.md:410`、`design.md:490`（令牌桶） | `TodoCreateRateLimiter.java:47-51,63-68`、`FixedWindowCounter.java:38-59` | 集群计数为**单实例**固定窗口，多副本下阈值放大 N 倍且窗口边界可双倍突刺（P1-2） |

### REQ-8: `R09 功能开关与灰度`

| Scenario | 结果 | Spec证据 | 代码证据 | 说明 |
|----------|------|----------|----------|------|
| `enabled=false` → TODO_004 | ✅ | `design.md:411`、`design.md:558` | `TodoItemServiceImpl.java:164-167`；`TodoItemServiceImplTest.java:313-327` | — |
| 租户尾号不在灰度名单 → TODO_004 | ✅ | `design.md:552` | `TodoItemServiceImpl.java:168-175`；`TodoItemServiceImplTest.java:329-358` | 空名单=全量放开，语义与设计一致 |
| 开关修改后秒级生效（无需重启） | ❌ | `design.md:558`「无需发版、无需回滚」 | `TodoCreateProperties.java:14-21`、`application.yml:28-31` | `@ConfigurationProperties` 读本地配置，无 `@RefreshScope`/配置中心，需重启生效（P1-5） |

### REQ-9: `异常场景与错误码映射`

| Scenario | 结果 | Spec证据 | 代码证据 | 说明 |
|----------|------|----------|----------|------|
| 参数非法 → TODO_001/400；幂等冲突 → TODO_002/409；限流 → TODO_003/429；系统异常 → TODO_500/500 | ✅ | `design.md:414-427` | `GlobalExceptionHandler.java:30-77`、`TodoErrorEnum.java:12-31`；`TodoItemControllerTest.java:104-177` | 6 个 Controller 用例覆盖全部映射 |
| 405/415 等客户端错误 | ⚠️ | 设计未列 | `GlobalExceptionHandler.java:66-72` | 被兜底 `Exception` 处理器吞成 TODO_500/500（P2-4） |

### REQ-10: `兼容性与数据模型`

| Scenario | 结果 | Spec证据 | 代码证据 | 说明 |
|----------|------|----------|----------|------|
| 新增表向前兼容，含 tenant 隔离与幂等唯一键 | ✅ | `design.md:41`、`design.md:262-266` | `todo_item.sql:16-18` | `pk_`/`uk_`/`idx_` 命名、最左前缀均符合 |
| 逻辑删除后唯一键与查询条件协同 | ⚠️ | `design.md:561`（支持逻辑删除） | `todo_item.sql:17`、`TodoItemMapper.xml:27` | 唯一键不含 `is_deleted`，查询却过滤 `is_deleted=0`（P2-1，本期无删除入口，前瞻风险） |

---

## 4. Step 3 — 可读性检查

| 结果 | 说明（违规写 Ax.x 与 `path:行`） |
|------|--------------------------------|
| ⚠️/❌ | **A2.4 ❌**：非静态 import 未按 ASCII 字典序（`java.*` 位于 `org.*` 之后），示例 `src/main/java/com/antdigital/todo/todo/service/impl/TodoItemServiceImpl.java:15-24`，全仓同风格（P2-9）。**A3.4 ❌**：`src/test/java/com/antdigital/todo/todo/service/impl/TodoItemServiceImplTest.java:213`、`:229` 行宽 > 120（P2-6）。**A1/A2.1-2.3/A2.5/A3.1-3.3/A3.5-3.8/A4/A5/A6/A7 ✅**：UTF-8 无 Tab、无 `import *`、K&R 与 4 空格、命名规范（类/方法/常量/测试类）、`@Override` 齐备、无空 catch、无 switch/数组 C 风格、`long` 字面量带 `L`、public 类与方法有 Javadoc（getter/setter 属 A7.3 豁免）。 |

---

## 5. Step 4 — 可靠性检查

| 域 | 参考 | 结果 | 等级 | 说明（列命中 ID 或「已扫无命中」） |
|----|------|------|------|-------------------------------------|
| 可靠性 | `reliability-checklist.md` G1–G18 | ⚠️ | P1 | **G8.1** 埋点 `catch (Throwable)` 过宽（P2-2）；**G12.2 / G17.1** 开关读本地配置、需重启生效（P1-5）；**G16.1** 指标未接入监控（P1-4）；**G16.2** 异常日志缺 traceId/tenant 上下文（P1-3）；G1.1/G1.2/G2.1/G4.x/G8.3/G8.5/G9.1/G9.2/G11.x/G13.1/G14.2-14.4/G15.x/G17.2/G17.3 ✅；G5/G6/G7/G12.1/G11.4/G14.1 N/A（无 MQ/缓存/调度/资金） |
| 安全 | `security-checklist.md` S1–S10 | ⚠️ | P1 | **S8.1** 身份/租户取自客户端请求头且无签名校验（P1-1）；**S9.1** DB 默认口令占位（P2-3）；**S8.3** 自增主键可预测（本期无读接口，P2 备注）；S1.1 ✅ 全 `#{}`；S9.2 ✅ 描述原文不落日志；S10.1/S10.2 无 Cookie 会话/未开 CORS |
| Bug 模式 | `bug-pattern-checklist.md` B/M/I（120） | ✅ | P2 | 预扫 `scan-all-rules.sh` 命中 3 条 `G16.2` 均误报（catch 内有日志）；LLM 逐条核销 120 条：B001–B081、M001–M027、I001–I010 无 Blocker/Major 命中；`B022` ✅ `DateTimeFormatter`、`B049/B052` ✅ `yyyy-MM-dd`、`B055` ✅ Mockito 用法、`B080` ✅ 全部用例有断言、`M027` ✅ `ThreadLocal` 为 `static final`。仅 P2 见 §7.1 |

**预扫命令与输出（已并入）**：

```text
bash references/script/scan-all-rules.sh src/main/java src/test/java
[P0] G16.2 — CatchWithoutLogging: .../TodoItemServiceImpl.java:67   -> 复核：误报（:68 埋点后 rethrow，:96-97 LOGGER.warn）
[P0] G16.2 — CatchWithoutLogging: .../TodoItemServiceImpl.java:95   -> 复核：误报（catch 内 LOGGER.warn）
[P0] G16.2 — CatchWithoutLogging: .../TodoCreateMetrics.java:43     -> 复核：有日志；catch Throwable 本身按 P2-2 记录
[P2] A3.4 — LineWidthExceeded: .../TodoItemServiceImplTest.java:213 -> 成立
[P2] A3.4 — LineWidthExceeded: .../TodoItemServiceImplTest.java:229 -> 成立
=== Summary: 5 findings (P0=3, P1=0, P2=2) | 52/222 rules scanned ===
```

---

## 6. Step 5 — 自定义扩展检查

| 域 | 参考 | 结果 | 等级 | 说明 |
|----|------|------|------|------|
| 自定义扩展 | `customized-checklist.md` U* | N/A | — | `N/A(未启用自定义规则)`；其示例项「Controller 入参必须 `@Valid`」经核对已满足（`TodoItemController.java:43`） |

---

## 7. 结论

- **合并建议**：**修复后合并**（无 P0；5 项 P1 建议合并前修复，其中 P1-1/P1-2 与本迭代内网内部使用的定位可接受，但必须补齐信任边界与集群限流口径）
- **P0**：无。核心链路 F01–F04 功能与 `design.md` 一致：单表幂等创建、唯一键兜底、错误码与 HTTP 语义映射、参数清洗与边界校验均有实现与用例证据；SQL 全部参数化，无注入面。
- **P1**：
  1. `S8.1` 身份/租户来自客户端可写请求头，应用侧无签名或来源校验（P1-1）。
  2. `R08` 集群限流按实例计数 + 固定窗口，与「集群 200 QPS、令牌桶」不符（P1-2）。
  3. `G16.2` 异常日志缺 traceId/tenantId/creator，排障不可追溯（P1-3）。
  4. `G16.1` 指标未暴露给监控系统，6.5 告警规则无法落地（P1-4）。
  5. `G12.2/G17.1` 应急开关读本地配置、需重启生效，未达「秒级止血」（P1-5）。
- **P1/P2**：P2 共 9 项：逻辑删除后幂等键冲突（P2-1）、`catch (Throwable)`（P2-2）、DB 默认口令（P2-3）、405/415 误映射 500（P2-4）、`FEATURE_CLOSED` 用 403（P2-5）、测试行宽（P2-6）、限流阈值缺配置校验（P2-7）、`@Pattern` 先于 trim（P2-8）、import 顺序（P2-9）。
- **一句话**：`功能闭环与幂等/校验工程质量良好，主要缺口集中在「身份信任边界、集群限流口径、可观测性与秒级应急」四项非功能设计承诺，属修复后可合并。`

---

## 7.1 问题片段（必填）

### P1-1 `S8.1` `src/main/java/com/antdigital/todo/common/web/LoginInterceptor.java:34-44` — 身份与租户直接取客户端请求头，无签名/来源校验，可伪造任意 `tenantId`/`creator` 落库。

片段范围：`src/main/java/com/antdigital/todo/common/web/LoginInterceptor.java:34-44`

```java
L34|        String tenantId = request.getHeader(WebConstants.HEADER_TENANT_ID);
L35|        String creator = request.getHeader(WebConstants.HEADER_USER_ID);
L36|        if (!isValidLoginState(tenantId, WebConstants.TENANT_ID_MAX_LEN)
L37|                || !isValidLoginState(creator, WebConstants.CREATOR_MAX_LEN)) {
L38|            LOGGER.warn("unauthorized request, uri={}, tenantIdPresent={}, creatorPresent={}",
L39|                    request.getRequestURI(), tenantId != null, creator != null);
L40|            writeUnauthorized(response);
L41|            return false;
L42|        }
L43|        InvokerContextHolder.set(new InvokerContext(tenantId.strip(), creator.strip()));
L44|        return true;
```

> 依据 `design.md:513`「全局登录态拦截器统一校验」与 `design.md:62` A02「tenant_id、creator 均取自统一登录态，前端不可传入」：当前仅校验「头存在且非空白」，未校验网关签名/可信来源。需在文档与部署层显式声明「应用仅可由网关访问、外部同名头必须被剥离」，或增加网关签名校验；否则应升级为 P0。

### P1-2 `R08` `src/main/java/com/antdigital/todo/todo/support/TodoCreateRateLimiter.java:47-51` — 集群阈值按单实例计数，多副本下实际放行 = 200 × 副本数；计数器为固定窗口，窗口边界允许 2 倍突刺。

片段范围：`src/main/java/com/antdigital/todo/todo/support/TodoCreateRateLimiter.java:47-51`

```java
L47|    TodoCreateRateLimiter(TodoCreateProperties properties, LongSupplier timeSupplier) {
L48|        this.userQpsLimit = properties.getUserQpsLimit();
L49|        this.clusterCounter = new FixedWindowCounter(properties.getClusterQpsLimit(), timeSupplier);
L50|        this.timeSupplier = timeSupplier;
L51|    }
```

片段范围：`src/main/java/com/antdigital/todo/todo/support/FixedWindowCounter.java:42-58`

```java
L42|        long now = timeSupplier.getAsLong();
L43|        long currentWindowStart = now / WINDOW_MILLIS * WINDOW_MILLIS;
L44|        while (true) {
L45|            WindowState current = state.get();
L46|            if (current.windowStart() != currentWindowStart) {
L47|                if (state.compareAndSet(current, new WindowState(currentWindowStart, 1))) {
L48|                    return true;
L49|                }
L50|                continue;
L51|            }
L52|            if (current.count() >= limit) {
L53|                return false;
L54|            }
```

> 另：`acquire()` 先扣集群额度再判单用户额度（`TodoCreateRateLimiter.java:58-61`），被单用户限流拒绝的请求也会消耗集群配额。

### P1-3 `G16.2` `src/main/java/com/antdigital/todo/common/exception/GlobalExceptionHandler.java:30-43` — 异常日志只有错误码与异常类型，缺少 traceId / tenantId / creator，线上无法定位到人。

片段范围：`src/main/java/com/antdigital/todo/common/exception/GlobalExceptionHandler.java:30-43`

```java
L30|    @ExceptionHandler(BizException.class)
L31|    public ResponseEntity<ApiResult<Void>> handleBizException(BizException ex) {
L32|        HttpStatus httpStatus = ex.getHttpStatus();
L33|        if (httpStatus.is5xxServerError()) {
L34|            LOGGER.error("biz exception, errorCode={}, message={}", ex.getErrorCode(), ex.getMessage(), ex);
L35|        } else {
L36|            LOGGER.warn("biz exception, errorCode={}, message={}", ex.getErrorCode(), ex.getMessage());
L37|        }
```

片段范围：`src/main/java/com/antdigital/todo/common/exception/GlobalExceptionHandler.java:66-72`

```java
L66|    @ExceptionHandler(Exception.class)
L67|    public ResponseEntity<ApiResult<Void>> handleException(Exception ex) {
L68|        LOGGER.error("system exception, type={}", ex.getClass().getName(), ex);
L69|        return ResponseEntity.status(TodoErrorEnum.SYSTEM_ERROR.getHttpStatus())
L70|                .body(ApiResult.failure(TodoErrorEnum.SYSTEM_ERROR.getCode(),
L71|                        TodoErrorEnum.SYSTEM_ERROR.getMessage()));
L72|    }
```

> `design.md:533` 要求结构化日志含 `traceId、tenantId、creator、itemId、result、cost、idempotentHit`。

### P1-4 `G16.1` `src/main/java/com/antdigital/todo/todo/support/TodoCreateMetrics.java:26-46` — 指标只在进程内累加并打日志，未注册 Micrometer/未输出到监控采集，`design.md:534` 的成功率/P95/TODO_500 告警无法生效。

片段范围：`src/main/java/com/antdigital/todo/todo/support/TodoCreateMetrics.java:26-46`

```java
L26|    private final Map<String, LongAdder> counters = new ConcurrentHashMap<>();
...
L35|    public void record(String resultCode, long costMillis, boolean idempotentHit) {
L36|        try {
L37|            counters.computeIfAbsent(resultCode, key -> new LongAdder()).increment();
L38|            if (idempotentHit) {
L39|                counters.computeIfAbsent(KEY_IDEMPOTENT_HIT, key -> new LongAdder()).increment();
L40|            }
L41|            LOGGER.info("todo_create_total result={}, cost={}ms, idempotentHit={}",
L42|                    resultCode, costMillis, idempotentHit);
L43|        } catch (Throwable throwable) {
L44|            LOGGER.warn("todo create metrics failed, result={}", resultCode, throwable);
L45|        }
L46|    }
```

### P1-5 `G17.1` `src/main/java/com/antdigital/todo/todo/config/TodoCreateProperties.java:14-21` — 应急开关绑定本地 `application.yml`，无配置中心/`@RefreshScope`，关闭需重启，未满足「秒级止血」。

片段范围：`src/main/java/com/antdigital/todo/todo/config/TodoCreateProperties.java:14-21`

```java
L14|@ConfigurationProperties(prefix = "todo.create")
L15|public class TodoCreateProperties {
L16|
L17|    /** 创建功能总开关。 */
L18|    private boolean enabled = true;
L19|
L20|    /** 灰度租户尾号集合；为空表示全量放开。 */
L21|    private List<String> grayTenants = new ArrayList<>();
```

> `design.md:558`：「配置中心 `todo.create.enabled=false` 秒级关闭创建入口……无需发版、无需回滚」；`impl.md:236` 已将其列为后续项。

### P2-1 `src/main/resources/mapper/TodoItemMapper.xml:21-29` + `src/main/resources/db/todo_item.sql:17` — 唯一键不含 `is_deleted`，查询却过滤 `is_deleted = 0`：逻辑删除后同 `requestId` 重试会插入冲突 → 回查为空 → 返回 TODO_500。

片段范围：`src/main/resources/mapper/TodoItemMapper.xml:21-29`（非 Java，按 §7.1 说明给出 XML 证据）

```xml
L21|    <select id="selectByRequestId" resultMap="TodoItemResultMap">
L22|        SELECT
L23|        <include refid="BaseColumns"/>
L24|        FROM todo_item
L25|        WHERE tenant_id = #{tenantId}
L26|        AND request_id = #{requestId}
L27|        AND is_deleted = 0
L28|        LIMIT 1
L29|    </select>
```

片段范围：`src/main/resources/db/todo_item.sql:16-18`

```sql
L16|    PRIMARY KEY (`id`),
L17|    UNIQUE KEY `uk_todo_item_tenant_req` (`tenant_id`, `request_id`),
L18|    KEY `idx_todo_item_tenant_creator` (`tenant_id`, `creator`, `gmt_create`)
```

> 本期无删除接口，风险不外露；后续引入删除能力时需将 `is_deleted` 纳入唯一键或改为「删除即失效 requestId」。

### P2-2 `G8.1（降级 P2）` `src/main/java/com/antdigital/todo/todo/support/TodoCreateMetrics.java:43` — `catch (Throwable)` 会连 `OutOfMemoryError`/`StackOverflowError` 一并吞掉，建议收窄为 `RuntimeException`。

片段范围：`src/main/java/com/antdigital/todo/todo/support/TodoCreateMetrics.java:41-45`

```java
L41|            LOGGER.info("todo_create_total result={}, cost={}ms, idempotentHit={}",
L42|                    resultCode, costMillis, idempotentHit);
L43|        } catch (Throwable throwable) {
L44|            LOGGER.warn("todo create metrics failed, result={}", resultCode, throwable);
L45|        }
```

> R10 确要求「埋点失败不影响主流程」，此处按 P2 而非 G8.1 默认 P1 记录；保留「不影响主流程」语义的前提下收窄捕获范围即可。

### P2-3 `S9.1（降级 P2）` `src/main/resources/application.yml:11-15` — DB 口令带默认占位值，生产若忘记注入则静默使用弱口令；建议去掉默认值，让启动直接失败。

片段范围：`src/main/resources/application.yml:11-15`

```yaml
L11|  datasource:
L12|    driver-class-name: com.mysql.cj.jdbc.Driver
L13|    url: jdbc:mysql://127.0.0.1:3306/todo?...&connectTimeout=1000&socketTimeout=3000
L14|    username: ${TODO_DB_USERNAME:todo}
L15|    password: ${TODO_DB_PASSWORD:todo}
```

> 非真实密钥（占位），故按 P2；若仓库未来出现真实口令则立即升为 P0。

### P2-4 `G10.1` `src/main/java/com/antdigital/todo/common/exception/GlobalExceptionHandler.java:66-72` — 缺少 405/415/404 专用处理，方法不支持、Content-Type 不支持等调用方错误被统一映射成 TODO_500/500，掩盖真实原因并污染系统异常告警。

片段范围：`src/main/java/com/antdigital/todo/common/exception/GlobalExceptionHandler.java:66-72`

```java
L66|    @ExceptionHandler(Exception.class)
L67|    public ResponseEntity<ApiResult<Void>> handleException(Exception ex) {
L68|        LOGGER.error("system exception, type={}", ex.getClass().getName(), ex);
L69|        return ResponseEntity.status(TodoErrorEnum.SYSTEM_ERROR.getHttpStatus())
L70|                .body(ApiResult.failure(TodoErrorEnum.SYSTEM_ERROR.getCode(),
L71|                        TodoErrorEnum.SYSTEM_ERROR.getMessage()));
L72|    }
```

### P2-5 `src/main/java/com/antdigital/todo/common/exception/TodoErrorEnum.java:21-25` — 功能开关关闭/灰度未命中使用 403 FORBIDDEN，语义偏「无权限」，易被网关/WAF 与前端统一拦截逻辑误判；建议 503（或 200 + 业务码）。

片段范围：`src/main/java/com/antdigital/todo/common/exception/TodoErrorEnum.java:21-25`

```java
L21|    /** 创建频率超限。 */
L22|    RATE_LIMITED("TODO_003", "创建频率超限，请稍后重试", HttpStatus.TOO_MANY_REQUESTS),
L23|
L24|    /** 创建功能已关闭。 */
L25|    FEATURE_CLOSED("TODO_004", "功能暂未开放", HttpStatus.FORBIDDEN),
```

### P2-6 `A3.4` `src/test/java/com/antdigital/todo/todo/service/impl/TodoItemServiceImplTest.java:213` 与 `:229` — 单行超 120 字符。

片段范围：`src/test/java/com/antdigital/todo/todo/service/impl/TodoItemServiceImplTest.java:211-215`

```java
L211|        TodoItemDO existing = buildExistingRecord(1000235L, ITEM_NAME, DESCRIPTION);
L212|        when(todoItemRepository.queryByRequestId(TENANT_ID, REQUEST_ID)).thenReturn(null, existing);
L213|        when(todoItemRepository.insert(any(TodoItemDO.class))).thenThrow(new DuplicateKeyException("uk_todo_item_tenant_req"));
L214|
L215|        // Act
```

### P2-7 `src/main/java/com/antdigital/todo/todo/config/TodoCreateProperties.java:23-27` — 限流阈值无 `@Min` 校验，配合 `FixedWindowCounter` 的 `limit <= 0 直接放行`，配置为 0/负数会**静默关闭**限流且无告警。

片段范围：`src/main/java/com/antdigital/todo/todo/config/TodoCreateProperties.java:23-27`

```java
L23|    /** 单用户创建 QPS 上限。 */
L24|    private int userQpsLimit = TodoConstants.DEFAULT_USER_QPS_LIMIT;
L25|
L26|    /** 集群创建 QPS 上限。 */
L27|    private int clusterQpsLimit = TodoConstants.DEFAULT_CLUSTER_QPS_LIMIT;
```

片段范围：`src/main/java/com/antdigital/todo/todo/support/FixedWindowCounter.java:38-41`

```java
L38|    public boolean tryAcquire() {
L39|        if (limit <= 0) {
L40|            return true;
L41|        }
```

### P2-8 `src/main/java/com/antdigital/todo/todo/model/dto/CreateTodoItemCmd.java:23-26` — `@Pattern` 先于服务端 trim 生效，带首尾空白的 `requestId` 会被直接判为 TODO_001，与 `design.md:242`「服务端统一 trim」不一致。

片段范围：`src/main/java/com/antdigital/todo/todo/model/dto/CreateTodoItemCmd.java:23-26`

```java
L23|    /** 幂等键，必填，32~64 位字母、数字或中划线。 */
L24|    @NotBlank(message = "请求标识不能为空")
L25|    @Pattern(regexp = "^[A-Za-z0-9-]{32,64}$", message = "请求标识非法")
L26|    private String requestId;
```

片段范围：`src/main/java/com/antdigital/todo/todo/service/impl/TodoItemServiceImpl.java:74-80`

```java
L74|        String itemName = TextUtil.cleanText(cmd.getItemName());
L75|        String description = TextUtil.cleanText(cmd.getDescription());
L76|        String requestId = TextUtil.cleanText(cmd.getRequestId());
L77|
L78|        validateItemName(itemName);
L79|        validateDescription(description);
L80|        validateRequestId(requestId);
```

### P2-9 `A2.4` `src/main/java/com/antdigital/todo/todo/service/impl/TodoItemServiceImpl.java:15-24` — 非静态 import 未按 ASCII 字典序（`java.*` 应排在 `com.*`/`org.*` 之间之前），全仓 32 个 Java 文件同风格。

片段范围：`src/main/java/com/antdigital/todo/todo/service/impl/TodoItemServiceImpl.java:15-24`

```java
L15|import org.slf4j.Logger;
L16|import org.slf4j.LoggerFactory;
L17|import org.springframework.dao.DuplicateKeyException;
L18|import org.springframework.stereotype.Service;
L19|
L20|import java.time.Clock;
L21|import java.time.LocalDateTime;
L22|import java.time.format.DateTimeFormatter;
L23|import java.util.List;
L24|import java.util.regex.Pattern;
```

---

## 8. 修复任务列表

> 供后续改代码时逐项执行与核销；与 §3–§7 中 `❌/⚠️` 及结论可执行项一一对应。

### P0

- 无。

### P1

- [ ] **P1** `src/main/java/com/antdigital/todo/common/web/LoginInterceptor.java:34`（`S8.1`）— 补充网关信任边界：剥离外部同名头或校验网关签名，并在部署文档声明「应用仅可由网关访问」；否则升级 P0 处理。
- [ ] **P1** `src/main/java/com/antdigital/todo/todo/support/TodoCreateRateLimiter.java:49`（`R08`）— 将集群限流改为集中式（网关/Redis/配置中心换算），或明确按「每实例 200/N」配置并在文档固化；同时避免被单用户拒绝的请求消耗集群额度。
- [ ] **P1** `src/main/java/com/antdigital/todo/common/exception/GlobalExceptionHandler.java:34`（`G16.2`）— 异常与成功日志统一补齐 traceId（成功路径同时补 `TodoItemServiceImpl.java:104`），tenantId/creator 从 `InvokerContextHolder` 取并处理为空场景。
- [ ] **P1** `src/main/java/com/antdigital/todo/todo/support/TodoCreateMetrics.java:35`（`G16.1`）— 以 Micrometer（或日志采集约定字段）暴露 `todo_create_total{result}`、`todo_create_cost_ms`、`todo_create_idempotent_hit_total`，使 6.5 告警可配置。
- [ ] **P1** `src/main/java/com/antdigital/todo/todo/config/TodoCreateProperties.java:18`（`G12.2/G17.1`）— 接入配置中心并支持动态刷新（`@RefreshScope`/Nacos/Apollo），实现 `enabled` 与 `gray-tenants` 秒级生效。

### P2（可选）

- [ ] **P2** `src/main/java/com/antdigital/todo/common/exception/TodoErrorEnum.java:25` — 将 `FEATURE_CLOSED` 的 HTTP 状态改为 503（或 200 + 业务码），保留响应体错误码不变。
- [ ] **P2** `src/main/java/com/antdigital/todo/common/exception/GlobalExceptionHandler.java:66` — 增加 `HttpRequestMethodNotSupportedException`(405)、`HttpMediaTypeNotSupportedException`(415)、`NoResourceFoundException`(404) 映射，避免统一 500。
- [ ] **P2** `src/main/java/com/antdigital/todo/todo/config/TodoCreateProperties.java:24` — 为 `userQpsLimit`/`clusterQpsLimit` 增加 `@Min(1)` 并在 `limit <= 0` 时启动告警，避免误配置静默关闭限流。
- [ ] **P2** `src/main/java/com/antdigital/todo/todo/model/dto/CreateTodoItemCmd.java:25` — 移除 `requestId` 上的 `@Pattern`（或改为服务端 trim 后校验），由 `TodoItemServiceImpl#validateRequestId` 统一负责。
- [ ] **P2** `src/main/java/com/antdigital/todo/todo/support/TodoCreateMetrics.java:43` — 将 `catch (Throwable)` 收窄为 `catch (RuntimeException)`。
- [ ] **P2** `src/main/resources/application.yml:15` — 去掉 `${TODO_DB_PASSWORD:todo}` 默认值，改为必填环境变量，缺失时启动失败。
- [ ] **P2** `src/main/resources/db/todo_item.sql:17` — 与 `TodoItemMapper.xml:27` 对齐：唯一键纳入 `is_deleted`（或删除后改写 `request_id`），消除逻辑删除后的幂等 500。
- [ ] **P2** `src/test/java/com/antdigital/todo/todo/service/impl/TodoItemServiceImplTest.java:213` — 折行至 ≤120 字符（`:229` 同）。
- [ ] **P2** `src/main/java/com/antdigital/todo/todo/service/impl/TodoItemServiceImpl.java:15` — 按 A2.4 重排 import（或在团队规范中显式豁免该条，全仓统一）。
