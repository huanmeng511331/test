# Code Review Checklist

> **Change** `20261215-目标_帮助用户记录日常待办事项_核心功能` · **分支/Commit** `task/DEV-d885ee0d...` / `b201f14` · **日期** 2026-12-15

> **执行顺序**：已先运行 `references/script/scan-all-rules.sh`（输出见 Step 4 备注），再由 LLM 完成 Step 2–5 补扫。

---

## Step 1 — 执行队列（产物 A）

| # | 文件（仓库相对路径） | 归属原因 | Step2 | Step3 | G1–G17 | S1–S10 | 总状态 |
|---|----------------------|----------|-------|-------|--------|---------|--------|
| 1 | `src/main/java/com/example/todo/TodoApplication.java` | REQ-基础启动 | ✅ | ✅ | ✅ | ✅ | ✅ 已审 |
| 2 | `src/main/java/com/example/todo/common/ApiResponse.java` | REQ-5 响应结构 | ✅ | ✅ | ✅ | ✅ | ✅ 已审 |
| 3 | `src/main/java/com/example/todo/common/AuthInterceptor.java` | REQ-7 R01 登录态 | ❌ | ⚠️ A7.1/A3.4 | ⚠️ G8.1/G14.2/G16.2 | ❌ S8.1/S9.1 | ⚠️ 已审有问题 |
| 4 | `src/main/java/com/example/todo/common/BizException.java` | REQ-5 异常 | ✅ | ✅ | ✅ | ✅ | ✅ 已审 |
| 5 | `src/main/java/com/example/todo/common/Constants.java` | REQ-2 约束常量 | ✅ | ✅ | ✅ | ✅ | ✅ 已审 |
| 6 | `src/main/java/com/example/todo/common/ErrorCode.java` | REQ-5 错误码 | ⚠️ | ✅ | ✅ | ✅ | ⚠️ 已审有问题 |
| 7 | `src/main/java/com/example/todo/common/GlobalExceptionHandler.java` | REQ-5 异常处理 | ⚠️ | ✅ | ⚠️ G16.2 | ✅ | ⚠️ 已审有问题 |
| 8 | `src/main/java/com/example/todo/common/RateLimiter.java` | REQ-4 R08 限流 | ✅ | ⚠️ A7.1 | ⚠️ G11.2 | ✅ | ⚠️ 已审有问题 |
| 9 | `src/main/java/com/example/todo/common/UserContext.java` | REQ-7 上下文 | ✅ | ✅ | ✅ | ✅ | ✅ 已审 |
| 10 | `src/main/java/com/example/todo/common/UserContextHolder.java` | REQ-7 上下文 | ✅ | ✅ | ✅ G8.5✅ | ✅ | ✅ 已审 |
| 11 | `src/main/java/com/example/todo/common/WebMvcConfig.java` | REQ-7 拦截器注册 | ✅ | ✅ | ✅ | ✅ | ✅ 已审 |
| 12 | `src/main/java/com/example/todo/todo/controller/TodoItemController.java` | REQ-1/REQ-4 | ✅ | ✅ | ⚠️ G17.1 | ✅ | ⚠️ 已审有问题 |
| 13 | `src/main/java/com/example/todo/todo/dao/mapper/TodoItemMapper.java` | REQ-1 数据访问 | ✅ | ✅ | ✅ | ✅ | ✅ 已审 |
| 14 | `src/main/java/com/example/todo/todo/model/dto/CreateTodoItemRequest.java` | REQ-1 入参 | ✅ | ⚠️ A7.1 | ✅ | ✅ | ⚠️ 已审有问题 |
| 15 | `src/main/java/com/example/todo/todo/model/dto/TodoItemVO.java` | REQ-1 出参 | ✅ | ⚠️ A2.4 | ✅ | ✅ | ⚠️ 已审有问题 |
| 16 | `src/main/java/com/example/todo/todo/model/entity/TodoItemDO.java` | REQ-6 实体 | ✅ | ✅ | ✅ | ✅ | ✅ 已审 |
| 17 | `src/main/java/com/example/todo/todo/service/IdempotentService.java` | REQ-3 幂等 | ✅ | ✅ | ✅ | ✅ | ✅ 已审 |
| 18 | `src/main/java/com/example/todo/todo/service/TodoItemService.java` | REQ-1 S01 | ✅ | ✅ | ✅ | ✅ | ✅ 已审 |
| 19 | `src/main/java/com/example/todo/todo/service/impl/TodoItemServiceImpl.java` | REQ-1/2/3 | ❌ | ⚠️ A3.4 | ❌ G2.2/G9.2/G14.3/G16.1/G16.2/G17.1 | ✅ | ⚠️ 已审有问题 |
| 20 | `src/test/java/com/example/todo/todo/service/impl/TodoItemServiceImplTest.java` | REQ-3 单测 | ✅ | ✅ | ⚠️ G11.2 | ✅ | ⚠️ 已审有问题 |

跳过（非 Java）：`pom.xml`、`src/main/resources/application.yml`（已作为 S9.1/G9.2 证据参考）、`src/main/resources/db/schema.sql`、`src/main/resources/mapper/TodoItemMapper.xml`（已在 S1.1/G4 复核）、`impl.md`。

`scan-all-rules.sh` 预扫结论（52/222 规则）：`[P0] G16.2 CatchWithoutLogging AuthInterceptor.java:61`（复核：返回 null→401 补救，降为 P2 G8.1）、`TodoItemServiceImpl.java:70/78`（复核：两分支均有日志，误报）、`[P1] M016 JavaTimeDefaultTimeZone TodoItemServiceImpl.java:94`（确认为 P1）。


---

## Step 2 — 功能（产物 B）

| REQ | Scenario | Spec证据（原文/章节） | 关联文件 | 状态 | 代码证据（文件/测试/接口） |
|-----|----------|----------------------|----------|------|----------------------------|
| REQ-1 新增待办事项 W01 | Given 有效登录态与合法 title/description When POST /api/todo/item/create Then 落库并返回 id/title/description/status=0/gmtCreate | design.md §4.1 W01、§5.1.2 W01、F01 | TodoItemController.java / TodoItemServiceImpl.java / TodoItemMapper.xml | ✅ | TodoItemController.java:37-48；TodoItemServiceImpl.java:67-82；TodoItemMapper.xml:19-25；测试 should_createTodoItem_when_validRequest |
| REQ-2 参数校验与归属绑定 | Given 空/超长 title 或超长 description When 创建 Then 返回 TODO_001/002/003；归属取上下文，忽略前端传入；status=0,is_deleted=0 | design.md §5.1.3.1 R02/R03/R04/R05/R07 | TodoItemServiceImpl.java / CreateTodoItemRequest.java | ⚠️ | TodoItemServiceImpl.java:41-57（R02/R03/R04/R07 满足）；但 R03 长度校验在 HTML 转义之后（见 P1#1），且 R01 身份来源可伪造（见 P0#1） |
| REQ-3 幂等与重复提交防护 | Given 相同 (tenantId,ownerId,idemKey) Why 重复/并发提交 Then 返回已存在记录（幂等成功），不重复插入、不报错 | design.md §5.1.3.1 R06、并发控制、异常场景“唯一索引冲突” | IdempotentService.java / TodoItemServiceImpl.java / TodoItemMapper.xml | ❌ | TodoItemServiceImpl.java:58-75：首次命中可返回；但同一事务内 DuplicateKey 后回查在 MySQL RR 快照下看不到并发已提交记录→抛 TODO_005（P0#2）；idemKey 为空生成 UUID（:99-108）符合 |
| REQ-4 单用户限流 R08 | Given 单用户 1 秒内 >10 次请求 When 创建 Then 返回 COMMON_003 | design.md §5.1.3.1 R08 | RateLimiter.java / TodoItemController.java | ✅ | TodoItemController.java:43-45；RateLimiter.java:20-30（单机内存实现，见 P2） |
| REQ-5 统一响应与错误码 | Then 响应 {result,msg,data}，错误码 OK/TODO_001~005/COMMON_001~003 | design.md §5.0、§5.1.2 错误码表 | ApiResponse.java / ErrorCode.java / GlobalExceptionHandler.java | ⚠️ | ApiResponse.java:21-31；ErrorCode.java:8-16；GlobalExceptionHandler.java:19-37（TODO_004 未使用、兜底异常映射 TODO_005，见 P2） |
| REQ-6 表结构 todo_item | Then schema 与 design 字段/索引一致（含 uk_todo_item_tenant_owner_idem） | design.md §5.1.1.1 | schema.sql / TodoItemDO.java | ✅ | schema.sql:2-16；TodoItemDO.java:10-19 |
| REQ-7 登录态拦截 R01 | Given 无有效登录态 When 请求 /api/** Then 返回 COMMON_001（HTTP 401） | design.md §5.1.3.1 R01、§6.4.2.3 | AuthInterceptor.java / WebMvcConfig.java | ❌ | AuthInterceptor.java:34-45 信任客户端可伪造请求头（P0#1）；401 响应体 COMMON_001 正确 |
| REQ-8 非功能：监控/灰度/应急 | Then 具备 §6.5/§7.1 监控埋点、§7.2 灰度开关、§7.3 一键关闭功能开关 | design.md §6.5、§7.1、§7.2、§7.3 | 全局（TodoItemController.java / application.yml） | ❌ | 无埋点、无开关实现（P1#4、P1#5、G15.3） |
| REQ-9 异常场景处理 | Given 参数格式错误/DB 写入异常 Then COMMON_002 / TODO_005，记录错误日志与 traceId | design.md §5.1.3.1 异常场景表 | GlobalExceptionHandler.java / TodoItemServiceImpl.java | ⚠️ | GlobalExceptionHandler.java:27-37；TodoItemServiceImpl.java:78-81（有日志，无 traceId，见 P1#5） |

---

## Step 3 — 可读性检查（产物 C）

| ID | 检查项 | 状态 | 备注（命中写 `path:line`） |
|----|--------|------|----------------------------|
| A1 | 源文件格式 | ⚠️ | A1.3 无 Tab、UTF-8 ✅；无违规 |
| A2 | 源文件结构/import 顺序 | ⚠️ | A2.2 无 import *；A2.4 TodoItemVO.java:5-7 `com.fasterxml` 先于 `com.example` 违反 ASCII 字典序（P2） |
| A3 | 代码样式 | ⚠️ | A3.4 行宽>120：TodoItemServiceImpl.java:79（121）、AuthInterceptor.java:17（124）（P2）；其余 K&R/缩进✅ |
| A4 | 命名规范 | ✅ | 类/方法/常量/包名符合 lowerCamel/UPPER_SNAKE |
| A5 | 编码实践 | ✅ | @Override 齐全，无空 catch，无 finalize |
| A6 | 特定元素样式 | ✅ | 无 C 风格数组、无 switch、注解与 long 字面量合规 |
| A7 | Javadoc 规范 | ⚠️ | A7.1 public 成员缺 Javadoc：RateLimiter.java:20、TodoItemController.java:29、CreateTodoItemRequest.java:8-10（P2） |

---

## Step 4 — 可靠性检查（产物 D）

### 4.1 Bug 模式（`bug-pattern-checklist.md`）

> 预扫 `scan-all-rules.sh` 已执行（52/222 条）：命中见 Step 1 备注；其余由 LLM 按 120 条逐条核对。

| ID | 状态 | 备注（命中写 `path:line`） |
|----|------|--------------------------|
| B001 | ✅ | 已扫无命中 |
| B002 | ✅ | ✅ 无数组 equals |
| B003 | ✅ | 已扫无命中 |
| B004 | ✅ | ✅ 无数组 toString |
| B005 | ✅ | 已扫无命中 |
| B006 | ✅ | ✅ 单测 assertEquals(expected, actual) 顺序正确 |
| B007 | ✅ | 已扫无命中 |
| B008 | ✅ | 已扫无命中 |
| B009 | ✅ | 已扫无命中 |
| B010 | ✅ | 已扫无命中 |
| B011 | ✅ | ✅ 无包装类型 == |
| B012 | ✅ | 已扫无命中 |
| B013 | ✅ | 已扫无命中 |
| B014 | ✅ | 已扫无命中 |
| B015 | ✅ | 已扫无命中 |
| B016 | ✅ | 已扫无命中 |
| B017 | ✅ | 已扫无命中 |
| B018 | ✅ | 已扫无命中 |
| B019 | ✅ | 已扫无命中 |
| B020 | ✅ | 已扫无命中 |
| B021 | ✅ | 已扫无命中 |
| B022 | ✅ | ✅ 未使用 SimpleDateFormat |
| B023 | ✅ | 已扫无命中 |
| B024 | ✅ | 已扫无命中 |
| B025 | ✅ | 已扫无命中 |
| B026 | ✅ | ✅ 无 x.equals(null) |
| B027 | ✅ | 已扫无命中 |
| B028 | ✅ | 已扫无命中 |
| B029 | ✅ | 已扫无命中 |
| B030 | ✅ | 已扫无命中 |
| B031 | ✅ | 已扫无命中 |
| B032 | ✅ | 已扫无命中 |
| B033 | ✅ | 已扫无命中 |
| B034 | ✅ | 已扫无命中 |
| B035 | ✅ | 已扫无命中 |
| B036 | ✅ | 已扫无命中 |
| B037 | ✅ | 已扫无命中 |
| B038 | ✅ | 已扫无命中 |
| B039 | ✅ | 已扫无命中 |
| B040 | ✅ | 已扫无命中 |
| B041 | ✅ | 已扫无命中 |
| B042 | ✅ | 已扫无命中 |
| B043 | ✅ | 已扫无命中 |
| B044 | ✅ | 已扫无命中 |
| B045 | ✅ | 已扫无命中 |
| B046 | ✅ | 已扫无命中 |
| B047 | ✅ | 已扫无命中 |
| B048 | ✅ | 已扫无命中 |
| B049 | ✅ | ✅ 日期格式 yyyy-MM-dd HH:mm:ss 正确 |
| B050 | ✅ | ✅ HH 24小时制无 a |
| B051 | ✅ | 已扫无命中 |
| B052 | ✅ | ✅ yyyy 非 YYYY |
| B053 | ✅ | 已扫无命中 |
| B054 | ✅ | 已扫无命中 |
| B055 | ✅ | ✅ Mockito 用法正确 |
| B056 | ✅ | 已扫无命中 |
| B057 | ✅ | 已扫无命中 |
| B058 | ✅ | 已扫无命中 |
| B059 | ✅ | 已扫无命中 |
| B060 | ✅ | ✅ 无 null 三元拆箱 |
| B061 | ✅ | 已扫无命中 |
| B062 | ✅ | 已扫无命中 |
| B063 | ✅ | 已扫无命中 |
| B064 | ✅ | 已扫无命中 |
| B065 | ✅ | 已扫无命中 |
| B066 | ✅ | 已扫无命中 |
| B067 | ✅ | 已扫无命中 |
| B068 | ✅ | 已扫无命中 |
| B069 | ✅ | 已扫无命中 |
| B070 | ✅ | 已扫无命中 |
| B071 | ✅ | 已扫无命中 |
| B072 | ✅ | 已扫无命中 |
| B073 | ✅ | 已扫无命中 |
| B074 | ✅ | 已扫无命中 |
| B075 | ✅ | 已扫无命中 |
| B076 | ✅ | ✅ @Transactional 标注在 public 方法 TodoItemServiceImpl:39 |
| B077 | ✅ | ✅ 无 catch Throwable |
| B078 | ✅ | 已扫无命中 |
| B079 | ✅ | ✅ @Mock 字段未显式赋值 |
| B080 | ✅ | ✅ 单测均含断言 |
| B081 | ✅ | 已扫无命中 |
| M001 | ✅ | 已扫无命中 |
| M002 | ✅ | 已扫无命中 |
| M003 | ✅ | 已扫无命中 |
| M004 | ✅ | ✅ 无 printStackTrace |
| M005 | ✅ | ✅ 内部类 RateLimiter.Window 已 static |
| M006 | ✅ | 已扫无命中 |
| M007 | ✅ | ✅ 无空 catch |
| M008 | ✅ | 已扫无命中 |
| M009 | ✅ | 已扫无命中 |
| M010 | ✅ | 已扫无命中 |
| M011 | ✅ | 已扫无命中 |
| M012 | ✅ | ✅ finally 无 return |
| M013 | ✅ | 已扫无命中 |
| M014 | ✅ | 已扫无命中 |
| M015 | ✅ | 已扫无命中 |
| M016 | ❌ | ❌ P1 TodoItemServiceImpl.java:94 依赖 JVM 默认时区 LocalDateTime.now() |
| M017 | ✅ | 已扫无命中 |
| M018 | ✅ | 已扫无命中 |
| M019 | ✅ | 已扫无命中 |
| M020 | ✅ | ✅ 重写方法均带 @Override |
| M021 | ✅ | 已扫无命中 |
| M022 | ✅ | 已扫无命中 |
| M023 | ✅ | 已扫无命中 |
| M024 | ✅ | 已扫无命中 |
| M025 | ✅ | ✅ final 类无 protected |
| M026 | ✅ | 已扫无命中 |
| M027 | ✅ | ✅ UserContextHolder.java:8 static final ThreadLocal |
| I001 | ✅ | ✅ 单测断言错误码 |
| I002 | ✅ | 已扫无命中 |
| I003 | ✅ | 已扫无命中 |
| I004 | ✅ | ✅ 未使用 java.util.Date |
| I005 | ✅ | 已扫无命中 |
| I006 | ✅ | 已扫无命中 |
| I007 | ✅ | 已扫无命中 |
| I008 | ✅ | 已扫无命中 |
| I009 | ✅ | 已扫无命中 |
| I010 | ✅ | 已扫无命中 |

### 4.2 可靠性（`reliability-checklist.md`）

| ID | 状态 | 备注 |
|----|------|------|
| G1.1 | ✅ | 无关键先读后写；幂等靠唯一索引 |
| G1.2 | N/A | 无显式加锁 |
| G1.3 | N/A | 未使用乐观锁 |
| G1.4 | N/A | 无多锁 |
| G2.1 | ✅ | idemKey+唯一索引 uk_todo_item_tenant_owner_idem |
| G2.2 | ❌ | P0 TodoItemServiceImpl.java:59-75 DuplicateKey 后同事务回查，MySQL RR 快照不可见并发已提交记录→抛 TODO_005，R06 幂等失败 |
| G2.3 | ✅ | 与系分 (tenantId,ownerId,idemKey) 粒度一致 |
| G3.1 | N/A | 单库单表 |
| G3.2 | ✅ | 事务内仅 DB 访问 |
| G4.1 | ✅ | 无复杂 SQL 业务分支 |
| G4.2 | ✅ | WHERE 列无函数/隐式转换 |
| G4.3 | N/A | 仅按唯一键 LIMIT 1，无大列表查询 |
| G5.1 | N/A | 无 MQ |
| G6.1 | N/A | 无缓存 |
| G6.2 | N/A | 无缓存 |
| G7.1 | N/A | 无调度任务 |
| G7.2 | N/A | 无调度任务 |
| G8.1 | ⚠️ | P2 AuthInterceptor.java:61 NumberFormatException 静默返回 null（由 401 补救，缺上下文日志） |
| G8.2 | N/A | 无外部强依赖 |
| G8.3 | ✅ | 无流/连接/锁资源 |
| G8.4 | N/A | 无线程池 |
| G8.5 | ✅ | UserContextHolder clear 于 AuthInterceptor.afterCompletion |
| G8.6 | N/A | 无线程池 |
| G9.1 | ✅ | DB 异常区分 DuplicateKey/RuntimeException 并转 TODO_005 |
| G9.2 | ❌ | P1 application.yml:9 JDBC 未设 connectTimeout/socketTimeout，DB 慢时无限等待 |
| G9.3 | N/A | 无重试 |
| G10.1 | ✅ | msg 与 result 明确区分 |
| G10.2 | N/A | 新建接口无契约变更 |
| G11.1 | ✅ | TodoItemServiceImplTest 覆盖 10 个场景且均有断言 |
| G11.2 | ⚠️ | P2 缺 Controller/RateLimiter/AuthInterceptor 测试；缺 idemKey 超长、description null 边界 |
| G11.3 | ✅ | context/request/title/description 均防御 |
| G11.4 | N/A | 无金额/数值运算 |
| G12.1 | N/A | 非资金场景 |
| G12.2 | N/A | 非资金场景 |
| G13.1 | ✅ | 日志级别使用正确 |
| G14.1 | N/A | 无金额 |
| G14.2 | ❌ | P0 AuthInterceptor.java:34-45 tenantId/ownerId 取自客户端可伪造请求头 X-Tenant-Id/X-Owner-Id，无鉴权校验 |
| G14.3 | ❌ | P1 TodoItemServiceImpl.java:94 LocalDateTime.now() 用 JVM 默认时区，与配置 Asia/Shanghai 不一致 |
| G14.4 | ✅ | @JsonFormat 依赖已配置 spring.jackson.time-zone |
| G15.1 | ✅ | 新建表，无破坏性 DDL |
| G15.2 | N/A | 无旧接口 |
| G15.3 | ⚠️ | P1 系分 §7.2 灰度开关未实现（无开关/白名单） |
| G16.1 | ⚠️ | P1 系分 §6.5/§7.1 要求的调用量/成功率/P99 埋点未实现 |
| G16.2 | ⚠️ | P1 日志缺 traceId；AuthInterceptor.java:61 静默 catch（见 G8.1） |
| G16.3 | ✅ | 业务异常 WARN、系统异常 ERROR |
| G16.4 | ✅ | 无空 catch / printStackTrace |
| G17.1 | ❌ | P1 系分 §7.3 要求保留一键关闭功能开关，实现缺失（TodoItemController.java:37 无开关判定） |
| G17.2 | N/A | 无外部依赖降级场景 |
| G17.3 | ✅ | 仅新增表，回滚无需数据变更 |
| G18.1 | N/A | 模板外补充项，安全要求已按 S1–S10 核销 |
| G18.2 | N/A | 模板外补充项，安全要求已按 S1–S10 核销 |
| G18.3 | N/A | 模板外补充项，安全要求已按 S1–S10 核销 |

### 4.3 安全（`security-checklist.md`）

| ID | 状态 | 备注 |
|----|------|------|
| S1.1 | ✅ | Mapper XML 全部使用 #{} |
| S1.2 | N/A | 无动态排序/表名 |
| S1.3 | ✅ | 无 like/in 拼接（selectByIdemKey 为等值） |
| S2.1 | ✅ | 服务端做 HTML 转义（但存库转义见 P1 问题） |
| S2.2 | N/A | 无富文本 |
| S2.3 | N/A | 无模板引擎 |
| S3.1 | N/A | 无外部 URL 请求 |
| S3.2 | N/A | 无跳转 |
| S3.3 | N/A | 无外部请求 |
| S4.1 | N/A | 无系统命令 |
| S4.2 | N/A | 无文件操作 |
| S5.1 | N/A | 无 XML 解析 |
| S5.2 | N/A | 无 XPath |
| S6.1 | N/A | 无反序列化 |
| S6.2 | ✅ | Jackson 无 @JsonTypeInfo 多态 |
| S6.3 | N/A | 无敏感字段 |
| S7.1 | N/A | 无文件上传 |
| S7.2 | N/A | 无文件路径 |
| S7.3 | N/A | 无文件操作 |
| S8.1 | ❌ | P0 AuthInterceptor.java:34-45 直接信任 X-Tenant-Id/X-Owner-Id 请求头，无登录态真实性校验→可伪造任意用户身份越权 |
| S8.2 | ✅ | 创建使用 POST |
| S8.3 | ✅ | id 自增主键按系分 5.1.1.1 约定（内网非敏感资源） |
| S8.4 | N/A | 无 Cookie |
| S9.1 | ⚠️ | P1 application.yml:11 数据库口令默认回退值 todo 硬编码 |
| S9.2 | ✅ | 日志仅打印 id/idemKey 等非敏感值 |
| S9.3 | ✅ | 部署链路 HTTPS（系分 2 集成），应用层无额外存储加密要求 |
| S9.4 | ✅ | UUID.randomUUID 使用 SecureRandom 实现 |
| S10.1 | N/A | 无 Cookie 会话认证，使用请求头身份 |
| S10.2 | ✅ | 未配置跨域，默认同源 |
| S10.3 | N/A | 无 URL 跳转 |

---

## Step 5 — 自定义扩展检查（产物 E）

N/A(未启用自定义规则)：`customized-checklist.md` 仅含示例项，未配置团队私有规则。

| ID | 状态 | 备注 |
|----|------|------|
| U1.1 | N/A | 未启用自定义规则 |
| U1.2 | N/A | 未启用自定义规则 |
| U1.3 | N/A | 未启用自定义规则 |
| U2.1 | N/A | 未启用自定义规则 |
| U2.2 | N/A | 未启用自定义规则 |
| U2.3 | N/A | 未启用自定义规则 |

---

## 终检（防漏检）

- [x] 执行队列中每个文件 Step2 / Step3 / G / S 各列均非 ⬜
- [x] Step 2 每个 REQ/Scenario 均非 ⬜
- [x] Step 3 A1–A7 均非 ⬜
- [x] Step 4 全部 G/S 与 B001–B081 / M001–M027 / I001–I010 均非 ⬜
- [x] Step 5 U* 均标 N/A
- [x] 所有 ❌/⚠️ 已写入 cr_report.md 并含 ID + path:line
