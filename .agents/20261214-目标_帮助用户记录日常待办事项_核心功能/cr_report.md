# Code Review Report

> **Change** `20261214-目标_帮助用户记录日常待办事项_核心功能` · **分支/Commit** `task/DEV-d885ee0d-…-d700a1641ff6` / `87009ec`（对比基线 `395832c`） · **日期** 2026-12-14 · **审查者** AI
>
> **AI**：等级 **P0 / P1 / P2**；G/S 以 `cr-checklist.md` 行内定义为准；Bug 模式以 `bug-pattern-checklist.md` 表头为准（Blocker→P0、Major→P1、Info→P2）。已先运行 `scan-all-rules.sh`，再完成 Step 2–5 中脚本未覆盖项。
>
> **验证说明**：本环境无 `java` / `mvn`（`command -v java` → not found），**未执行编译与单测**；结论基于静态代码审查 + 脚本预扫。所有 `path:line` 均已逐一打开文件核对。

---

## 1. 审查范围

| 项 | 值 |
|----|-----|
| `.java` 文件数 | 25（main 23 + test 2） |
| 变更行数 | `+2775 / -0`（34 个文件，全部新增） |
| 归因 | 分支 `git diff HEAD~1`；工作区无未提交变更 |

| 类/接口 | 路径 | 角色（可选） |
|---------|------|--------------|
| TodoApplication | `src/main/java/com/dtazziboot/todo/TodoApplication.java` | 启动类 |
| TodoItemController | `src/main/java/com/dtazziboot/todo/api/controller/TodoItemController.java` | O01/O02 入口 |
| CreateTodoItemRequest | `src/main/java/com/dtazziboot/todo/api/request/CreateTodoItemRequest.java` | 创建入参 |
| WebMvcConfig | `src/main/java/com/dtazziboot/todo/common/config/WebMvcConfig.java` | 拦截器注册 |
| DeletedEnum / ErrorCode / TodoConst / TodoStatusEnum | `src/main/java/com/dtazziboot/todo/common/constant/*.java` | 常量与枚举 |
| OperatorContext / OperatorContextHolder | `src/main/java/com/dtazziboot/todo/common/context/*.java` | 操作人上下文 |
| BusinessException / GlobalExceptionHandler | `src/main/java/com/dtazziboot/todo/common/exception/*.java` | 统一异常 |
| AuthContextInterceptor | `src/main/java/com/dtazziboot/todo/common/interceptor/AuthContextInterceptor.java` | 登录态解析 |
| ApiResponse | `src/main/java/com/dtazziboot/todo/common/model/ApiResponse.java` | 统一响应体 |
| RequestUtil | `src/main/java/com/dtazziboot/todo/common/util/RequestUtil.java` | Header 解析 |
| TodoItemDO / TodoRequestLogDO | `src/main/java/com/dtazziboot/todo/dao/entity/*.java` | 数据对象 |
| TodoItemMapper / TodoRequestLogMapper | `src/main/java/com/dtazziboot/todo/dao/mapper/*.java` | 数据访问 |
| TodoItemVO | `src/main/java/com/dtazziboot/todo/model/vo/TodoItemVO.java` | 视图对象 |
| TodoItemService / TodoRequestLogService | `src/main/java/com/dtazziboot/todo/service/*.java` | 领域服务接口 |
| TodoItemServiceImpl | `src/main/java/com/dtazziboot/todo/service/impl/TodoItemServiceImpl.java` | 创建/查询主逻辑 |
| TodoRequestLogServiceImpl | `src/main/java/com/dtazziboot/todo/service/impl/TodoRequestLogServiceImpl.java` | 幂等登记 |
| TodoItemServiceImplTest / TodoRequestLogServiceImplTest | `src/test/java/com/dtazziboot/todo/service/impl/*.java` | 单测 |

---

## 2. 问题计数

| P0 | P1 | P2 |
|----|----|-----|
| 3 | 6 | 4 |

> 明细：P0 = P0-1（并发幂等路径 500）、P0-2（DB 池耗尽全局被误报为维护中）、P0-3（创建响应缺 `gmtCreate`、`duplicated` 恒 null）。
> **blocker_count = 3**（写入 `run_context.json`）。

---

## 3. Step 2 — 功能（REQ）

### REQ-1: `F01 新增待办事项`（设计 §1.2 F01 / §5.2.2 O01）

| Scenario | 结果 | Spec证据 | 代码证据 | 说明 |
|----------|------|----------|----------|------|
| `Given 合法 title(+description/requestId) When POST /openapi/todo/item/create Then 落库并返回 id` | ✅ | design.md §5.2.2 O01「创建一条归属当前登录用户的待办事项」 | `TodoItemController.java:55-61`、`TodoItemServiceImpl.java:58-94`、`TodoItemMapper.xml:25-31` | 主链路完整：事务内 `INSERT todo_item` → 可选幂等登记 → 返回 VO |
| `Then 初始 status=0 / is_deleted=0 / version=0（R07）` | ✅ | §5.2.3.1 R07 | `TodoItemServiceImpl.java:210-221`；`TodoItemServiceImplTest.java:80-101` | 服务端强制赋值，测试回查写入参数 |

### REQ-2: `F02 待办事项字段校验`（§1.2 F02 / §5.2.2 R01~R04）

| Scenario | 结果 | Spec证据 | 代码证据 | 说明 |
|----------|------|----------|----------|------|
| `title 必填、trim 后 1~128 字符（R01/R02）` | ✅ | §5.2.3.1 R01/R02、错误码 TODO_001/TODO_002 | `TodoItemServiceImpl.java:158-167`；`CreateTodoItemRequest.java:18` | trim + codePointCount 计字符，边界在 `Test.java:162-175` |
| `description 选填、≤1024（R03）` | ✅ | §5.2.3.1 R03、TODO_003 | `TodoItemServiceImpl.java:175-181` | null 归一化为空串 |
| `requestId ≤64 且仅字母/数字/-/_（R04）` | ✅ | §5.2.2 O01 入参、TODO_004 | `TodoItemServiceImpl.java:41,189-198` | 正则白名单 + 长度，非法值用例见 `Test.java:190-199` |
| `请求体为空/JSON 非法 → TODO_007` | ✅ | §5.2.3.1 异常场景 | `GlobalExceptionHandler.java:54-61` | `HttpMessageNotReadableException` 覆盖 |

### REQ-3: `F03 待办归属与租户隔离`（§5.2.3.3 R09~R11）

| Scenario | 结果 | Spec证据 | 代码证据 | 说明 |
|----------|------|----------|----------|------|
| `写操作强制注入 tenant_id/owner_id，客户端传入一律忽略` | ✅ | R09/R11「客户端传入的 ownerId/tenantId 一律忽略」 | `TodoItemServiceImpl.java:67-68,210-221` | 仅取 `OperatorContext`，请求体无 owner/tenant 字段 |
| `读操作按 tenant_id + owner_id 过滤，越权返回 TODO_005` | ✅ | R10/R13 | `TodoItemServiceImpl.java:104-108`、`TodoItemMapper.xml:37-40` | `is_deleted = 0` 硬编码在 SQL，不存在与越权统一提示 |
| `登录态缺失 → AUTH_001` | ✅ | §5.2.3.3 异常场景、O01 AUTH_001 | `AuthContextInterceptor.java:29-36`、`TodoItemController.java:79-85` | 拦截器 + Controller 双层防御；`@Value` 开关见下方脚本命中 |
| `Header 租户与登录态不一致 → 以登录态为准并 WARN` | ✅ | §5.2.3.3 异常场景 | `AuthContextInterceptor.java:37-41` | 系统内无登录态租户，取 Header/默认租户并记 WARN，与 A07（网关透传）一致 |

### REQ-4: `F04 创建幂等`（§5.2.3.1 R06 / §5.2.3.4）

| Scenario | 结果 | Spec证据 | 代码证据 | 说明 |
|----------|------|----------|----------|------|
| `同一 (tenant,owner,requestId) 先查后插，命中返回历史结果 duplicated=true` | ✅ | R06、§5.2.3.4 | `TodoItemServiceImpl.java:70-74,134-150`；`Test.java:103-120` | 先查 `todo_request_log` 再按 item_id 回读 |
| `并发同 requestId：唯一键冲突后回滚并回读首建结果（duplicated=true）` | ❌ | §5.2.3.1 异常场景「并发同 requestId 同时提交 → 一方唯一键冲突后回读其幂等记录与待办，返回 duplicated=true」；§5.2.3.1「事务与回滚」 | `TodoItemServiceImpl.java:79-84` + `TodoRequestLogServiceImpl.java:41-47` | **P0-1**：`register()` 内部捕获 `DuplicateKeyException` 后事务被标记 rollback-only，随后抛出的 `ConcurrentDuplicateException` 让事务直接回滚并以 500 暴露，既无回读也无 `duplicated=true` |
| `幂等记录存在但待办缺失 → ERROR + TODO_006` | ✅ | §5.2.3.1 异常场景 | `TodoItemServiceImpl.java:142-148`；`Test.java:224-239` | 记 ERROR 后返回 TODO_006 |
| `requestId 为空则跳过幂等` | ✅ | §5.2.3.4 | `TodoItemServiceImpl.java:134-137,189-192` | 空/空白视为 null |

### REQ-5: `F05 创建结果查询`（§5.2.2 O02 / §5.2.3.5 R12~R13）

| Scenario | 结果 | Spec证据 | 代码证据 | 说明 |
|----------|------|----------|----------|------|
| `id 缺失/非正整数 → TODO_007` | ✅ | R12 | `TodoItemServiceImpl.java:98-101`；`Test.java:270-288` | Controller `required=false` 交由 Service 统一抛码 |
| `仅返回本人未删除待办，否则 TODO_005` | ✅ | R13、O02 错误码 | `TodoItemServiceImpl.java:103-108` | 与水平权限一致 |
| `出参含 gmtModified` | ✅ | O02 出参表 | `TodoItemVO.java:45`（gmtModified）、`TodoItemServiceImpl.java:238` | 查询接口 `duplicated` 为 null |

### REQ-6: `O01 出参契约`（§5.2.2 O01 出参表）

| Scenario | 结果 | Spec证据 | 代码证据 | 说明 |
|----------|------|----------|----------|------|
| `data 含 id/title/description/status/gmtCreate/duplicated` | ❌ | §5.2.2 O01 出参表；§5.2.2 响应示例 `"gmtCreate": "2026-12-14 10:21:35"`、`"duplicated": false` | `TodoItemServiceImpl.java:76-78,91-93` + `TodoItemMapper.xml:27-30` + `WebMvcConfig.java`（无 JSON 过滤器） | **P0-3**：插入后只回填 `id`，未回填 `gmtCreate/gmtModified` ⇒ 创建响应 `gmtCreate` 为 null；快照中 `duplicated=false` 被全局 `NON_NULL` 过滤掉 ⇒ 字段缺失 |
| `时间字段格式 yyyy-MM-dd HH:mm:ss` | ✅ | §5.1 全局约定 | `application.yml:20-22` | Jackson 全局 format/time-zone |

### REQ-7: `§6.1 限流/降级` 与 `§5.2.2 SYSTEM_002`

| Scenario | 结果 | Spec证据 | 代码证据 | 说明 |
|----------|------|----------|----------|------|
| `DB 连接池耗尽/主从切换 → TODO_006 或 SYSTEM_002（仅创建接口）` | ❌ | §6.1「应用层… 降级策略：DB 连接池耗尽时可开启功能开关，创建接口返回 SYSTEM_002」；§6.3「事务：仅本地短事务」 | `GlobalExceptionHandler.java:82-87` | **P0-2**：`DataAccessException`（含 `QueryTimeoutException`/获取连接超时）一律 503 SYSTEM_002「功能维护中」，且对 O02 同样生效，与设计相反，会把数据库故障伪装成维护中 |

---

## 4. Step 3 — 可读性检查

> 已合并 `scan-all-rules.sh` 输出（A3.4 命中 11 处，均位于测试文件）。

| 结果 | 说明（违规写 Ax.x 与 `path:行`） |
|------|--------------------------------|
| ⚠️ | A1/A2/A4/A5/A6/A7 通过：UTF-8、无 Tab、import 分组有序、类/方法/常量命名规范、`@Override` 齐全、public 成员 Javadoc 完整（`@param/@return` 顺序正确）。 |
| ❌ `A3.4` | 行宽 >120：`TodoItemServiceImpl.java:28`（136 字符 Javadoc `<p>` 行）；脚本另报 `TodoItemServiceImplTest.java:70,113,141,155,183,194,214,217,230,234,248`（P2，测试可读性） |
| ✅ `A5.2` | 无空 catch；4 处 catch 均有注释说明（`RequestUtil.java:43-44`、`TodoItemServiceImpl.java:83-84`、`TodoRequestLogServiceImpl.java:44-46`），脚本 G16.2 命中经复核为误报（见 §5）。 |

---

## 5. Step 4 — 可靠性检查

| 域 | 参考 | 结果 | 等级 | 说明（列命中 ID 或「已扫无命中」） |
|----|------|------|------|-------------------------------------|
| 可靠性 | `reliability-checklist.md` G1–G17 | ⚠️ | P1 | **G1.1/G2.1/G2.2**：先查后插 + 唯一索引兜底设计正确，但冲突回读分支实现失效（见 P0-1）。**G8.5/M027**：`OperatorContextHolder` ThreadLocal 为 `static final` 且 `afterCompletion` 调用 `remove()`，通过。**G9.2**：Hikari `connection-timeout: 3000` 已设，通过。**G16.3**：业务/系统 WARN/ERROR 分级正确。**G17.1**：`todo.create.enabled` 为构造期注入的 final 字段，**不满足「秒级生效、无需重启」**，降级为 P1（见 P1-3）。**G11.2**：并发冲突分支无「回读成功」用例（`Test.java:241-251` 仅断言抛异常，反向固化缺陷），P2（见 P2-3）。 |
| 安全 | `security-checklist.md` S1–S10 | ✅ | — | S1.1 全量 `#{}` 参数化（两个 Mapper XML），无 `${}`；S8.1 接口经拦截器鉴权 + SQL 强制 `tenant_id/owner_id` 归属过滤；S9.1 DB 账号走环境变量（`application.yml:13-16`）；S9.2 日志不打印描述（`CreateTodoItemRequest.java:57-61` 仅 title/requestId）；S10.2 明示不做 CORS 放开；S4/S5/S6/S7 不相关（N/A）。 |
| Bug 模式 | `bug-pattern-checklist.md` B/M/I（120） | ⚠️ | P2 | 预扫 `scan-all-rules.sh`：15 命中（P0=4 G16.2、P2=11 A3.4），其中 G16.2 4 处经复核均为**有注释的 catch**，A5.2 合规 ⇒ 误报，不升级。LLM 补扫命中：**M016** `TodoItemServiceImpl.java:28`（Javadoc 外无 `now()` 调用，实际未命中，N/A）、**I001** `TodoItemServiceImplTest.java:63-78`（错误码断言已含，N/A）；真实命中 **B080→已满足**、**M027 通过**、**M020 通过**；LLM 复核补充 **G12.2/G16.1/G17** 归类见上。B076：`@Transactional` 位于 public 方法，通过。 |

---

## 6. Step 5 — 自定义扩展检查

| 域 | 参考 | 结果 | 等级 | 说明 |
|----|------|------|------|------|
| 自定义扩展 | `customized-checklist.md` U* | N/A | — | `N/A(未启用自定义规则)`（清单内 U1.1 为示例项、U2 为空） |

---

## 7. 结论

- **合并建议**：**阻止合并**（3 个 P0 均落在核心链路：并发幂等返回 500、DB 故障语义错位、创建响应契约缺失）
- **P0**：
  1. **P0-1** 并发同 `requestId` 时唯一键冲突不返回历史结果，客户端收到 500（`TodoItemServiceImpl.java:79-84` / `TodoRequestLogServiceImpl.java:41-47`）。
  2. **P0-2** `DataAccessException` 统一 503 SYSTEM_002「功能维护中」，与 §6.1「DB 不可用 → TODO_006 / SYSTEM_002（仅创建）」不符，且波及 O02（`GlobalExceptionHandler.java:82-87`）。
  3. **P0-3** 创建响应 `gmtCreate` 为 null、`duplicated=false` 被 NON_NULL 过滤 ⇒ 与 O01 出参表/响应示例不符（`TodoItemServiceImpl.java:76-78,91-93`；`TodoItemMapper.xml:25-31`；`application.yml:27-28`）。
- **P1/P2**：
  1. **P1-1** 代码在契约之外把所有 `@NotBlank/@Pattern` 风格的 `@Valid` 失败统一映射为 TODO_007，未按设计区分 TODO_001~004（设计 §5.2.3.2「双层防御」要求错误码与常量一致）。
  2. **P1-2** 写失败/校验失败日志缺 `traceId`（`GlobalExceptionHandler.java:41,58`）。
  3. **P1-3** 应急开关非运行时生效（`TodoItemController.java:43-47`、`application.yml:30-33`）。
  4. **P2-1** 创建响应缺失 `gmtModified` 待定；`ErrorCode.of` 未使用；`TodoConst.REQUEST_ID_MAX_LEN/DEFAULT_STATUS` 未用于实现（重复字面量 128/1024/64）。
  5. **P2-2** 可读性 A3.4 行宽超标 12 处。
  6. **P2-3** 并发用例只断言「抛异常」，未覆盖设计要求的回读成功路径，反向固化了 P0-1。
- **一句话**：分层与安全（参数化、租户/归属隔离、TraceLocal 清理）扎实，但幂等并发分支、异常语义与出参契约三处与系分不一致，会导致线上重试直接 500 与契约破坏，需按 §8 修复后再合并。

---

## 7.1 问题片段（必填）

- **P0** `RQ-4/并发` `src/main/java/com/dtazziboot/todo/service/impl/TodoItemServiceImpl.java:79` — 幂等登记冲突后未回读，直接以 500 结束。
  片段范围：`src/main/java/com/dtazziboot/todo/service/impl/TodoItemServiceImpl.java:76-89`

```java
L76|        TodoItemDO newItem = buildNewItem(tenantId, ownerId, title, description, requestId);
L77|        try {
L78|            todoItemMapper.insert(newItem);
L79|            if (requestId != null && !todoRequestLogService.register(tenantId, ownerId, requestId, newItem.getId())) {
L80|                // 并发同幂等键：本轮事务已写入一条重复待办，需回滚后回读首次结果
L81|                throw new ConcurrentDuplicateException(newItem.getId());
L82|            }
L83|        } catch (ConcurrentDuplicateException e) {
L84|            throw e; // 问题：本事务已 rollback-only，回读未发生，异常逃逸为 500
L85|        } catch (DataAccessException e) {
L86|            LOGGER.error("创建待办失败, ownerId:{}, tenantId:{}, traceId:{}",
L87|                    ownerId, tenantId, operator.traceId(), e);
L88|            throw new BusinessException(ErrorCode.TODO_006, e);
L89|        }
```

- **P0** `RQ-4/G2.2` `src/main/java/com/dtazziboot/todo/service/impl/TodoRequestLogServiceImpl.java:44` — catch 后事务已被标记 rollback-only，`false` 无法让调用方在**同一事务**内回读。
  片段范围：`src/main/java/com/dtazziboot/todo/service/impl/TodoRequestLogServiceImpl.java:34-48`

```java
L34|    @Override
L35|    public boolean register(Long tenantId, Long ownerId, String requestId, Long itemId) {
L36|        TodoRequestLogDO requestLog = new TodoRequestLogDO();
L37|        requestLog.setTenantId(tenantId);
L38|        requestLog.setOwnerId(ownerId);
L39|        requestLog.setRequestId(requestId);
L40|        requestLog.setItemId(itemId);
L41|        try {
L42|            todoRequestLogMapper.insert(requestLog);
L43|            return true;
L44|        } catch (DuplicateKeyException e) {
L45|            // 并发同幂等键：唯一键兜底，交由调用方回读历史结果
L46|            return false; // 问题：Spring 事务已标记 rollback-only，后续任何 DB 操作都抛 UnexpectedRollbackException
L47|        }
L48|    }
```

- **P0** `RQ-7/G9.1` `src/main/java/com/dtazziboot/todo/common/exception/GlobalExceptionHandler.java:82` — DB 故障被统一映射为 503「功能维护中」。
  片段范围：`src/main/java/com/dtazziboot/todo/common/exception/GlobalExceptionHandler.java:82-87`

```java
L82|    @ExceptionHandler(DataAccessException.class)
L83|    public ResponseEntity<ApiResponse<Void>> handleDataAccessException(DataAccessException e) {
L84|        LOGGER.error("数据库访问异常", e);
L85|        ErrorCode errorCode = ErrorCode.SYSTEM_002;
L86|        return ResponseEntity.status(errorCode.getHttpStatus()).body(ApiResponse.fail(errorCode));
L87|    } // 问题：503 SYSTEM_002=「功能维护中」；O02 也命中该处理，与设计 TODO_006/仅创建接口不符
```

- **P0** `RQ-6/契约` `src/main/java/com/dtazziboot/todo/service/impl/TodoItemServiceImpl.java:91` — 创建返回前未回填 `gmtCreate`，且 `duplicated=false` 会被 NON_NULL 过滤。
  片段范围：`src/main/java/com/dtazziboot/todo/service/impl/TodoItemServiceImpl.java:76-94`

```java
L76|        TodoItemDO newItem = buildNewItem(tenantId, ownerId, title, description, requestId);
L77|        try {
L78|            todoItemMapper.insert(newItem);
L79|            if (requestId != null && !todoRequestLogService.register(tenantId, ownerId, requestId, newItem.getId())) {
L81|                throw new ConcurrentDuplicateException(newItem.getId());
L82|            }
...
L91|        LOGGER.info("创建待办成功, todoId:{}, ownerId:{}, traceId:{}, cost:{}ms",
L92|                newItem.getId(), ownerId, operator.traceId(), System.currentTimeMillis() - startTime);
L93|        return convertToVO(newItem, Boolean.FALSE); // 问题：newItem.gmtCreate 为 null（DB 默认值未回填）
L94|    }
```

- **P0** `RQ-6/契约` `src/main/resources/mapper/TodoItemMapper.xml:25` — insert 未回填 `gmt_create`。
  片段范围：`src/main/resources/mapper/TodoItemMapper.xml:25-31`

```xml
L25|    <insert id="insert" parameterType="com.dtazziboot.todo.dao.entity.TodoItemDO"
L26|            useGeneratedKeys="true" keyProperty="id" keyColumn="id">
L27|        INSERT INTO todo_item (tenant_id, owner_id, title, description, status, request_id, version, is_deleted)
L28|        VALUES (#{tenantId,jdbcType=BIGINT}, #{ownerId,jdbcType=BIGINT}, #{title,jdbcType=VARCHAR},
L29|                #{description,jdbcType=VARCHAR}, #{status,jdbcType=TINYINT}, #{requestId,jdbcType=VARCHAR},
L30|                #{version,jdbcType=INTEGER}, #{isDeleted,jdbcType=TINYINT})
L31|    </insert>
```

- **P1** `RQ-2/§5.2.3.2` `src/main/java/com/dtazziboot/todo/common/exception/GlobalExceptionHandler.java:54` — `@Valid` 失败统一 TODO_007，未按 TODO_001~004 区分。
  片段范围：`src/main/java/com/dtazziboot/todo/common/exception/GlobalExceptionHandler.java:54-61`

```java
L54|    @ExceptionHandler({MethodArgumentNotValidException.class, BindException.class,
L55|            HttpMessageNotReadableException.class, MethodArgumentTypeMismatchException.class,
L56|            MissingServletRequestParameterException.class})
L57|    public ResponseEntity<ApiResponse<Void>> handleInvalidParam(Exception e) {
L58|        LOGGER.warn("入参非法: {}", describe(e)); // 问题：缺 traceId；且所有校验失败都返回 TODO_007
L59|        ErrorCode errorCode = ErrorCode.TODO_007;
L60|        return ResponseEntity.status(errorCode.getHttpStatus()).body(ApiResponse.fail(errorCode));
L61|    }
```

- **P1** `G16.2` `src/main/java/com/dtazziboot/todo/common/exception/GlobalExceptionHandler.java:41` — 系统异常日志不含 traceId，无法与调用链路对齐。
  片段范围：`src/main/java/com/dtazziboot/todo/common/exception/GlobalExceptionHandler.java:38-45`

```java
L38|        ErrorCode errorCode = e.getErrorCode();
L39|        // 校验失败属于用户输入问题，WARN 级别即可；系统类错误记 ERROR 并带堆栈
L40|        if (errorCode.getHttpStatus() >= ErrorCode.SYSTEM_001.getHttpStatus()) {
L41|            LOGGER.error("业务异常, code:{}", errorCode.getCode(), e); // 问题：无 traceId
L42|        } else {
L43|            LOGGER.warn("业务异常, code:{}, msg:{}", errorCode.getCode(), errorCode.getMsg());
L44|        }
```

- **P1** `G17.1` `src/main/java/com/dtazziboot/todo/api/controller/TodoItemController.java:43` — 开关在构造期绑定为 final，修改配置中心值不生效，需重启。
  片段范围：`src/main/java/com/dtazziboot/todo/api/controller/TodoItemController.java:43-59`

```java
L43|    public TodoItemController(TodoItemService todoItemService,
L44|                              @Value("${todo.create.enabled:true}") boolean createEnabled) {
L45|        this.todoItemService = todoItemService;
L46|        this.createEnabled = createEnabled;
L47|    }
...
L55|    @PostMapping("/create")
L56|    public ApiResponse<TodoItemVO> createTodoItem(@Valid @RequestBody CreateTodoItemRequest request) {
L57|        if (!createEnabled) { // 问题：final 字段，非运行时开关（设计 §7.3 要求秒级生效）
L58|            throw new BusinessException(ErrorCode.SYSTEM_002);
L59|        }
```

- **P2** `A3.4` `src/main/java/com/dtazziboot/todo/service/impl/TodoItemServiceImpl.java:28` — Javadoc 行宽 136 > 120。
  片段范围：`src/main/java/com/dtazziboot/todo/service/impl/TodoItemServiceImpl.java:27-29`

```java
L27| * <p>事务边界：todo_item 与 todo_request_log 的写入在同一本地事务内，任一步失败整体回滚。
L28| * 并发控制：先查后插 + 唯一索引 {@code uk_todo_request_log_req} 兜底，冲突后以只读方式回读历史结果。</p>
L29| *
```

- **P2** `G11.2` `src/test/java/com/dtazziboot/todo/service/impl/TodoItemServiceImplTest.java:241` — 并发用例只断言抛异常，未断言设计要求的 duplicated=true。
  片段范围：`src/test/java/com/dtazziboot/todo/service/impl/TodoItemServiceImplTest.java:241-251`

```java
L241|    @Test
L242|    void should_abortNewItem_when_concurrentRequestIdConflict() {
L243|        // Arrange
L244|        stubInsertReturnsId();
L245|        when(todoRequestLogService.register(TENANT_ID, OWNER_ID, REQUEST_ID, ITEM_ID)).thenReturn(false);
L246|
L247|        // Act & Assert
L248|        assertThatThrownBy(() -> todoItemService.createTodoItem(buildRequest(TITLE, DESCRIPTION, REQUEST_ID), buildOperator()))
L249|                .as("并发幂等冲突需抛异常触发事务回滚")
L250|                .isInstanceOf(RuntimeException.class); // 问题：断言的是「500 行为」，与设计「回读并 duplicated=true」相反
L251|    }
```

- **P2** `A3.4` `src/test/java/com/dtazziboot/todo/service/impl/TodoItemServiceImplTest.java:70` — 测试行宽 >120（脚本共报 11 处：70/113/141/155/183/194/214/217/230/234/248）。
  片段范围：`src/test/java/com/dtazziboot/todo/service/impl/TodoItemServiceImplTest.java:69-71`

```java
L69|        // Act
L70|        TodoItemVO result = todoItemService.createTodoItem(buildRequest(TITLE, DESCRIPTION, REQUEST_ID), buildOperator());
L71|
```

---

## 8. 修复任务列表

### P0

- [ ] **P0** `src/main/java/com/dtazziboot/todo/service/impl/TodoItemServiceImpl.java:79` — 幂等冲突路径改为「让事务回滚后以独立事务/新事务回读首次结果并返回 `duplicated=true`」：`createTodoItem` 外层不吞 `ConcurrentDuplicateException`，改由 Controller 侧重试调用只读的 `getByRequestId`，或抽取 `createInTx` + `createTodoItem(REQUIRES_NEW 外层)` 两段式；禁止在 rollback-only 事务内继续读写。
- [ ] **P0** `src/main/java/com/dtazziboot/todo/service/impl/TodoRequestLogServiceImpl.java:44` — `register` 捕获 `DuplicateKeyException` 后返回 `false` 的设计与 Spring 事务语义冲突：删除该方法内 catch，直接向上抛 `DuplicateKeyException`，由 `TodoItemServiceImpl` 在外层按「回滚 + 回读」处理（与 P0 第 1 条同改）。
- [ ] **P0** `src/main/java/com/dtazziboot/todo/common/exception/GlobalExceptionHandler.java:82` — 删除全局 `DataAccessException → SYSTEM_002` 映射；改为 `TODO_006`（创建/写路径映射到 500 SYSTEM_001 或 TODO_006），或由 `TodoItemServiceImpl` 捕获 `DataAccessException` 统一转 `TODO_006`，`getTodoItemById` 转 `SYSTEM_001`/`SYSTEM_002` 需与设计 §5.2.3.5 对齐后落码。
- [ ] **P0** `src/main/resources/mapper/TodoItemMapper.xml:25` — insert 后回填 `gmt_create/gmt_modified`：改用 `useGeneratedKeys` 之外的 `SELECT` 回查（`selectByIdAndOwner`）或 `keyProperty` 之外在 `INSERT` 中显式传入服务端时间，确保 `TodoItemVO.gmtCreate` 非 null。
- [ ] **P0** `src/main/java/com/dtazziboot/todo/api/controller/TodoItemController.java:60` — 创建响应 `duplicated=false` 需在 `TodoItemVO.duplicated` 上加 `@JsonInclude(JsonInclude.Include.ALWAYS)`（或在 `application.yml` 去掉全局 `default-property-inclusion: NON_NULL` 对创建响应的影响），保证 O01 出参含 `duplicated:false`。

### P1

- [ ] **P1** `src/main/java/com/dtazziboot/todo/common/exception/GlobalExceptionHandler.java:54` — 按校验失败字段区分错误码：`title` 为空/空白 → TODO_001，`title` 超长 → TODO_002，`description` 超长 → TODO_003，`requestId` → TODO_004，其余 → TODO_007；与 `CreateTodoItemRequest` 注解 message 保持一致。
- [ ] **P1** `src/main/java/com/dtazziboot/todo/common/exception/GlobalExceptionHandler.java:41` — 系统异常/校验失败日志补 `OperatorContextHolder.get().traceId()`（或 `MDC`），满足 §7.1「ERROR 含 traceId」。
- [ ] **P1** `src/main/java/com/dtazziboot/todo/api/controller/TodoItemController.java:43` — 应急开关改为运行时读取（`Environment.getProperty("todo.create.enabled", Boolean.class, true)` 每次请求读取，或配置中心动态刷新 `@RefreshScope`），满足 §7.3「秒级生效、无需发版」。

### P2（可选）

- [ ] **P2** `src/main/java/com/dtazziboot/todo/service/impl/TodoItemServiceImpl.java:28` — 收窄 Javadoc 行宽 ≤120（A3.4）。
- [ ] **P2** `src/test/java/com/dtazziboot/todo/service/impl/TodoItemServiceImplTest.java:241` — 补「并发冲突后回读返回 duplicated=true 且不产生重复待办」用例，替换 `should_abortNewItem_when_concurrentRequestIdConflict` 的错误断言。
- [ ] **P2** `src/test/java/com/dtazziboot/todo/service/impl/TodoItemServiceImplTest.java:70` — 按 A3.4 折行（70/113/141/155/183/194/214/217/230/234/248）。
- [ ] **P2** `src/main/java/com/dtazziboot/todo/common/constant/TodoConst.java:24` — `REQUEST_ID_MAX_LEN`/`DEFAULT_STATUS` 未被实现使用，`TodoItemServiceImpl` 中正则 `{1,64}` 与 `TodoStatusEnum.PENDING` 各自硬编码；建议统一引用常量避免漂移。
- [ ] **P2** `src/main/java/com/dtazziboot/todo/common/constant/ErrorCode.java:94` — `ErrorCode.of(String)` 无调用方，确认是否保留（死代码）。
- [ ] **P2** `src/main/java/com/dtazziboot/todo/model/vo/TodoItemVO.java:45` — 设计 O01 出参未列 `gmtModified`，确认是否在创建响应中返回，避免契约歧义（G10.1）。
