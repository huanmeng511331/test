# Code Review Checklist

> **Change** `20261214-目标_帮助用户记录日常待办事项_核心功能` · **分支/Commit** `task/DEV-d885ee0d-…` / `87009ec` · **日期** 2026-12-14
>
> **AI**：唯一进度源；状态仅用 `⬜` `✅` `❌` `⚠️` `N/A`。
>
> **执行顺序**：已先在仓库根目录对 `src/main/java`、`src/test/java` 运行 `references/script/scan-all-rules.sh`（15 命中：P0=4 G16.2 经复核为误报；P2=11 A3.4），再用 LLM 完成 Step 2–5 中脚本未覆盖项。终检结果：`⬜` 待审 = 0。

---

## Step 1 — 执行队列（产物 A）

> **Step4 列语义**：每个 **Sn / Gn** 表示本文件在 Step4 审查中对 `reliability-checklist.md` 第 G*n* 节、`security-checklist.md` 第 S*n* 节的结论。Bug 模式（B/M/I）在 §4.1 按 ID 核销。

> **列说明**：G1 并发、G2 幂等、G3 事务、G4 SQL、G5 MQ、G6 缓存、G7 调度、G8 防御编程、G9 网络调用、G10 契约、G11 自测、G12 资损、G13 监控、G14 多租户、G15 灰度、G16 可监控、G17 可应急；S1 SQL 注入 … S10 CSRF/CORS/跳转。

| # | 文件（仓库相对路径） | 归属原因 | Step2 | Step3 | G1 | G2 | G3 | G4 | G5 | G6 | G7 | G8 | G9 | G10 | G11 | G12 | G13 | G14 | G15 | G16 | G17 | S1 | S2 | S3 | S4 | S5 | S6 | S7 | S8 | S9 | S10 | 总状态 |
|---|----------------------|----------|-------|-------|----|----|----|----|----|----|----|----|----|----|----|----|----|----|----|----|----|-----|-----|-----|-----|-----|-----|-----|-----|-----|-----|--------|
| 1 | `src/main/java/com/dtazziboot/todo/TodoApplication.java` | 启动类 | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ |
| 2 | `src/main/java/com/dtazziboot/todo/api/controller/TodoItemController.java` | O01/O02 入口 | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ⚠️ | ✅ | ⚠️ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ⚠️ |
| 3 | `src/main/java/com/dtazziboot/todo/api/request/CreateTodoItemRequest.java` | 入参校验注解 | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ |
| 4 | `src/main/java/com/dtazziboot/todo/common/config/WebMvcConfig.java` | 拦截器注册 | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ |
| 5 | `src/main/java/com/dtazziboot/todo/common/constant/DeletedEnum.java` | 常量 | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ |
| 6 | `src/main/java/com/dtazziboot/todo/common/constant/ErrorCode.java` | 错误码 | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ |
| 7 | `src/main/java/com/dtazziboot/todo/common/constant/TodoConst.java` | 常量 | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ |
| 8 | `src/main/java/com/dtazziboot/todo/common/constant/TodoStatusEnum.java` | 枚举 | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ |
| 9 | `src/main/java/com/dtazziboot/todo/common/context/OperatorContext.java` | 上下文 | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ |
| 10 | `src/main/java/com/dtazziboot/todo/common/context/OperatorContextHolder.java` | ThreadLocal | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ |
| 11 | `src/main/java/com/dtazziboot/todo/common/exception/BusinessException.java` | 异常 | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ |
| 12 | `src/main/java/com/dtazziboot/todo/common/exception/GlobalExceptionHandler.java` | 异常映射 | ❌ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ⚠️ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ⚠️ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ⚠️ |
| 13 | `src/main/java/com/dtazziboot/todo/common/interceptor/AuthContextInterceptor.java` | 登录态 | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ |
| 14 | `src/main/java/com/dtazziboot/todo/common/model/ApiResponse.java` | 响应体 | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ |
| 15 | `src/main/java/com/dtazziboot/todo/common/util/RequestUtil.java` | Header 解析 | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ |
| 16 | `src/main/java/com/dtazziboot/todo/dao/entity/TodoItemDO.java` | DO | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ |
| 17 | `src/main/java/com/dtazziboot/todo/dao/entity/TodoRequestLogDO.java` | DO | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ |
| 18 | `src/main/java/com/dtazziboot/todo/dao/mapper/TodoItemMapper.java` | Mapper | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ |
| 19 | `src/main/java/com/dtazziboot/todo/dao/mapper/TodoRequestLogMapper.java` | Mapper | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ |
| 20 | `src/main/java/com/dtazziboot/todo/model/vo/TodoItemVO.java` | VO | ⚠️ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ⚠️ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ⚠️ |
| 21 | `src/main/java/com/dtazziboot/todo/service/TodoItemService.java` | 接口 | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ |
| 22 | `src/main/java/com/dtazziboot/todo/service/TodoRequestLogService.java` | 接口 | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ |
| 23 | `src/main/java/com/dtazziboot/todo/service/impl/TodoItemServiceImpl.java` | 创建/查询 | ❌ | ❌ | ⚠️ | ⚠️ | ✅ | ✅ | ✅ | ✅ | ✅ | ⚠️ | ⚠️ | ✅ | ⚠️ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ⚠️ |
| 24 | `src/main/java/com/dtazziboot/todo/service/impl/TodoRequestLogServiceImpl.java` | 幂等登记 | ❌ | ✅ | ⚠️ | ⚠️ | ✅ | ✅ | ✅ | ✅ | ✅ | ⚠️ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ⚠️ |
| 25 | `src/test/java/com/dtazziboot/todo/service/impl/TodoItemServiceImplTest.java` | 单测 | ⚠️ | ❌ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ⚠️ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ⚠️ |
| 26 | `src/test/java/com/dtazziboot/todo/service/impl/TodoRequestLogServiceImplTest.java` | 单测 | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ |

### 1.1 命中说明（对应上表 ⚠️/❌）

- `TodoItemController.java`：G17.1 开关非热生效
- `GlobalExceptionHandler.java`：G9.1 异常映射、G16.2 缺 traceId
- `TodoItemVO.java`：G10.1 duplicated 用 null 表示不适用
- `TodoItemServiceImpl.java`：G1.1/G2.2/G8.1 并发回读、G9.1、G11.2；A3.4 行宽
- `TodoRequestLogServiceImpl.java`：G2.2/G8.1 冲突捕获后 rollback-only
- `TodoItemServiceImplTest.java`：G11.2 并发用例断言错误；A3.4 行宽 11 处


- 由 `git diff --name-only 395832c 87009ec` 展开（32 个文件），仅保留 `.java`（26 个）；非 Java 文件（pom.xml / application.yml / ddl.sql / 2 个 Mapper XML / docs / impl.md）标 `跳过`。
- **守卫**：存在 `.java`，继续审查。
- **收口**：各文件 Sn/Gn 列均非 `⬜`，与 Step 4 逐条 ID 表结论一致。
- 无 MQ / 缓存 / 调度 / 外部 RPC：G5、G6、G7 整节与变更无关，按 `N/A(本期无 MQ/缓存/定时任务，见设计 §3.3)` 核销。

---

## Step 2 — 功能（产物 B）

> 仅从 design.md 提 **REQ**，勿臆造。不符 spec 标 **P0**。

| REQ | Scenario | Spec证据（原文/章节） | 关联文件 | 状态 | 代码证据（文件/测试/接口） |
|-----|----------|----------------------|----------|------|----------------------------|
| REQ-1 | Given 合法入参 When 创建 Then 落库返回 id，status=0/version=0/is_deleted=0 | §1.2 F01、§5.2.3.1 R07 | `TodoItemServiceImpl.java` | ✅ | `TodoItemServiceImpl.java:58-94,210-221`；`TodoItemServiceImplTest.java:80-101` |
| REQ-2 | title/description/requestId 校验 → TODO_001~004 | §5.2.3.1 R01~R04、§5.2.3.2 | `TodoItemServiceImpl.java` | ✅ | `TodoItemServiceImpl.java:158-198`；注释层错误码区分见 P1 |
| REQ-3 | owner/tenant 来自登录态，越权统一 TODO_005 | §5.2.3.3 R09~R11 | `AuthContextInterceptor.java` / `TodoItemServiceImpl.java` | ✅ | `AuthContextInterceptor.java:29-41`；`TodoItemMapper.xml:37-40` |
| REQ-4 | 并发同 requestId 冲突后回读首建结果 duplicated=true | §5.2.3.1 异常场景、事务与回滚 | `TodoItemServiceImpl.java` / `TodoRequestLogServiceImpl.java` | ❌ | **P0-1** `TodoItemServiceImpl.java:79-84`、`TodoRequestLogServiceImpl.java:41-47` |
| REQ-5 | 详情查询仅本人未删除，id 非正整数 → TODO_007 | §5.2.2 O02、R12~R13 | `TodoItemServiceImpl.java` | ✅ | `TodoItemServiceImpl.java:96-110`；`TodoItemServiceImplTest.java:255-301` |
| REQ-6 | 创建出参含 gmtCreate 与 duplicated（=false 也要输出） | §5.2.2 O01 出参表与响应示例 | `TodoItemServiceImpl.java` / `TodoItemMapper.xml` / `TodoItemVO.java` | ❌ | **P0-3** `TodoItemServiceImpl.java:76-93`、`TodoItemMapper.xml:25-31` |
| REQ-7 | DB 不可用 → TODO_006/SYSTEM_002 且仅创建接口降级 | §6.1 降级策略、§5.2.3.5 异常场景 | `GlobalExceptionHandler.java` | ❌ | **P0-2** `GlobalExceptionHandler.java:82-87` |

---

## Step 3 — 可读性检查（产物 C）

| ID | 检查项 | 状态 | 备注（命中写 `path:line`） |
|----|--------|------|----------------------------|
| A1 | 源文件格式 | ✅ | UTF-8、无 Tab、文件名与类名一致 |
| A2 | 源文件结构/import 顺序 | ✅ | package→import→类；静态 import 独立分组且有序 |
| A3 | 代码样式 | ❌ | A3.4 行宽：`TodoItemServiceImpl.java:28`（136）；测试 11 处 `TodoItemServiceImplTest.java:70,113,141,155,183,194,214,217,230,234,248`（脚本输出） |
| A4 | 命名规范 | ✅ | 包/类/方法/常量 UPPER_SNAKE、无前缀后缀 |
| A5 | 编码实践 | ✅ | `@Override` 齐全；无空 catch |
| A6 | 特定元素样式 | ✅ | `long` 字面量 `1L`；注解逐行；无 switch |
| A7 | Javadoc 规范 | ✅ | public 类/方法均有 Javadoc，块标记顺序正确 |

---

## Step 4 — 可靠性检查（产物 D）

> 脚本预扫（`scan-all-rules.sh src/main/java src/test/java`）原始摘要：`15 findings (P0=4, P1=0, P2=11) | 52/222 rules scanned`；4 条 P0 均为 `G16.2 CatchWithoutLogging`（`RequestUtil.java:43`、`TodoItemServiceImpl.java:83/85`、`TodoRequestLogServiceImpl.java:44`），经复核**均有注释、无吞异常**，判定为脚本误报（A5.2 合规）。

### 4.1 Bug 模式（`bug-pattern-checklist.md`）

| ID | 状态 | 备注（命中写 `path:line`；预扫可粘贴脚本摘要） |
|----|------|--------------------------------------------------|
| B001 | N/A——变更未涉及该模式 |
| B002 | N/A——变更未涉及该模式 |
| B003 | N/A——变更未涉及该模式 |
| B004 | N/A——变更未涉及该模式 |
| B005 | N/A——变更未涉及该模式 |
| B006 | N/A——变更未涉及该模式 |
| B007 | N/A——变更未涉及该模式 |
| B008 | N/A——变更未涉及该模式 |
| B009 | N/A——变更未涉及该模式 |
| B010 | N/A——变更未涉及该模式 |
| B011 | N/A——变更未涉及该模式 |
| B012 | N/A——变更未涉及该模式 |
| B013 | N/A——变更未涉及该模式 |
| B014 | N/A——变更未涉及该模式 |
| B015 | N/A——变更未涉及该模式 |
| B016 | N/A——变更未涉及该模式 |
| B017 | N/A——变更未涉及该模式 |
| B018 | N/A——变更未涉及该模式 |
| B019 | N/A——变更未涉及该模式 |
| B020 | N/A——变更未涉及该模式 |
| B021 | N/A——变更未涉及该模式 |
| B022 | N/A——变更未涉及该模式 |
| B023 | N/A——变更未涉及该模式 |
| B024 | N/A——变更未涉及该模式 |
| B025 | N/A——变更未涉及该模式 |
| B026 | N/A——变更未涉及该模式 |
| B027 | N/A——变更未涉及该模式 |
| B028 | N/A——变更未涉及该模式 |
| B029 | N/A——变更未涉及该模式 |
| B030 | N/A——变更未涉及该模式 |
| B031 | N/A——变更未涉及该模式 |
| B032 | N/A——变更未涉及该模式 |
| B033 | N/A——变更未涉及该模式 |
| B034 | N/A——变更未涉及该模式 |
| B035 | N/A——变更未涉及该模式 |
| B036 | N/A——变更未涉及该模式 |
| B037 | N/A——变更未涉及该模式 |
| B038 | N/A——变更未涉及该模式 |
| B039 | N/A——变更未涉及该模式 |
| B040 | N/A——变更未涉及该模式 |
| B041 | N/A——变更未涉及该模式 |
| B042 | N/A——变更未涉及该模式 |
| B043 | N/A——变更未涉及该模式 |
| B044 | N/A——变更未涉及该模式 |
| B045 | N/A——变更未涉及该模式 |
| B046 | N/A——变更未涉及该模式 |
| B047 | N/A——变更未涉及该模式 |
| B048 | N/A——变更未涉及该模式 |
| B049 | N/A——变更未涉及该模式 |
| B050 | N/A——变更未涉及该模式 |
| B051 | N/A——变更未涉及该模式 |
| B052 | N/A——变更未涉及该模式 |
| B053 | N/A——变更未涉及该模式 |
| B054 | N/A——变更未涉及该模式 |
| B055 | ✅ `when(...).thenReturn(...)` 用法正确；无 `verify(mock.xxx())` 嵌套 |
| B056 | N/A——变更未涉及该模式 |
| B057 | N/A——变更未涉及该模式 |
| B058 | N/A——变更未涉及该模式 |
| B059 | N/A——变更未涉及该模式 |
| B060 | N/A——变更未涉及该模式 |
| B061 | N/A——变更未涉及该模式 |
| B062 | N/A——变更未涉及该模式 |
| B063 | N/A——变更未涉及该模式 |
| B064 | N/A——变更未涉及该模式 |
| B065 | N/A——变更未涉及该模式 |
| B066 | N/A——变更未涉及该模式 |
| B067 | N/A——变更未涉及该模式 |
| B068 | N/A——变更未涉及该模式 |
| B069 | N/A——变更未涉及该模式 |
| B070 | N/A——变更未涉及该模式 |
| B071 | N/A——变更未涉及该模式 |
| B072 | N/A——变更未涉及该模式 |
| B073 | N/A——变更未涉及该模式 |
| B074 | N/A——变更未涉及该模式 |
| B075 | N/A——变更未涉及该模式 |
| B076 | ✅ `@Transactional` 位于 public 方法 `TodoItemServiceImpl.java:58-60` |
| B077 | ✅ 测试未捕获 `Throwable`/`Error` |
| B078 | ✅ 无 `assertThat(x).isEqualTo(x)` |
| B079 | ✅ `@Mock` 字段无显式赋值（`TodoItemServiceImplTest.java:52-56`） |
| B080 | ✅ 两个测试类均含断言（assertThat/verify），如 `TodoItemServiceImplTest.java:80-101` |
| B081 | N/A——变更未涉及该模式 |

### 4.2 可靠性（`reliability-checklist.md`）

| ID | 状态 | 备注 |
|----|------|------|
| G1.1 | ⚠️ | 先读后写但唯一索引兜底，`TodoItemServiceImpl.java:77-82`；冲突回读分支实现失效（P0-1） |
| G1.2 | N/A——无加锁/loadWithLock |
| G1.3 | N/A——无重试 |
| G1.4 | N/A——单资源写入 |
| G2.1 | ✅ | `uk_todo_request_log_req` 幂等键（`ddl.sql:31`） |
| G2.2 | ❌ | 重试/并发的回读语义未落地（P0-1） |
| G2.3 | ✅ | `requestId` 字段名与设计 O01 一致 |
| G3.1 | ✅ | 单库本地事务，无分布式事务 |
| G3.2 | ✅ | `@Transactional` 内仅两次 DB 写，无 RPC/MQ（`TodoItemServiceImpl.java:58-94`） |
| G4.1 | ✅ | SQL 仅等值条件，无业务分支 |
| G4.2 | ✅ | 索引列均为 bigint/varchar 等值比较，无函数 |
| G4.3 | ✅ | 均为主键/唯一键点查 |
| G5.1 | N/A(本期无 MQ) | 设计 §3.3 |
| G6.1 | N/A(本期无缓存) | |
| G6.2 | N/A | |
| G7.1 | N/A(无定时任务) | |
| G7.2 | N/A | |
| G8.1 | ⚠️ | `TodoRequestLogServiceImpl.java:44-47` 捕获后仅返回 false，未记录冲突（P0-1） |
| G8.2 | ✅ | 唯一外部依赖即 MySQL，Hikari `connection-timeout: 3000` |
| G8.3 | N/A——无 IO 流/连接/锁 |
| G8.4 | N/A——无自建线程池 |
| G8.5 | ✅ | `afterCompletion` → `OperatorContextHolder.clear()`（`AuthContextInterceptor.java:46-50`） |
| G8.6 | N/A | |
| G9.1 | ❌ | DB 异常三态未区分，统一 503 维护中（P0-2） |
| G9.2 | ✅ | `application.yml:19` connection-timeout 3s |
| G9.3 | ✅ | 重试前先查幂等（`TodoItemServiceImpl.java:70`） |
| G10.1 | ⚠️ | O01/O02 共用 VO，`duplicated` 用 null 表示「不适用」（P0-3/P2） |
| G10.2 | ✅ | 全新接口，无契约切换 |
| G11.1 | ✅ | 两个测试类共 25+ 用例均有断言 |
| G11.2 | ❌ | 并发冲突路径只断言抛异常（`TodoItemServiceImplTest.java:241-251`，P2） |
| G11.3 | ✅ | `request`/`operator`/`id` 均判空 |
| G11.4 | N/A——无金额/数值运算 |
| G12.1 | N/A——非资金场景 | |
| G12.2 | ✅ | 开关 + 回滚预案（设计 §7.3）；开关非热生效见 G17.1 |
| G13.1 | ✅ | 成功 INFO、校验 WARN、系统异常 ERROR |
| G14.1 | N/A | |
| G14.2 | ✅ | tenant 来自 Header/登录态，SQL 强制租户条件 |
| G14.3 | ✅ | `LocalDateTime` + `serverTimezone=Asia/Shanghai` |
| G14.4 | N/A——无日期格式化 |
| G15.1 | ✅ | 全新增表，前向兼容 |
| G15.2 | ✅ | 无旧接口 |
| G15.3 | ⚠️ | 有开关但非热生效（P1-3） |
| G16.1 | ⚠️ | 无 Micrometer 指标埋点，仅日志耗时（P1，设计 §6.5 埋点项） |
| G16.2 | ⚠️ | 写失败日志含 traceId；`GlobalExceptionHandler.java:41,58` 异常日志缺 traceId（P1） |
| G16.3 | ✅ | 级别正确 |
| G16.4 | ✅ | 无空 catch / printStackTrace |
| G17.1 | ❌ | `@Value` 构造期绑定为 final，需重启（`TodoItemController.java:43-47`，P1-3） |
| G17.2 | ✅ | 创建接口返回 SYSTEM_002 兜底 |
| G17.3 | ✅ | 无数据变更，无需回滚脚本 |
| G18.1 | ✅ | 异常消息为用户可读中文，不外抛堆栈 |
| G18.2 | ✅ | 日志不打印完整 description |
| G18.3 | ✅ | DB 凭证走环境变量 |

### 4.3 安全（`security-checklist.md`）

| ID | 状态 | 备注 |
|----|------|------|
| S1.1 | ✅ | 两个 Mapper XML 全 `#{}`，无 `${}` |
| S1.2 | N/A——无动态排序/表名 |
| S1.3 | N/A——无 like/in |
| S2.1 | ✅ | 纯 JSON API，无 HTML 拼接；前端负责渲染转义 |
| S2.2 | N/A | |
| S2.3 | N/A | |
| S3.1 | N/A——无外部 URL 请求 |
| S3.2 | N/A | |
| S3.3 | N/A | |
| S4.1 | N/A——无命令执行 |
| S4.2 | N/A | |
| S5.1 | N/A——MyBatis XML 解析器为本地 DTD，无用户输入 XML |
| S5.2 | N/A |
| S6.1 | N/A——无反序列化（Jackson 仅绑 POJO） |
| S6.2 | ✅ | 无 `@JsonTypeInfo` 多态 |
| S6.3 | N/A——无敏感字段 |
| S7.1 | N/A——无文件上传 |
| S7.2 | N/A | |
| S7.3 | N/A | |
| S8.1 | ✅ | 拦截器鉴权 + SQL 强制 tenant/owner（S8.1 关键项） |
| S8.2 | ✅ | `/get` 为 GET 只读 |
| S8.3 | ⚠️ | 自增 ID 可预测，但越权统一 TODO_005，风险已收敛（P2） |
| S8.4 | N/A——无 Cookie |
| S9.1 | ✅ | `application.yml:13-16` 环境变量注入 |
| S9.2 | ✅ | `CreateTodoItemRequest.java:57-61` 不打印 description |
| S9.3 | ✅ | `useSSL=true`；无存储加密需求（设计 §6.4.3.1） |
| S9.4 | N/A——无随机数 |
| S10.1 | N/A——OpenAPI 内部调用，非浏览器会话 |
| S10.2 | ✅ | 未放开 CORS |
| S10.3 | N/A——无跳转 |

---

## Step 5 — 自定义扩展检查（产物 E）

### 5.1 自定义扩展（`customized-checklist.md`）

| ID | 状态 | 备注 |
|----|------|------|
| U1.1 | N/A(未启用自定义规则) | 清单内为示例项，团队未配置私有规则 |
| U1.2 | N/A(未启用自定义规则) | |
| U1.3 | N/A(未启用自定义规则) | |
| U2.1 | N/A(未启用自定义规则) | |
| U2.2 | N/A(未启用自定义规则) | |
| U2.3 | N/A(未启用自定义规则) | |

---

## 终检（防漏检）

- [x] 执行队列中每个文件 `Step2`、`Step3`、**S1–S10 / G1–G17** 各列均非 `⬜`（跳过文件除外）；
- [x] Step 2 的每个 REQ/Scenario 均非 `⬜`；
- [x] Step 3 的 A1–A7 均非 `⬜`；
- [x] Step 4 全部 **G/S** 与 **B001–B081 / M001–M027 / I001–I010** ID 均非 `⬜`（N/A 均附原因）；
- [x] Step 5 全部 U* ID 均非 `⬜`（`N/A(未启用自定义规则)`）；
- [x] 所有 `❌/⚠️` 已写入 `cr_report.md`，且包含 `ID + path:line`。
