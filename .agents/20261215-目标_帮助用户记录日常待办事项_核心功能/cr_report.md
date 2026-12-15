# Code Review Report

> **Change** `20261215-目标_帮助用户记录日常待办事项_核心功能` · **分支/Commit** `task/DEV-d885ee0d-78e2-11f1-8f3f-75954cb1c56f-ab372cd9-44fb-469e-bb8b-baa42d556e6e` / `b201f14` · **日期** `2026-12-15` · **审查者** AI
>
> **AI**：等级 **P0 / P1 / P2**；G/S 以 checklist 行内定义为准；Bug 模式以 `bug-pattern-checklist.md` 表头为准（Blocker→P0、Major→P1、Info→P2）。**已先**运行 `scan-all-rules.sh` 并将要点并入 §5，**再**写 LLM 结论。问题含 `path:line` 或清单 ID。**每个 ❌/⚠️ 问题在 §7 后附 `.java` 问题片段**（见 §7.1）。

---

## 1. 审查范围

| 项 | 值 |
|----|-----|
| `.java` 文件数 | `20`（19 main + 1 test） |
| 变更行数 | `+1200 / -0`（25 文件，其中 Java 1142 行） |

| 类/接口 | 路径 | 角色（可选） |
|---------|------|--------------|
| `TodoApplication` | `src/main/java/com/example/todo/TodoApplication.java` | 启动类 |
| `ApiResponse` | `src/main/java/com/example/todo/common/ApiResponse.java` | 统一响应 |
| `AuthInterceptor` | `src/main/java/com/example/todo/common/AuthInterceptor.java` | 登录态拦截器 |
| `BizException` | `src/main/java/com/example/todo/common/BizException.java` | 业务异常 |
| `Constants` | `src/main/java/com/example/todo/common/Constants.java` | 常量 |
| `ErrorCode` | `src/main/java/com/example/todo/common/ErrorCode.java` | 错误码枚举 |
| `GlobalExceptionHandler` | `src/main/java/com/example/todo/common/GlobalExceptionHandler.java` | 全局异常处理 |
| `RateLimiter` | `src/main/java/com/example/todo/common/RateLimiter.java` | 单用户限流 |
| `UserContext` | `src/main/java/com/example/todo/common/UserContext.java` | 上下文 record |
| `UserContextHolder` | `src/main/java/com/example/todo/common/UserContextHolder.java` | ThreadLocal 持有 |
| `WebMvcConfig` | `src/main/java/com/example/todo/common/WebMvcConfig.java` | 拦截器注册 |
| `TodoItemController` | `src/main/java/com/example/todo/todo/controller/TodoItemController.java` | W01 接口 |
| `TodoItemMapper` | `src/main/java/com/example/todo/todo/dao/mapper/TodoItemMapper.java` | Mapper 接口 |
| `CreateTodoItemRequest` | `src/main/java/com/example/todo/todo/model/dto/CreateTodoItemRequest.java` | 入参 DTO |
| `TodoItemVO` | `src/main/java/com/example/todo/todo/model/dto/TodoItemVO.java` | 出参 VO |
| `TodoItemDO` | `src/main/java/com/example/todo/todo/model/entity/TodoItemDO.java` | 实体 |
| `IdempotentService` | `src/main/java/com/example/todo/todo/service/IdempotentService.java` | 幂等组件 |
| `TodoItemService` | `src/main/java/com/example/todo/todo/service/TodoItemService.java` | 服务接口 S01 |
| `TodoItemServiceImpl` | `src/main/java/com/example/todo/todo/service/impl/TodoItemServiceImpl.java` | 创建服务实现 |
| `TodoItemServiceImplTest` | `src/test/java/com/example/todo/todo/service/impl/TodoItemServiceImplTest.java` | 单测 10 场景 |

> 审查驱动清单：`.agents/20261215-目标_帮助用户记录日常待办事项_核心功能/2026-12-15-cr-checklist.md`（逐文件 Step2/3/4/5 状态均已核销）。

---

## 2. 问题计数

| P0 | P1 | P2 |
|----|----|-----|
| 2 | 10 | 9 |

---

## 3. Step 2 — 功能（REQ）

### REQ-1: 新增待办事项 W01

| Scenario | 结果 | Spec证据 | 代码证据 | 说明 |
|----------|------|----------|----------|------|
| 有效登录态+合法 title/description → POST `/api/todo/item/create` 返回 id/title/description/status=0/gmtCreate | ✅ | design.md §4.1 W01、§5.1.2 W01、F01 | TodoItemController.java:37-48；TodoItemServiceImpl.java:67-82；TodoItemMapper.xml:19-25；测试 `should_createTodoItem_when_validRequest` | 链路完整，`useGeneratedKeys` 回填主键 |

### REQ-2: 参数校验与归属绑定

| Scenario | 结果 | Spec证据 | 代码证据 | 说明 |
|----------|------|----------|----------|------|
| title 空白 → TODO_001；超长 → TODO_002/003 | ⚠️ | design.md §5.1.3.1 R02/R03 | TodoItemServiceImpl.java:47-57 | R02/R03 存在；但长度在 HTML 转义之后判定（`<`→`&lt;` 膨胀），100 字符合法标题可能被误判 TODO_002，且落库为转义文本（P1#1） |
| 归属以拦截器上下文为准，status=0/is_deleted=0 | ✅ | design.md §5.1.3.1 R04/R07 | TodoItemServiceImpl.java:87-95 | 服务端强制赋值 |

### REQ-3: 幂等与重复提交防护

| Scenario | 结果 | Spec证据 | 代码证据 | 说明 |
|----------|------|----------|----------|------|
| 相同 (tenantId,ownerId,idemKey) 重复提交 → 返回已存在记录（幂等成功） | ✅ | design.md §5.1.3.1 R06 | TodoItemServiceImpl.java:58-66；测试 `should_returnExisting_when_idemKeyHit` | 串行重复场景满足 |
| 幂等键并发冲突（唯一索引冲突）→ 查询并返回已存在记录，不报错 | ❌ | design.md §5.1.3.1 异常场景表“幂等键并发冲突（唯一索引冲突）” | TodoItemServiceImpl.java:39,59-77 | 同一 `@Transactional` 内 `DuplicateKeyException` 后走快照读（RR 下看不到并发事务已提交行），`findExisting` 返回 null → 抛 TODO_005。P0#2 |
| idemKey 为空 → 服务端生成 UUID | ✅ | design.md §5.1.3.1 并发控制、§5.1.1.1 UK 说明 | TodoItemServiceImpl.java:99-108；测试 `should_generateIdemKey_when_idemKeyBlank` | — |

### REQ-4: 单用户限流 R08

| Scenario | 结果 | Spec证据 | 代码证据 | 说明 |
|----------|------|----------|----------|------|
| 单用户 >10 次/秒 → COMMON_003 | ✅ | design.md §5.1.3.1 R08 | TodoItemController.java:43-45；RateLimiter.java:20-30 | 单机内存实现，多副本不共享（P2） |

### REQ-5: 统一响应与错误码

| Scenario | 结果 | Spec证据 | 代码证据 | 说明 |
|----------|------|----------|----------|------|
| `{result,msg,data}` + OK/TODO_001~005/COMMON_001~003 | ⚠️ | design.md §5.0、§5.1.2 错误码表 | ApiResponse.java:21-31；ErrorCode.java:8-16；GlobalExceptionHandler.java:19-37 | TODO_004 定义未使用；兜底异常一律映射 TODO_005（P2#3） |

### REQ-6: 表结构 todo_item

| Scenario | 结果 | Spec证据 | 代码证据 | 说明 |
|----------|------|----------|----------|------|
| 字段/索引与 design §5.1.1.1 一致 | ✅ | design.md §5.1.1.1 | schema.sql:2-16；TodoItemDO.java:10-19；TodoItemMapper.xml:6-17 | 含 uk_todo_item_tenant_owner_idem、idx_todo_item_owner_create |

### REQ-7: 登录态拦截 R01

| Scenario | 结果 | Spec证据 | 代码证据 | 说明 |
|----------|------|----------|----------|------|
| 无有效登录态 → COMMON_001 | ❌ | design.md §5.1.3.1 R01、§6.4.2.1、§6.4.2.3 | AuthInterceptor.java:34-45 | 直接信任客户端 `X-Tenant-Id`/`X-Owner-Id` 请求头，无登录态真实性校验，可伪造任意身份。P0#1 |

### REQ-8: 非功能（监控/灰度/应急）

| Scenario | 结果 | Spec证据 | 代码证据 | 说明 |
|----------|------|----------|----------|------|
| §6.5/§7.1 监控埋点、§7.2 灰度、§7.3 一键关闭开关 | ❌ | design.md §6.5、§7.1、§7.2、§7.3 | 全局（TodoItemController.java、application.yml） | 均未实现（P1#4/P1#5/P1#9） |

### REQ-9: 异常场景处理

| Scenario | 结果 | Spec证据 | 代码证据 | 说明 |
|----------|------|----------|----------|------|
| 参数格式错误→COMMON_002；DB 写入异常→TODO_005 且记录错误日志与 traceId | ⚠️ | design.md §5.1.3.1 异常场景表 | GlobalExceptionHandler.java:27-37；TodoItemServiceImpl.java:78-81 | 错误码与 ERROR 日志具备；无 traceId（P1#6） |

---

## 4. Step 3 — 可读性检查

| 结果 | 说明（违规写 Ax.x 与 `path:行`） |
|------|--------------------------------|
| ⚠️ | A1/A4/A5/A6 通过（无 Tab、命名规范、`@Override` 齐全、无空 catch）。A2.4：`TodoItemVO.java:5-7` import 顺序 `com.fasterxml...` 先于 `com.example...`（P2#1）。A3.4：`TodoItemServiceImpl.java:79`(121 字符)、`AuthInterceptor.java:17`(124 字符) 超 120（P2#2）。A7.1：`RateLimiter.java:20`、`TodoItemController.java:29`、`CreateTodoItemRequest.java:8-10` public 成员缺 Javadoc（P2#3） |

---

## 5. Step 4 — 可靠性检查

| 域 | 参考 | 结果 | 等级 | 说明（列命中 ID 或「已扫无命中」） |
|----|------|------|------|-------------------------------------|
| 可靠性 | `reliability-checklist.md` G1–G17 | ❌ | P0–P2 | ❌ P0 2 项：`G2.2` 并发幂等（TodoItemServiceImpl.java:59-77）、`G14.2` 租户/用户来自可伪造请求头（AuthInterceptor.java:34-45）。P1：`G9.2` 无 DB 超时（application.yml:9）、`G14.3`/M016 默认时区（TodoItemServiceImpl.java:94）、`G17.1` 无功能开关（TodoItemController.java:37）、`G16.1` 无埋点、`G16.2` 无 traceId、`G15.3` 无灰度开关、`G1.1` 内存限流多副本失效（RateLimiter.java:18）。P2：`G8.1` 静默 catch（AuthInterceptor.java:61）、`G11.2` 单测边界不足、`G16.3` 成功无操作日志 |
| 安全 | `security-checklist.md` S1–S10 | ❌ | P0–P1 | ❌ P0：`S8.1` 鉴权缺失（AuthInterceptor.java:34-45，同时命中 G14.2）。P1：`S9.1` 默认 DB 口令（application.yml:11）。S1（全 `#{}`）、S2（服务端转义）、S6.2、S8.2、S9.4 通过；其余 N/A(无对应场景) |
| Bug 模式 | `bug-pattern-checklist.md` B/M/I（120） | ⚠️ | P0–P2 | 预扫 `scan-all-rules.sh`（52/222 条）原始输出：`[P0] G16.2 CatchWithoutLogging AuthInterceptor.java:61`（复核：下游返回 401 补救，降为 P2 `G8.1`）、`[P0] G16.2 CatchWithoutLogging TodoItemServiceImpl.java:70` 与 `:78`（复核误报：分支均有 `LOGGER.error`/`LOGGER.info`）、`[P1] M016 JavaTimeDefaultTimeZone TodoItemServiceImpl.java:94`（确认 P1）。LLM 补扫 120 条无新增 Blocker；`B076`/`B080`/`B055` 等通过（`@Transactional` 在 public 方法、单测有断言、Mockito 用法正确） |

---

## 6. Step 5 — 自定义扩展检查

| 域 | 参考 | 结果 | 等级 | 说明（列命中 ID 或「未启用自定义规则」） |
|----|------|------|------|------------------------------------------|
| 自定义扩展 | `customized-checklist.md` U* | N/A | — | N/A(未启用自定义规则)：清单仅含示例项，未配置团队私有规则 |

---

## 7. 结论

- **合并建议**：修复后合并（当前存在 2 项 P0，须先修复）
- **P0**：1) `S8.1`/`G14.2` AuthInterceptor.java:34-45 直接信任请求头 `X-Tenant-Id`/`X-Owner-Id`，可伪造任意用户身份越权创建；2) `G2.2`/REQ-3 TodoItemServiceImpl.java:59-77 幂等并发冲突在同一事务内快照回查不到已提交记录，R06 幂等失效返回 TODO_005。
- **P1/P2**：P1 共 10 项（见 §8）；P2 共 9 项（风格/可维护性改进）。
- **一句话**：`分层与表结构清晰、单测覆盖主路径，但身份来源可伪造与幂等并发实现存在阻断性缺陷，且系分要求的开关/监控未落地。`

---

## 7.1 问题片段（必填）

### src/main/java/com/example/todo/common/AuthInterceptor.java:34-45
- **P0** `S8.1 / G14.2` `src/main/java/com/example/todo/common/AuthInterceptor.java:34-45` — 直接信任客户端请求头解析身份，无登录态真实性校验，可伪造任意 tenantId/ownerId 越权。  
  片段范围：`src/main/java/com/example/todo/common/AuthInterceptor.java:30-45`

```java
L30|
L31|    @Override
L32|    public boolean preHandle(HttpServletRequest request, HttpServletResponse response, Object handler)
L33|            throws IOException {
L34|        String tenantHeader = request.getHeader(HEADER_TENANT_ID);
L35|        String ownerHeader = request.getHeader(HEADER_OWNER_ID);
L36|        Long tenantId = parseLong(tenantHeader);
L37|        Long ownerId = parseLong(ownerHeader);
L38|        if (tenantId == null || ownerId == null) {
L39|            response.setStatus(HttpStatus.UNAUTHORIZED.value());
L40|            response.setContentType(MediaType.APPLICATION_JSON_VALUE);
L41|            response.setCharacterEncoding(StandardCharsets.UTF_8.name());
L42|            response.getWriter().write(objectMapper.writeValueAsString(ApiResponse.fail(ErrorCode.COMMON_001)));
L43|            return false;
L44|        }
L45|        UserContextHolder.set(new UserContext(tenantId, ownerId));
```

### src/main/java/com/example/todo/todo/service/impl/TodoItemServiceImpl.java:59-77
- **P0** `G2.2 / REQ-3` `src/main/java/com/example/todo/todo/service/impl/TodoItemServiceImpl.java:59-77` — `@Transactional` 内唯一键冲突后回查为快照读，MySQL RR 下看不到并发事务已提交行，`findExisting` 返回 null → 抛 TODO_005，R06 幂等失败；应改为新事务/独立数据源回查，或改为先占用幂等记录。  
  片段范围：`src/main/java/com/example/todo/todo/service/impl/TodoItemServiceImpl.java:57-78`

```java
L57|        }
L58|        String idemKey = resolveIdemKey(request.getIdemKey(), context);
L59|        if (isProvidedIdemKey(request.getIdemKey())) {
L60|            TodoItemDO existing = idempotentService.findExisting(context.tenantId(), context.ownerId(), idemKey);
L61|            if (existing != null) {
L62|                LOGGER.info("幂等命中, tenantId={}, ownerId={}, idemKey={}, id={}",
L63|                        context.tenantId(), context.ownerId(), idemKey, existing.getId());
L64|                return existing;
L65|            }
L66|        }
L67|        TodoItemDO todoItem = buildTodoItem(context, title, description, idemKey);
L68|        try {
L69|            todoItemMapper.insert(todoItem);
L70|        } catch (DuplicateKeyException ex) {
L71|            TodoItemDO existing = idempotentService.findExisting(context.tenantId(), context.ownerId(), idemKey);
L72|            if (existing != null) {
L73|                LOGGER.info("幂等键并发冲突，返回已存在记录, id={}", existing.getId());
L74|                return existing;
L75|            }
L76|            LOGGER.error("待办事项保存失败", ex);
L77|            throw new BizException(ErrorCode.TODO_005);
L78|        } catch (RuntimeException ex) {
```

### src/main/java/com/example/todo/todo/service/impl/TodoItemServiceImpl.java:47-57
- **P1** `G10.1 / R03` `src/main/java/com/example/todo/todo/service/impl/TodoItemServiceImpl.java:47-57` — 长度校验在 HTML 转义之后执行：`<`→`&lt;` 使长度膨胀，100 字符合法 title 可能被误判 TODO_002；且 description 未 trim。应先按原始字符长度校验再清洗/转义。  
  片段范围：`src/main/java/com/example/todo/todo/service/impl/TodoItemServiceImpl.java:47-57`

```java
L47|        String title = sanitize(request.getTitle()).trim();
L48|        if (!StringUtils.hasText(title)) {
L49|            throw new BizException(ErrorCode.TODO_001);
L50|        }
L51|        if (title.length() > Constants.TITLE_MAX_LENGTH) {
L52|            throw new BizException(ErrorCode.TODO_002);
L53|        }
L54|        String description = sanitize(request.getDescription());
L55|        if (description.length() > Constants.DESCRIPTION_MAX_LENGTH) {
L56|            throw new BizException(ErrorCode.TODO_003);
L57|        }
```

### src/main/resources/application.yml:9
- **P1** `G9.2` `src/main/resources/application.yml:9` — JDBC URL 未设置 `connectTimeout`/`socketTimeout`，DB 慢或不可达时请求线程无限阻塞，拖垮应用。  
  片段范围：`src/main/resources/application.yml:8-12`

```java
L8|    driver-class-name: com.mysql.cj.jdbc.Driver
L9|    url: jdbc:mysql://127.0.0.1:3306/todo?useUnicode=true&characterEncoding=utf8&serverTimezone=Asia/Shanghai
L10|    username: ${DB_USERNAME:todo}
L11|    password: ${DB_PASSWORD:todo}
L12|  jackson:
```

### src/main/java/com/example/todo/todo/service/impl/TodoItemServiceImpl.java:94
- **P1** `G14.3 / M016` `src/main/java/com/example/todo/todo/service/impl/TodoItemServiceImpl.java:94` — `LocalDateTime.now()` 依赖 JVM 默认时区，与 `application.yml` 配置的 `Asia/Shanghai` 不一致，跨时区部署会写入错误时间；应显式传 `ZoneId`。  
  片段范围：`src/main/java/com/example/todo/todo/service/impl/TodoItemServiceImpl.java:92-96`

```java
L92|        todoItem.setIdemKey(idemKey);
L93|        todoItem.setIsDeleted(Constants.NOT_DELETED);
L94|        todoItem.setGmtCreate(java.time.LocalDateTime.now());
L95|        todoItem.setGmtModified(todoItem.getGmtCreate());
L96|        return todoItem;
```

### src/main/java/com/example/todo/todo/controller/TodoItemController.java:37-48
- **P1** `G17.1` `src/main/java/com/example/todo/todo/controller/TodoItemController.java:37-48` — 系分 §7.3 要求保留一键关闭「新增待办」的功能开关，实现中无任何开关/配置判定。  
  片段范围：`src/main/java/com/example/todo/todo/controller/TodoItemController.java:36-48`

```java
L36|     */
L37|    @PostMapping("/create")
L38|    public ApiResponse<TodoItemVO> create(@RequestBody CreateTodoItemRequest request) {
L39|        UserContext context = UserContextHolder.get();
L40|        if (context == null) {
L41|            throw new BizException(ErrorCode.COMMON_001);
L42|        }
L43|        if (!rateLimiter.tryAcquire(context.ownerId())) {
L44|            throw new BizException(ErrorCode.COMMON_003);
L45|        }
L46|        TodoItemDO todoItem = todoItemService.createTodoItem(context, request);
L47|        return ApiResponse.ok(toVO(todoItem));
L48|    }
```

### src/main/java/com/example/todo/TodoApplication.java:9-14
- **P1** `G16.1` `src/main/java/com/example/todo/TodoApplication.java:9-14` — 系分 §6.5/§7.1 要求的调用量、成功率、P99 耗时、错误码分布埋点均未实现（无 Micrometer/Metrics 相关代码）。  
  片段范围：`src/main/java/com/example/todo/TodoApplication.java:9-14`

```java
L9|@SpringBootApplication
L10|public class TodoApplication {
L11|
L12|    public static void main(String[] args) {
L13|        SpringApplication.run(TodoApplication.class, args);
L14|    }
```

### src/main/java/com/example/todo/todo/service/impl/TodoItemServiceImpl.java:78-81
- **P1** `G16.2` `src/main/java/com/example/todo/todo/service/impl/TodoItemServiceImpl.java:78-81` — 异常与幂等日志缺少 traceId/请求上下文，系分异常场景表要求「记录错误日志与 traceId」，线上排障不可追溯。  
  片段范围：`src/main/java/com/example/todo/todo/service/impl/TodoItemServiceImpl.java:76-82`

```java
L76|            LOGGER.error("待办事项保存失败", ex);
L77|            throw new BizException(ErrorCode.TODO_005);
L78|        } catch (RuntimeException ex) {
L79|            LOGGER.error("待办事项保存失败, tenantId={}, ownerId={}", context.tenantId(), context.ownerId(), ex);
L80|            throw new BizException(ErrorCode.TODO_005);
L81|        }
L82|        return todoItem;
```

### src/main/resources/application.yml:1-19
- **P1** `G15.3` `src/main/resources/application.yml:1-19` — 系分 §7.2 的按租户尾号灰度/白名单开关未实现，无法分批放量与快速回退。  
  片段范围：`src/main/resources/application.yml:15-19`

```java
L15|
L16|mybatis:
L17|  mapper-locations: classpath:mapper/*.xml
L18|  configuration:
L19|    map-underscore-to-camel-case: true
```

### src/main/resources/application.yml:10-11
- **P1** `S9.1` `src/main/resources/application.yml:10-11` — 数据库账号口令以明文默认值形式硬编码（`${DB_USERNAME:todo}` / `${DB_PASSWORD:todo}`），应改为无默认值并从配置中心/密钥管理获取。  
  片段范围：`src/main/resources/application.yml:9-11`

```java
L9|    url: jdbc:mysql://127.0.0.1:3306/todo?useUnicode=true&characterEncoding=utf8&serverTimezone=Asia/Shanghai
L10|    username: ${DB_USERNAME:todo}
L11|    password: ${DB_PASSWORD:todo}
```

### src/main/java/com/example/todo/common/RateLimiter.java:18-29
- **P1** `G1.1 / R08` `src/main/java/com/example/todo/common/RateLimiter.java:18-29` — 限流窗口为单机内存 Map，系分 §2 部署为 2 副本，限流阈值按实例独立计算，实际放行量翻倍且无共享存储。  
  片段范围：`src/main/java/com/example/todo/common/RateLimiter.java:18-30`

```java
L18|    private final Map<Long, Window> windows = new ConcurrentHashMap<>();
L19|
L20|    public boolean tryAcquire(Long ownerId) {
L21|        long now = System.currentTimeMillis();
L22|        Window window = windows.computeIfAbsent(ownerId, key -> new Window(now));
L23|        synchronized (window) {
L24|            if (now - window.startMillis >= WINDOW_MILLIS) {
L25|                window.startMillis = now;
L26|                window.count.set(0);
L27|            }
L28|            return window.count.incrementAndGet() <= MAX_REQUESTS_PER_SECOND;
L29|        }
L30|    }
```

### src/main/java/com/example/todo/todo/dao/mapper/TodoItemMapper.xml:27-36
- **P1** `G2.3` `src/main/java/com/example/todo/todo/dao/mapper/TodoItemMapper.xml:27-36` — 唯一索引 `(tenant_id, owner_id, idem_key)` 不含 `is_deleted`，但回查 SQL 过滤 `is_deleted = 0`；逻辑删除后复用同一 idemKey 将永久命中 DuplicateKey 且回查为 null（TODO_005）。  
  片段范围：`src/main/resources/mapper/TodoItemMapper.xml:27-36`

```java
L27|    <select id="selectByIdemKey" resultMap="TodoItemResultMap">
L28|        SELECT id, tenant_id, owner_id, title, description, status, idem_key, is_deleted,
L29|               gmt_create, gmt_modified
L30|        FROM todo_item
L31|        WHERE tenant_id = #{tenantId}
L32|          AND owner_id = #{ownerId}
L33|          AND idem_key = #{idemKey}
L34|          AND is_deleted = 0
L35|        LIMIT 1
L36|    </select>
```

### src/main/java/com/example/todo/todo/model/dto/TodoItemVO.java:5-7
- **P2** `A2.4` `src/main/java/com/example/todo/todo/model/dto/TodoItemVO.java:5-7` — import 未按完整引入名 ASCII 字典序排列（`com.fasterxml` 应在 `com.example` 之后）。  
  片段范围：`src/main/java/com/example/todo/todo/model/dto/TodoItemVO.java:1-8`

```java
L1|package com.example.todo.todo.model.dto;
L2|
L3|import java.time.LocalDateTime;
L4|
L5|import com.fasterxml.jackson.annotation.JsonFormat;
L6|
L7|import com.example.todo.common.Constants;
L8|
```

### src/main/java/com/example/todo/common/AuthInterceptor.java:17
- **P2** `A3.4` `src/main/java/com/example/todo/common/AuthInterceptor.java:17` — 注释行 124 字符、`TodoItemServiceImpl.java:79` 121 字符，超出 120 字符行宽规范。  
  片段范围：`src/main/java/com/example/todo/common/AuthInterceptor.java:15-20`

```java
L15|/**
L16| * 全局登录态拦截器：解析内部统一登录态并注入租户/用户上下文。
L17| * 示例实现从网关注入的请求头 X-Tenant-Id、X-Owner-Id 读取，实际接入内部 SSO 时替换解析逻辑。
L18| */
L19|@Component
L20|public class AuthInterceptor implements HandlerInterceptor {
```

### src/main/java/com/example/todo/common/RateLimiter.java:20
- **P2** `A7.1` `src/main/java/com/example/todo/common/RateLimiter.java:20` — public 成员缺 Javadoc：`RateLimiter.tryAcquire`(:20)、`TodoItemController` 构造器(:29)、`CreateTodoItemRequest` 属性(:8-10)。  
  片段范围：`src/main/java/com/example/todo/common/RateLimiter.java:18-22`

```java
L18|    private final Map<Long, Window> windows = new ConcurrentHashMap<>();
L19|
L20|    public boolean tryAcquire(Long ownerId) {
L21|        long now = System.currentTimeMillis();
L22|        Window window = windows.computeIfAbsent(ownerId, key -> new Window(now));
```

### src/main/java/com/example/todo/common/GlobalExceptionHandler.java:33-37
- **P2** `REQ-5` `src/main/java/com/example/todo/common/GlobalExceptionHandler.java:33-37` — 兜底 `Exception` 处理器统一映射为 `TODO_005`（固定写死待办模块错误码），其他模块异常语义错误；`ErrorCode.TODO_004` 定义后全工程未使用。  
  片段范围：`src/main/java/com/example/todo/common/GlobalExceptionHandler.java:33-37`

```java
L33|    @ExceptionHandler(Exception.class)
L34|    public ResponseEntity<ApiResponse<Void>> handleException(Exception ex) {
L35|        LOGGER.error("系统异常", ex);
L36|        return ResponseEntity.status(HttpStatus.INTERNAL_SERVER_ERROR).body(ApiResponse.fail(ErrorCode.TODO_005));
L37|    }
```

### src/main/java/com/example/todo/common/AuthInterceptor.java:55-64
- **P2** `G8.1` `src/main/java/com/example/todo/common/AuthInterceptor.java:55-64` — `NumberFormatException` 被静默吞掉返回 null，虽由下游 401 兜底，但缺少日志/告警，非法请求无法观测（脚本 G16.2 误报复核后降级）。  
  片段范围：`src/main/java/com/example/todo/common/AuthInterceptor.java:55-64`

```java
L55|    private Long parseLong(String value) {
L56|        if (!StringUtils.hasText(value)) {
L57|            return null;
L58|        }
L59|        try {
L60|            return Long.valueOf(value.trim());
L61|        } catch (NumberFormatException ex) {
L62|            return null;
L63|        }
L64|    }
```

### src/test/java/com/example/todo/todo/service/impl/TodoItemServiceImplTest.java:44-166
- **P2** `G11.2` `src/test/java/com/example/todo/todo/service/impl/TodoItemServiceImplTest.java:44-166` — 未覆盖 idemKey 超长(COMMON_002)、description=null、空白 title+特殊字符组合，且 Controller/RateLimiter/AuthInterceptor 无单测。  
  片段范围：`src/test/java/com/example/todo/todo/service/impl/TodoItemServiceImplTest.java:103-111`

```java
L103|    @Test
L104|    void should_throwTodo001_when_titleBlank() {
L105|        CreateTodoItemRequest request = buildRequest("   ", "描述", null);
L106|
L107|        BizException ex = assertThrows(BizException.class,
L108|                () -> todoItemService.createTodoItem(CONTEXT, request));
L109|
L110|        assertEquals(ErrorCode.TODO_001, ex.getErrorCode());
L111|    }
```

### src/main/java/com/example/todo/todo/controller/TodoItemController.java:46-47
- **P2** `G16.3` `src/main/java/com/example/todo/todo/controller/TodoItemController.java:46-47` — 创建成功路径无任何 INFO 操作日志（系分 §6.5 要求记录 tenantId/ownerId/操作结果），不利于审计与统计。  
  片段范围：`src/main/java/com/example/todo/todo/controller/TodoItemController.java:44-48`

```java
L44|            throw new BizException(ErrorCode.COMMON_003);
L45|        }
L46|        TodoItemDO todoItem = todoItemService.createTodoItem(context, request);
L47|        return ApiResponse.ok(toVO(todoItem));
L48|    }
```

### pom.xml:39-43
- **P2** `A4.4` `pom.xml:39-43` — 声明了 lombok 依赖但代码未使用任何 Lombok 注解，属于冗余依赖，应移除以减少构建与供应链面。  
  片段范围：`pom.xml:39-43`

```java
L39|        <dependency>
L40|            <groupId>org.projectlombok</groupId>
L41|            <artifactId>lombok</artifactId>
L42|            <optional>true</optional>
L43|        </dependency>
```

---

## 8. 修复任务列表

### P0

- [ ] **P0** `src/main/java/com/example/todo/common/AuthInterceptor.java:34-45` — 改为从受信任的登录态（网关签名/SSO 会话）解析 tenantId/ownerId，禁止直接信任客户端可伪造的 `X-Tenant-Id`/`X-Owner-Id` 请求头（`S8.1`/`G14.2`）
- [ ] **P0** `src/main/java/com/example/todo/todo/service/impl/TodoItemServiceImpl.java:59-77` — 修复并发唯一键冲突幂等：冲突后在新事务/独立连接回查已提交记录，或改为先占用幂等记录再写入，确保 R06 返回已存在记录而非 TODO_005（`G2.2`）

### P1

- [ ] **P1** `src/main/java/com/example/todo/TodoApplication.java:9-14` — 补充创建接口调用量/成功率/耗时代码埋点（Micrometer），落地 §6.5/§7.1 监控要求（`G16.1`）
- [ ] **P1** `src/main/java/com/example/todo/common/RateLimiter.java:18-29` — 限流改为共享存储（Redis）或明确为单实例额度并同步修订系分，避免 2 副本下阈值翻倍（`G1.1`/R08）
- [ ] **P1** `src/main/java/com/example/todo/todo/controller/TodoItemController.java:37-48` — 新增可配置的功能开关，支持一键关闭创建入口并返回兜底错误（`G17.1`/§7.3）
- [ ] **P1** `src/main/java/com/example/todo/todo/service/impl/TodoItemServiceImpl.java:47-57` — 先按原始字符长度校验 title/description，再做去控制字符与转义，避免转义膨胀导致合法输入误判 TODO_002（`G10.1`/R03）
- [ ] **P1** `src/main/java/com/example/todo/todo/service/impl/TodoItemServiceImpl.java:76-82` — 日志统一补充 traceId/租户/用户等可追溯上下文（`G16.2`）
- [ ] **P1** `src/main/java/com/example/todo/todo/service/impl/TodoItemServiceImpl.java:94` — 时间生成显式指定时区（如 `LocalDateTime.now(ZoneId.of("Asia/Shanghai"))` 或统一 UTC+Instant），消除 `M016`
- [ ] **P1** `src/main/resources/application.yml:10-11` — 移除数据库账号口令明文默认值，改为密钥管理/配置中心注入（`S9.1`）
- [ ] **P1** `src/main/resources/application.yml:15-19` — 增加按租户/白名单灰度开关配置，落地 §7.2 灰度方案（`G15.3`）
- [ ] **P1** `src/main/resources/application.yml:9` — 为 JDBC URL 增加 `connectTimeout`/`socketTimeout` 参数（`G9.2`）
- [ ] **P1** `src/main/resources/mapper/TodoItemMapper.xml:27-36` — 统一唯一索引与回查 SQL 的 `is_deleted` 口径（索引加 is_deleted 或回查不过滤），避免逻辑删除后幂等键永久冲突（`G2.3`）

### P2（可选）

- [ ] **P2** `pom.xml:39-43` — 移除未使用的 lombok 依赖（`A4.4`）
- [ ] **P2** `src/main/java/com/example/todo/common/AuthInterceptor.java:17` — 拆分超 120 字符的行（含 `TodoItemServiceImpl.java:79`）（`A3.4`）
- [ ] **P2** `src/main/java/com/example/todo/common/AuthInterceptor.java:55-64` — `NumberFormatException` 分支补充 WARN 日志（`G8.1`）
- [ ] **P2** `src/main/java/com/example/todo/common/GlobalExceptionHandler.java:33-37` — 兜底异常改为通用系统错误码，并移除或使用未使用的 `TODO_004`（`REQ-5`）
- [ ] **P2** `src/main/java/com/example/todo/common/RateLimiter.java:18` — 为限流窗口 Map 增加过期清理，避免 ownerId 只增不减导致内存增长
- [ ] **P2** `src/main/java/com/example/todo/common/RateLimiter.java:20` — 为 public 成员补充 Javadoc（`A7.1`）
- [ ] **P2** `src/main/java/com/example/todo/todo/controller/TodoItemController.java:44-48` — 补充创建成功 INFO 操作日志（`G16.3`）
- [ ] **P2** `src/main/java/com/example/todo/todo/model/dto/TodoItemVO.java:5-7` — 调整 import 顺序为 ASCII 字典序（`com.example` 在 `com.fasterxml` 之前）（`A2.4`）
- [ ] **P2** `src/test/java/com/example/todo/todo/service/impl/TodoItemServiceImplTest.java:44-166` — 补充 idemKey 超长、description=null 边界及 Controller/RateLimiter/AuthInterceptor 单测（`G11.2`）
