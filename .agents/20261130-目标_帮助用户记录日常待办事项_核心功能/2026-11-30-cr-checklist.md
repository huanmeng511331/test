# Code Review Checklist

> **Change** `todo-item-create` · **分支/Commit** `task/DEV-d885ee0d-…` / `049a02b` · **日期** `2026-11-30`
>
> **AI**：唯一进度源；状态仅用 `⬜` `✅` `❌` `⚠️` `N/A`。
> **完成标准**：所有核销项必须从 `⬜` 变为其他状态；`N/A` 需写原因。
>
> **执行顺序（强制）**：已在目标仓库对变更路径执行 `references/script/scan-all-rules.sh`，输出贴入 Step 3 / Step 4 备注，再由 LLM 完成 Step 2–5 中脚本未覆盖项及复核。
>
> **表格形式说明**：Step 1 队列的 `G1–G17 / S1–S10` 逐列矩阵在本 change（32 个 Java 文件 × 27 列，绝大多数单元为 N/A）改用「Step4 结论」列给出每个文件的命中 ID，并在 §4.1–§4.3 以 **ID 为行**逐条核销并注明涉及文件；信息量等价，无 `⬜` 遗留。

---

## 预扫输出（`scan-all-rules.sh src/main/java src/test/java`）

```text
=== Step 4 Rule Scan (B/M/I + A/S/G) ===
Targets: src/main/java src/test/java
Engine:  ripgrep

[P0] G16.2 — CatchWithoutLogging: src/main/java/com/antdigital/todo/todo/service/impl/TodoItemServiceImpl.java:67
[P0] G16.2 — CatchWithoutLogging: src/main/java/com/antdigital/todo/todo/service/impl/TodoItemServiceImpl.java:95
[P0] G16.2 — CatchWithoutLogging: src/main/java/com/antdigital/todo/todo/support/TodoCreateMetrics.java:43
[P2] A3.4 — LineWidthExceeded: src/test/java/com/antdigital/todo/todo/service/impl/TodoItemServiceImplTest.java:213
[P2] A3.4 — LineWidthExceeded: src/test/java/com/antdigital/todo/todo/service/impl/TodoItemServiceImplTest.java:229

=== Summary: 5 findings (P0=3, P1=0, P2=2) | 52/222 rules scanned ===
```

**人工复核结论（脚本误报判定）**：

- `TodoItemServiceImpl.java:67`、`:95`：`catch (RuntimeException ex)` 与 `catch (DuplicateKeyException ex)` 均**有**日志（`:68` 埋点后 `throw ex`、`:96-97` `LOGGER.warn`），判定为**误报**，→ `✅`。
- `TodoCreateMetrics.java:43`：`catch (Throwable)` 内 `LOGGER.warn(..., throwable)` 有日志，脚本「无日志」判定误报；但「catch Throwable」本身成立，按 P2 记录（见 §4.2 G8.1）。
- `A3.4` 两处行宽超标成立 → `❌` P2。

---

## Step 1 — 执行队列（产物 A）

变更范围：`git diff --stat HEAD~1 HEAD` = 41 个文件、`+3045 / -0`，其中 `.java` **32** 个（主代码 27 + 测试 5），其余为文档/配置/SQL/XML（标 `跳过`）。

| # | 文件（仓库相对路径） | 归属原因 | Step2 | Step3 | Step4 结论（命中 ID） | 总状态 |
|---|----------------------|----------|-------|-------|------------------------|--------|
| 1 | `src/main/java/com/antdigital/todo/TodoApplication.java` | 启动类（工程骨架） | N/A(无业务) | ✅ | 无 SQL/并发/外部调用，G/S N/A | ✅ 已审 |
| 2 | `src/main/java/com/antdigital/todo/common/api/ApiResult.java` | F04 统一出参 | ✅ | ✅ | G10.1 ✅ | ✅ 已审 |
| 3 | `src/main/java/com/antdigital/todo/common/config/ClockConfig.java` | F04 时间格式/时区 | ✅ | ✅ | G14.4 ✅ | ✅ 已审 |
| 4 | `src/main/java/com/antdigital/todo/common/config/WebMvcConfig.java` | R06 登录态拦截范围 | ✅ | ✅ | S8.1 ⚠️（P1-1 关联） | ⚠️ 已审有问题 |
| 5 | `src/main/java/com/antdigital/todo/common/constant/TodoConstants.java` | F02 常量定义 | ✅ | ✅ | A4.4 ✅ | ✅ 已审 |
| 6 | `src/main/java/com/antdigital/todo/common/constant/WebConstants.java` | R06 请求头常量 | ✅ | ✅ | ✅ | ✅ 已审 |
| 7 | `src/main/java/com/antdigital/todo/common/context/InvokerContext.java` | R06 调用者上下文 | ✅ | ✅ | G11.3 ✅ | ✅ 已审 |
| 8 | `src/main/java/com/antdigital/todo/common/context/InvokerContextHolder.java` | R06 ThreadLocal 持有 | ✅ | ✅ | G8.5 ✅ / M027 ✅ | ✅ 已审 |
| 9 | `src/main/java/com/antdigital/todo/common/exception/BizException.java` | 错误码载体 | ✅ | ✅ | ✅ | ✅ 已审 |
| 10 | `src/main/java/com/antdigital/todo/common/exception/GlobalExceptionHandler.java` | 异常→错误码映射 | ✅ | ✅ | G16.2 ⚠️(P1-3)、G16.3 ✅、P2-4 | ⚠️ 已审有问题 |
| 11 | `src/main/java/com/antdigital/todo/common/exception/TodoErrorEnum.java` | 错误码表 | ✅ | ✅ | P2-5（FEATURE_CLOSED 403） | ⚠️ 已审有问题 |
| 12 | `src/main/java/com/antdigital/todo/common/util/TextUtil.java` | R03/R07 清洗 | ✅ | ✅ | G11.3 ✅ | ✅ 已审 |
| 13 | `src/main/java/com/antdigital/todo/common/web/LoginInterceptor.java` | R06 身份注入 | ✅ | ✅ | S8.1 ⚠️(P1-1)、G8.5 ✅ | ⚠️ 已审有问题 |
| 14 | `src/main/java/com/antdigital/todo/todo/config/TodoCreateProperties.java` | R08/R09 配置 | ✅ | ✅ | P2-7、P1-5 关联 | ⚠️ 已审有问题 |
| 15 | `src/main/java/com/antdigital/todo/todo/controller/HealthController.java` | 部署健康检查 | N/A(无业务) | ✅ | ✅ | ✅ 已审 |
| 16 | `src/main/java/com/antdigital/todo/todo/controller/TodoItemController.java` | F01/W01 入口 | ✅ | ✅ | S8.1 ⚠️(P1-1) | ⚠️ 已审有问题 |
| 17 | `src/main/java/com/antdigital/todo/todo/dao/mapper/TodoItemMapper.java` | S02/S03 数据访问 | ✅ | ✅ | ✅ | ✅ 已审 |
| 18 | `src/main/java/com/antdigital/todo/todo/model/dto/CreateTodoItemCmd.java` | F02 入参 | ✅ | ✅ | P2-8（trim 顺序） | ⚠️ 已审有问题 |
| 19 | `src/main/java/com/antdigital/todo/todo/model/entity/TodoItemDO.java` | 表映射 | ✅ | ✅ | ✅（toString 不含描述） | ✅ 已审 |
| 20 | `src/main/java/com/antdigital/todo/todo/model/vo/TodoItemVO.java` | F04 出参 | ✅ | ✅ | ✅ | ✅ 已审 |
| 21 | `src/main/java/com/antdigital/todo/todo/repository/TodoItemRepository.java` | S02/S03 接口 | ✅ | ✅ | ✅ | ✅ 已审 |
| 22 | `src/main/java/com/antdigital/todo/todo/repository/impl/TodoItemRepositoryImpl.java` | 数据访问实现 | ✅ | ✅ | ✅ | ✅ 已审 |
| 23 | `src/main/java/com/antdigital/todo/todo/service/TodoItemService.java` | S01 接口 | ✅ | ✅ | ✅ | ✅ 已审 |
| 24 | `src/main/java/com/antdigital/todo/todo/service/impl/TodoItemServiceImpl.java` | F01–F05 主逻辑 | ✅ | ✅ | G1.1 ✅、G2.1 ✅、G11.3 ✅、P2-1 | ⚠️ 已审有问题 |
| 25 | `src/main/java/com/antdigital/todo/todo/support/FixedWindowCounter.java` | R08 计数器 | ✅ | ✅ | P2-7 关联（limit<=0 放行） | ⚠️ 已审有问题 |
| 26 | `src/main/java/com/antdigital/todo/todo/support/TodoCreateMetrics.java` | F05 埋点 | ⚠️ | ✅ | G16.1 ⚠️(P1-4)、G8.1 P2-2 | ⚠️ 已审有问题 |
| 27 | `src/main/java/com/antdigital/todo/todo/support/TodoCreateRateLimiter.java` | R08 限流 | ⚠️ | ✅ | R08 ⚠️(P1-2) | ⚠️ 已审有问题 |
| 28 | `src/test/java/com/antdigital/todo/common/util/TextUtilTest.java` | R03/R07 单测 | ✅ | ✅ | B080 ✅ | ✅ 已审 |
| 29 | `src/test/java/com/antdigital/todo/todo/TodoItemCreateIntegrationTest.java` | R05 集成测试 | ✅ | ✅ | I010 ✅ | ✅ 已审 |
| 30 | `src/test/java/com/antdigital/todo/todo/controller/TodoItemControllerTest.java` | W01 契约单测 | ✅ | ✅ | B055 ✅ | ✅ 已审 |
| 31 | `src/test/java/com/antdigital/todo/todo/service/impl/TodoItemServiceImplTest.java` | F01–F04 单测 | ✅ | ❌ | A3.4 ❌(P2-6) | ⚠️ 已审有问题 |
| 32 | `src/test/java/com/antdigital/todo/todo/support/TodoCreateRateLimiterTest.java` | R08 单测 | ✅ | ✅ | B080 ✅ | ✅ 已审 |
| — | `pom.xml` | 构建依赖 | 跳过 | 跳过 | 跳过(非 Java) | 跳过 |
| — | `src/main/resources/application.yml` | R08/R09 配置 | 跳过 | 跳过 | 跳过(非 Java，P2-3/P1-5 证据) | 跳过 |
| — | `src/main/resources/db/todo_item.sql` | 表结构 | 跳过 | 跳过 | 跳过(非 Java，P2-1 证据) | 跳过 |
| — | `src/main/resources/mapper/TodoItemMapper.xml` | SQL 映射 | 跳过 | 跳过 | 跳过(非 Java，P2-1 证据) | 跳过 |
| — | `src/test/resources/application-test.yml` | 测试配置 | 跳过 | 跳过 | 跳过(非 Java) | 跳过 |
| — | `src/test/resources/db/schema-h2.sql` | 测试表结构 | 跳过 | 跳过 | 跳过(非 Java) | 跳过 |
| — | `.agents/**`、`docs/**` | 文档产物 | 跳过 | 跳过 | 跳过(非 Java) | 跳过 |

**守卫**：变更含 `.java` → 继续执行。**预扫**：已完成，见文首。

---

## Step 2 — 功能（产物 B）

> 仅从 `design.md` 提取 REQ，勿臆造；证据列给出 `design.md` 行号与代码 `path:line`。

| REQ | Scenario | Spec证据（原文/章节） | 关联文件 | 状态 | 代码证据（文件/测试/接口） |
|-----|----------|----------------------|----------|------|----------------------------|
| REQ-1 (F01) | Given 登录用户提交合法 itemName/description/requestId，When POST /api/todo/item/create，Then 落库并返回 itemId | design.md:27「新增待办事项：录入事项名称（必填）与事项描述（选填），提交后落库并返回事项标识」；design.md:51 F01 | `TodoItemController.java`、`TodoItemServiceImpl.java` | ✅ | `TodoItemController.java:42-47`、`TodoItemServiceImpl.java:63-109`；`TodoItemCreateIntegrationTest.java:60-79` |
| REQ-2 (F02/R01–R04,R07) | Given 名称为空/超 128、描述超 1024、requestId 非法或全占位，When 创建，Then 返回 TODO_001；控制字符/零宽字符被静默过滤 | design.md:403-409 R01–R04、R07；design.md:489 | `CreateTodoItemCmd.java`、`TextUtil.java`、`TodoItemServiceImpl.java` | ⚠️ | `TodoItemServiceImpl.java:138-162`、`TextUtil.java:35-65`；`TextUtilTest.java`、`TodoItemServiceImplTest.java:244-309`；⚠️ 带首尾空白的 requestId 在 Bean Validation 阶段即被拒（P2-8） |
| REQ-3 (F03/R05) | Given 同一 tenant+requestId 重复提交，When 内容一致，Then 返回首次记录；内容不一致则 TODO_002；并发同键由唯一键兜底回查 | design.md:407 R05；design.md:422、434；design.md:53 F03 | `TodoItemServiceImpl.java`、`TodoItemMapper.xml`、`todo_item.sql` | ✅ | `TodoItemServiceImpl.java:83-100,121-136`、`TodoItemMapper.xml:21-29`、`todo_item.sql:17`；`TodoItemCreateIntegrationTest.java:81-105` |
| REQ-4 (F04) | Given 创建成功，When 返回，Then data 含 itemId(字符串)/itemName/description/creator/gmtCreate(yyyy-MM-dd HH:mm:ss) | design.md:307-317、design.md:240-241 | `TodoItemVO.java`、`ApiResult.java`、`TodoItemServiceImpl.java` | ✅ | `TodoItemServiceImpl.java:192-202`、`TodoItemVO.java:10-69`；`TodoItemControllerTest.java:90-100` |
| REQ-5 (F05/R10) | Given 任意创建请求，When 返回前，Then 上报结果码/耗时/幂等命中；日志含 traceId、tenantId、creator、itemId 且不含描述原文 | design.md:412 R10；design.md:533 | `TodoCreateMetrics.java`、`TodoItemServiceImpl.java` | ⚠️ | 部分满足：`TodoCreateMetrics.java:35-46`、`TodoItemServiceImpl.java:102-107`（无 traceId，指标未接入监控 → P1-3/P1-4） |
| REQ-6 (R06) | Given 请求进入，When 解析身份，Then tenantId/creator 只取登录态、忽略入参，缺失返回 UNAUTHORIZED | design.md:408 R06；design.md:62 A02；design.md:305 | `LoginInterceptor.java`、`InvokerContextHolder.java`、`CreateTodoItemCmd.java` | ⚠️ | Body 中同名入参被忽略 ✅；身份来自 `X-Tenant-Id`/`X-User-Id` 请求头且无校验 → S8.1 P1-1；`TodoItemControllerTest.java:117-127` 覆盖缺头 401 |
| REQ-7 (R08) | Given 单用户 >20 QPS 或集群 >200 QPS，When 创建，Then TODO_003 + 429 + Retry-After:1 | design.md:410 R08；design.md:490；design.md:425 | `TodoCreateRateLimiter.java`、`FixedWindowCounter.java`、`application.yml` | ⚠️ | 单用户限流 ✅（`TodoCreateRateLimiter.java:70-80`）；集群上限按实例计数、固定窗口非令牌桶 → P1-2 |
| REQ-8 (R09) | Given `todo.create.enabled=false` 或租户尾号不在灰度名单，When 创建，Then TODO_004 | design.md:411 R09；design.md:558 | `TodoCreateProperties.java`、`TodoItemServiceImpl.java` | ✅ | `TodoItemServiceImpl.java:164-176`；`TodoItemServiceImplTest.java:313-358` |
| REQ-9 (异常场景) | Given 缺登录态/参数非法/幂等冲突/限流/系统异常，When 请求，Then 分别 401/400/409/429/500 且结构为 {result,msg,data} | design.md:414-427 | `GlobalExceptionHandler.java`、`LoginInterceptor.java` | ✅ | `GlobalExceptionHandler.java:30-72`；`TodoItemControllerTest.java:104-177` |
| REQ-10 (兼容/数据) | Given 新增表与新增接口，When 发布，Then 向前兼容、表含 tenant_id 隔离索引 | design.md:41、design.md:206、design.md:262-266 | `todo_item.sql` | ✅ | `todo_item.sql:16-18`（pk_/uk_/idx_ 命名与最左前缀一致） |

---

## Step 3 — 可读性检查（产物 C）

> 预扫命中：`A3.4` ×2（已复核成立）。

| ID | 检查项 | 状态 | 备注（命中写 `path:line`） |
|----|--------|------|----------------------------|
| A1 | 源文件格式 | ✅ | 文件名=顶层类名；UTF-8；抽查 32 个 `.java` 无 Tab 缩进 |
| A2 | 源文件结构/import 顺序 | ❌ | 无 `import *` ✅；`A2.4` 违反：非静态 import 未按 ASCII 字典序（`java.*` 排在 `org.*` 之后），示例 `TodoItemServiceImpl.java:15-24`，全仓同风格 → P2-9 |
| A3 | 代码样式 | ❌ | K&R/4 空格/成员空行 ✅；`A3.4` 行宽 >120：`TodoItemServiceImplTest.java:213`、`:229` → P2-6 |
| A4 | 命名规范 | ✅ | 包全小写、类 UpperCamelCase、常量 UPPER_SNAKE、测试类 `*Test` 均符合（`TodoConstants.java:11-50`） |
| A5 | 编码实践 | ✅ | 实现方法均带 `@Override`；无空 catch（`TodoCreateMetrics.java:43-45` 有日志）；无 `finalize` |
| A6 | 特定元素样式 | ✅ | 无数组 C 风格；无 switch；`long` 字面量用 `L`（`FixedWindowCounter.java:16`、`TodoCreateRateLimiter.java:32`） |
| A7 | Javadoc 规范 | ✅ | public 类/服务方法均有 Javadoc；getter/setter 属 A7.3 简易访问器豁免 |

---

## Step 4 — 可靠性检查（产物 D）

### 4.1 Bug 模式（`bug-pattern-checklist.md`）

| ID | 状态 | 备注（命中写 `path:line`） |
|----|------|--------------------------|
| B001 | N/A | 无字面量 `parse/of` 调用 |
| B002 | N/A | 无数组内容比较 |
| B003 | N/A | 无 `Arrays.fill` |
| B004 | N/A | 无数组 `toString` |
| B005 | N/A | 无 `Arrays.asList` |
| B006 | N/A | 使用 AssertJ，无 `assertEquals` 参数顺序问题 |
| B007 | ✅ | 测试未捕获 `Throwable`/`Error`（`TodoItemServiceImplTest.java` 使用 `catchThrowableOfType`） |
| B008 | N/A | 未使用 `Executors` |
| B009 | N/A | 无移位运算 |
| B010 | N/A | 无 `BigDecimal` |
| B011 | ✅ | 包装类型比较均用 `equals`/AssertJ（`TodoItemServiceImpl.java:133`） |
| B012 | N/A | 无 `Calendar` |
| B013 | N/A | 无 `Calendar.HOUR` |
| B014 | ✅ | 集合查询键类型一致（`Map<String, FixedWindowCounter>`，`TodoCreateRateLimiter.java:34`） |
| B015 | N/A | 无 `Collection.toArray` |
| B016 | N/A | 无自定义 `Comparable` |
| B017 | ✅ | 无 `this == null` |
| B018 | ✅ | 三目分支均为引用类型（`TodoCreateMetrics.java:56`） |
| B019 | N/A | 无 Money API |
| B020 | ✅ | 常量乘法首操作数带 `L`（`TodoCreateRateLimiter.java:32`） |
| B021 | N/A | 无 Jedis |
| B022 | ✅ | 时间格式化用 `DateTimeFormatter` 静态常量（`TodoItemServiceImpl.java:42`） |
| B023 | ✅ | 无「创建异常未抛」 |
| B024 | N/A | 无 `Thread` 创建 |
| B025 | ✅ | 无双括号初始化 |
| B026 | ✅ | 判空均用 `== null` |
| B027 | N/A | 无自定义 `equals` |
| B028 | N/A | 未使用 `commons DateUtil` |
| B029 | ✅ | 逐字段核对 `TodoItemDO`/`TodoItemVO`/`CreateTodoItemCmd` setter 无错位 |
| B030 | N/A | 无浮点比较 |
| B031 | ✅ | 无 `String.format` |
| B032 | N/A | 无注解实例 `getClass` |
| B033 | N/A | 无 `Unsafe` |
| B034 | N/A | 无 `Hashtable` |
| B035 | ✅ | 无同对象二元自运算 |
| B036 | N/A | 无 `IdentityHashMap` |
| B037 | N/A | 无可变参数 |
| B038 | ✅ | 无递归调用 |
| B039 | N/A | 无 `indexOf` |
| B040 | N/A | 无 `Class.isInstance` |
| B041 | N/A | 连接由 MyBatis/Hikari 管理，无手工 JDBC |
| B042 | N/A | 全部 JUnit 5 |
| B043 | N/A | 无内部测试类 |
| B044 | ✅ | 未混用 JUnit3/4 |
| B045 | ✅ | 无 `synchronized` |
| B046 | ✅ | `TextUtil.java:40` 循环索引自增，条件可终止 |
| B047 | N/A | 无精度敏感 `compare` |
| B048 | N/A | 无 `Math.round` |
| B049 | ✅ | 模式 `yyyy-MM-dd HH:mm:ss`（`TodoItemServiceImpl.java:42`） |
| B050 | ✅ | 24 小时制 `HH` 未配 `a` |
| B051 | N/A | 无 `Boolean.getBoolean` |
| B052 | ✅ | 未使用 `YYYY` |
| B053 | ✅ | 期望抛异常处使用 `catchThrowableOfType` 并断言，无需 `fail()` |
| B054 | N/A | 无 `EqualsTester` |
| B055 | ✅ | `when().thenReturn/thenThrow`、`doThrow().when(mock)`、`verify(mock).x` 用法正确（`TodoItemControllerTest.java:86-101,148-149`） |
| B056 | N/A | 无 `Arrays.asList` 后修改 |
| B057 | ✅ | 增强 for 内未修改集合（`TextUtil.java:40` 为索引循环） |
| B058 | N/A | 无集合自传参 |
| B059 | N/A | 无 `Collections.nCopies` |
| B060 | ✅ | 三目无自动拆箱（`TodoCreateMetrics.java:56` 返回 `LongAdder` 引用） |
| B061 | N/A | 无 `sun.misc` |
| B062 | N/A | 无 ClassLoader 强转 |
| B063 | N/A | 无 `javax.xml.bind` |
| B064 | N/A | 未使用 `Optional` |
| B065 | ✅ | 无 POJO 自赋值 |
| B066 | N/A | 无 `Math.random` |
| B067 | N/A | 无 `Random` |
| B068 | ✅ | 构造器赋值均带 `this.`（`TodoItemServiceImpl.java:56-59`） |
| B069 | N/A | 无 `compareTo` |
| B070 | N/A | 无 `equals` 自比 |
| B071 | ✅ | 无 `size() >= 0` |
| B072 | N/A | 无 `Stream` 打印 |
| B073 | ✅ | `new StringBuilder(text.length())`（`TextUtil.java:39`） |
| B074 | ✅ | `substring(tenantId.length() - 1)`（`TodoItemServiceImpl.java:172`） |
| B075 | ✅ | `for (int index = 0; index < text.length(); index++)` 方向一致（`TextUtil.java:40`） |
| B076 | N/A | 无 `@Transactional` |
| B077 | ✅ | 测试未捕获 `Throwable`/`Error` |
| B078 | ✅ | 无自我 `isEqualTo` |
| B079 | ✅ | `@Mock` 字段未赋值（`TodoItemServiceImplTest.java:69-73`） |
| B080 | ✅ | 45 个用例均含 assert/verify（抽查 5 个测试类） |
| B081 | N/A | 无「新建集合排序后丢弃」 |
| M001 | ✅ | 无连续同条件判断（`resolveResultCode`/`checkFeatureEnabled` 条件互不相同，`TodoItemServiceImpl.java:164-176,204-209`） |
| M002 | ✅ | `EX instanceof BizException` 为父→子判断，非恒真（`TodoItemServiceImpl.java:205`） |
| M003 | ✅ | 无 `new Long/Integer(...)` |
| M004 | ✅ | 无 `printStackTrace()`（全部走 SLF4J） |
| M005 | N/A | 无成员内部类；`WindowState` 为嵌套 record（隐式 static，`FixedWindowCounter.java:76`） |
| M006 | ✅ | 无编译期可判定的布尔表达式 |
| M007 | ✅ | 无空 catch（`TodoCreateMetrics.java:43-45` 有日志） |
| M008 | N/A | 未重写 `equals`，无 Hash 容器键 |
| M009 | N/A | 无跨类型 `equals` |
| M010 | N/A | 无位运算 |
| M011 | N/A | 无 `switch` |
| M012 | ✅ | 无 finally 中 return/throw |
| M013 | N/A | 无浮点强转 |
| M014 | N/A | 未对枚举实例调 `getClass` |
| M015 | N/A | 无继承体系字段隐藏 |
| M016 | ✅ | `Clock.system(ZoneId.of("Asia/Shanghai"))`（`ClockConfig.java:18-23`），无隐式系统时区 |
| M017 | ✅ | 用例均带 `@Test`/`@ParameterizedTest`（逐文件核对，无遗漏注解的 test 前缀方法） |
| M018 | N/A | 无显式 `lock()/unlock()` |
| M019 | N/A | 无枚举 `switch` |
| M020 | ✅ | 接口实现与 `preHandle/afterCompletion`/`toString` 均带 `@Override`（`TodoItemServiceImpl.java:62`、`LoginInterceptor.java:31,47`） |
| M021 | N/A | 无 `equals` 重载 |
| M022 | N/A | 未使用 `Optional` |
| M023 | ✅ | `TodoItemDO`/`TodoItemVO`/`CreateTodoItemCmd` 均重写 `toString` |
| M024 | N/A | 未使用 `Optional` |
| M025 | ✅ | final 工具类成员为 `public static final` 或 `private`（`TextUtil.java:11-23`） |
| M026 | ✅ | `@Mock` 字段均非 static（`TodoItemServiceImplTest.java:69-73`） |
| M027 | ✅ | `private static final ThreadLocal<InvokerContext>`（`InvokerContextHolder.java:13`） |
| I001 | ✅ | 断言错误码与提示语，非仅类型（`TodoItemServiceImplTest.java:271-272`、`TodoCreateRateLimiterTest.java:52-53`） |
| I002 | N/A | 无 `@DoNotMock` 类型 |
| I003 | N/A | 无 `@AutoValue` 类型 |
| I004 | ✅ | 业务代码用 `LocalDateTime`；仅集成测试以 `Timestamp` 读取 JDBC 列（`TodoItemCreateIntegrationTest.java:76-77`） |
| I005 | N/A | 无 JUnit3 |
| I006 | ✅ | 初始化方法为 `@BeforeEach`（`TodoItemServiceImplTest.java:79`） |
| I007 | ✅ | 清理方法为 `@AfterEach`（`TodoItemControllerTest.java:72`） |
| I008 | N/A | 无 `dataProvider` |
| I009 | ✅ | 统计到 45 个用例（仅统计用途） |
| I010 | ✅ | 需 Spring 容器的用例独立为 `TodoItemCreateIntegrationTest`（`@SpringBootTest`），未混入单测 |

### 4.2 可靠性（`reliability-checklist.md`）

| ID | 状态 | 备注 |
|----|------|------|
| G1.1 | ✅ | 并发写采用「先查 + 唯一键 + 冲突回查」（`TodoItemServiceImpl.java:83-100`、`todo_item.sql:17`），符合系分 5.1.3.1 并发控制 |
| G1.2 | ✅ | 冲突后回查并二次比对内容（`TodoItemServiceImpl.java:121-136`） |
| G1.3 | N/A | 无乐观锁重试 |
| G1.4 | N/A | 无多资源加锁 |
| G2.1 | ✅ | 幂等键 requestId + uk_todo_item_tenant_req |
| G2.2 | N/A | 无 MQ/定时任务重投 |
| G2.3 | ✅ | 幂等粒度 tenantId+requestId 与系分 R05 一致 |
| G3.1 | N/A | 单库单表 |
| G3.2 | ✅ | 无事务包裹外部 I/O |
| G4.1 | ✅ | 单表简单 SQL，无业务分支入 SQL（`TodoItemMapper.xml:21-37`） |
| G4.2 | ✅ | `tenant_id`/`request_id` 直接等值，无函数/隐式转换 |
| G4.3 | ✅ | 单条 `LIMIT 1` 查询，无大列表 |
| G5.1 | N/A | 本期无 MQ（design.md:205） |
| G6.1 | N/A | 本期无缓存（design.md:204） |
| G6.2 | N/A | 同上 |
| G7.1 | N/A | 无调度任务 |
| G7.2 | N/A | 同上 |
| G8.1 | ⚠️ | 异常均有日志，无静默吞异常；`TodoCreateMetrics.java:43` `catch (Throwable)` 范围过宽（P2-2） |
| G8.2 | ✅ | 仅依赖 DB，超时 `connectTimeout=1000&socketTimeout=3000`（`application.yml:13`） |
| G8.3 | ✅ | 无手工 IO/连接/锁资源 |
| G8.4 | N/A | 无自建线程池/定时任务 |
| G8.5 | ✅ | `InvokerContextHolder.clear()` 在 `afterCompletion` 调用（`LoginInterceptor.java:47-51`） |
| G8.6 | ✅ | 未使用 `Executors` 默认线程池 |
| G9.1 | ✅ | DB 异常 → TODO_500（`GlobalExceptionHandler.java:66-72`） |
| G9.2 | ✅ | JDBC 超时参数齐全（`application.yml:13`） |
| G9.3 | N/A | 无外部调用重试 |
| G10.1 | ⚠️ | 业务失败与系统异常错误码分离 ✅；但 405/415 等客户端错误被并入 TODO_500（P2-4） |
| G10.2 | ✅ | 新增接口，无契约变更（design.md:41） |
| G11.1 | ✅ | 45 个用例均含断言，无「只调不通」 |
| G11.2 | ✅ | 覆盖空/全角空白/最大长度/幂等并发/限流窗口（`TodoItemServiceImplTest.java`、`TodoCreateRateLimiterTest.java`） |
| G11.3 | ✅ | `@Valid` + `cleanText(null)→""` + 长度校验（`CreateTodoItemCmd.java:17-26`、`TextUtil.java:35-38`） |
| G11.4 | N/A | 无数值/金额运算 |
| G12.1 | N/A | 无资金场景 |
| G12.2 | ⚠️ | 有 `todo.create.enabled` 开关，但读本地配置、修改需重启，未达「秒级止血」（P1-5） |
| G13.1 | ✅ | 业务异常 WARN、系统异常 ERROR、成功 INFO（`GlobalExceptionHandler.java:33-37`） |
| G14.1 | N/A | 无金额 |
| G14.2 | ✅ | 所有 SQL 均带 `tenant_id`（`TodoItemMapper.xml:25`）；来源风险见 S8.1 |
| G14.3 | ✅ | `DATETIME` + `serverTimezone=Asia/Shanghai` + `Clock` 固定 Asia/Shanghai |
| G14.4 | ✅ | `Clock.system(ZoneId.of("Asia/Shanghai"))`（`ClockConfig.java:18-23`），格式化无隐式时区 |
| G15.1 | ✅ | 新增表，无删列/改类型 |
| G15.2 | N/A | 无旧接口下线 |
| G15.3 | ✅ | `enabled` + `gray-tenants` 提供灰度（`TodoCreateProperties.java:17-21`） |
| G16.1 | ⚠️ | 指标仅进程内 `LongAdder` + 日志，未暴露给监控系统，系分 6.5 告警无法落地（P1-4） |
| G16.2 | ⚠️ | 异常日志缺 traceId/tenantId/creator 上下文（P1-3） |
| G16.3 | ✅ | 级别使用正确 |
| G16.4 | ✅ | 无空 catch、无 `printStackTrace` |
| G17.1 | ⚠️ | 开关存在但需重启/重新发布生效（P1-5） |
| G17.2 | ✅ | DB 不可用快速失败返回 TODO_500，不重试放大流量 |
| G17.3 | ✅ | 新增表无数据变更；异常数据支持逻辑删除（design.md:561） |
| G18.1 | ✅ | 输入侧白名单/边界校验齐全（长度、字符集、全占位），无拼接 SQL（`TodoItemServiceImpl.java:138-162`） |
| G18.2 | ✅ | 系统异常对外统一文案，不返回堆栈/内部类名（`GlobalExceptionHandler.java:66-72`、`TodoErrorEnum.java:31`） |
| G18.3 | ✅ | 日志脱敏：不打印 `description`/`itemName` 原文，仅长度与标识（`TodoItemServiceImpl.java:104-107`、`TodoItemDO.java:108-118`） |

### 4.3 安全（`security-checklist.md`）

| ID | 状态 | 备注 |
|----|------|------|
| S1.1 | ✅ | Mapper 全部 `#{}`（`TodoItemMapper.xml:25-36`） |
| S1.2 | N/A | 无动态 order by/表名 |
| S1.3 | N/A | 无 like/in 查询 |
| S2.1 | ✅ | JSON 输出由 Jackson 转义；HTML 转义由展示层负责（design.md:523） |
| S2.2 | N/A | 无富文本 |
| S2.3 | N/A | 无模板引擎 |
| S3.1 | N/A | 无外部 URL 请求 |
| S3.2 | N/A | 无 302 跳转 |
| S3.3 | N/A | 同上 |
| S4.1 | ✅ | 无命令拼接 |
| S4.2 | N/A | 无文件操作 |
| S5.1 | N/A | 无 XML 解析 |
| S5.2 | N/A | 无 XPath |
| S6.1 | N/A | 无 Java 反序列化 |
| S6.2 | ✅ | Spring MVC JSON 绑定未启用多态类型（无 `@JsonTypeInfo`） |
| S6.3 | N/A | 无敏感字段 |
| S7.1 | N/A | 无文件上传 |
| S7.2 | N/A | 同上 |
| S7.3 | N/A | 同上 |
| S8.1 | ⚠️ | 鉴权仅校验请求头存在性，无签名/来源校验，租户与创建人可伪造（P1-1） |
| S8.2 | ✅ | 写操作仅 POST（`TodoItemController.java:42`） |
| S8.3 | ⚠️ | 主键为自增 bigint，可预测；本期无读接口，风险暂不外露（设计已确认采用自增，P2 备注） |
| S8.4 | N/A | 不下发 Cookie |
| S9.1 | ⚠️ | DB 口令存在默认占位值 `todo`，支持环境变量覆盖（P2-3） |
| S9.2 | ✅ | 日志不打印 description/itemName 原文（`TodoItemServiceImpl.java:104-107`、`TodoItemDO.java:108-118`） |
| S9.3 | ✅ | 网关 HTTPS（design.md:146）；存储不做字段级加密（design.md:519 已论证） |
| S9.4 | N/A | 无随机数生成（幂等键由前端 UUID 生成） |
| S10.1 | N/A | 纯 JSON API + 自定义头，无 Cookie 会话，CSRF 面不适用 |
| S10.2 | ✅ | 未开放 CORS |
| S10.3 | N/A | 无跳转 |

---

## Step 5 — 自定义扩展检查（产物 E）

### 5.1 自定义扩展（`customized-checklist.md`）

| ID | 状态 | 备注 |
|----|------|------|
| U1.1 | N/A | `N/A(未启用自定义规则)`；示例项「Controller 入参必须 @Valid」经核对本 change 实际满足（`TodoItemController.java:43`） |
| U1.2 | N/A | `N/A(未启用自定义规则)` |
| U1.3 | N/A | `N/A(未启用自定义规则)` |
| U2.1 | N/A | `N/A(未启用自定义规则)` |
| U2.2 | N/A | `N/A(未启用自定义规则)` |
| U2.3 | N/A | `N/A(未启用自定义规则)` |

---

## 终检（防漏检）

- [x] 执行队列 32 个 Java 文件 `Step2`/`Step3`/Step4 结论均非 `⬜`（跳过项除外，已标注原因）。
- [x] Step 2 的 REQ-1 ~ REQ-10 均非 `⬜`。
- [x] Step 3 的 A1–A7 均非 `⬜`。
- [x] Step 4 全部 **G/S**（G1.1–G18.3、S1.1–S10.3）与 **B001–B081 / M001–M027 / I001–I010** 均非 `⬜`（`N/A` 均注明原因）。
- [x] Step 5 全部 U* 已标 `N/A(未启用自定义规则)`。
- [x] 所有 `❌/⚠️` 已写入 report（`cr_report.md` §3–§7.1），含 `ID + path:line`。
- [x] 预扫 `scan-all-rules.sh` 输出已贴入文首并完成误报复核。
