# Code Review Checklist

> **Change** 内部待办事项记录（最小闭环：新增待办） · **分支/Commit** `task/DEV-d885ee0d-78e2-11f1-8f3f-75954cb1c56f-46e129b2-f0ca-41eb-981c-d46c774235f2` / `c1e5026` · **日期** `2026-12-15`
>
> **AI**：唯一进度源；状态仅用 `⬜` `✅` `❌` `⚠️` `N/A`。
> **完成标准**：所有核销项必须从 `⬜` 变为其他状态；`N/A` 需写原因。

> **⚠️ 语言适配声明（Java 守卫触发）**：本次变更**不含任何 `.java` 文件**（26 个变更文件全部为 Go / SQL / HTML / Markdown）。技能的 Java 守卫按其内部约定应终止审查；但依据本任务的最高优先级硬性约束（① `<outputs_content>` 产物强制输出、② 全流水线禁止阻塞等待人工确认），本节点将技能的 SDD 结构化审查方法论（Step 1–5、P0/P1/P2 分级、逐文件核销）**适配到 Go 代码**继续执行：
> - `scan-all-rules.sh` 预扫已对变更目录执行（`cmd/todo-server internal/todo internal/webconsole db`）：**输出 `No findings. 52/222 rules scanned`**——52 条可程序化规则均为 Java 语法模式，对 Go 源码无匹配（详见 Step 4 备注）；
> - Java 语言专属条目（A6/A7、B\*/M\*/I\* 全部、G/S 中 Java 专属信号）核销为 `N/A(语言不适用)`；
> - 语言无关条目（可靠性/安全概念等价物）逐条人工核对，命中写 `path:line`；
> - 该适配与编码节点（impl.md 决策 D1：系分第 2 章明确否决 Java Spring Boot、仓库纯 Go 现状）一脉相承。

---

## Step 1 — 执行队列（产物 A）

> **列说明（适配）**：原模板的逐文件 G1–G17/S1–S10 列矩阵为 Java 文件设计（非 Java 文件统一标 `跳过`）。因本次全部文件非 Java，为避免整表退化为空转，逐文件矩阵改为 **Step4 结论总列**，G/S 逐条 ID 核销统一在 §4.2/§4.3 全局表完成（每条 ID 均覆盖其涉及的文件），核销完整性由 §终检保障。

| # | 文件（仓库相对路径） | 归属原因 | Step2 | Step3 | Step4 | 总状态 |
|---|----------------------|----------|-------|-------|-------|--------|
| 1 | `.agents/20261215-目标_帮助用户记录日常待办事项_核心功能/design.md` | 系分文档（REQ 唯一来源） | 跳过 | 跳过 | 跳过 | 跳过（spec 来源，非被审源码） |
| 2 | `.agents/20261215-目标_帮助用户记录日常待办事项_核心功能/impl.md` | 编码实现报告 | 跳过 | 跳过 | 跳过 | 跳过（过程文档，非被审源码） |
| 3 | `cmd/todo-server/main.go` | 进程入口（DB 装配/连接池/优雅退出） | ✅ | ✅ | ⚠️ | ⚠️ 已审有问题（R5 S9.1 / R6 日志通道） |
| 4 | `db/todo_item.sql` | todo_item 建表 DDL（5.1.1.1） | ✅ | ✅ | ✅ | ✅ 已审 |
| 5 | `go.mod` | 模块定义（mysql 驱动依赖） | ✅ | ✅ | ✅ | ✅ 已审 |
| 6 | `go.sum` | 依赖校验（自动生成） | 跳过 | 跳过 | 跳过 | 跳过（`go build` 依赖解析验证通过，等价核销） |
| 7 | `internal/todo/model.go` | TodoItem 实体 | ✅ | ✅ | ✅ | ✅ 已审 |
| 8 | `internal/todo/errors.go` | 错误码/业务错误 | ✅ | ✅ | ✅ | ✅ 已审 |
| 9 | `internal/todo/validate.go` | R01/R02 校验 | ✅ | ✅ | ✅ | ✅ 已审 |
| 10 | `internal/todo/repository.go` | DAO 接口 | ✅ | ✅ | ✅ | ✅ 已审 |
| 11 | `internal/todo/mysql_repository.go` | MySQL 参数化 INSERT（R04） | ✅ | ✅ | ✅ | ✅ 已审 |
| 12 | `internal/todo/service.go` | S01 业务服务 | ✅ | ✅ | ✅ | ✅ 已审 |
| 13 | `internal/todo/handler.go` | W01 HTTP 入口 | ✅ | ✅ | ⚠️ | ⚠️ 已审有问题（R1 S10.1；R4 关联） |
| 14 | `internal/todo/auth.go` | 登录拦截（R03） | ✅ | ✅ | ✅ | ✅ 已审 |
| 15 | `internal/todo/switch.go` | 创建开关（7.3） | ✅ | ✅ | ⚠️ | ⚠️ 已审有问题（R2 G17.1） |
| 16 | `internal/todo/access_log.go` | 访问日志中间件 | ✅ | ✅ | ⚠️ | ⚠️ 已审有问题（R3 G16.1；R7 小项） |
| 17 | `internal/todo/server.go` | 路由与中间件装配 | ✅ | ✅ | ✅ | ✅ 已审 |
| 18 | `internal/webconsole/console.go` | 表单页处理器 | ✅ | ✅ | ✅ | ✅ 已审 |
| 19 | `internal/webconsole/index.html` | 新增待办表单页 | ✅ | ✅ | ⚠️ | ⚠️ 已审有问题（R1 S10.1 关联：fetch 无 CSRF token） |
| 20 | `internal/todo/fakes_test.go` | 测试替身/断言工具 | ✅ | ✅ | ✅ | ✅ 已审 |
| 21 | `internal/todo/validate_test.go` | R01/R02 边界测试 | ✅ | ✅ | ✅ | ✅ 已审 |
| 22 | `internal/todo/service_test.go` | S01 测试 | ✅ | ✅ | ✅ | ✅ 已审 |
| 23 | `internal/todo/handler_test.go` | W01 全分支测试 | ✅ | ✅ | ✅ | ✅ 已审 |
| 24 | `internal/todo/auth_test.go` | 登录拦截测试 | ✅ | ✅ | ✅ | ✅ 已审 |
| 25 | `internal/todo/server_test.go` | 路由链/真实 TCP 测试 | ✅ | ✅ | ✅ | ✅ 已审 |
| 26 | `internal/todo/access_log_test.go` | 访问日志测试 | ✅ | ✅ | ✅ | ✅ 已审 |
| 27 | `internal/todo/mysql_repository_test.go` | R04 参数化守卫测试 | ✅ | ✅ | ✅ | ✅ 已审 |

> 队列共 27 项（对应 git 变更 26 文件 + impl.md 未单列变更清单中的 go.sum 已计入）；跳过 3 项（均写明原因），其余 24 项全部完成 Step 2→3→4→5 核销，`⬜ 待审` 为 0。

---

## Step 2 — 功能（产物 B）

> REQ 全部提取自 `design.md`（系分 v1.0）原文；不发明 change 外功能点。功能性不符统一标 **P0**。

| REQ | Scenario | Spec证据（原文/章节） | 关联文件 | 状态 | 代码证据（文件/测试/接口） |
|-----|----------|----------------------|----------|------|----------------------------|
| REQ-01 | Given 登录用户 When POST /api/todo/item 携带名称描述 Then 落库并返回 id+gmt_create | 「核心功能：新增待办事项——录入事项名称（必填）与描述（选填），保存成功后返回记录标识」+ W01（4.1/5.1.2）+ S01（4.3） | `internal/todo/handler.go` `service.go` `mysql_repository.go` | ✅ | handler.go:68-127 → service.go:45-67 → mysql_repository.go:24-34；server_test.go:125-166 真实 TCP 往返返回 `{code:OK,data:{id,gmt_create}}` |
| REQ-02 | Given title 为空白/超长 When 创建 Then 400/TODO_001 不落库 | R01「title 必填，去首尾空白后长度 1~128 字符…返回 400 / TODO_001」 | `internal/todo/validate.go` | ✅ | validate.go:17-23；validate_test.go:52-74（0/空白/128/129）；handler_test.go:87-125 校验失败 svc.calls=0 |
| REQ-03 | Given description > 2048 字符 When 创建 Then 400/TODO_002 | R02「description 长度 ≤ 2048 字符…返回 400 / TODO_002」 | `internal/todo/validate.go` | ✅ | validate.go:26-31（RuneCount 按字符）；validate_test.go:104-112（2048/2049） |
| REQ-04 | Given 未登录或 body 携带 creator 字段 When 创建 Then 401/TODO_003 或忽略入参 creator | R03「creator_id 取自登录态，禁止入参传入…入参携带 creator 类字段一律忽略」+ 6.4.2.3 | `internal/todo/auth.go` `handler.go` | ✅ | auth.go:18-29（X-User-Id 校验+注入 ctx）；handler.go:23-26 仅声明 title/description；handler_test.go:69-85（creator_id/creator/userId 全被忽略）；auth_test.go:40-84（401） |
| REQ-05 | Given 任意用户输入 When 落库 Then SQL 一律参数化预编译 | R04「SQL 一律参数化预编译，禁止字符串拼接…违规属缺陷并由测试拦截」 | `internal/todo/mysql_repository.go` | ✅ | mysql_repository.go:10,25-26 常量 SQL + ExecContext 占位符；mysql_repository_test.go:10-26 守卫测试（5 占位符+显式列名） |
| REQ-06 | Given 内容相同 When 重复创建 Then 允许（不去重） | R05「内容相同的待办允许重复创建（不去重）」+ A06 | `db/todo_item.sql` | ✅ | DDL 无唯一约束；Service/Repository 无去重逻辑（service.go:45-67 直插） |
| REQ-07 | Given 任一响应 When 输出 Then `{code,msg,data}`、成功 OK、data 空对象、错误码 TODO_{SEQ} | 5.0「通用出参结构…code 成功固定 OK」「错误码格式 {MODULE}_{SEQ}」 | `internal/todo/errors.go` `handler.go` | ✅ | errors.go:7-24（TODO_001~999+补充 004/998）；handler.go:36-40,139-149；access_log_test.go:95-106（data 空对象） |
| REQ-08 | Given 建表 When 执行 DDL Then 字段/索引/引擎/字符集与 5.1.1.1 一致 | 5.1.1.1 表结构（id/title/description/creator_id/gmt_create/gmt_modified + pk/idx） | `db/todo_item.sql` | ✅ | DDL 逐字段比对一致：BIGINT 自增 PK、VARCHAR(128/2048/64)、DATETIME×2、`idx_todo_item_creator(creator_id,gmt_create)`、InnoDB+utf8mb4 |
| REQ-09 | Given 超大请求体/DB 慢写 When 处理 Then 64KB 上限、2s 写超时、连接池上限、优雅退出 | 6.3「请求体上限 64KB…DB 写超时 2s；连接池上限（如 20）+ 获取超时快速失败；进程优雅退出」 | `internal/todo/handler.go` `service.go` `cmd/todo-server/main.go` | ✅ | handler.go:81-91（MaxBytesReader+测试 70KB→400）；service.go:11,61-62（2s ctx）；main.go:35-40（池 20/10/30m/5m）+83-105（SIGINT/SIGTERM+Shutdown 10s） |
| REQ-10 | Given 未登录访问 /api/** 任意路径 When 请求 Then 401/TODO_003 | 6.4.2.3「/api/** 全路径由统一拦截器校验登录态…未登录返回 401/TODO_003」 | `internal/todo/server.go` `auth.go` | ✅ | server.go:22（`root.Handle("/api/", RequireLogin(api))`）；server_test.go:47-69（无头 401）、88-102（登录后未知路径 404，拦截顺序正确） |
| REQ-11 | Given 系统错误 When 记日志 Then 含 traceId 与 title 长度、不打印 description 正文 | 6.4.3.2「日志与埋点不打印 title/description 全文（仅长度、记录 id、错误码）」 | `internal/todo/handler.go` | ✅ | handler.go:114-119（trace_id/title_len/err）；handler_test.go:281-311 断言日志不含 description 正文 |
| REQ-12 | Given 任意请求 When 完成 Then 访问日志含用户标识/接口/耗时/结果码/traceId | 6.5「访问日志（用户标识、接口、耗时、结果码）+ ERROR 日志（含 traceId）」 | `internal/todo/access_log.go` | ✅ | access_log.go:35-58；access_log_test.go:18-91（透传/生成 traceId、字段断言） |
| REQ-13 | Given 开关关闭 When 创建 Then 503/「系统维护中」 | 7.3「开关止血：todo.create.enabled…关闭后创建入口返回系统维护中」 | `internal/todo/switch.go` `handler.go` | ⚠️ | handler.go:70-73 返回 503/TODO_998 ✅（handler_test.go:195-217）；**但开关仅 env 承载、运行期不可热更（R2/G17.1，P2）** |
| REQ-14 | Given 内部用户 When 打开表单页 Then 提交防抖、401 提示、结果展示 | A01「按 B/S Web 服务设计：内部 Web 控制台」+ 交互层说明 | `internal/webconsole/console.go` `index.html` | ✅ | index.html:49-87（preventDefault/防抖禁用按钮/401 提示/成功展示编号与时间）；server_test.go:104-123 |
| REQ-15 | Given 上线 When 可监控 Then 接口/DB 埋点输出至 metrics 平台 | 7.1「创建接口入口/出口埋点（接口名、调用结果 code、耗时）、DB INSERT 埋点…输出至内部 metrics 平台（A10）」 | `internal/todo/access_log.go` | ⚠️ | 指标数据以结构化访问日志承载（code/status/duration_ms ✅）；**metrics 平台直接导出未实现（R3，P2；A10 环境不可用，impl.md 已声明统计基于访问日志）** |
| REQ-16 | Given 上线 When 可灰度 Then 用户白名单逐步放开 | 7.2「采用②——按工号白名单开放入口」 | `internal/todo/switch.go` | ⚠️ | **白名单灰度未实现，以全局开关 TODO_CREATE_ENABLED 承接（R4/G15.3，P2；impl.md 附录 B-2 已记录替换路径）** |
| REQ-17 | Given 部署 When 传输与登录 Then HTTPS + SSO 复用（部署层） | 1「接口走内部网络 HTTPS」+ 6.4.1 复用内部统一登录 | （部署配置层，无代码） | N/A | 代码不涉及证书/账户体系（系分明确不自建账户）；A02 为部署侧假设，代码侧由 X-User-Id 透传承接，无反证 |

---

## Step 3 — 可读性检查（产物 C）

> 对照 `readability-checklist.md` A1–A7，按 Go 语言等价物核销（A6/A7 为 Java 专属条目）。

| ID | 检查项 | 状态 | 备注 |
|----|--------|------|------|
| A1 | 源文件格式 | ✅ | UTF-8；Go 以 gofmt 为准（`gofmt -l internal cmd` 无输出）；A1.3「禁止 Tab」为 Java 规约，Go 官方标准即 Tab 缩进——语言适配 |
| A2 | 源文件结构/import 顺序 | ✅ | 各文件 import 分组清晰：标准库 / 第三方 / 本地模块，组内有序、无通配导入（main.go:9-25、console.go:5-8 等） |
| A3 | 代码样式 | ✅ | gofmt 零差异；抽样行宽 ≤ ~110 字符（超 120 无）；大括号/换行符合 Go 惯例 |
| A4 | 命名规范 | ✅ | Go 惯例：导出 PascalCase（TodoHandler/RequireLogin）、包内 camelCase（writeJSON/fixedClock）、常量语义化（CodeOK/dbWriteTimeout）；A4.4 全大写下划线为 Java 规约（impl.md 附录 A 已声明偏差） |
| A5 | 编码实践 | ✅ | 无空 catch（Go 错误显式处理）；忽略错误处显式 `_ =`（handler.go:149、console.go:19，语义明确）；无 `finalize` 等价物滥用 |
| A6 | 特定元素样式 | N/A | Java 专属（数组括号/switch fall-through/修饰符顺序/long 字面量）；Go 代码无 switch 语句、无数组 C 风格声明 |
| A7 | Javadoc 规范 | N/A | Java 专属；Go 以导出符号 doc comment 承载：全部导出符号均有注释（CodeXxx/方法/类型逐一核对，model.go:8、errors.go:45 等） |

---

## Step 4 — 可靠性检查（产物 D）

### 4.0 自动化预扫记录（强制项）

`bash …/references/script/scan-all-rules.sh cmd/todo-server internal/todo internal/webconsole db` 终端完整输出：

```text
=== Step 4 Rule Scan (B/M/I + A/S/G) ===
Targets: cmd/todo-server internal/todo internal/webconsole db
Engine:  ripgrep


=== No findings. 52/222 rules scanned ===
EXIT=0
```

结论：脚本 52 条可程序化规则全部为 Java 语法/库特征（如 `printStackTrace`、`SimpleDateFormat`、`Executors.newCachedThreadPool`），对 Go/SQL/HTML 变更无匹配，无命中。脚本未覆盖项（全部条目）由 LLM 逐条人工核对如下。

### 4.1 Bug 模式（`bug-pattern-checklist.md`，120 条）

> 逐条核销。除下列标注「✅(等价)」的少数语言无关等价物已人工核对之外，其余全部为 **Java 语言/库专属缺陷模式**（依赖 JDK 类库语义），对 Go 变更不适用，统一 `N/A(Java 特定)`；其概念等价物已在 §4.2/§4.3 G/S 条目核销。

| ID | 状态 | 备注 |
|----|------|------|
| B001 | N/A | Java 特定（LocalDate.parse/UUID.fromString 字面量） |
| B002 | N/A | Java 特定（Arrays.equals） |
| B003 | N/A | Java 特定（Arrays.fill） |
| B004 | N/A | Java 特定（数组 toString） |
| B005 | N/A | Java 特定（asList 装箱） |
| B006 | N/A | Java 特定（JUnit 断言顺序） |
| B007 | N/A | Java 特定（catch Throwable 吞断言） |
| B008 | ✅(等价) | 无线程池创建（全仓库无 goroutine 池；唯一 goroutine 为 server 监听 main.go:87-90） |
| B009 | N/A | Java 特定（int 移位溢出） |
| B010 | N/A | Java 特定（BigDecimal） |
| B011 | N/A | Java 特定（包装类 ==） |
| B012 | N/A | Java 特定（Calendar 加 365 天） |
| B013 | N/A | Java 特定（Calendar.HOUR） |
| B014 | N/A | Java 特定（集合泛型不兼容 get） |
| B015 | N/A | Java 特定（toArray 参数） |
| B016 | N/A | Java 特定（Comparable 泛型） |
| B017 | N/A | Java 特定（this==null） |
| B018 | N/A | Java 特定（三目数值提升） |
| B019 | N/A | Java 特定（Money API） |
| B020 | N/A | Java 特定（常量乘法溢出；Go 无隐式截断） |
| B021 | N/A | Java 特定（Jedis） |
| B022 | ✅(等价) | 无共享可变格式化器（time.Time.Format 无状态、并发安全；timeLayout 为不可变常量） |
| B023 | N/A | Java 特定（new 异常未 throw；Go err 均显式返回） |
| B024 | N/A | Java 特定（Thread 未 start） |
| B025 | N/A | Java 特定（双括号初始化） |
| B026 | N/A | Java 特定（equals(null)） |
| B027 | N/A | Java 特定（equals 比较错属性） |
| B028 | N/A | Java 特定（commons DateUtil） |
| B029 | N/A | Java 特定（setter 赋错字段；Go 结构体字面量显式键名 service.go:53-59） |
| B030 | ✅(等价) | 无浮点相等比较（唯一浮点 duration_ms 仅用于日志输出 access_log.go:56） |
| B031 | ✅(等价) | 格式化占位符与参数匹配（fmt.Errorf("%w", err) 均成对：service.go:65、mysql_repository.go:28,32、main.go:95,102,113,124） |
| B032 | N/A | Java 特定（注解 getClass） |
| B033 | N/A | Java 特定（Unsafe/String 底层） |
| B034 | N/A | Java 特定（Hashtable.contains） |
| B035 | N/A | Java 特定（同对象二元运算） |
| B036 | N/A | Java 特定（IdentityHashMap） |
| B037 | N/A | Java 特定（varargs 条件装箱） |
| B038 | N/A | Java 特定（无条件递归；全仓库无递归调用） |
| B039 | N/A | Java 特定（indexOf 参数颠倒） |
| B040 | N/A | Java 特定（isInstance 不兼容类型） |
| B041 | ✅(等价) | database/sql 连接池自动回收：ExecContext 获取/归还连接，无需手工 close（mysql_repository.go:25）；db.Close 于进程退出 defer（main.go:67） |
| B042 | N/A | Java 特定（JUnit3） |
| B043 | N/A | Java 特定（JUnit 内部类） |
| B044 | N/A | Java 特定（JUnit3/4 混用） |
| B045 | N/A | Java 特定（包装类加锁；Go 无锁对象） |
| B046 | ✅(等价) | 无死循环风险（业务代码无循环；唯一循环为测试表驱动 for-range） |
| B047 | N/A | Java 特定（compare 精度损失） |
| B048 | N/A | Java 特定（Math.round 整型截断） |
| B049 | N/A | Java 特定（DD 日期格式；Go 布局 "2006-01-02" 无歧义） |
| B050 | ✅(等价) | timeLayout "2006-01-02 15:04:05" 为 24 小时制（Go 布局语义唯一，无 12/24 混淆，handler.go:16） |
| B051 | N/A | Java 特定（Boolean.getBoolean） |
| B052 | N/A | Java 特定（YYYY 周年；Go "2006" 即日历年） |
| B053 | N/A | Java 特定（MissingFail） |
| B054 | N/A | Java 特定（EqualsTester） |
| B055 | N/A | Java 特定（Mockito 用法） |
| B056 | N/A | Java 特定（asList 定长） |
| B057 | N/A | Java 特定（增强 for 修改集合） |
| B058 | N/A | Java 特定（集合传自身） |
| B059 | N/A | Java 特定（nCopies 参数颠倒） |
| B060 | N/A | Java 特定（三目 null 拆箱） |
| B061 | N/A | Java 特定（sun.misc.BASE64） |
| B062 | N/A | Java 特定（ClassLoader 强转） |
| B063 | N/A | Java 特定（javax.xml 移除） |
| B064 | N/A | Java 特定（Optional ==） |
| B065 | N/A | Java 特定（Pojo 自赋值） |
| B066 | N/A | Java 特定（Math.random 强转） |
| B067 | N/A | Java 特定（Random 取余） |
| B068 | N/A | Java 特定（变量自赋值） |
| B069 | N/A | Java 特定（compareTo 自身） |
| B070 | N/A | Java 特定（equals 自身） |
| B071 | N/A | Java 特定（size()>=0） |
| B072 | N/A | Java 特定（Stream.toString） |
| B073 | N/A | Java 特定（StringBuilder char 构造） |
| B074 | N/A | Java 特定（substring(0)） |
| B075 | ✅(等价) | 无 for 循环条件矛盾（无业务循环，见 B046） |
| B076 | N/A | Java 特定（@Transactional 非 public） |
| B077 | N/A | Java 特定（测试 catch Throwable） |
| B078 | N/A | Java 特定（isEqualTo 自身） |
| B079 | N/A | Java 特定（@Mock 显式赋值） |
| B080 | ✅(等价) | 全部测试均含断言（无仅调不通用例；32 个测试方法逐文件核对，均以 t.Fatalf/t.Errorf/assertBizError 收尾） |
| B081 | N/A | Java 特定（原地改新集合） |
| M001 | N/A | Java 特定（重复条件分支） |
| M002 | N/A | Java 特定（instanceof 父类） |
| M003 | N/A | Java 特定（包装类构造器） |
| M004 | ✅(等价) | 无「捕获后仅 printStackTrace」：错误均 slog 记录（handler.go:116）或包装上抛（service.go:65、mysql_repository.go:28） |
| M005 | N/A | Java 特定（内部类 static） |
| M006 | N/A | Java 特定（编译期布尔常量） |
| M007 | ✅(等价) | 无空 catch/空错误分支；唯一错误忽略点显式 `_ =` 且语义明确（handler.go:149、console.go:19） |
| M008 | N/A | Java 特定（equals/hashCode 契约；Go 无 Map 键语义依赖该契约） |
| M009 | N/A | Java 特定（不可能类型 equals） |
| M010 | N/A | Java 特定（位运算恒 0） |
| M011 | N/A | Java 特定（switch fall-through；代码无 switch 语句） |
| M012 | N/A | Java 特定（finally return） |
| M013 | N/A | Java 特定（类型转换优先级） |
| M014 | N/A | Java 特定（枚举 getClass） |
| M015 | N/A | Java 特定（子类隐藏字段） |
| M016 | ✅(等价) | time.Now() 使用进程本地时区——系分内部单时区工具（datetime+loc=Local 为 5.1.1.1 决策），非国际化场景；详见 G14.3 |
| M017 | N/A | Java 特定（缺 @Test） |
| M018 | N/A | Java 特定（lock/try 顺序；Go 无显式锁） |
| M019 | N/A | Java 特定（枚举 switch 缺 case） |
| M020 | N/A | Java 特定（@Override；Go 接口实现无注解语法） |
| M021 | N/A | Java 特定（equals 非重写） |
| M022 | N/A | Java 特定（Optional.of(null)） |
| M023 | N/A | Java 特定（Object.toString 打印） |
| M024 | N/A | Java 特定（Optional.get） |
| M025 | N/A | Java 特定（final 类 protected） |
| M026 | N/A | Java 特定（static @Mock） |
| M027 | N/A | Java 特定（ThreadLocal 声明；Go 无 ThreadLocal） |
| I001 | N/A | Java 特定（断言异常详情建议；Go 测试已断言错误码与消息 handler_test.go:111-116） |
| I002 | N/A | Java 特定（@DoNotMock） |
| I003 | N/A | Java 特定（@AutoValue） |
| I004 | N/A | Java 特定（java.util.Date） |
| I005 | N/A | Java 特定（JUnit3 中用 JUnit4） |
| I006 | N/A | Java 特定（setUp 缺 @Before） |
| I007 | N/A | Java 特定（tearDown 缺 @After） |
| I008 | N/A | Java 特定（DataProvider 不存在） |
| I009 | N/A | Java 特定（单测方法统计；已以 go test -v 计 55 个 RUN/32 方法替代） |
| I010 | N/A | Java 特定（容器 Runner） |

### 4.2 可靠性（`reliability-checklist.md`）

| ID | 状态 | 备注 |
|----|------|------|
| G1.1 | N/A | 纯 INSERT 无「先读后写」竞争（系分 5.1.3 并发控制：无锁并发、自增主键分配，方案①已论证） |
| G1.2 | N/A | 无 update 流程 |
| G1.3 | N/A | 无乐观锁 |
| G1.4 | N/A | 无多资源加锁 |
| G2.1 | ✅ | 写接口无幂等键为**系分明示豁免**（A07「不做服务端幂等键」+R05 允许重复），非缺陷；缓解：服务端不自动重试（service.go:61-66）+ 前端防抖（index.html:57-59） |
| G2.2 | ✅ | 重试/超时后不重复落库：无服务端自动重试（A07 明确；超时快速失败 500/TODO_999） |
| G2.3 | N/A | 无上游幂等键约定（A07） |
| G3.1 | N/A | 单语句 INSERT、无跨库（系分 5.1.3「单语句原子性由 InnoDB 保证」） |
| G3.2 | N/A | 无事务包装外部 I/O（无事务注解等价物） |
| G4.1 | ✅ | 业务逻辑全在代码层；SQL 仅一条参数化 INSERT 常量（mysql_repository.go:9-10） |
| G4.2 | N/A | 无 WHERE 查询（本期无读接口） |
| G4.3 | N/A | 无列表/分页查询 |
| G5.1 | N/A | 无 MQ（系分排除范围） |
| G6.1 | N/A | 无缓存（系分过度设计检查：不引入） |
| G6.2 | N/A | 无缓存双写 |
| G7.1 | N/A | 无定时任务 |
| G7.2 | N/A | 无调度任务 |
| G8.1 | ✅ | 异常路径完整：DB 错误→包装→500/TODO_999+ERROR 日志（handler.go:108-121）；无吞异常 |
| G8.2 | ✅ | 唯一下游 MySQL：2s 写超时（service.go:11,61）、连接池上限 20+5s ping（main.go:35-39） |
| G8.3 | ✅ | 资源释放：`defer db.Close()`（main.go:67）、resp/r.Body 由 net/http 管理；无泄漏点 |
| G8.4 | ✅ | 无线程池/调度器需 shutdown；HTTP server 优雅退出（main.go:92-105，SIGINT/SIGTERM+Shutdown 10s 排空） |
| G8.5 | N/A | 无 ThreadLocal 等价物（请求态经 context 显式传递 auth.go:26、access_log.go:46） |
| G8.6 | N/A | 无业务 goroutine 池 |
| G9.1 | ✅ | 外部调用（DB）错误区分成功/失败并映射错误码（500/TODO_999）；参数类与登录类独立 400/401（errors.go:7-35） |
| G9.2 | ✅ | 超时全覆盖：DB 写 2s（service.go:61）、HTTP Read/Write 10s（main.go:43-48）、启动 ping 5s（main.go:39）、Shutdown 10s |
| G9.3 | ✅ | 无重试前状态查询诉求（不重试，A07） |
| G10.1 | ✅ | 出参契约无 null 双语义：envelope 恒 `{code,msg,data}`，data 空时输出 `{}`（handler.go:139-142；测试 access_log_test.go:95-106） |
| G10.2 | N/A | 全新接口无旧调用方（系分 8 兼容性：不适用） |
| G11.1 | ✅ | 新逻辑 32 个测试方法均含断言（AAA+表驱动；`go test ./internal/... -count=1` 全过，55 RUN/0 FAIL） |
| G11.2 | ✅ | 边界覆盖：0/1/128/129（validate_test.go:27-74）、2048/2049（:91-112）、64KB/70KB（handler_test.go:170-193）、65 字符头（auth_test.go:48）、秒精度截断（service_test.go:94-110） |
| G11.3 | ✅ | 空值防御：creator 空白（service.go:47-49）、header 空/超长（auth.go:22）、body 空/坏 JSON/超限（handler.go:83-91）、nil enabled/logger（handler.go:52-57） |
| G11.4 | N/A | 无数值运算/金额字段（无溢出、除零、精度风险点） |
| G12.1 | N/A | 无资金/转账/库存场景 |
| G12.2 | ✅ | 止血手段存在：创建开关（switch.go）+ 应用回滚（纯新增变更，系分 7.3） |
| G13.1 | ✅ | 级别正确：访问日志 INFO（access_log.go:49）、系统错误 ERROR（handler.go:116、main.go:53）；业务 4xx 以访问日志 code 字段承载（系分 6.5 口径） |
| G14.1 | N/A | 无金额/币种 |
| G14.2 | N/A | 单租户，不引入 tenant_id（A05 系分决策） |
| G14.3 | ✅ | 时间存储：DATETIME（非 TIMESTAMP，DDL:10-11）+ DSN `loc=Local`（main.go:30）+ 出参本地时间字符串（handler.go:125）；内部单时区工具，无跨区展示诉求（系分 5.1.1.1/5.1.2） |
| G14.4 | N/A | 无国际化/跨区格式化场景 |
| G15.1 | ✅ | 全新表（`CREATE TABLE IF NOT EXISTS`，无删列/改列），向前兼容 |
| G15.2 | N/A | 无新旧接口共存 |
| G15.3 | ⚠️ | 止血/维护逻辑由开关控制 ✅（handler.go:70-73）；**用户白名单灰度未实现（R4，P2）** |
| G16.1 | ⚠️ | 指标数据存在：访问日志含 code/status/duration_ms/user_id（access_log.go:49-57，系分 6.5 统计口径基于访问日志）；**metrics 平台直接导出未实现（R3，P2，A10 环境不可用）** |
| G16.2 | ✅ | 异常路径 ERROR 日志含 trace_id（handler.go:116-119）；访问日志含 trace_id（access_log.go:50） |
| G16.3 | ✅ | 业务异常=访问日志 INFO+code（无 WARN 噪声）；系统异常=ERROR；正常=INFO |
| G16.4 | ✅ | 无空 catch；rand.Read 失败有兜底（access_log.go:70-76）；静态页写错误显式忽略（console.go:19，无补救动作） |
| G17.1 | ⚠️ | 开关存在且免发版读取（每请求实时读 env，switch.go:14-20）✅；**但运行中的进程环境不可外部热更，「秒级生效」依赖配置中心接入（R2，P2，impl.md 附录 B-2 已记录）** |
| G17.2 | ✅ | 降级预案：开关关闭→503/TODO_998「系统维护中」+ 页面兜底提示（index.html:77-79） |
| G17.3 | ✅ | 数据变更可回滚：纯新增（表保留、应用回滚即恢复，系分 7.3 已论证无存量兼容负担） |
| G18.1 | N/A | references/reliability-checklist.md 未定义 G18 章节（模板预留行无检查内容） |
| G18.2 | N/A | 同上 |
| G18.3 | N/A | 同上 |

### 4.3 安全（`security-checklist.md`）

| ID | 状态 | 备注 |
|----|------|------|
| S1.1 | ✅ | SQL 全参数化（mysql_repository.go:10,25-26）；守卫测试 mysql_repository_test.go:10-26 |
| S1.2 | N/A | 无 order by/group by/动态表名字段名 |
| S1.3 | N/A | 无 like/in 查询 |
| S2.1 | ✅ | 输出转义：前端全部 `textContent` 赋值（index.html:44-47,71-78，无 innerHTML/insertHTML）；API 出参 JSON 编码（handler.go:149） |
| S2.2 | N/A | 无富文本内容 |
| S2.3 | N/A | 无模板引擎（静态页 go:embed） |
| S3.1 | N/A | 无外部 URL 请求（服务端无出站 HTTP） |
| S3.2 | N/A | 无 302 跳转 |
| S3.3 | N/A | 无出站调用超时诉求 |
| S4.1 | N/A | 无系统命令拼接 |
| S4.2 | N/A | 无文件/图片操作 |
| S5.1 | N/A | 无 XML 解析 |
| S5.2 | N/A | 无 XPath |
| S6.1 | ✅ | encoding/json 标准库静态类型 Decode（handler.go:83），来源为网关后请求体；无自定义反序列化器 |
| S6.2 | ✅ | 无多态类型反序列化（Go 无 @JsonTypeInfo 等价面） |
| S6.3 | N/A | 出参仅 id/时间，无敏感字段序列化 |
| S7.1 | N/A | 无文件上传 |
| S7.2 | N/A | 无文件下载/路径拼接 |
| S7.3 | N/A | 无文件重命名存储 |
| S8.1 | ✅ | /api/** 全路径登录拦截（server.go:22+auth.go:18-29）；创建归属=登录者（creator 服务端注入 R03，handler_test.go:69-85 验证伪造无效） |
| S8.2 | ✅ | 仅注册 POST 路由，GET 访问 W01 路径 405（server.go:19；server_test.go:71-86） |
| S8.3 | N/A | 系分 5.1.4 选型①自增主键并返回 id（内部工具量级，spec 明示；impl.md 附录 A 声明不触 2^53 边界） |
| S8.4 | N/A | 应用不设 Cookie（登录态在网关侧，A02） |
| S9.1 | ⚠️ | **R5（P2）：默认 DSN 内置开发态凭证 `todo:todo@...`（main.go:30）；生产建议强制显式 TODO_DB_DSN** |
| S9.2 | ✅ | 日志不落敏感正文：ERROR 仅 title_len（handler.go:116-119），测试断言 description 不出现（handler_test.go:281-311）；user_id 为系分 6.5 允许的访问日志字段 |
| S9.3 | ✅ | 传输 HTTPS/存储明文为系分 6.4.3 部署层决策（低敏 A09；代码不涉及证书处理） |
| S9.4 | ✅ | traceId 用 crypto/rand（access_log.go:70-76） |
| S10.1 | ⚠️ | **R1（P1）：W01 写接口无 CSRF 防护——JSON 解码不校验 Content-Type/Origin（handler.go:83）；A02 Cookie 会话场景下 text/plain 跨站表单可伪造写入** |
| S10.2 | ✅ | 未设置任何 CORS 响应头（默认不跨域暴露；跨域 fetch 因预检失败被阻） |
| S10.3 | N/A | 无 URL 跳转 |

---

## Step 5 — 自定义扩展检查（产物 E）

> `customized-checklist.md` 仅含示例项（U1.1）且 U2 为空 → 整节 N/A(未启用自定义规则)。

| ID | 状态 | 备注 |
|----|------|------|
| U1.1 | N/A | 未启用自定义规则（清单为示例项） |
| U1.2 | N/A | 未启用自定义规则 |
| U1.3 | N/A | 未启用自定义规则 |
| U2.1 | N/A | 未启用自定义规则（U2 节为空） |
| U2.2 | N/A | 未启用自定义规则（U2 节为空） |
| U2.3 | N/A | 未启用自定义规则（U2 节为空） |

---

## 终检（防漏检）

- [x] 执行队列 27 项全部非 `⬜`（跳过 3 项均写明原因：design.md/impl.md 为文档、go.sum 为自动生成并经 build 等价核销）
- [x] Step 2 的 17 个 REQ 均非 `⬜`（14 ✅ / 3 ⚠️ / 1 N/A 部署层）
- [x] Step 3 的 A1–A7 均非 `⬜`（5 ✅ / 2 N/A 语言适配）
- [x] Step 4 全部 G/S 与 B001–B081 / M001–M027 / I001–I010 共 202 个 ID 均非 `⬜`（✅/✅(等价)/⚠️/N/A 均含原因）
- [x] Step 5 全部 U\* ID 均非 `⬜`（N/A(未启用自定义规则)）
- [x] 所有 `❌/⚠️` 已写入 report，且包含 `ID + path:line`（R1–R7）
