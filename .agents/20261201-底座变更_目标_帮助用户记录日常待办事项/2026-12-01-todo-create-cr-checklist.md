# Code Review Checklist

> **Change** `底座变更-待办事项新增（todo 最小闭环）` · **分支/Commit** `task/DEV-f025f710-…-786c34218a40` / `ecc2f2c` · **日期** `2026-12-01`
>
> **AI**：唯一进度源；状态仅用 `⬜` `✅` `❌` `⚠️` `N/A`。
> **执行顺序**：已先对 `src` + `pom.xml` 运行 `scan-all-rules.sh`（输出见 Step 4 备注区），再由 LLM 完成 Step 2–5 逐文件核销。
> **审查范围**：`git diff cad4991..HEAD`（系分提交之后的编码变更），31 个文件，+1558/-0，全新增。

---

## Step 1 — 执行队列（产物 A）

**Java 守卫**：存在 22 个 `.java` 文件 → 继续审查（不触发终止）。

**列说明（本表对模板 31 列做分组压缩，逐 ID 核销见 Step 4.1/4.2/4.3，不得以本表替代）**：
`G并发`=G1–G4、`G运维`=G8–G11、`G监控应急`=G13–G17、`S`=S1–S10 分组结论；单项结论以 Step 4 各表为准。

| # | 文件（仓库相对路径） | 归属原因 | Step2 | Step3 | G并发 | G运维 | G监控应急 | S | 总状态 |
|---|----------------------|----------|-------|-------|-------|-------|-----------|---|--------|
| 1 | src/main/java/com/dtazziboot/base/TodoBaseApplication.java | 应用入口 | ✅ | ✅ | N/A | N/A | N/A | N/A | ✅ 已审 |
| 2 | src/main/java/com/dtazziboot/base/common/constant/CommonConstants.java | 出参常量 | ✅ | ✅ | N/A | N/A | N/A | N/A | ✅ 已审 |
| 3 | src/main/java/com/dtazziboot/base/common/exception/BizException.java | 业务异常 | ✅ | ✅ | N/A | N/A | N/A | ✅ | ✅ 已审 |
| 4 | src/main/java/com/dtazziboot/base/common/exception/CommonErrorCodeEnum.java | 通用错误码 | ✅ | ✅ | N/A | N/A | N/A | N/A | ⚠️ 已审有问题(P2-3) |
| 5 | src/main/java/com/dtazziboot/base/common/exception/ErrorCode.java | 错误码契约 | ✅ | ✅ | N/A | N/A | N/A | N/A | ✅ 已审 |
| 6 | src/main/java/com/dtazziboot/base/common/exception/GlobalExceptionHandler.java | 全局异常 | ✅ | ✅ | N/A | ✅ | ✅ | ✅ | ✅ 已审 |
| 7 | src/main/java/com/dtazziboot/base/common/model/ApiResponse.java | 统一出参 | ✅ | ✅ | N/A | N/A | N/A | ✅ | ✅ 已审 |
| 8 | src/main/java/com/dtazziboot/base/common/web/LoginStateInterceptor.java | 登录态解析 | ✅ | ✅ | N/A | ✅ | ⚠️(G16.2/P2-5) | ✅ | ⚠️ 已审有问题(P2-5) |
| 9 | src/main/java/com/dtazziboot/base/common/web/LoginUser.java | 登录用户模型 | ✅ | ✅ | N/A | N/A | N/A | N/A | ✅ 已审 |
| 10 | src/main/java/com/dtazziboot/base/common/web/UserContextHolder.java | ThreadLocal 上下文 | ✅ | ✅ | N/A | ✅ | N/A | N/A | ✅ 已审 |
| 11 | src/main/java/com/dtazziboot/base/common/web/WebMvcConfig.java | 拦截器注册 | ✅ | ✅ | N/A | N/A | N/A | ✅ | ✅ 已审 |
| 12 | src/main/java/com/dtazziboot/base/todo/api/controller/TodoItemController.java | W01 入口 | ✅ | ✅ | N/A | ✅(G11.3 备注) | N/A | ✅ | ✅ 已审 |
| 13 | src/main/java/com/dtazziboot/base/todo/constant/TodoErrorCodeEnum.java | 模块错误码 | ✅ | ✅ | N/A | N/A | N/A | N/A | ✅ 已审 |
| 14 | src/main/java/com/dtazziboot/base/todo/constant/TodoItemConsts.java | 长度常量 | ✅ | ✅ | N/A | N/A | N/A | N/A | ✅ 已审 |
| 15 | src/main/java/com/dtazziboot/base/todo/dao/entity/TodoItemDO.java | DO | ✅ | ✅ | N/A | N/A | N/A | N/A | ✅ 已审 |
| 16 | src/main/java/com/dtazziboot/base/todo/dao/mapper/TodoItemMapper.java | Mapper 接口 | ✅ | ✅ | N/A | N/A | N/A | ✅ | ✅ 已审 |
| 17 | src/main/java/com/dtazziboot/base/todo/service/TodoService.java | Service 契约 | ✅ | ✅ | N/A | ⚠️(G11.3/P2-2) | N/A | N/A | ⚠️ 已审有问题(P2-2) |
| 18 | src/main/java/com/dtazziboot/base/todo/service/dto/TodoCreateRequest.java | 入参 DTO | ✅ | ✅ | N/A | N/A | N/A | ✅ | ✅ 已审 |
| 19 | src/main/java/com/dtazziboot/base/todo/service/dto/TodoCreateResult.java | 出参 DTO | ✅ | ✅ | N/A | N/A | N/A | N/A | ✅ 已审 |
| 20 | src/main/java/com/dtazziboot/base/todo/service/impl/TodoServiceImpl.java | F01 核心实现 | ✅ | ✅ | ✅ | ⚠️(G11.3) | ⚠️(M016/G14.3、G16.1、G17.1) | ✅ | ⚠️ 已审有问题(P1-1/P1-2/P2-1/P2-2) |
| 21 | src/test/java/com/dtazziboot/base/todo/api/controller/TodoItemControllerTest.java | W01 契约测试 | ✅ | ✅ | N/A | ⚠️(L2 未运行) | N/A | N/A | ⚠️ 已审有问题(P2-6) |
| 22 | src/test/java/com/dtazziboot/base/todo/service/impl/TodoServiceImplTest.java | Service 契约测试 | ✅ | ✅ | N/A | N/A | N/A | N/A | ✅ 已审 |

**非 Java 变更（9 个，`跳过`逐文件 Java 审查；脚本可程序化规则已在 Step 4 覆盖）**：
`pom.xml`、`.gitignore`、`src/main/resources/application.yml`、`src/main/resources/mapper/TodoItemMapper.xml`、`src/main/resources/db/todo_item.sql`、`docs/ARCHITECTURE.md`、`docs/modules/todo/README.md`、`.agents/.../impl.md`、`.agents/.../design.md`（XML/SQL/YML 的 S1.1、G15.1 等在 Step 4 单独核销）。

---

## Step 2 — 功能（产物 B）

> REQ 全部摘自 `.agents/20261201-底座变更_目标_帮助用户记录日常待办事项/design.md`（下称"系分"），未臆造。

| REQ | Scenario | Spec证据（原文/章节） | 关联文件 | 状态 | 代码证据（文件/测试/接口） |
|-----|----------|----------------------|----------|------|----------------------------|
| REQ-1 | 提交 name(+description) → POST /api/todo/items 持久化并返回 data.id | 系分 4.1 W01、4.3 S01、5.1.2 | TodoItemController.java、TodoServiceImpl.java、TodoItemMapper.xml | ✅ | TodoItemController:38-42 → Service:45-84 → insert；TodoItemControllerTest:58-71 断言 `code=OK/data.id` |
| REQ-2 | name trim 后非空且 ≤64，否则 TODO_001/TODO_002 | 系分 5.1.3.1 R01、5.1.2 错误码 | TodoItemController.java、TodoErrorCodeEnum.java、TodoItemConsts.java | ✅ | Controller:49-55；TodoItemControllerTest:89-116（空白/缺 name/65 字符） |
| REQ-3 | description 可选 trim 后 ≤512，超长 TODO_003 | 系分 5.1.3.1 R02、异常场景表 | TodoItemController.java | ✅ | Controller:56-59；TodoItemControllerTest:119-130（513 字符） |
| REQ-4 | 归属仅从登录态注入，前端传入忽略；缺失返回 TODO_004 | 系分 5.1.2 入参表、R03/R04、6.4.2.1 | TodoServiceImpl.java、LoginStateInterceptor.java、UserContextHolder.java、TodoCreateRequest.java | ✅ | Service:51-59；DTO 无归属字段（未知属性 Spring Boot 默认忽略）；TodoServiceImplTest:147-155 断言 TODO_004 且 never insert。备注：系分写"网关/拦截器拦截"，实现为"拦截器解析+Service 强制校验"，行为等价（缺失必返 TODO_004），落地方式偏差已在 impl.md §6-3 标注 |
| REQ-5 | 仅去首尾空白、内部空白保留；空描述落库 '' | 系分 5.1.3.1 R05、5.1.1.1 description | TodoServiceImpl.java、TodoItemMapper.xml | ✅ | Service:60-61 `trimToEmpty`；TodoServiceImplTest:102-130 |
| REQ-6 | 同一用户允许同名重复创建，不做查重 | 系分 5.1.3.1 R06、A05 | todo_item.sql、TodoServiceImplTest.java | ✅ | DDL 无唯一约束（todo_item.sql:5-15）；TodoServiceImplTest:133-144 `times(2)` |
| REQ-7 | 出参 `{code,msg,data}` 成功 code=OK；错误码 TODO_001~004/999 | 系分 5.1 全局约定、5.1.2 | ApiResponse.java、CommonConstants.java、TodoErrorCodeEnum.java、GlobalExceptionHandler.java | ✅ | MockMvc jsonPath 断言（TodoItemControllerTest:67-69,95,114,128,139,154）；码值逐一比对系分 5.1.2 一致。备注：TODO_005 与 COMMON_400/500 为系分外补充，impl.md §5 已声明 → P2-3 确认项 |
| REQ-8 | 表结构与系分 5.1.1.1 一致（字段/类型/约束/索引 pk_/idx_/utf8mb4/InnoDB） | 系分 5.1.1.1、3. 模型说明 | todo_item.sql | ✅ | todo_item.sql:5-15 逐列比对一致（id/tenant_id/creator_id/name/description/gmt_create/gmt_modified + idx_todo_item_creator） |
| REQ-9 | 应急开关：关闭时返回"功能未开放"而非系统错误 | 系分 7.2/7.3 | TodoServiceImpl.java、application.yml、TodoErrorCodeEnum.java | ✅ | Service:47-49 → TODO_005；application.yml:28-30 默认 true；TodoServiceImplTest:184-193。备注：热生效缺口见 G17.1（P2-1） |
| REQ-10 | 日志不落全量内容，仅记录记录 ID 与内容长度 | 系分 6.4.3.2、6.5 | TodoServiceImpl.java | ✅ | Service:69-82 仅 nameLen/descLen/ID/归属 ID |
| REQ-11 | 底座登录态校验与归属过滤（水平权限基线） | 系分 6.4.2.1、6.4.2.3 | WebMvcConfig.java、LoginStateInterceptor.java | ✅ | WebMvcConfig:21-24 `/api/**` 全拦截无白名单；写入归属取自登录态（Service:58-59） |

---

## Step 3 — 可读性检查（产物 C）

对照 `readability-checklist.md` A1–A7（22 个 Java 文件全量核对）：

| ID | 检查项 | 状态 | 备注（命中写 `path:line`） |
|----|--------|------|----------------------------|
| A1 | 源文件格式 | ✅ | 文件名=类名；UTF-8；脚本 A1.3 无 Tab 命中 |
| A2 | 源文件结构/import | ✅ | 无 `import *`（脚本）；分组有序、组间空行；A2.3 未强制静态组位置（测试文件静态组居后，可读性无碍） |
| A3 | 代码样式 | ✅ | K&R、4 空格缩进、行宽 ≤120（脚本 A3.4/A3.7 无命中）、成员间空行 |
| A4 | 命名规范 | ✅ | 包全小写、类 UpperCamelCase、常量 UPPER_SNAKE（TodoItemConsts:14,19）、测试类 `*Test` |
| A5 | 编码实践 | ✅ | 覆写均有 `@Override`；无空 catch（LoginStateInterceptor:53 兜底 return 且原因见 Javadoc:45）；无实例调静态 |
| A6 | 特定元素样式 | ✅ | 注解每行一个；无 switch/数组后缀/小写 long 字面量（脚本 A6.3/A6.5 无命中） |
| A7 | Javadoc 规范 | ✅ | public 类/成员均有 Javadoc；Lombok 简单 getter 免注（A7.3） |

---

## Step 4 — 可靠性检查（产物 D）

### 4.0 自动化预扫输出（scan-all-rules.sh，2026-12-01）

```text
Targets: src pom.xml | Engine: ripgrep
[P0] G16.2 — CatchWithoutLogging: src/main/java/com/dtazziboot/base/common/web/LoginStateInterceptor.java:53   ← 误报（见 4.2 G16.2）
[P0] G16.2 — CatchWithoutLogging: src/main/java/com/dtazziboot/base/todo/service/impl/TodoServiceImpl.java:73  ← 误报（catch 内 log.error(...,e) 且抛出）
[P0] S1.1 — MyBatisSqlInjection: pom.xml:36                                                                   ← 误报（Maven 属性 ${mybatis-spring-boot.version}）
[P1] M016 — JavaTimeDefaultTimeZone: src/main/java/com/dtazziboot/base/todo/service/impl/TodoServiceImpl.java:62 ← 确认命中（P1-1）
=== Summary: 4 findings (P0=3, P1=1, P2=0) | 52/222 rules scanned ===
```

### 4.1 Bug 模式（`bug-pattern-checklist.md`，118 条逐 ID 核销）

| ID | 状态 | 备注 |
|----|------|------|
| B001 | ✅ | 无字面量 parse/of 调用 |
| B002 | N/A | 无数组内容比较 |
| B003 | N/A | 无 Arrays.fill |
| B004 | N/A | 无数组 toString |
| B005 | ✅ | 脚本未命中；无 Arrays.asList |
| B006 | N/A | 测试用 AssertJ assertThat，未用 assertEquals |
| B007 | ✅ | 无 catch Throwable/Error |
| B008 | ✅ | 无 Executors（无自建线程池） |
| B009 | N/A | 无移位运算 |
| B010 | ✅ | 脚本未命中；无 new BigDecimal(double) |
| B011 | ✅ | 无包装类型 `==` 比较（rows 为 int） |
| B012 | ✅ | 脚本未命中；无 Calendar |
| B013 | ✅ | 脚本未命中 |
| B014 | N/A | 无集合按类型查询 |
| B015 | N/A | 无 toArray(T[]) |
| B016 | N/A | 无 Comparable 实现 |
| B017 | ✅ | 脚本未命中 |
| B018 | N/A | 无数值三目 |
| B019 | N/A | 无 Money API |
| B020 | N/A | 无常量乘法 |
| B021 | N/A | 无 Jedis |
| B022 | ✅ | 无 SimpleDateFormat |
| B023 | ✅ | 无未抛出的异常实例 |
| B024 | N/A | 无手工 Thread |
| B025 | N/A | 无双括号初始化 |
| B026 | ✅ | 脚本未命中；判空均用 `==` |
| B027 | N/A | 无自定义 equals |
| B028 | N/A | 无 DateUtil.formatDate |
| B029 | ✅ | DO setter 使用正确（Lombok 生成 + Service 赋值字段一一对应 Service:58-64） |
| B030 | N/A | 无浮点比较 |
| B031 | N/A | 无 String.format |
| B032 | N/A | 无注解实例反射 |
| B033 | N/A | 无 Unsafe |
| B034 | N/A | 无 Hashtable |
| B035 | N/A | 无同对象二元运算 |
| B036 | ✅ | 无 IdentityHashMap |
| B037 | N/A | 无 varargs 条件表达式 |
| B038 | ✅ | 无无限递归 |
| B039 | N/A | 无 indexOf(int,int) |
| B040 | N/A | 无 isInstance |
| B041 | N/A | 无手工 JDBC 连接（Hikari 托管） |
| B042 | N/A | JUnit5（无 JUnit3） |
| B043 | N/A | 无内部类 @Test |
| B044 | N/A | 无 JUnit3/4 混用 |
| B045 | N/A | 无 synchronized |
| B046 | N/A | 无循环 |
| B047 | N/A | 无 compare 数值转换 |
| B048 | N/A | 无 Math.round |
| B049 | ✅ | 脚本未命中；无日期格式串 |
| B050 | N/A | 无 hh/aa 格式 |
| B051 | ✅ | 无 Boolean.getBoolean |
| B052 | ✅ | 无 YYYY 格式串 |
| B053 | ✅ | 异常路径用 assertThatThrownBy（隐含 fail） |
| B054 | N/A | 无 EqualsTester |
| B055 | ✅ | `when().thenReturn/doAnswer` 与 `verify(mock)` 用法正确（两测试文件全量核对） |
| B056 | ✅ | 无 Arrays.asList 修改 |
| B057 | N/A | 无增强 for 修改集合 |
| B058 | N/A | 无集合自传参 |
| B059 | ✅ | 无 Collections.nCopies |
| B060 | ✅ | 无 null 拆箱三目 |
| B061 | ✅ | 无 sun.misc.BASE64* |
| B062 | N/A | 无 ClassLoader 强转 |
| B063 | ✅ | 无 javax.xml.bind/ws/soap（jakarta 正确） |
| B064 | N/A | 无 Optional |
| B065 | ✅ | 无 POJO 自赋值 |
| B066 | ✅ | 无 (int)Math.random() |
| B067 | ✅ | 无 nextInt()%n |
| B068 | ✅ | 无变量自赋值 |
| B069 | N/A | 无 compareTo |
| B070 | N/A | 无自定义 equals |
| B071 | ✅ | 无 size()>=0 |
| B072 | N/A | 无 Stream.toString |
| B073 | ✅ | 无 new StringBuilder('c') |
| B074 | ✅ | 无 substring(0) |
| B075 | N/A | 无 for 循环 |
| B076 | ✅ | 无 @Transactional（单行 insert 无需事务注解） |
| B077 | ✅ | 无 catch Throwable |
| B078 | ✅ | assertThat 均比较不同对象 |
| B079 | ✅ | @Mock 字段均未显式赋值（两测试类核对） |
| B080 | ✅ | 测试均含 assertThat/jsonPath/verify 断言 |
| B081 | N/A | 无新建集合排序后弃用 |
| M001 | ✅ | 无重复条件分支 |
| M002 | N/A | 无 instanceof |
| M003 | ✅ | 脚本未命中；无包装类构造器 |
| M004 | ✅ | 无 printStackTrace（脚本未命中） |
| M005 | N/A | 无内部类 |
| M006 | N/A | 无编译期布尔常量 |
| M007 | ✅ | 无空 catch（唯一 catch 均有 return/log） |
| M008 | ✅ | Lombok @Data 成对生成 equals/hashCode（DO/DTO）；LoginUser 不参与散列容器 |
| M009 | N/A | 无跨类型 equals |
| M010 | N/A | 无位运算 |
| M011 | N/A | 无 switch |
| M012 | N/A | 无 finally |
| M013 | N/A | 无类型转换算术 |
| M014 | N/A | 无枚举 getClass |
| M015 | ✅ | 无父子类同名字段 |
| M016 | ❌ | **命中（P1-1）**：`src/main/java/com/dtazziboot/base/todo/service/impl/TodoServiceImpl.java:62` — `LocalDateTime.now()` 依赖 JVM 默认时区，与 JDBC 固定 `serverTimezone=Asia/Shanghai`（application.yml:9）不一致，跨时区部署将偏移 gmt_create/gmt_modified |
| M017 | N/A | 测试方法均有 @Test |
| M018 | N/A | 无显式锁 |
| M019 | N/A | 无 switch |
| M020 | ✅ | 覆写方法均带 @Override（preHandle/afterCompletion/addInterceptors/createTodo/getCode/getMessage） |
| M021 | N/A | 无 equals(SpecificType) |
| M022 | ✅ | 无 Optional.of(null) |
| M023 | ✅ | 日志均打印显式字段，未打印裸对象 |
| M024 | N/A | 无 Optional.get |
| M025 | N/A | 无 final 类 protected 成员（CommonConstants/TodoItemConsts 均私有构造） |
| M026 | ✅ | @Mock 均为实例字段 |
| M027 | ✅ | ThreadLocal 为 `private static final`（UserContextHolder:12，脚本排除规则确认） |
| I001 | ✅ | 测试均断言错误码内容（getCode()）而非仅类型 |
| I002 | N/A | 无 @DoNotMock 类被 mock |
| I003 | N/A | 无 @AutoValue |
| I004 | ✅ | 无 java.util.Date |
| I005 | N/A | JUnit5 |
| I006 | N/A | JUnit5（@BeforeEach 正确） |
| I007 | N/A | JUnit5（@AfterEach 正确） |
| I008 | N/A | 无 dataProvider |
| I009 | ✅ | 测试方法计数：8+7=15 个 @Test |
| I010 | ✅ | MockMvc standalone，未拉起容器 |

### 4.2 可靠性（`reliability-checklist.md`）

| ID | 状态 | 备注 |
|----|------|------|
| G1.1 | N/A | insert-only，无读改写竞争（系分 5.1.3.1 并发控制已论证） |
| G1.2 | N/A | 无锁更新场景 |
| G1.3 | N/A | 无乐观锁重试 |
| G1.4 | N/A | 无多资源加锁 |
| G2.1 | ✅ | 写接口无幂等键，但系分 5.1.3.1 并发控制明确决策"前端防抖+服务端不设幂等键"（insert-only、R06 允许同名、非资金场景），实现与 spec 一致，不按 P0 计 |
| G2.2 | N/A | 无重试/定时/MQ 重投 |
| G2.3 | N/A | 无幂等键约定 |
| G3.1 | N/A | 无跨库一致性 |
| G3.2 | ✅ | 无 @Transactional（单行 INSERT 天然原子，系分 5.1.3.1） |
| G4.1 | ✅ | SQL 为单表单行 INSERT，无业务逻辑下沉 |
| G4.2 | N/A | 无 WHERE 查询 |
| G4.3 | N/A | 无列表查询 |
| G5.1 | N/A | 无 MQ |
| G6.1 | N/A | 无缓存 |
| G6.2 | N/A | 无双写 |
| G7.1 | N/A | 无定时任务 |
| G7.2 | N/A | 无定时任务 |
| G8.1 | ✅ | 异常路径均有日志并透出错误码，无"吞异常只打日志" |
| G8.2 | N/A | 无外部服务依赖（仅 DB，属核心链路本体） |
| G8.3 | ✅ | 无手工 I/O/连接/锁；连接由 Hikari 托管 |
| G8.4 | N/A | 无自建线程池/定时器 |
| G8.5 | ✅ | ThreadLocal 在 afterCompletion 中 `remove()`（LoginStateInterceptor:41 → UserContextHolder:39），测试 setUp/tearDown 亦清理 |
| G8.6 | ✅ | 无 Executors 默认无界线程池 |
| G9.1 | ✅ | DB 异常统一捕获（DataAccessException → TODO_999）并区分受影响行数异常（Service:66-79）；DB 唯一下游 |
| G9.2 | ✅ | 连接获取超时 3s（application.yml:16）+ 语句超时 3s（application.yml:25），系分 6.3 落实 |
| G9.3 | ✅ | 无自动重试（系分明确：避免重复记录） |
| G10.1 | ✅ | 出参 code/msg 语义明确，无 null 双义 |
| G10.2 | N/A | 全新接口无存量契约 |
| G11.1 | ✅ | 15 个用例全部含断言 |
| G11.2 | ✅ | 边界覆盖：空串/纯空白/最大长度放行/超长/null 描述/开关关闭/DB 异常/行数异常 |
| G11.3 | ⚠️ | **P2-2**：`TodoService.createTodo` 未对 `request == null` 防御（TodoServiceImpl:60 首次解引用）；当前唯一调用方 Controller 经 @RequestBody 绑定不可能传 null，且 TodoService.java:17 Javadoc 已约定"Web 层完成校验"，故不计 P0，建议 Service 层兜底 |
| G11.4 | N/A | 无数值运算/金额 |
| G12.1 | N/A | 非资金/库存场景 |
| G12.2 | ✅ | 应急开关 + 回退发布包预案（系分 7.3） |
| G13.1 | ✅ | 业务异常 WARN、系统异常 ERROR、成功 INFO（脚本未命中） |
| G14.1 | N/A | 无金额字段 |
| G14.2 | ✅ | 租户隔离：tenant_id 从登录态注入写入（Service:58）；本期待办无查询接口；impl.md §6-2 已声明后续查询强制带 tenant_id |
| G14.3 | ⚠️ | **P1-1（与 M016 同源）**：gmt_create/gmt_modified 由 JVM 默认时区生成，而 JDBC 会话固定 `serverTimezone=Asia/Shanghai`（application.yml:9），容器 JVM 为 UTC 时入库时间偏移 8 小时 |
| G14.4 | N/A | 无格式化/解析（时间仅落库不展示） |
| G15.1 | ✅ | 全新 CREATE TABLE，无 DROP COLUMN/CHANGE（脚本 G15.1 未命中） |
| G15.2 | ✅ | 全新接口无旧接口共存 |
| G15.3 | ✅ | `todo.create.enabled` 开关控制（application.yml:28-30） |
| G16.1 | ⚠️ | **P1-2**：系分 6.5/7.1 要求接口 QPS、RT P99、错误码分布、DB 写入耗时与连接池水位监控；当前仅日志输出，pom.xml 未引入 actuator/micrometer，应用侧埋点未落地 |
| G16.2 | ⚠️ | **P2-5**：脚本在 LoginStateInterceptor.java:53 报 P0 属**误报**（catch 有 `return null` 兜底且忽略原因已在 Javadoc:45 说明，非吞异常）；建议将说明下沉为 catch 行内注释。TodoServiceImpl.java:73 同为**误报**（catch 内 log.error(...,e) 并抛 TODO_999） |
| G16.3 | ✅ | 日志级别符合：业务异常 WARN（GlobalExceptionHandler:34）、系统异常 ERROR（:62, TodoServiceImpl:69,75）、成功 INFO（:81） |
| G16.4 | ✅ | 无空 catch/printStackTrace/关键路径静默继续 |
| G17.1 | ⚠️ | **P2-1**：开关存在（TodoServiceImpl:40 `@Value("${todo.create.enabled:true}")`），但 @Value 启动时一次性绑定，改配置需重启或另接配置中心/refresh 才能满足系分 7.3"秒级生效" |
| G17.2 | ✅ | 关闭时返回 TODO_005"功能未开放"（非系统错误）；DB 故障快速失败 TODO_999，无静默降级（系分 6.1：宁可失败不丢数据） |
| G17.3 | ✅ | 纯新增表+接口，回退发布包即可、无需数据回滚（系分 7.3） |
| G18.1 | N/A | 模板预留项，无对应规则 |

### 4.3 安全（`security-checklist.md`）

| ID | 状态 | 备注 |
|----|------|------|
| S1.1 | ✅ | TodoItemMapper.xml 全 `#{}` 预编译；脚本命中 pom.xml:36 为 Maven 属性 `${mybatis-spring-boot.version}`，**误报**（非 SQL 文件） |
| S1.2 | N/A | 无 order by/group by/动态表名 |
| S1.3 | N/A | 无 like/in 查询 |
| S2.1 | ✅ | 出参经 Jackson 序列化（application/json），无手工拼接 HTML/JS |
| S2.2 | N/A | 无富文本 |
| S2.3 | N/A | 无模板引擎 |
| S3.1 | N/A | 无外部 URL 请求 |
| S3.2 | N/A | 无 302 跳转 |
| S3.3 | N/A | 无外部 HTTP 调用 |
| S4.1 | N/A | 无命令执行（脚本未命中） |
| S4.2 | N/A | 无文件操作 |
| S5.1 | N/A | 无 XML 解析器处理用户输入（mapper XML 为静态资源） |
| S5.2 | N/A | 无 XPath |
| S6.1 | N/A | 无 Java 原生反序列化（脚本未命中） |
| S6.2 | ✅ | JSON 反序列化无 @JsonTypeInfo 多态 |
| S6.3 | ✅ | BizException.errorCode 已 `transient`（BizException.java:11） |
| S7.1 | N/A | 无文件上传 |
| S7.2 | N/A | 无路径拼接 |
| S7.3 | N/A | 无文件存储 |
| S8.1 | ✅ | `/api/**` 全量拦截（WebMvcConfig:22-23），登录态缺失由 Service 强制 TODO_004；本期 insert 无跨人资源访问 |
| S8.2 | ✅ | 创建操作使用 POST（TodoItemController:38） |
| S8.3 | ⚠️ | **P2-4**：记录 ID 为自增可预测（todo_item.sql:6）；系分 5.1.1.1 明确"整形单列自增主键"，且本期无按 ID 查询/修改接口、数据个人私有，按 spec 决策不升 P1；后续查询功能落地时评估是否需要不可预测 ID |
| S8.4 | N/A | 无 Cookie（登录态由网关注入 Header） |
| S9.1 | ✅ | DB 口令走环境变量 `${MYSQL_PASSWORD:}`（application.yml:11），无硬编码（脚本未命中业务代码） |
| S9.2 | ✅ | 日志仅记 ID/tenantId/creatorId/nameLen/descLen（TodoServiceImpl:69-82），不落名称/描述内容；备注：GlobalExceptionHandler:49,62 打印 `e.getMessage()` 属框架层异常信息，含用户内容片段概率低，保持关注即可 |
| S9.3 | N/A | HTTPS 由 LB/网关层终结（系分 2.2），应用内无加密算法 |
| S9.4 | N/A | 无随机数（脚本未命中） |
| S10.1 | N/A | CSRF 防护属网关/会话层职责，系分未要求应用内实现；接口为内部 oneapi 接入 |
| S10.2 | ✅ | 未配置任何 CORS 通配（脚本未命中） |
| S10.3 | N/A | 无 URL 跳转 |

---

## Step 5 — 自定义扩展检查（产物 E）

| ID | 状态 | 备注 |
|----|------|------|
| U1.1 | ⚠️ | 示例项（非强制）：Controller 校验采用手工 `checkCreateRequest` 而非 `@Valid` 注解，与系分"Ctrl 层完成 R01/R02"一致且已全覆盖，仅作风格参考 |
| U1.2 | N/A | 未启用 |
| U1.3 | N/A | 未启用 |
| U2.1 | N/A | 未启用 |
| U2.2 | N/A | 未启用 |
| U2.3 | N/A | 未启用 |

> 结论：`N/A(未启用自定义规则)`，U1.1 为示例项仅备注不计数。

---

## 终检（防漏检）

- [x] 执行队列 22 个 Java 文件 Step2/Step3/G/S 各列均非 `⬜`（9 个非 Java 标注 `跳过` 并在 Step 4 核销相关 S/G 项）
- [x] Step 2 的 11 个 REQ 均非 `⬜`（全部 ✅，含 2 条落地方式备注）
- [x] Step 3 的 A1–A7 均非 `⬜`
- [x] Step 4 全部 B001–B081/M001–M027/I001–I010 与 G/S ID 均非 `⬜`（N/A 均写明原因）
- [x] Step 5 全部 U* ID 均非 `⬜`
- [x] 所有 `❌/⚠️` 已写入 report（P1-1、P1-2、P2-1~P2-6，均含 ID + path:line）
