# Code Review Checklist

> **Change** `todo（待办事项新增）` · **分支/Commit** `task/DEV-d885ee0d-78e2-11f1-8f3f-75954cb1c56f-1863cac2-4032-44fe-8a44-ce7f7d68527f` / `f192212` · **日期** `2026-12-01`
>
> **AI**：唯一进度源；状态仅用 `⬜` `✅` `❌` `⚠️` `N/A`。已先运行 `scan-all-rules.sh`（52/222 条，No findings）。

---

## Step 1 — 执行队列（产物 A）

| # | 文件（仓库相对路径） | 归属原因 | Step2 | Step3 | 总状态 |
|---|----------------------|----------|-------|-------|--------|
| 1 | `src/main/java/com/example/todo/TodoApplication.java` | 启动类 | ✅ | ✅ | ✅ 已审 |
| 2 | `src/main/java/com/example/todo/common/constant/TodoErrorCode.java` | 错误码 | ✅ | ✅ | ⚠️ 已审（P2 命名） |
| 3 | `src/main/java/com/example/todo/common/context/LoginContext.java` | 登录上下文模型 | ✅ | ✅ | ✅ 已审 |
| 4 | `src/main/java/com/example/todo/common/context/LoginContextHolder.java` | ThreadLocal 持有器 | ✅ | ✅ | ⚠️ 已审（P1 集成缺口） |
| 5 | `src/main/java/com/example/todo/common/enums/TodoStatusEnum.java` | 状态枚举 | ✅ | ✅ | ✅ 已审 |
| 6 | `src/main/java/com/example/todo/common/exception/BusinessException.java` | 业务异常 | ✅ | ✅ | ✅ 已审 |
| 7 | `src/main/java/com/example/todo/common/exception/GlobalExceptionHandler.java` | 全局异常 | ✅ | ✅ | ❌ 已审（P0） |
| 8 | `src/main/java/com/example/todo/common/result/Result.java` | 统一出参 | ✅ | ✅ | ⚠️ 已审（P2 文案） |
| 9 | `src/main/java/com/example/todo/controller/TodoController.java` | REST 控制器 | ✅ | ✅ | ❌ 已审（P0 触发点） |
| 10 | `src/main/java/com/example/todo/dao/mapper/TodoMapper.java` | Mapper 接口 | ✅ | ✅ | ✅ 已审 |
| 11 | `src/main/java/com/example/todo/model/do/TodoDO.java` | 数据对象 | ✅ | ✅ | ✅ 已审 |
| 12 | `src/main/java/com/example/todo/model/dto/TodoCreateRequest.java` | 请求 DTO | ✅ | ✅ | ⚠️ 已审（P2 双源真值） |
| 13 | `src/main/java/com/example/todo/model/dto/TodoCreateResult.java` | 结果 DTO | ✅ | ✅ | ✅ 已审 |
| 14 | `src/main/java/com/example/todo/service/TodoService.java` | 服务接口 | ✅ | ✅ | ✅ 已审 |
| 15 | `src/main/java/com/example/todo/service/impl/TodoServiceImpl.java` | 服务实现 | ✅ | ✅ | ⚠️ 已审（P1/P2） |
| 16 | `src/test/java/com/example/todo/service/impl/TodoServiceImplTest.java` | 单元测试 | ✅ | ✅ | ⚠️ 已审（P2 边界） |
| — | `pom.xml` / `application.yml` / `TodoMapper.xml` / `schema.sql` / `.gitignore` | 非 Java | 跳过 | 跳过 | 跳过（随 Java 核对） |

- 守卫：含 `.java` 文件，继续审查。无二进制文件。

---

## Step 2 — 功能（产物 B）

| REQ | Scenario | Spec证据（原文/章节） | 关联文件 | 状态 | 代码证据 |
|-----|----------|----------------------|----------|------|----------|
| REQ-F01 | POST /api/todo/create | design 4.1 W01 | `TodoController.java` | ✅ | `:20,35-36` |
| REQ-F01 | 名称去空格非空（R01/TODO_001） | design 5.1.3 R01 | `TodoServiceImpl.java` | ✅ | `:70-75,97-99` + 单测 |
| REQ-F01 | 长度 ≤100/≤1000（R02） | design 5.1.3 R02 | `TodoServiceImpl.java` | ✅ | `:100-105` |
| REQ-F01 | 登录态注入 tenant/user（R03） | design 5.1.3 R03 / 6.4.2 | `TodoServiceImpl.java` | ✅ | `:48-51,118-119` |
| REQ-F01 | 系统填充 status=PENDING+时间（R04） | design 5.1.3 R04 | `TodoServiceImpl.java` / `TodoMapper.xml` | ✅ | `:122` / `:25-34` |
| REQ-F01 | 出参 {code,msg,data} 含 id | design 5.0 / 5.1.2 | `Result.java` / `TodoController.java` | ✅ | `:39-41` / `:37` |
| REQ-F01 | HTTP 层校验失败返回 TODO_001/002/003 | design 5.1.2 / 异常场景表 | `GlobalExceptionHandler.java` | ❌ | `:38-41` 兜底吞 MethodArgumentNotValidException → TODO_004（P0） |

---

## Step 3 — 可读性检查（产物 C）

| ID | 检查项 | 状态 | 备注 |
|----|--------|------|------|
| A1 | 源文件格式 | ✅ | 无 Tab（脚本已扫） |
| A2 | 源文件结构/import 顺序 | ✅ | 无 `import *`（脚本已扫） |
| A3 | 代码样式 | ✅ | 无超 120 行（脚本已扫） |
| A4 | 命名规范 | ⚠️ | `TodoErrorCode` 未带 Enum 后缀，与 `TodoStatusEnum` 不一致（P2） |
| A5 | 编码实践 | ✅ | `@Override` 齐全，无空 catch |
| A6 | 特定元素样式 | ✅ | 修饰符顺序/字面量合规 |
| A7 | Javadoc 规范 | ✅ | public 类/方法均有；getter/setter 豁免 |

---

## Step 4 — 可靠性检查（产物 D）

### 4.1 Bug 模式（`bug-pattern-checklist.md`）

> 脚本已扫 B005/B008/B010/B012/B013/B017/B022/B023/B026/B028/B036/B049/B051/B052/B056/B059/B061/B062/B063/B066/B067/B071/B073/B074/B076 + M003/M004/M007/M016/M022/M027 + I001/I004：No findings。

| ID | 状态 | 备注 |
|----|------|------|
| B001 | N/A | 无字面量 parse/of 调用 |
| B002 | N/A | 无数组 `equals` |
| B003 | N/A | 无 `Arrays.fill` |
| B004 | N/A | 无数组 `toString` |
| B005 | ✅ | 脚本已扫无命中 |
| B006 | N/A | 使用 AssertJ，无 `assertEquals` |
| B007 | N/A | 无 catch Throwable |
| B008 | ✅ | 脚本已扫（无 Executors） |
| B009 | N/A | 无移位运算 |
| B010 | ✅ | 脚本已扫（无 BigDecimal(double)） |
| B011 | N/A | 无包装类型 `==` |
| B012 | ✅ | 脚本已扫 |
| B013 | ✅ | 脚本已扫 |
| B014 | N/A | 无集合查询异类型 |
| B015 | N/A | 无 toArray |
| B016 | N/A | 无 Comparable 实现 |
| B017 | ✅ | 脚本已扫 |
| B018 | N/A | 无数值三目提升 |
| B019 | N/A | 无 Money |
| B020 | N/A | 无编译期乘法溢出 |
| B021 | N/A | 无 Jedis |
| B022 | ✅ | 脚本已扫（无 SimpleDateFormat） |
| B023 | ✅ | 脚本已扫（无 DeadException） |
| B024 | N/A | 无 Thread |
| B025 | N/A | 无双括号初始化 |
| B026 | ✅ | 脚本已扫 |
| B027 | N/A | 无自定义 equals |
| B028 | ✅ | 脚本已扫 |
| B029 | ✅ | setter 赋值字段一致 |
| B030 | N/A | 无浮点 `==` |
| B031 | N/A | 无 String.format |
| B032 | N/A | 无注解 getClass |
| B033 | N/A | 无 Unsafe |
| B034 | N/A | 无 Hashtable |
| B035 | N/A | 无恒等二元表达式 |
| B036 | ✅ | 脚本已扫 |
| B037 | N/A | 无可变参数三目 |
| B038 | N/A | 无递归 |
| B039 | N/A | 无 indexOf 颠倒 |
| B040 | N/A | 无 isInstance |
| B041 | N/A | 无手工 JDBC |
| B042 | N/A | JUnit5 |
| B043 | N/A | 无内部类 @Test |
| B044 | N/A | JUnit5 |
| B045 | N/A | 无 synchronized |
| B046 | N/A | 无循环 |
| B047 | N/A | 无数值 compare |
| B048 | N/A | 无 Math.round |
| B049 | ✅ | 脚本已扫 |
| B050 | N/A | 无日期格式化字符串 |
| B051 | ✅ | 脚本已扫 |
| B052 | ✅ | 脚本已扫 |
| B053 | ✅ | 使用 `assertThatThrownBy` |
| B054 | N/A | 无 EqualsTester |
| B055 | ✅ | `when().thenReturn/thenAnswer`、`verify` 用法正确 |
| B056 | ✅ | 脚本已扫 |
| B057 | N/A | 无增强 for 修改集合 |
| B058 | N/A | 无集合自身作参数 |
| B059 | ✅ | 脚本已扫 |
| B060 | N/A | 无拆箱三目 |
| B061 | ✅ | 脚本已扫 |
| B062 | ✅ | 脚本已扫 |
| B063 | ✅ | 脚本已扫 |
| B064 | N/A | 无 Optional `==` |
| B065 | N/A | 无 Pojo 自赋值 |
| B066 | ✅ | 脚本已扫 |
| B067 | ✅ | 脚本已扫 |
| B068 | N/A | 无自赋值 |
| B069 | N/A | 无 compareTo |
| B070 | N/A | 无自定义 equals |
| B071 | ✅ | 脚本已扫 |
| B072 | N/A | 无 Stream.toString |
| B073 | ✅ | 脚本已扫 |
| B074 | ✅ | 脚本已扫 |
| B075 | N/A | 无 for 循环 |
| B076 | ✅ | `@Transactional` 在 public 方法 |
| B077 | N/A | 无 catch Throwable |
| B078 | N/A | 无 Truth |
| B079 | ✅ | `@Mock` 未显式赋值 |
| B080 | ✅ | 单测含 `assertThat` |
| B081 | N/A | 无集合原地修改 |
| M001 | N/A | 无重复条件判断 |
| M002 | N/A | 无 instanceof |
| M003 | ✅ | 脚本已扫（无包装构造器） |
| M004 | ✅ | 脚本已扫（无 printStackTrace） |
| M005 | N/A | 无内部类 |
| M006 | N/A | 无编译期布尔 |
| M007 | ✅ | 脚本已扫（无空 catch） |
| M008 | N/A | 无 equals 重写 |
| M009 | N/A | 无异类型 equals |
| M010 | N/A | 无位运算 |
| M011 | N/A | 无 switch |
| M012 | N/A | 无 finally return/throw |
| M013 | N/A | 无浮点强转 |
| M014 | N/A | 无枚举 getClass |
| M015 | N/A | 无继承字段隐藏 |
| M016 | ✅ | 脚本已扫（无 now() 默认时区） |
| M017 | ✅ | JUnit5 `@Test` |
| M018 | N/A | 无 lock |
| M019 | N/A | 无枚举 switch |
| M020 | ✅ | `@Override` 齐全 |
| M021 | N/A | 无 equals |
| M022 | ✅ | 脚本已扫 |
| M023 | N/A | 无对象打印 |
| M024 | N/A | 无 Optional.get |
| M025 | ✅ | `LoginContextHolder` final 且成员 private |
| M026 | ✅ | `@Mock` 非 static |
| M027 | ✅ | `ThreadLocal` 为 `static final` |
| I001 | ✅ | 使用 `assertThatThrownBy`+错误码断言（优于 expected） |
| I002 | N/A | 无 @DoNotMock |
| I003 | N/A | 无 @AutoValue |
| I004 | ✅ | 脚本已扫（无 java.util.Date） |
| I005–I010 | N/A | JUnit5，无对应特性 |

### 4.2 可靠性（`reliability-checklist.md`）

| ID | 状态 | 备注 |
|----|------|------|
| G1.1 | N/A | 单条独立插入，无先读后写竞争 |
| G1.2 | N/A | 无加锁后更新 |
| G1.3 | N/A | 无乐观锁 |
| G1.4 | N/A | 无多资源加锁 |
| G2.1 | N/A | 设计 5.1.3 明确无需幂等键（独立新增、允许同名重复） |
| G2.2 | N/A | 无重试/MQ 重投 |
| G2.3 | N/A | 无幂等键约定 |
| G3.1 | N/A | 无跨库分布式事务 |
| G3.2 | ✅ | 单 SQL，无外部 I/O 在事务内 |
| G4.1 | ✅ | 简单 INSERT，业务逻辑在代码 |
| G4.2 | ✅ | 无 WHERE 索引函数转换 |
| G4.3 | ✅ | 无列表查询 |
| G5.1 | N/A | 无 MQ |
| G6.1 | N/A | 无缓存 |
| G6.2 | N/A | 无缓存 |
| G7.1 | N/A | 无调度任务 |
| G7.2 | N/A | 无调度任务 |
| G8.1 | ✅ | 异常均有处理/日志/抛出 |
| G8.2 | N/A | 无强依赖外部非核心调用 |
| G8.3 | ✅ | 无 I/O 句柄 |
| G8.4 | N/A | 无线程池 |
| G8.5 | ⚠️ | ThreadLocal 生产侧无 `set()` 调用方、无 `finally remove()` 时机（P1，见报告 §7） |
| G8.6 | N/A | 无 Executors（脚本 B008 已扫） |
| G9.1 | N/A | 无直接外部调用（DB 经 MyBatis） |
| G9.2 | N/A | 无直接外部调用 |
| G9.3 | N/A | 无重试 |
| G10.1 | ✅ | `data=null` 仅表示无数据，异常用 code 区分 |
| G10.2 | ✅ | 全新接口无存量契约 |
| G11.1 | ✅ | 7 个单测均有断言 |
| G11.2 | ⚠️ | 未覆盖恰好 100/1000 边界与 Controller 层映射（P2） |
| G11.3 | ✅ | title null/blank、无登录态均有防御 |
| G11.4 | N/A | 无数值/金额运算 |
| G12.1 | N/A | 无资损场景 |
| G12.2 | N/A | 无资损场景 |
| G13.1 | ✅ | 系统异常 ERROR、正常流程 INFO |
| G14.1 | N/A | 无金额 |
| G14.2 | ✅ | tenant_id 来自登录上下文，非请求参数 |
| G14.3 | N/A | 单地域内部应用，无跨区展示 |
| G14.4 | N/A | 无 DateTimeFormatter |
| G15.1 | ✅ | 全新建表，无 DROP/CHANGE（脚本已扫） |
| G15.2 | N/A | 全新接口 |
| G15.3 | N/A | 全新接口无切换需求 |
| G16.1 | ⚠️ | 无调用量/耗时埋点，仅基础日志（P2，见报告 §8） |
| G16.2 | ✅ | 系统异常日志含异常栈（脚本已扫无空 catch） |
| G16.3 | ✅ | 业务异常不记日志可接受（返回明确错误码），系统异常 ERROR |
| G16.4 | ✅ | 无空 catch/printStackTrace |
| G17.1 | ⚠️ | 设计 7.3 接口级开关未落地（P2，见报告 §8） |
| G17.2 | N/A | 核心链路无外部依赖降级需求 |
| G17.3 | N/A | 全新建表无数据迁移/回滚脚本需求 |

### 4.3 安全（`security-checklist.md`）

| ID | 状态 | 备注 |
|----|------|------|
| S1.1 | ✅ | SQL 全 `#{}`（脚本已扫） |
| S1.2 | N/A | 无 order by/动态表名 |
| S1.3 | N/A | 无 like/in 查询 |
| S2.1 | N/A | 无 HTML/JS 输出 |
| S2.2 | N/A | 无富文本 |
| S2.3 | N/A | 无模板引擎 |
| S3.1 | N/A | 无外部 URL 请求 |
| S3.2 | N/A | 无跳转 |
| S3.3 | N/A | 无外部请求 |
| S4.1 | ✅ | 无命令执行（脚本已扫） |
| S4.2 | N/A | 无文件操作 |
| S5.1 | N/A | 无 XML 解析 |
| S5.2 | N/A | 无 XPath |
| S6.1 | N/A | 无反序列化 |
| S6.2 | N/A | 无 JSON 多态 |
| S6.3 | N/A | 无敏感字段 |
| S7.1 | N/A | 无文件上传 |
| S7.2 | N/A | 无文件路径 |
| S7.3 | N/A | 无文件存储 |
| S8.1 | ⚠️ | 接口鉴权依赖统一认证拦截器，生产无注入点（P1，见报告 §7） |
| S8.2 | ✅ | 增操作使用 POST |
| S8.3 | N/A | 仅创建，id 自增无暴露 |
| S8.4 | N/A | 无 Cookie 处理 |
| S9.1 | ✅ | 无硬编码密钥（脚本已扫；密码走环境变量） |
| S9.2 | ✅ | 日志不打印描述内容；错误日志打印 title（业务文本，低风险） |
| S9.3 | N/A | 内部部署，传输加密由网关负责 |
| S9.4 | N/A | 无随机数 |
| S10.1 | N/A | 内部 oneapi，无 CSRF 场景 |
| S10.2 | N/A | 无 CORS 配置（脚本已扫） |
| S10.3 | N/A | 无 URL 跳转 |

---

## Step 5 — 自定义扩展检查（产物 E）

| ID | 状态 | 备注 |
|----|------|------|
| U1.1 | N/A | 示例项，未启用自定义规则 |
| U1.2 | N/A | 未启用 |
| U1.3 | N/A | 未启用 |
| U2.1 | N/A | 未启用 |
| U2.2 | N/A | 未启用 |
| U2.3 | N/A | 未启用 |

---

## 终检（防漏检）

- [x] 执行队列 16 个 `.java` 文件 Step2/Step3 均非 `⬜`，非 Java 标跳过
- [x] Step 2 每个 REQ/Scenario 均非 `⬜`
- [x] Step 3 A1–A7 均非 `⬜`
- [x] Step 4 G/S 与 B001–B081 / M001–M027 / I001–I010 均非 `⬜`
- [x] Step 5 U* 均非 `⬜`（未启用自定义规则）
- [x] 所有 ❌/⚠️ 已写入 report 并含 ID + `path:line`
