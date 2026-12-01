# Code Review Report

> **Change** `todo-item-create`（新增待办事项 · 最小闭环） · **分支/Commit** `task/DEV-d885ee0d-78e2-11f1-8f3f-75954cb1c56f-39bda987-2026-4609-960c-940fbacac40b` / `ad71494`（基线 `37b3fac`） · **日期** 2026-12-01 · **审查者** AI
>
> **AI**：等级 **P0 / P1 / P2**；G/S 以 checklist 行内定义为准；Bug 模式以 `bug-pattern-checklist.md` 表头为准（Blocker→P0、Major→P1、Info→P2）。已先运行 `scan-all-rules.sh src`（12 findings，P0=4 经复核**全部误报**、P1=2 成立、P2=6 成立），再完成 LLM 逐文件 Step 2→5。
>
> **Spec 来源**：`.agents/20261201-目标_帮助用户记录日常待办事项_核心功能/design.md`（下称 design）、`impl.md`（下称 impl）。
>
> **验证限制**：本环境无 JDK/Maven（impl.md §L2 已记录同一限制），**未执行编译与单测**；以下结论基于源码、Mapper XML、DDL、配置与 spec 的静态比对。凡涉及运行时行为（Spring 异常映射、MySQL 驱动时序）的条目均显式标注 `Unverified`。

---

## 1. 审查范围

| 项 | 值 |
|----|-----|
| `.java` 文件数 | `41`（35 主代码 + 5 单测 + 1 启动类） |
| 变更行数 | `+3709 / -0`（47 个文件，含 6 个非 Java：pom.xml、3 个 yml、DDL、2 个 Mapper XML、2 个 md） |

| 类/接口 | 路径 | 角色 |
|---------|------|------|
| `TodoItemController` | `src/main/java/com/dtazziboot/todo/todo/api/controller/TodoItemController.java` | W01 创建入口（REQ-01/09） |
| `TodoServiceImpl` | `src/main/java/com/dtazziboot/todo/todo/service/impl/TodoServiceImpl.java` | 主流程：校验→幂等→落库→回显（REQ-01~12） |
| `IdempotentServiceImpl` | `src/main/java/com/dtazziboot/todo/todo/service/impl/IdempotentServiceImpl.java` | 幂等占位/确认/释放（REQ-07） |
| `AuthInterceptor` | `src/main/java/com/dtazziboot/todo/support/web/AuthInterceptor.java` | 登录态解析 + ThreadLocal 写入（REQ-03/12） |
| `WebMvcConfig` | `src/main/java/com/dtazziboot/todo/support/web/WebMvcConfig.java` | 拦截器注册 + 健康检查白名单 |
| `IdentityResolver(Impl)` / `IdentityContextHolder` / `UserContext` | `src/main/java/com/dtazziboot/todo/support/identity/` | 请求级身份上下文 |
| `GlobalExceptionHandler` | `src/main/java/com/dtazziboot/todo/support/web/GlobalExceptionHandler.java` | 统一异常 → `{result,msg,data}`（REQ-04） |
| `Result` / `ErrorCode` / `BusinessException` | `src/main/java/com/dtazziboot/todo/support/common/`、`.../exception/` | 响应结构与错误码契约 |
| `InMemoryRateLimiter` / `RateLimiter` | `src/main/java/com/dtazziboot/todo/support/ratelimit/` | 30 次/分钟限流（REQ-09） |
| `SnowflakeIdGenerator` | `src/main/java/com/dtazziboot/todo/support/util/SnowflakeIdGenerator.java` | 业务主键生成（含时钟回拨保护） |
| `TextSanitizer` | `src/main/java/com/dtazziboot/todo/support/util/TextSanitizer.java` | 裁剪/去控制符/HTML 转义/码点计数（REQ-08） |
| `TodoCreateRequest` / `TodoCreateVO` / `TodoCreateCmd` / `TodoCreateResult` | `.../todo/api/request/`、`.../api/response/`、`.../model/dto/` | 入参/出参/DTO |
| `TodoItemDO` / `TodoRequestLogDO` | `.../todo/dao/entity/` | 落库实体 |
| `TodoItemMapper(Impl XML)` / `TodoRequestLogMapper(Impl XML)` | `.../dao/mapper/`、`src/main/resources/mapper/` | 数据访问 |
| `TodoConstants` / `Todo*Enum`（4 个） | `.../todo/common/` | 常量与枚举 |
| `TodoHealthController` | `.../todo/api/controller/TodoHealthController.java` | W02 探活（白名单） |
| `TodoApplication` | `src/main/java/com/dtazziboot/todo/TodoApplication.java` | 启动类 |
| 5 个 `*Test` | `src/test/java/...` | 单测 |
| 配置 | `pom.xml`、`application.yml`、`application-local.yml`、`application-prod.yml`、`db/todo_ddl.sql` | 工程/配置/DDL |

逐文件执行队列与全量 ID 核销见：`.agents/cr/2026-12-01-todo-item-create-code-review/2026-12-01-todo-item-create-cr-checklist.md`。

---

## 2. 问题计数

| P0 | P1 | P2 |
|----|----|-----|
| 1 | 4 | 6 |

> P0 = 阻塞项数即 `blocker_count`。P1/P2 明细见 §7 与 §8。

---

## 3. Step 2 — 功能（REQ）

### REQ-01: 新增待办事项（F01，P0）

| Scenario | 结果 | Spec证据 | 代码证据 | 说明 |
|----------|------|----------|----------|------|
| Given 合法 title+content，When `POST /api/todo/item/create`，Then 落库并返回 itemId/title/status/gmtCreate/duplicated=false | ✅ | design §2 F01「新增待办事项」；§5.3.1 W01 出入参 | `TodoItemController.java:48-59`、`TodoServiceImpl.java:75-107`、`TodoItemMapper.xml:26-32`、`TodoServiceImplTest.java:72-95` | 路径、方法、事务边界与 spec 一致 |

### REQ-02: 必填与长度校验、非法输入拒绝（F02，P0）

| Scenario | 结果 | Spec证据 | 代码证据 | 说明 |
|----------|------|----------|----------|------|
| title 空白 → TODO_001 | ✅ | design 规则 R02 | `TodoServiceImpl.java:134-138` | 空白净化后判空 |
| title 码点 >100 → TODO_002 | ✅ | design 规则 R03「字符数（Unicode 码点）≤100」 | `TodoServiceImpl.java:139-141`、`TextSanitizer.java:66-71` | 用 `codePointCount` 正确 |
| content >1000 → TODO_003 | ✅ | design 规则 R04 | `TodoServiceImpl.java:151-160` | 空 content 归一为空串，符合「可空」 |
| priority ∉{1,2,3} → TODO_004 | ✅ | design 规则 R05 | `TodoServiceImpl.java:168-177` | — |
| 请求体缺失 / 非 JSON → COMMON_400 | ⚠️ | design 异常场景表「请求体过大（>64KB）或非 JSON → 框架层拒绝」；§5.3.1 错误码表含 COMMON_400 | `TodoItemController.java:49-52`、`GlobalExceptionHandler.java:42-46` | `required=false` + 手工判空可覆盖「空请求体」；但 `application.yml:19` 未显式设置 `spring.mvc.problemdetails.enabled=false`，Spring MVC 解析异常若经 `DefaultHandlerExceptionResolver` 先行处理，`@ExceptionHandler(HttpMessageNotReadableException)` 可能不生效 → **P1（Unverified）** |

### REQ-03: 归属当前登录用户（F03，P0）

| Scenario | 结果 | Spec证据 | 代码证据 | 说明 |
|----------|------|----------|----------|------|
| 无 `x-user-id` → COMMON_001，不进入业务 | ✅ | design 规则 R01、异常场景「未登录/票据过期」 | `AuthInterceptor.java:42-46`、`WebMvcConfig.java:28-32` | 拦截 `/api/**`，仅放行 health |
| ThreadLocal 不串号 | ✅ | design 说明「已登录用户上下文请求级生效」 | `AuthInterceptor.java:53-57`、`IdentityContextHolder.java:38-40` | `afterCompletion` → `remove()` |
| 写库 owner 取登录态 | ⚠️ | design 规则 R12「租户与创建人取登录态，入参一律忽略」 | `TodoServiceImpl.java:213-214` 取 `userContext` ✅；`AuthInterceptor.java:47-49,65-75` 租户取自客户端头 | userId 合规；tenantId 不满足 R12 → **P1**（见 §5.3 S8.1 / §7.1） |

### REQ-04: 创建结果回显（F04，P1）

| Scenario | 结果 | Spec证据 | 代码证据 | 说明 |
|----------|------|----------|----------|------|
| 统一结构 `{result,msg,data}`，成功 `OK/SUCCESS` | ✅ | design §5.3.1 W01、统一响应约定 | `Result.java:15-20,53-55` | — |
| 失败 `{MODULE}_{SEQ}` 且 `data=null` | ✅ | design §5.3.1 失败示例 | `Result.java:65-67`、`GlobalExceptionHandler.java:30-34` | — |
| `data.itemId` 大整数精度安全 | ✅ | design §5.3.1 出参示例 19 位数值 | `TodoItemController.java:69` | 以 String 返回，HTTP JSON 中为字符串；与 spec 表格写作 Long 有形态差异但语义更安全（见 §7 P2-4） |

### REQ-07: 幂等（F01 支撑，P0）

| Scenario | 结果 | Spec证据 | 代码证据 | 说明 |
|----------|------|----------|----------|------|
| 首次请求 → 占位 PROCESSING → 落库 → confirm SUCCESS | ✅ | design §5.3.1 时序 alt「首次请求」 | `IdempotentServiceImpl.java:39-58,60-64`、`TodoServiceImpl.java:86-103` | — |
| 已成功重放 → 返回首次结果 duplicated=true | ✅ | design 规则 R07 | `TodoServiceImpl.java:117-126` | itemId 查不到时回退 requestId 查询，稳妥 |
| 处理中 → TODO_007 | ✅ | design 规则 R07 | `IdempotentServiceImpl.java:84-86` | — |
| 并发唯一键冲突 → 回查首次结果 | ✅ | design 异常场景「唯一键冲突（uk_todo_item_request）」 | `TodoServiceImpl.java:92-102` | — |
| **幂等占位成功但业务失败 → 幂等记录置失败（proc_status=3，记 fail_code），允许同 requestId 重试** | ❌ | design 异常场景表原文；§5.3.1「事务与回滚策略：…失败则主事务回滚并将幂等记录标记失败」 | `IdempotentService.java:36-42`（`release` 仅定义）、`IdempotentServiceImpl.java:66-71`（实现存在）、`TodoServiceImpl.java:75-107`（**无任何调用**）；全仓 `release(` 命中仅接口声明、实现与 `IdempotentServiceImplTest.java:157` | **P0**：业务失败后 `todo_request_log` 永久停留 PROCESSING，同 requestId 重试恒 TODO_007，与 spec 相悖，且无 TTL 自愈（`TodoConstants.java:33` 的 `IDEMPOTENT_TTL_SECONDS` 定义后从未被引用） |

### REQ-08: 落库前净化（P0）

| Scenario | 结果 | Spec证据 | 代码证据 | 说明 |
|----------|------|----------|----------|------|
| 裁剪首尾空白、去不可见控制字符 | ✅ | design 规则 R08 | `TextSanitizer.java:21-33`、`TextSanitizerTest.java` | 保留 `\n\t`，其余 ISO 控制符剔除 |
| 危险字符转义 | ✅ | design 规则 R08 | `TextSanitizer.java:41-58` | `& < > " '` 全覆盖 |
| 落库值不突破列宽 | ⚠️ | (impl 契约一致性，非 spec 明列) | `TodoServiceImpl.java:139-142`（先按原串校验 ≤100 码点，后 `escapeHtml` 最多 5 倍膨胀）、`todo_ddl.sql:8`（`title VARCHAR(200)` 按 N 字符计） | `title` 若为 100 个 `&`（或 `<`/`"`），转义后 500（`&amp;` 为 5 字符）字符 → 超过 `VARCHAR(200)` 上限触发 `Data too long`（非 `DuplicateKeyException`），Create 失败且**叠加触发 P0-1 的幂等卡死** → **P1** |

### REQ-09: 限流 R09（P0）

| Scenario | 结果 | Spec证据 | 代码证据 | 说明 |
|----------|------|----------|----------|------|
| 同用户 >30 次/分钟 → TODO_006 | ✅ | design 规则 R09；非功能「30 次/分钟/用户」 | `InMemoryRateLimiter.java:47-58`、`TodoItemController.java:54-56`、`application.yml:21` | 固定窗口计数，边界（第 31 次）正确拒绝 |
| 限流容器不无限增长 | ⚠️ | (可靠性 G6/内存安全) | `InMemoryRateLimiter.java:36,51-56` | `windows` Map 只增不删，窗口切换仅重置计数不淘汰条目 → **P1** |
| Redis 原子计数 + 故障降级放行 | ⚠️ | design §5.1.3「限流计数使用 Redis 原子自增（1 分钟窗口）；Redis 异常时限流降级放行」 | `RateLimiter.java` 仅内存实现 | 实现偏差：未接入 Redis（正确性不依赖，影响多实例限流精度）→ **P2** |

### REQ-10: 落库字段约束 R10/R11（P0）

| Scenario | 结果 | Spec证据 | 代码证据 | 说明 |
|----------|------|----------|----------|------|
| status 恒 1、priority 入参或 2、due_time 恒 NULL、is_deleted=0 | ✅ | design 规则 R10 | `TodoServiceImpl.java:217-223` | 代码强制赋值，不接受调用方指定 |
| gmt_create/gmt_modified 由代码赋值 | ✅ | design 规则 R11 | `TodoServiceImpl.java:210,222-223` | 值来源存在时区隐患（见 P1-2） |
| 表结构符合 spec §5.1.2 | ✅ | design 5.1.2 字段/索引 | `todo_ddl.sql:1-39` | UK/IDX 命名与字段类型一致 |

### REQ-11/12: itemId 精度与身份隔离

| Scenario | 结果 | Spec证据 | 代码证据 | 说明 |
|----------|------|----------|----------|------|
| itemId 精度安全 | ✅ | design §5.3.1 出参 | `TodoItemController.java:69` | String 化 |
| userId 取登录态 | ✅ | design 规则 R12 | `TodoServiceImpl.java:214`、`TodoItemMapper.xml:38-40` | 查询/写库均带 userId 条件 |
| tenantId 取登录态 | ⚠️ | design 规则 R12 | `AuthInterceptor.java:47-49` | 取客户端头 → P1（同 REQ-03） |

---

## 4. Step 3 — 可读性检查

| 结果 | 说明 |
|------|------|
| ❌ A3.4（P2） | 6 处行宽 >120：`IdempotentServiceImplTest.java:58,77,104,122,147`、`TodoServiceImplTest.java:89` |
| ✅ A1 | 文件名=顶层类名、UTF-8、无 Tab |
| ✅ A2 | 无 `import *`；静态 import 单独成组且组内字典序 |
| ✅ A4 | 包小写、类 UpperCamelCase、常量 UPPER_SNAKE_CASE、测试类 `*Test` 同包 |
| ✅ A5 | `@Override` 齐备；无空 catch；catch 块均含处理或重抛 |
| ✅ A6 | 无 C 风格数组；switch 为箭头式且含 default；`long` 字面量均大写 `L` |
| ✅ A7 | public 成员 Javadoc 完备，`@param→@return→@throws` 顺序正确，含 `@author/@date` |

> 整体可读性良好：分层（api/model/dao/service/common）、构造器注入、无魔法值（阈值集中于 `TodoConstants`/yml）、日志用占位符。唯一系统性问题是单测中的超长行。

---

## 5. Step 4 — 可靠性检查

| 域 | 参考 | 结果 | 等级 | 说明（列命中 ID 或「已扫无命中」） |
|----|------|------|------|-------------------------------------|
| 可靠性 | `reliability-checklist.md` G1–G17 | ⚠️ | P0/P1 | **G8.1/G17.2**（幂等失败补偿缺失，P0）；**G12.2/G15.3/G17.1**（开关不可热更新，P1）；**G14.2**（租户头可伪造，P1）；**G14.3**（时区，P1）；**G16.1**（无指标埋点，P1）；**G16.2**（失败分支无日志，P1）；**G9.2**（未设 socketTimeout，P2）；**G11.1**（失败路径无单测，P2）。其余 G1–G7、G8.3–G8.6、G9.1/9.3、G10、G11.2–11.4、G13、G15.1、G16.4 已扫无命中 |
| 安全 | `security-checklist.md` S1–S10 | ⚠️ | P1/P2 | **S8.1**（tenantId 信任客户端头，P1）；**S2.1**（存储即转义，P2）；**S9.1/S9.3**（local 明文凭据与 `useSSL=false`，P2 提醒）。S1.1/S1.2 全部 `#{}` 参数化无 `${}`；S6.2 无多态反序列化；S8.2 创建为 POST；S8.3 雪花 ID 不可枚举；S9.2 日志无敏感信息；S10.2 无 CORS 通配 — 均无命中 |
| Bug 模式 | `bug-pattern-checklist.md` B/M/I（120） | ❌ | P1/P2 | 预扫 `scan-all-rules.sh`：G16.2×4（**复核为误报**：4 处 catch 均可控且非吞异常——`AuthInterceptor.java:71`、`TodoHealthController.java:68`、`IdempotentServiceImpl.java:49`、`TodoServiceImpl.java:94`）、M016×2（**成立** P1）、A3.4×6（成立 P2）。LLM 补扫 120 条：**M016**（`TodoServiceImpl.java:210`、`IdempotentServiceImpl.java:102`）为唯一实际命中；B001–B081/M001–M027/I001–I010 其余均为 N/A 或 ✅（明细见 checklist §4.1） |

---

## 6. Step 5 — 自定义扩展检查

| 域 | 参考 | 结果 | 等级 | 说明 |
|----|------|------|------|------|
| 自定义扩展 | `customized-checklist.md` U* | N/A | — | **N/A(未启用自定义规则)**：文件仅含示例项 U1.1，项目未提供私有审查规则 |

---

## 7. 结论

- **合并建议**：**阻止合并**（存在 1 个 P0 功能/可靠性缺陷）
- **P0**：
  1. **幂等失败补偿未落地，失败后 requestId 永久锁死**：`IdempotentService.release(...)` 生产代码零调用，`TodoServiceImpl.create` 无失败回写；业务/存储异常后 `todo_request_log` 停留 `PROC_STATUS=1`，同 `requestId` 重试恒返回 `TODO_007`，与 design「置失败（proc_status=3，记 fail_code），允许同 requestId 重试」「由幂等记录 TTL 过期自愈」直接冲突（design §5.3.1 异常场景表 + 「事务与回滚策略」）。
- **P1/P2**：
  1. （P1）先校验后转义导致落库值可突破 `title VARCHAR(200)` 字符上限，并叠加触发 P0-1 的幂等卡死。
  2. （P1）`LocalDateTime.now()` 使用 JVM 默认时区，与固定 GMT+8 的 `DATE_TIME_FORMATTER` 组合会产出错位时间（M016 / G14.3）。
  3. （P1）`tenantId` 完全信任客户端 `x-tenant-id` 头且非法值静默回落 0，违反 R12「租户取登录态」（S8.1 / G14.2）。
  4. （P1）`todo.create.enabled` 构造注入不可热切换 + 关闭时复用 `TODO_006`（G12.2/G15.3/G17.1）。
  5. （P1）`InMemoryRateLimiter` 的 `windows` Map 无淘汰，单实例长期运行内存持续增长。
  6. （P1）空请求体/畸形 JSON 的错误映射存在 `problemdetails` 干扰风险（REQ-02、Unverified）。
  7. （P2×6）行宽 6 处、`IDEMPOTENT_TTL_SECONDS` 死常量、存储即转义、无指标埋点/失败分支无日志、local 明文凭据与 `useSSL=false`、`itemId` 出参形态与 spec 表格不一致。
- **一句话**：分层结构、参数化 SQL、ThreadLocal 清理、码点计长与 DuplicateKey 并发兜底质量较好；但幂等只在「成功路径」闭环，失败路径与应急开关两处可靠性缺口需先修后合。

---

## 7.1 问题片段（必填）

### P0-1 · `G8.1` / `G17.2` · REQ-07 · `src/main/java/com/dtazziboot/todo/todo/service/impl/TodoServiceImpl.java:86-106`

幂等占位成功后无 try/catch 回写失败；`release` 从未被调用，导致 `PROC_STATUS` 永久停留 1。

```java
L86 |        Long existedItemId = idempotentService.acquire(userContext, TodoConstants.BIZ_TYPE_TODO_CREATE, requestId);
L87 |        if (existedItemId != null) {
L88 |            return replay(userContext, requestId, existedItemId);
L89 |        }
L90 |
L91 |        TodoItemDO record = buildRecord(userContext, requestId, title, content, priority);
L92 |        try {
L93 |            todoItemMapper.insert(record);
L94 |        } catch (DuplicateKeyException e) {
L95 |            // 唯一索引兜底：并发同幂等键命中，回查首次结果返回
L96 |            TodoItemDO duplicated = todoItemMapper.selectByRequestId(
L97 |                    userContext.getTenantId(), userContext.getUserId(), requestId);
L98 |            if (duplicated == null) {
L99 |                throw new BusinessException(ErrorCode.TODO_DUPLICATED_PROCESSING, e);
L100|            }
L101|            return toResult(duplicated, true);
L102|        }
L103|        idempotentService.confirm(userContext, TodoConstants.BIZ_TYPE_TODO_CREATE, requestId, record.getItemId());
L104|        logger.info("todo item created, tenantId={}, userId={}, itemId={}, requestId={}",
L105|                userContext.getTenantId(), userContext.getUserId(), record.getItemId(), requestId);
L106|        return toResult(record, false);
```

问题：`insert`（L93）之后若 `confirm`（L103）之前的任何一步抛出非 `DuplicateKeyException` 异常，事务回滚，但 `todo_request_log` 的 PROCESSING 记录不在回滚范围内（`acquire` 已提交），亦无 `release` 调用 → 永久 TODO_007。

### P0-1（附）· `IdempotentService.release` 零调用 · `src/main/java/com/dtazziboot/todo/todo/service/IdempotentService.java:36-42`

```java
L36 |    /**
L37 |     * 幂等释放：将记录置为失败，独立事务提交以便主事务回滚后状态可见
L38 |     *
L39 |     * @param userContext 当前用户
L40 |     * @param bizType     幂等业务类型
L41 |     * @param requestId   幂等键
L42 |     * @param failCode    失败错误码
L43 |     */
L44 |    void release(UserContext userContext, String bizType, String requestId, String failCode);
```

问题：接口与实现（`IdempotentServiceImpl.java:66-71`）齐备且设计正确（`REQUIRES_NEW`），但**生产调用方为零**（仅 `IdempotentServiceImplTest.java:157` 覆盖），即设计意图未接线。

### P1-1 · REQ-08 · `src/main/java/com/dtazziboot/todo/todo/service/impl/TodoServiceImpl.java:134-160`

长度校验作用于**未转义**原文，`escapeHtml` 在之后执行，转义膨胀最多 5 倍。

```java
L134|    private String validateAndNormalizeTitle(TodoCreateRequest request) {
L135|        String title = TextSanitizer.normalize(request.getTitle());
L136|        if (title == null || title.isEmpty()) {
L137|            throw new BusinessException(ErrorCode.TODO_TITLE_REQUIRED);
L138|        }
L139|        if (TextSanitizer.codePointLength(title) > TodoConstants.TITLE_MAX_LEN) {
L140|            throw new BusinessException(ErrorCode.TODO_TITLE_TOO_LONG);
L141|        }
L142|        return TextSanitizer.escapeHtml(title);   // 100 个 '&' → 500 字符 > VARCHAR(200)
L143|    }
```

### P1-2 · `M016` / `G14.3` · `src/main/java/com/dtazziboot/todo/todo/service/impl/TodoServiceImpl.java:50-52, 210`

落库时间取 JVM 默认时区，展示用固定 GMT+8。

```java
L50 |    private static final DateTimeFormatter DATE_TIME_FORMATTER =
L51 |            DateTimeFormatter.ofPattern(TodoConstants.DATE_TIME_PATTERN)
L52 |                    .withZone(ZoneId.of(TodoConstants.ZONE_GMT8));   // 展示固定 GMT+8
...
L210|        LocalDateTime now = LocalDateTime.now();   // 落库取 JVM 默认时区（未显式指定）
L211|        TodoItemDO record = new TodoItemDO();
```

同类问题：`src/main/java/com/dtazziboot/todo/todo/service/impl/IdempotentServiceImpl.java:102`

```java
L101|    private TodoRequestLogDO buildProcessingLog(UserContext userContext, String bizType, String requestId) {
L102|        LocalDateTime now = LocalDateTime.now();
L103|        TodoRequestLogDO record = new TodoRequestLogDO();
```

### P1-3 · `S8.1` / `G14.2` · `src/main/java/com/dtazziboot/todo/support/web/AuthInterceptor.java:47-49, 65-75`

租户标识取自客户端可伪造的头，非法值静默回落默认租户。

```java
L43|        String userId = request.getHeader(HEADER_USER_ID);
L44|        if (!StringUtils.hasText(userId)) {
L45|            throw new BusinessException(ErrorCode.COMMON_NOT_LOGIN);
L46|        }
L47|        String tenantHeader = request.getHeader(HEADER_TENANT_ID);
L48|        long tenantId = parseTenantId(tenantHeader);   // 客户端可控
L49|        IdentityContextHolder.set(new UserContext(userId.trim(), tenantId));
...
L69|        try {
L70|            return Long.parseLong(tenantHeader.trim());
L71|        } catch (NumberFormatException e) {
L72|            logger.warn("tenant header invalid, fallback to default. tenantHeader={}", tenantHeader);
L73|            return DEFAULT_TENANT_ID;   // 静默回落 0，可能导致跨租户写入
L74|        }
```

### P1-4 · `G12.2` / `G15.3` / `G17.1` · `src/main/java/com/dtazziboot/todo/todo/service/impl/TodoServiceImpl.java:63, 68, 78-80`

应急开关为构造期注入，不能运行时关闭；关闭时复用限流错误码误导排障。

```java
L63 |    private final boolean createEnabled;
...
L68 |                           @Value("${todo.create.enabled:true}") boolean createEnabled) {
...
L78 |        if (!createEnabled) {
L79 |            throw new BusinessException(ErrorCode.TODO_RATE_LIMITED);   // 语义应为"功能已停用"
L80 |        }
```

### P1-5 · `InMemoryRateLimiter` 容器无淘汰 · `src/main/java/com/dtazziboot/todo/support/ratelimit/InMemoryRateLimiter.java:36, 47-58`

```java
L36 |    private final Map<String, Window> windows = new ConcurrentHashMap<>();
...
L51 |        Window window = windows.compute(key, (k, existing) -> {
L52 |            if (existing == null || existing.windowKey() != currentWindowKey) {
L53 |                return new Window(new AtomicInteger(0), currentWindowKey);
L54 |            }
L55 |            return existing;
L56 |        });
L57 |        return window.count().incrementAndGet() <= maxPerMinute;
```

问题：旧窗口条目不会被移除，`tenantId:userId` 基数随时间单调增长；单实例长期运行存在内存泄漏与 GC 压力。

### P1-6 · REQ-02 · `src/main/resources/application.yml:1-25`（与 `TodoItemController.java:49-52` 配合）

```yaml
L4 |spring:
L5 |  application:
L6 |    name: todo-app
L7 |  jackson:
L8 |    date-format: yyyy-MM-dd HH:mm:ss
L9 |    time-zone: GMT+8
```

问题：未显式设置 `spring.mvc.problemdetails.enabled=false`（Spring Boot 3 默认装配 `ProblemDetailsExceptionHandler`，其 `Order` 高于普通 `@ExceptionHandler`）。空请求体 / 畸形 JSON 时可能返回 RFC 7807 的 `application/problem+json` 而非 `{result,msg,data}`，破坏 REQ-04 统一契约。**Unverified**（本环境无 JDK 无法实测），需补一条 MockMvc 空体用例固化契约。

### P2-1 · `A3.4` · `src/test/java/com/dtazziboot/todo/todo/service/impl/IdempotentServiceImplTest.java:58, 77, 104, 122, 147`、`src/test/java/com/dtazziboot/todo/todo/service/impl/TodoServiceImplTest.java:89`

```java
L58 |        when(todoRequestLogMapper.selectByKey(anyLong(), anyString(), anyString(), anyString())).thenReturn(null);
```

6 处超 120 字符，建议按参数换行（每个 `anyXxx()` 一行）。

### P2-2 · 死常量 · `src/main/java/com/dtazziboot/todo/todo/common/TodoConstants.java:30-33`

```java
L30|    /**
L31|     * 幂等键有效期（秒）
L32|     */
L33|    public static final long IDEMPOTENT_TTL_SECONDS = 600L;   // 全仓无引用
```

### P2-3 · `S2.1` · `src/main/java/com/dtazziboot/todo/support/util/TextSanitizer.java:41-58`（调用点 `TodoServiceImpl.java:142,159`）

```java
L49|                case '&' -> builder.append("&amp;");
L50|                case '<' -> builder.append("&lt;");
L51|                case '>' -> builder.append("&gt;");
L52|                case '"' -> builder.append("&quot;");
L53|                case '\'' -> builder.append("&#39;");
```

存储即转义属于"入库变形"，后续若按 HTML 渲染将双重转义、按纯文本渲染则输出 `&lt;`。建议改为输出端按上下文编码，DB 存原文（与 R08 的"静默净化"意图可兼顾：仅裁剪 + 去控制符）。

### P2-4 · `G16.1` / `G16.2` · `src/main/java/com/dtazziboot/todo/todo/service/impl/TodoServiceImpl.java:104-105`

```java
L104|        logger.info("todo item created, tenantId={}, userId={}, itemId={}, requestId={}",
L105|                userContext.getTenantId(), userContext.getUserId(), record.getItemId(), requestId);
```

成功路径有上下文日志，但失败路径（异常上抛）无含 `requestId` 的日志，且 spec §7「指标埋点」要求的 QPS/成功数/错误码计数/P99 未接入 Micrometer。

### P2-5 · `S9.1` / `S9.3` · `src/main/resources/application-local.yml:1-10`

```yaml
L4 |    url: jdbc:mysql://127.0.0.1:3306/todo?useUnicode=true&characterEncoding=utf8&serverTimezone=Asia/Shanghai&useSSL=false
L5 |    username: todo
L6 |    password: todo
```

本地库凭据可接受，但请在 README/运维配置中确认 `application-prod.yml` 的 `${TODO_DB_URL}` 含 `useSSL=true`（prod 密码已走环境变量，✅）。

### P2-6 · REQ-04 形态一致性 · `src/main/java/com/dtazziboot/todo/todo/api/controller/TodoItemController.java:67-75`

```java
L68|        TodoCreateVO vo = new TodoCreateVO();
L69|        vo.setItemId(createResult.getItemId() == null ? null : String.valueOf(createResult.getItemId()));
L70|        vo.setTitle(createResult.getTitle());
L71|        vo.setStatus(createResult.getStatus());
```

spec W01 出参表格写 `data.itemId | Long`，实现为 JSON 字符串（未配置 Long→String 序列化，与 impl.md 声明不同）。行为更安全，但需同步修订 design 出参表格，避免前端按数字解析。

---

## 8. 修复任务列表

### P0

- [ ] **P0** `src/main/java/com/dtazziboot/todo/todo/service/impl/TodoServiceImpl.java:91-103` — 在 `insert`/`confirm` 外层加 try-catch，捕获非 `DuplicateKeyException` 异常时调用 `idempotentService.release(userContext, BIZ_TYPE_TODO_CREATE, requestId, errorCode)` 后原样重抛，使 `todo_request_log.proc_status` 落 3 并允许同 requestId 重试
- [ ] **P0** `src/test/java/com/dtazziboot/todo/todo/service/impl/TodoServiceImplTest.java:72` — 补「幂等占位成功后 `insert` 抛 `DataAccessException` → `release` 被调用且异常上抛」的用例，并在集成层验证同 requestId 二次请求可成功创建

### P1

- [ ] **P1** `src/main/java/com/dtazziboot/todo/todo/service/impl/TodoServiceImpl.java:139-142` — 长度校验改用「转义后字符串的码点数 ≤ 列宽」（`title VARCHAR(200)` / `content VARCHAR(4000)`），或将转义移出落库链路（见 P2 存储即转义项），保证落库值不超列宽
- [ ] **P1** `src/main/java/com/dtazziboot/todo/todo/service/impl/TodoServiceImpl.java:210` — 改用 `LocalDateTime.now(ZoneId.of(TodoConstants.ZONE_GMT8))` 或统一 `Clock` 注入，显式指定时区
- [ ] **P1** `src/main/java/com/dtazziboot/todo/todo/service/impl/IdempotentServiceImpl.java:102` — 同上，改为显式时区（抽 `TodoConstants.ZONE_GMT8`）
- [ ] **P1** `src/main/java/com/dtazziboot/todo/support/web/AuthInterceptor.java:47-49,65-75` — 租户一律取网关注入的可信身份（与 userId 同源），非法/缺失时拒绝（返回 COMMON_002 类错误码）而非静默回落 0
- [ ] **P1** `src/main/java/com/dtazziboot/todo/todo/service/impl/TodoServiceImpl.java:63,68,78-80` — 开关改为运行时可读（`@RefreshScope`/`Environment` 每次读取/配置中心），并新增专用错误码（如 `TODO_010`「功能已停用」）替代复用 `TODO_RATE_LIMITED`
- [ ] **P1** `src/main/java/com/dtazziboot/todo/support/ratelimit/InMemoryRateLimiter.java:36,51-56` — 为 `windows` 增加过期淘汰（周期性清理 `windowKey` 落后于当前窗口的键，或改用 Caffeine `expireAfterWrite(1~2 分钟)`）
- [ ] **P1** `src/main/resources/application.yml:1-25` — 显式设置 `spring.mvc.problemdetails.enabled: false`（并在 `TodoItemControllerTest` 增加空请求体/畸形 JSON 的 MockMvc 用例，固化 `{result,msg,data}` 契约）

### P2（可选）

- [ ] **P2** `src/test/java/com/dtazziboot/todo/todo/service/impl/IdempotentServiceImplTest.java:58,77,104,122,147` 与 `src/test/java/com/dtazziboot/todo/todo/service/impl/TodoServiceImplTest.java:89` — 按参数换行，行宽 ≤120
- [ ] **P2** `src/main/java/com/dtazziboot/todo/todo/common/TodoConstants.java:33` — 删除或启用 `IDEMPOTENT_TTL_SECONDS`（与 P0 修复的幂等自愈/过期清理配套使用）
- [ ] **P2** `src/main/java/com/dtazziboot/todo/todo/service/impl/TodoServiceImpl.java:142,159` — 调整 R08 策略：DB 存净化后原文，输出端按上下文编码，避免双重转义
- [ ] **P2** `src/main/java/com/dtazziboot/todo/todo/service/impl/TodoServiceImpl.java:104-106` — 失败分支补带 `requestId` 的 WARN/ERROR 日志，并接入 Micrometer 创建计数/错误码计数/耗时指标
- [ ] **P2** `src/main/resources/application-local.yml:4-6` — 确认 prod 的 `TODO_DB_URL` 含 `useSSL=true`，并将本地凭据说明写入运维文档
- [ ] **P2** `src/main/java/com/dtazziboot/todo/todo/api/controller/TodoItemController.java:69` — 同步修订 design §5.3.1 出参表为 `data.itemId | String`（或以 `@JsonSerialize(using = ToStringSerializer.class)` 统一长整型策略）
- [ ] **P2** `src/main/java/com/dtazziboot/todo/support/ratelimit/RateLimiter.java:1` — 若坚持 spec 的 Redis 原子计数方案，补 Redis 实现 + 内存降级；否则修订 design 中的 Redis 限流描述
- [ ] **P2** `src/main/resources/application-local.yml:9`、`application-prod.yml:9` — 补充 MySQL `socketTimeout`（JDBC url 参数）以覆盖读超时，避免长事务挂起
