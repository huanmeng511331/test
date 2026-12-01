# Code Review Report

> **Change** `底座变更-待办事项新增（todo 最小闭环）` · **分支/Commit** `task/DEV-f025f710-e705-11f1-9809-c5d922fa5be5-19fb78df-6d8d-40e5-a4ed-786c34218a40` / `ecc2f2c`（基线 `cad4991` 系分提交之后） · **日期** `2026-12-01` · **审查者** AI（dtazziboot-java-code-review v1.1.0）
>
> **AI**：等级 P0/P1/P2；G/S 以 checklist 行内定义为准；Bug 模式以 `bug-pattern-checklist.md` 表头为准（Blocker→P0、Major→P1、Info→P2）。已先运行 `scan-all-rules.sh` 并将要点并入 §5，再写 LLM 结论。
> **配套清单**：`.agents/20261201-底座变更_目标_帮助用户记录日常待办事项/2026-12-01-todo-create-cr-checklist.md`（逐 ID 核销，118 条 B/M/I + 50 条 G/S + A1–A7 全部核销）。

---

## 1. 审查范围

| 项 | 值 |
|----|-----|
| `.java` 文件数 | 22（主代码 20 + 单测 2） |
| 变更行数 | +1558 / -0（31 个文件全新增；含 pom.xml、application.yml、TodoItemMapper.xml、todo_item.sql、.gitignore、docs×2、.agents 产物） |

| 类/接口 | 路径 | 角色 |
|---------|------|------|
| TodoItemController | src/main/java/com/dtazziboot/base/todo/api/controller/TodoItemController.java | W01 入口 + R01/R02 校验 |
| TodoService / TodoServiceImpl | src/main/java/com/dtazziboot/base/todo/service/… | S01 核心实现（开关/归属注入/trim/落库） |
| TodoItemMapper(+xml) / TodoItemDO | src/main/java/.../todo/dao/…、src/main/resources/mapper/… | 存储访问（全 `#{}` 预编译） |
| LoginStateInterceptor / UserContextHolder / LoginUser / WebMvcConfig | src/main/java/.../common/web/… | 登录态解析与 ThreadLocal 上下文 |
| GlobalExceptionHandler / BizException / ErrorCode / CommonErrorCodeEnum / ApiResponse / CommonConstants | src/main/java/.../common/… | 统一出参与错误码契约 |
| TodoErrorCodeEnum / TodoItemConsts | src/main/java/.../todo/constant/… | 模块错误码与长度常量 |
| TodoServiceImplTest / TodoItemControllerTest | src/test/java/... | 15 个契约用例 |

---

## 2. 问题计数

| P0 | P1 | P2 |
|----|----|-----|
| 0 | 2 | 6 |

> 脚本预扫 3 条 P0（2×G16.2、1×S1.1）经人工逐条复核均为**误报**，已在 checklist §4.0/§4.2/§4.3 记录复核依据，不计入 P0。

---

## 3. Step 2 — 功能（REQ）

> 11 个 REQ 全部取自系分 `design.md`（4.1 W01、4.3 S01、5.1.1/5.1.2、5.1.3.1 R01–R06、6.4.2、6.4.3.2、7.2/7.3），全部满足，无功能性 P0。

| Scenario | 结果 | Spec证据 | 代码证据 | 说明 |
|----------|------|----------|----------|------|
| POST /api/todo/items 创建并返回 data.id | ✅ | 系分 4.1 W01、5.1.2 出参 | TodoItemController:38-42；TodoServiceImpl:45-84；TodoItemControllerTest:58-71 | — |
| R01 name trim 后非空 ≤64（TODO_001/002） | ✅ | 系分 5.1.3.1 R01 | Controller:49-55；Test:89-116 | — |
| R02 description trim ≤512（TODO_003） | ✅ | 系分 R02/异常场景表 | Controller:56-59；Test:119-130 | — |
| R03/R04 归属仅登录态注入；缺失 TODO_004 | ✅ | 系分 R03/R04、6.4.2.1 | Service:51-59；Interceptor/UserContextHolder；Test:147-155 | 落地方式备注：系分为"网关/拦截器拦截"，实现为"拦截器解析 + Service 强制校验"，行为等价 |
| R05 仅去首尾空白、内部保留、空描述存 '' | ✅ | 系分 R05、5.1.1.1 | Service:60-61 `trimToEmpty`；Test:102-130 | — |
| R06 允许同名重复创建 | ✅ | 系分 R06、A05 | todo_item.sql 无唯一约束；Test:133-144 | — |
| 出参 `{code,msg,data}`、错误码 TODO_001~004/999 | ✅ | 系分 5.1 全局约定、5.1.2 | ApiResponse、TodoErrorCodeEnum:16-41；MockMvc jsonPath 断言 | TODO_005/COMMON_400/500 为系分外补充 → P2-3 |
| 表结构 todo_item 与系分 5.1.1.1 一致 | ✅ | 系分 5.1.1.1 | todo_item.sql:5-15 逐列比对 | — |
| 应急开关：关闭返回"功能未开放" | ✅ | 系分 7.2/7.3 | Service:47-49 → TODO_005；application.yml:28-30 | 热生效缺口 → P2-1 |
| 日志不落全量内容（仅 ID+长度） | ✅ | 系分 6.4.3.2 | Service:69-82 | — |
| `/api/**` 登录态全拦截无白名单 | ✅ | 系分 6.4.2.3 | WebMvcConfig:21-24 | — |

---

## 4. Step 3 — 可读性检查

| 结果 | 说明 |
|------|------|
| ✅ | A1–A7 全部通过：脚本 A1.3/A2.2/A3.4/A3.7/A4.1/A5.4/A6.3/A6.5 零命中；import 分组有序、覆写均有 `@Override`、public 成员 Javadoc 齐全、常量 UPPER_SNAKE、无空 catch。唯一观察项：测试文件静态 import 组位于非静态组之后（A2.3 未强制组序，不计违规） |

---

## 5. Step 4 — 可靠性检查

**自动化预扫**（`scan-all-rules.sh src pom.xml`，52/222 条）：4 命中 → 3 误报（LoginStateInterceptor:53 与 TodoServiceImpl:73 的 G16.2 均有兜底/日志+抛出；pom.xml:36 的 S1.1 为 Maven 属性 `${mybatis-spring-boot.version}`）、1 确认（M016）。完整输出见 checklist §4.0。

| 域 | 参考 | 结果 | 等级 | 说明 |
|----|------|------|------|------|
| 可靠性 | G1–G17 | ⚠️ | P1/P2 | P1-2：G16.1 监控埋点未落地；P2-1：G17.1 开关非热生效；P2-2：G11.3 入参防御；P2-5：G16.2 行内注释。其余 ✅/N/A：幂等缺失为系分 5.1.3.1 既定决策（G2.1 ✅）；DB 超时已配置（G9.2 ✅）；ThreadLocal 已 remove（G8.5 ✅）；无空 catch（G16.4 ✅） |
| 安全 | S1–S10 | ⚠️ | P2 | P2-4：S8.3 自增 ID 可预测（系分既定，本期无按 ID 读改接口，不升 P1）。其余通过：SQL 全 `#{}`（S1.1 ✅）、口令走环境变量（S9.1 ✅）、日志脱敏（S9.2 ✅）、POST 写操作（S8.2 ✅） |
| Bug 模式 | B/M/I（118 条） | ❌→⚠️ | P1 | M016 命中 1 条（P1-1）；脚本 B/M/I 其余 32 条规则零命中，LLM 补扫 86 条未覆盖规则全部 N/A/✅；Mockito/JUnit5 用法正确（B055/B079/M026 ✅） |

---

## 6. Step 5 — 自定义扩展检查

| 域 | 参考 | 结果 | 等级 | 说明 |
|----|------|------|------|------|
| 自定义扩展 | customized-checklist.md U* | N/A(未启用自定义规则) | — | U1.1 为示例项：Controller 采用手工校验而非 `@Valid`，与系分"Ctrl 层完成 R01/R02"一致，仅风格参考 |

---

## 7. 结论

- **合并建议**：**修复后合并**（无 P0；2 项 P1 建议合并前修复，改动均为小改动）。
- **P0**：无。
- **P1**：
  1. **P1-1（M016/G14.3）** `src/main/java/com/dtazziboot/base/todo/service/impl/TodoServiceImpl.java:62` — `LocalDateTime.now()` 依赖 JVM 默认时区，与 JDBC 固定 `serverTimezone=Asia/Shanghai`（application.yml:9）不一致；容器 JVM 为 UTC（常见默认）时 gmt_create/gmt_modified 偏移 8 小时。建议显式 `LocalDateTime.now(TodoItemConsts.SYSTEM_ZONE)`（ZoneId 常量与 JDBC URL 同源维护）。
  2. **P1-2（G16.1）** `pom.xml:25-63` — 系分 6.5/7.1 要求接口 QPS、RT P99、错误码分布、DB 写入耗时与连接池水位监控，当前仅日志、未引入 actuator/micrometer，应用侧指标埋点未落地。
- **P2**：P2-1 应急开关非"秒级"热生效；P2-2 Service 入参无 null 防御；P2-3 COMMON_400/500 错误码格式待规范确认；P2-4 自增 ID 可预测；P2-5 拦截器 catch 建议补行内注释；P2-6 L2 动态验证未运行。
- **一句话**：功能与系分全量对齐、无阻塞缺陷，代码风格与安全基线扎实；主要风险集中在时区一致性与可观测性埋点两处 P1，均为小改动，修复后可合并。

---

## 7.1 问题片段（必填）

- **P1** `M016/G14.3` `src/main/java/com/dtazziboot/base/todo/service/impl/TodoServiceImpl.java:60-64` — 时间取 JVM 默认时区，与 DB 会话时区（Asia/Shanghai）可能不一致。

```java
L60|        todoItem.setName(StringUtils.trimToEmpty(request.getName()));
L61|        todoItem.setDescription(StringUtils.trimToEmpty(request.getDescription()));
L62|        LocalDateTime now = LocalDateTime.now();   // 问题：未显式指定时区
L63|        todoItem.setGmtCreate(now);
L64|        todoItem.setGmtModified(now);
```

- **P1** `G16.1` `pom.xml:25-63` — 依赖仅 web/mybatis/mysql/lang3/lombok/test，无监控埋点能力（问题为"缺失类"，无直接 Java 片段，N/A(非 Java)）。

```xml
L25|    <dependencies>
L26|        <!-- Web（含 Jackson，承载 oneapi REST 出入参） -->
L27|        <dependency>
L28|            <groupId>org.springframework.boot</groupId>
L29|            <artifactId>spring-boot-starter-web</artifactId>
L30|        </dependency>
L31|
L32|        <!-- 数据访问：MyBatis + MySQL -->   <!-- 问题：无 spring-boot-starter-actuator / micrometer-registry-* -->
```

- **P2** `G17.1` `src/main/java/com/dtazziboot/base/todo/service/impl/TodoServiceImpl.java:39-43` — 开关为启动期一次性绑定，改配置需重启。

```java
L39|    public TodoServiceImpl(TodoItemMapper todoItemMapper,
L40|            @Value("${todo.create.enabled:true}") boolean createEnabled) {
L41|        this.todoItemMapper = todoItemMapper;
L42|        this.createEnabled = createEnabled;
L43|    }
```

- **P2** `G11.3` `src/main/java/com/dtazziboot/base/todo/service/impl/TodoServiceImpl.java:46-53` — 入参未判空（当前调用链安全，建议兜底）。

```java
L46|    public TodoCreateResult createTodo(TodoCreateRequest request) {
L47|        if (!createEnabled) {
L48|            throw new BizException(TodoErrorCodeEnum.CREATE_DISABLED);
L49|        }
L50|        // R03/R04：归属仅从登录态注入，不信任前端传入
L51|        LoginUser loginUser = UserContextHolder.getUser();
```

- **P2** `G16.2(误报复核)` `src/main/java/com/dtazziboot/base/common/web/LoginStateInterceptor.java:51-56` — 静默兜底已有 Javadoc（:45）说明，建议下沉行内注释。

```java
L51|        try {
L52|            return Long.valueOf(raw.trim());
L53|        } catch (NumberFormatException e) {
L54|            return null;   // 建议：行内注明"非法头值视为未注入，业务层 TODO_004 兜底"
L55|        }
L56|    }
```

- **P2** `P2-3(错误码规范)` `src/main/java/com/dtazziboot/base/common/exception/CommonErrorCodeEnum.java:14-19` — COMMON_400/500 偏离 `{MODULE}_{SEQ}` 格式，impl.md §5 已标注待评审。

```java
L14|    PARAM_INVALID("COMMON_400", "请求参数错误"),
L15|
L16|    /**
L17|     * 系统内部错误（未归类异常兜底）
L18|     */
L19|    SYSTEM_ERROR("COMMON_500", "系统内部错误，请稍后重试");
```

- **P2** `S8.3` `src/main/resources/db/todo_item.sql:5-8` — 自增主键可预测（系分既定决策，N/A(非 Java)）。

```sql
L5| CREATE TABLE `todo_item` (
L6|     `id`           BIGINT       NOT NULL AUTO_INCREMENT COMMENT '系统自增主键',
L7|     `tenant_id`    BIGINT       NOT NULL COMMENT '租户ID，租户隔离，取自登录态',
L8|     `creator_id`   BIGINT       NOT NULL COMMENT '创建人ID（底座登录账号），取自登录态',
```

- **P2** `P2-6(L2 未运行)` `src/test/java/com/dtazziboot/base/todo/api/controller/TodoItemControllerTest.java:63-69` — `data.id` 以 Long 断言，依赖 Spring JsonPath 数值类型转换（Long vs Integer），需 `mvn test` 实测确认。

```java
L63|        mockMvc.perform(post(CREATE_URI)
L64|                        .contentType(MediaType.APPLICATION_JSON)
L65|                        .content("{\"name\":\"整理周会纪要\",\"description\":\"周五 18:00 前完成\"}"))
L66|                .andExpect(status().isOk())
L67|                .andExpect(jsonPath("$.code").value("OK"))
L68|                .andExpect(jsonPath("$.msg").value("SUCCESS"))
L69|                .andExpect(jsonPath("$.data.id").value(CREATED_ID));
```

---

## 8. 修复任务列表

### P0

- 无待修复项。

### P1

- [ ] **P1** `src/main/java/com/dtazziboot/base/todo/service/impl/TodoServiceImpl.java:62`（M016/G14.3）— 将 `LocalDateTime.now()` 改为显式时区（新增与 JDBC `serverTimezone` 同源的 `ZoneId` 常量，如 `Asia/Shanghai`），并同步同步测试断言。
- [ ] **P1** `pom.xml`（G16.1）— 引入 `spring-boot-starter-actuator`（必要时加 micrometer registry），暴露接口 QPS/RT/错误码与 hikari 连接池指标，对齐系分 6.5/7.1。

### P2（可选）

- [ ] **P2** `TodoServiceImpl.java:40`（G17.1）— 应急开关接入配置中心/`@RefreshScope` 或在运维预案中明确"改配置需重启"，满足系分 7.3 秒级生效。
- [ ] **P2** `TodoServiceImpl.java:46`（G11.3）— Service 入口对 `request == null` 兜底抛 TODO_001/参数异常。
- [ ] **P2** `CommonErrorCodeEnum.java:14-19`（P2-3）— 与底座错误码规范 owner 确认 COMMON_400/COMMON_500 格式后定稿。
- [ ] **P2** `todo_item.sql:6`（S8.3）— 后续查询/详情功能设计时评估记录 ID 不可预测性（UUID/加密）。
- [ ] **P2** `LoginStateInterceptor.java:53`（G16.2）— catch 内补一行注释说明"非法头值视为未注入"。
- [ ] **P2** `impl.md §4`（P2-6）— 在 JDK17+Maven 环境执行 `mvn compile` 与 `mvn test -Dtest=TodoServiceImplTest,TodoItemControllerTest`，验证编译与 jsonPath 数值断言。
