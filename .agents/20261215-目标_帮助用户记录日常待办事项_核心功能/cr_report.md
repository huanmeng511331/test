# Code Review Report

> **Change** `20261215-目标_帮助用户记录日常待办事项_核心功能 / 新增待办事项` · **分支/Commit** `task/DEV-d885ee0d` / `51eee21` · **日期** `2026-12-15` · **审查者** AI
>
> **AI**：等级 **P0 / P1 / P2**；G/S 以 checklist 行内定义为准；Bug 模式以 `bug-pattern-checklist.md` 表头为准（Blocker→P0、Major→P1、Info→P2）。已**先**运行 `scan-all-rules.sh` 并将要点并入 §5，**再**写 LLM 结论。
> **验证说明**：环境无 JDK/Maven（`java`/`mvn` 均不存在），未执行编译与单测；结论基于静态审查与脚本预扫。

---

## 1. 审查范围

| 项 | 值 |
|----|-----|
| `.java` 文件数 | `20` |
| 变更行数 | `+946 / -0` |

| 类/接口 | 路径 | 角色 |
|---------|------|------|
| TodoApplication | `src/main/java/com/dtazziboot/todo/TodoApplication.java` | 启动类 |
| LoginInterceptor | `src/main/java/com/dtazziboot/todo/auth/LoginInterceptor.java` | 登录态拦截 |
| LoginUser / LoginUserContext | `src/main/java/com/dtazziboot/todo/auth/LoginUser.java`、`LoginUserContext.java` | 登录上下文 |
| Result / ResultCode | `src/main/java/com/dtazziboot/todo/common/Result.java`、`ResultCode.java` | 统一响应与结果码 |
| TodoProperties / WebMvcConfig | `src/main/java/com/dtazziboot/todo/config/TodoProperties.java`、`WebMvcConfig.java` | 配置 |
| TodoItemController | `src/main/java/com/dtazziboot/todo/controller/TodoItemController.java` | I01 新增待办 |
| BizException / GlobalExceptionHandler | `src/main/java/com/dtazziboot/todo/exception/BizException.java`、`GlobalExceptionHandler.java` | 异常处理 |
| TodoItemMapper | `src/main/java/com/dtazziboot/todo/mapper/TodoItemMapper.java` | 数据访问 |
| TodoItemCreateRequest / TodoItemCreateResponse | `src/main/java/com/dtazziboot/todo/model/dto/*.java` | 入参/出参 DTO |
| TodoItemDO | `src/main/java/com/dtazziboot/todo/model/entity/TodoItemDO.java` | 实体 |
| TodoStatusEnum / DeleteFlagEnum | `src/main/java/com/dtazziboot/todo/model/enums/*.java` | 枚举 |
| TodoItemService / TodoItemServiceImpl | `src/main/java/com/dtazziboot/todo/service/**` | 创建业务编排 |
| TodoItemServiceImplTest | `src/test/java/com/dtazziboot/todo/service/impl/TodoItemServiceImplTest.java` | 单测 |

---

## 2. 问题计数

| P0 | P1 | P2 |
|----|----|-----|
| 0 | 5 | 5 |

---

## 3. Step 2 — 功能（REQ）

### REQ-1: 新增待办事项主链路（F01 / I01）

| Scenario | 结果 | Spec证据 | 代码证据 | 说明 |
|----------|------|----------|----------|------|
| 已登录用户提交 name+description，返回 {code,msg,data:{id,name,description}} | ✅ | design §4.1 I01、§5.1.2 出参 | `TodoItemController.java:32-35`、`TodoItemServiceImpl.java:50-107` | 路径、返回结构一致 |
| 默认 status=0、is_deleted=0、version=0 | ✅ | design R06 | `TodoItemServiceImpl.java:96-98` | — |
| 功能开关关闭返回维护提示 | ✅ | design §7.3 | `TodoItemServiceImpl.java:57-59`、`TodoProperties.java:14` | 扩展结果码 TODO_004 |

### REQ-2: 登录态与归属校验（F02）

| Scenario | 结果 | Spec证据 | 代码证据 | 说明 |
|----------|------|----------|----------|------|
| 未登录拒绝并返回 TODO_002 | ✅ | design R01、§6.4.2.3 | `LoginInterceptor.java:20-28`、`TodoItemServiceImpl.java:53-56` | — |
| 归属取上下文、忽略请求体 | ✅ | design R04 | `TodoItemServiceImpl.java:77-78,92-93` | DTO 不含归属字段 |

### REQ-3: 参数边界校验

| Scenario | 结果 | Spec证据 | 代码证据 | 说明 |
|----------|------|----------|----------|------|
| name 去首尾空白后 1~100；description ≤500 | ✅ | design R02/R03、A04 | `TodoItemServiceImpl.java:64-71`、`TodoItemCreateRequest.java:12-18` | `@Valid` + Service 双重校验 |

### REQ-4: 创建防重（F03）

| Scenario | 结果 | Spec证据 | 代码证据 | 说明 |
|----------|------|----------|----------|------|
| 同一创建人 5 秒内相同 name+description 返回首次记录 | ✅ | design R05、A06 | `TodoItemServiceImpl.java:80-89`、`TodoItemMapper.xml:24-35` | 索引 `idx_todo_item_tenant_creator` 覆盖 |
| requestId 幂等键命中直接返回首次结果 | ❌ | design §5.1.3.1 并发控制「第一层：`requestId` 幂等键…命中直接返回首次结果」 | `TodoItemServiceImpl.java:72-75`（仅长度校验与日志） | 接口契约声明 requestId「用于防止重复提交」，实现未接入 → **P1**（见 §5 G2.1） |
| 并发同内容请求不重复落库 | ⚠️ | design §5.1.3.1 并发控制三层保护 | `TodoItemServiceImpl.java:80-100` | 事务内先查后写无锁、无唯一约束 → **P1**（见 §5 G1.1） |

### REQ-5: 异常与日志

| Scenario | 结果 | Spec证据 | 代码证据 | 说明 |
|----------|------|----------|----------|------|
| 异常统一转 `{code,msg,data}` | ✅ | design §5.1.2 异常场景 | `GlobalExceptionHandler.java:20-46` | — |
| 异常日志含可追溯上下文 | ⚠️ | design §6.5「日志…`tenant_id/creator_id`；异常记录堆栈」 | `GlobalExceptionHandler.java:22,32,38` | 无 traceId/身份上下文 → **P1** |

---

## 4. Step 3 — 可读性检查

| 结果 | 说明（违规写 Ax.x 与 `path:行`） |
|------|--------------------------------|
| ⚠️ | `A3.4` 行宽超限：`LoginInterceptor.java:12`（152 字符，Javadoc 长句）→ P2 |
| ⚠️ | `A3.4` 行宽超限：`TodoItemServiceImpl.java:83`（123 字符，脚本预扫命中）→ P2 |
| ✅ | 其余 A1–A7：无 Tab、无通配符 import、命名规范、`@Override` 齐备、Javadoc 完整 |

---

## 5. Step 4 — 可靠性检查

**预扫输出**（`scan-all-rules.sh src/main/java src/test/java`）：

```
[P1] M016 — JavaTimeDefaultTimeZone: src/main/java/com/dtazziboot/todo/service/impl/TodoItemServiceImpl.java:82
[P2] A3.4 — LineWidthExceeded: src/main/java/com/dtazziboot/todo/service/impl/TodoItemServiceImpl.java:83
=== Summary: 2 findings (P0=0, P1=1, P2=1) | 52/222 rules scanned ===
```

| 域 | 参考 | 结果 | 等级 | 说明（列命中 ID 或「已扫无命中」） |
|----|------|------|------|-------------------------------------|
| 可靠性 | `reliability-checklist.md` G1–G17 | ❌ | P1/P2 | 命中：G1.1、G2.1、G14.3（M016）、G16.2、G16.1、G17.1、G11.2；其余已扫无命中 |
| 安全 | `security-checklist.md` S1–S10 | ❌ | P1 | 命中：S8.1；S1.1 参数化、S9.1/S9.2 通过，其余 N/A |
| Bug 模式 | `bug-pattern-checklist.md` B/M/I（120） | ❌ | P1 | 预扫：M016 命中（同 G14.3）；A3.4 归入可读性；B001–B081/M001–M027/I001–I010 其余已扫无命中 |

分项问题：

| 等级 | 规则ID | 定位 | 问题 |
|------|--------|------|------|
| P1 | `G1.1` | `TodoItemServiceImpl.java:80-100` | 事务内先 `selectRecentDuplicate` 再 `insert`，无悲观锁/无 DB 唯一约束，并发同内容请求可重复落库 |
| P1 | `G2.1` | `TodoItemServiceImpl.java:72-75` | `requestId` 幂等键仅校验长度并打日志，未参与防重，违背 I01 入参契约 |
| P1 | `G14.3` / `M016` | `TodoItemServiceImpl.java:82` | `LocalDateTime.now()` 未指定时区，与 DB `CURRENT_TIMESTAMP` 时区可能不一致，防重窗口偏移 |
| P1 | `G16.2` | `GlobalExceptionHandler.java:22,32,38` | 异常日志缺少 traceId/tenantId/creatorId 上下文 |
| P1 | `S8.1` | `LoginInterceptor.java:21-26` | 直接信任 `X-Tenant-Id`/`X-User-Id` 请求头，服务绕过网关直连可伪造身份 |
| P2 | `A3.4` | `LoginInterceptor.java:12` | 行宽 152 > 120 |
| P2 | `G11.2` | `TodoItemServiceImplTest.java` | 未覆盖 requestId 超长、name 首尾空白裁剪、description=null 边界 |
| P2 | `G16.1` | `TodoItemServiceImpl.java:104-105` | 仅日志打点，无接口级成功率/耗时要指标埋点 |
| P2 | `G17.1` | `TodoProperties.java:14` | 开关来自 yml/环境变量，关闭需重启，未接动态配置刷新 |

---

## 6. Step 5 — 自定义扩展检查

| 域 | 参考 | 结果 | 等级 | 说明（列命中 ID 或「未启用自定义规则」） |
|----|------|------|------|------------------------------------------|
| 自定义扩展 | `customized-checklist.md` U* | N/A | - | N/A(未启用自定义规则) |

---

## 7. 结论

- **合并建议**：修复后合并
- **P0**：无
- **P1/P2**：
  1. P1 `G2.1` `TodoItemServiceImpl.java:72-75` — `requestId` 幂等键未落地，与 I01 入参契约不符
  2. P1 `G1.1` `TodoItemServiceImpl.java:80-100` — 先查后写无并发保护，可能重复落库
  3. P1 `G14.3`/`M016` `TodoItemServiceImpl.java:82` — 应用时区与 DB 时区不一致，防重窗口偏移
  4. P1 `G16.2` `GlobalExceptionHandler.java:22,32,38` — 异常日志无可追溯上下文
  5. P1 `S8.1` `LoginInterceptor.java:21-26` — 信任客户端可伪造的身份请求头
  6. P2 `A3.4` `LoginInterceptor.java:12`、`TodoItemServiceImpl.java:83` — 行宽超 120
  7. P2 `G11.2`/`G16.1`/`G17.1` — 边界单测、指标埋点、开关动态刷新
- **一句话**：主链路、参数校验、归属隔离与 SQL 参数化实现正确，但幂等键未落地、并发防重与身份信任存在可靠性/安全隐患，建议修复 P1 后合并。

---

## 7.1 问题片段（必填）

### P1 `G1.1` `src/main/java/com/dtazziboot/todo/service/impl/TodoItemServiceImpl.java:80-100`

先查防重再插入，事务内无锁、无唯一约束，并发同内容请求可重复落库。片段范围：`TodoItemServiceImpl.java:80-100`

```java
L80|long windowSeconds = todoProperties.getDedupWindowSeconds();
L81|if (windowSeconds > 0) {
L82|    LocalDateTime sinceTime = LocalDateTime.now().minusSeconds(windowSeconds);
L83|    TodoItemDO duplicate = todoItemMapper.selectRecentDuplicate(tenantId, creatorId, name, description, sinceTime);
L84|    if (duplicate != null) {
L85|        LOGGER.info("命中短窗防重, tenantId={}, creatorId={}, id={}, requestId={}",
L86|                tenantId, creatorId, duplicate.getId(), requestId);
L87|        return new TodoItemCreateResponse(duplicate.getId(), duplicate.getName(), duplicate.getDescription());
L88|    }
L89|}
```

### P1 `G2.1` `src/main/java/com/dtazziboot/todo/service/impl/TodoItemServiceImpl.java:72-75`

`requestId` 仅做长度校验，未作为幂等键参与防重，契约「用于防止重复提交」未生效。片段范围：`TodoItemServiceImpl.java:72-75`

```java
L72|String requestId = request.getRequestId();
L73|if (requestId != null && requestId.length() > REQUEST_ID_MAX_LENGTH) {
L74|    throw new BizException(ResultCode.PARAM_INVALID, "请求标识长度超出限制");
L75|}
```

### P1 / `M016` / `G14.3` `src/main/java/com/dtazziboot/todo/service/impl/TodoItemServiceImpl.java:82-83`

`LocalDateTime.now()` 未指定时区，与 DB `CURRENT_TIMESTAMP` 时区可能不一致，防重窗口偏移。片段范围：`TodoItemServiceImpl.java:82-83`

```java
L82|    LocalDateTime sinceTime = LocalDateTime.now().minusSeconds(windowSeconds);
L83|    TodoItemDO duplicate = todoItemMapper.selectRecentDuplicate(tenantId, creatorId, name, description, sinceTime);
```

### P1 `G16.2` `src/main/java/com/dtazziboot/todo/exception/GlobalExceptionHandler.java:20-46`

异常日志未携带 traceId 与 tenantId/creatorId 上下文，排障可观测性不足。片段范围：`GlobalExceptionHandler.java:20-24`

```java
L20|@ExceptionHandler(BizException.class)
L21|public Result<Void> handleBizException(BizException ex) {
L22|    LOGGER.warn("业务异常, code={}, msg={}", ex.getResultCode().getCode(), ex.getMessage());
L23|    return Result.failure(ex.getResultCode(), ex.getMessage());
L24|}
```

### P1 `S8.1` `src/main/java/com/dtazziboot/todo/auth/LoginInterceptor.java:20-28`

直接信任请求头 `X-Tenant-Id`/`X-User-Id`，服务可绕过网关直连时可伪造身份（水平越权）。片段范围：`LoginInterceptor.java:20-28`

```java
L20|public boolean preHandle(HttpServletRequest request, HttpServletResponse response, Object handler) {
L21|    String tenantId = request.getHeader(HEADER_TENANT_ID);
L22|    String userId = request.getHeader(HEADER_USER_ID);
L23|    if (isBlank(tenantId) || isBlank(userId)) {
L24|        throw new BizException(ResultCode.UNAUTHORIZED);
L25|    }
L26|    LoginUserContext.set(new LoginUser(tenantId.trim(), userId.trim()));
L27|    return true;
L28|}
```

### P2 `A3.4` `src/main/java/com/dtazziboot/todo/auth/LoginInterceptor.java:12`

Javadoc 行宽 152 > 120 字符。片段范围：`LoginInterceptor.java:12`

```java
L12| * <p>约定请求头 {@code X-Tenant-Id} 与 {@code X-User-Id} 由网关统一鉴权后透传，本服务不再信任请求体中的归属字段。</p>
```

### P2 `G11.2` `src/test/java/com/dtazziboot/todo/service/impl/TodoItemServiceImplTest.java:163-169`

边界用例未覆盖 requestId 超长、name 首尾空白裁剪、description=null。片段范围：`TodoItemServiceImplTest.java:163-169`

```java
L163|private TodoItemCreateRequest buildRequest(String name, String description, String requestId) {
L164|    TodoItemCreateRequest request = new TodoItemCreateRequest();
L165|    request.setName(name);
L166|    request.setDescription(description);
L167|    request.setRequestId(requestId);
L168|    return request;
L169|}
```

### P2 `G16.1` `src/main/java/com/dtazziboot/todo/service/impl/TodoItemServiceImpl.java:104-106`

仅日志记录 costMs，无接口级指标埋点。片段范围：`TodoItemServiceImpl.java:104-106`

```java
L104|LOGGER.info("待办事项创建成功, id={}, tenantId={}, creatorId={}, costMs={}",
L105|        todoItem.getId(), tenantId, creatorId, System.currentTimeMillis() - startTime);
L106|return new TodoItemCreateResponse(todoItem.getId(), name, description);
```

### P2 `G17.1` `src/main/java/com/dtazziboot/todo/config/TodoProperties.java:13-17`

开关来自静态配置，关闭需重启，未接动态配置刷新。片段范围：`TodoProperties.java:13-17`

```java
L13|/** 新增入口功能开关，异常时可关闭。 */
L14|private boolean enabled = true;
L15|
L16|/** 内容短窗防重窗口（秒）。 */
L17|private long dedupWindowSeconds = 5L;
```

---

## 8. 修复任务列表

### P0

- 无。

### P1

- [ ] **P1** `G2.1` `src/main/java/com/dtazziboot/todo/service/impl/TodoItemServiceImpl.java:72-75` — 实现 `requestId` 幂等键（如基于 `(tenant_id, creator_id, requestId)` 的防重存储/唯一键），命中时返回首次创建结果，或从 I01 入参契约中移除该字段
- [ ] **P1** `G1.1` `src/main/java/com/dtazziboot/todo/service/impl/TodoItemServiceImpl.java:80-100` — 为并发创建增加防重保护（如数据库唯一约束或基于幂等键的原子占位），避免同内容请求并发重复落库
- [ ] **P1** `G14.3` / `M016` `src/main/java/com/dtazziboot/todo/service/impl/TodoItemServiceImpl.java:82` — 显式指定时区（如 `ZoneId.systemDefault()` 或统一 UTC/Asia/Shanghai）与数据库时间口径对齐，保证防重窗口正确
- [ ] **P1** `G16.2` `src/main/java/com/dtazziboot/todo/exception/GlobalExceptionHandler.java:22` — 在异常日志中补充 traceId、tenantId、creatorId 等可追溯上下文
- [ ] **P1** `S8.1` `src/main/java/com/dtazziboot/todo/auth/LoginInterceptor.java:21-26` — 对 `X-Tenant-Id`/`X-User-Id` 增加网关签名校验或强制由网关覆盖外部请求头，防止绕过网关时身份伪造

### P2（可选）

- [ ] **P2** `A3.4` `src/main/java/com/dtazziboot/todo/auth/LoginInterceptor.java:12` — 拆分过长 Javadoc 行至 ≤120 字符
- [ ] **P2** `A3.4` `src/main/java/com/dtazziboot/todo/service/impl/TodoItemServiceImpl.java:83` — 拆分超长语句至 ≤120 字符
- [ ] **P2** `G11.2` `src/test/java/com/dtazziboot/todo/service/impl/TodoItemServiceImplTest.java:163` — 补充 requestId 超长、name 首尾空白裁剪、description=null 边界单测
- [ ] **P2** `G16.1` `src/main/java/com/dtazziboot/todo/service/impl/TodoItemServiceImpl.java:104` — 接入接口级成功率/耗时指标埋点
- [ ] **P2** `G17.1` `src/main/java/com/dtazziboot/todo/config/TodoProperties.java:14` — 将功能开关接入动态配置（配置中心/刷新能力），支持无需重启关闭
