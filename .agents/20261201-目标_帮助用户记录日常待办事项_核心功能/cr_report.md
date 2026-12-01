# Code Review Report

> **Change** `todo（待办事项新增）` · **分支/Commit** `task/DEV-d885ee0d-78e2-11f1-8f3f-75954cb1c56f-1863cac2-4032-44fe-8a44-ce7f7d68527f` / `f192212` · **日期** `2026-12-01` · **审查者** AI
>
> **AI**：等级 **P0 / P1 / P2**；G/S 以 checklist 行内定义为准；Bug 模式以 `bug-pattern-checklist.md` 表头为准（Blocker→P0、Major→P1、Info→P2）。已先运行 `scan-all-rules.sh`（52/222 条可程序化规则），输出并入 §5。问题均含 `path:line` 与规则 ID。

---

## 1. 审查范围

| 项 | 值 |
|----|-----|
| `.java` 文件数 | 16 |
| 变更行数 | `+1161 / -0` |

| 类/接口 | 路径 | 角色 |
|---------|------|------|
| `TodoApplication` | `src/main/java/com/example/todo/TodoApplication.java` | 启动类 |
| `TodoErrorCode` | `src/main/java/com/example/todo/common/constant/TodoErrorCode.java` | 错误码枚举 |
| `LoginContext` | `src/main/java/com/example/todo/common/context/LoginContext.java` | 登录上下文模型 |
| `LoginContextHolder` | `src/main/java/com/example/todo/common/context/LoginContextHolder.java` | ThreadLocal 持有器 |
| `TodoStatusEnum` | `src/main/java/com/example/todo/common/enums/TodoStatusEnum.java` | 状态枚举 |
| `BusinessException` | `src/main/java/com/example/todo/common/exception/BusinessException.java` | 业务异常 |
| `GlobalExceptionHandler` | `src/main/java/com/example/todo/common/exception/GlobalExceptionHandler.java` | 全局异常处理 |
| `Result` | `src/main/java/com/example/todo/common/result/Result.java` | 统一出参 |
| `TodoController` | `src/main/java/com/example/todo/controller/TodoController.java` | REST 控制器 |
| `TodoMapper` | `src/main/java/com/example/todo/dao/mapper/TodoMapper.java` | 数据访问层 |
| `TodoDO` | `src/main/java/com/example/todo/model/do/TodoDO.java` | 数据对象 |
| `TodoCreateRequest` | `src/main/java/com/example/todo/model/dto/TodoCreateRequest.java` | 请求 DTO |
| `TodoCreateResult` | `src/main/java/com/example/todo/model/dto/TodoCreateResult.java` | 结果 DTO |
| `TodoService` / `TodoServiceImpl` | `src/main/java/com/example/todo/service/` | 业务服务 |
| `TodoServiceImplTest` | `src/test/java/com/example/todo/service/impl/TodoServiceImplTest.java` | 单元测试 |

非 Java 变更：`pom.xml`、`application.yml`、`TodoMapper.xml`、`schema.sql`、`.gitignore`（随 Java 一起核对，不计入 Java 文件数）。

---

## 2. 问题计数

| P0 | P1 | P2 |
|----|----|-----|
| 1 | 1 | 6 |

---

## 3. Step 2 — 功能（REQ）

> 唯一功能点来自 design.md `1.5`（F01）。REQ 按 design 业务规则 R01–R04 拆分。

### REQ-F01: 新增待办事项（仅创建）

| Scenario | 结果 | Spec证据 | 代码证据 | 说明 |
|----------|------|----------|----------|------|
| 接口路径与方法 `POST /api/todo/create` | ✅ | design 4.1 W01 / 5.1.2 | `TodoController.java:20,35-36` | 路径与动作一致 |
| 名称去首尾空格后非空（R01→TODO_001） | ✅（Service 层） | design 5.1.3 R01 | `TodoServiceImpl.java:70-75,97-99` | 单测覆盖空白/null |
| 名称≤100、描述≤1000（R02→TODO_002/003） | ✅（Service 层） | design 5.1.3 R02 | `TodoServiceImpl.java:100-105` | 单测覆盖超限 |
| tenant_id/user_id 从登录态注入，无登录态拒绝（R03） | ✅ | design 5.1.3 R03 / 6.4.2 | `TodoServiceImpl.java:48-51,118-119` | 防御性检查存在 |
| 系统填充 status=PENDING 与时间（R04） | ✅ | design 5.1.3 R04 | `TodoServiceImpl.java:122`；`TodoMapper.xml:25-34` | PENDING 代码填充，时间由 DB `NOW()` |
| 出参结构 `{code,msg,data}`，data 含新记录 id | ✅ | design 5.0 / 5.1.2 | `Result.java:39-41`；`TodoController.java:37` | id 经 `useGeneratedKeys` 回填 |
| **校验失败经 HTTP 层返回对应错误码（TODO_001/002/003）** | ❌ | design 5.1.2 错误码表 / 异常场景表「参数校验失败 返回对应错误码」 | `TodoController.java:36`（`@Valid`）→ `GlobalExceptionHandler.java:38-41`（`@ExceptionHandler(Exception.class)`） | `@Valid` 触发 `MethodArgumentNotValidException`，被兜底 `Exception` 处理器吞掉并返回 `TODO_004 系统内部异常`，设计要求的 TODO_001/002/003 在 HTTP 层不可达 → **P0** |

---

## 4. Step 3 — 可读性检查

> 对照 `readability-checklist.md` A1–A7；`scan-all-rules.sh` 已扫 A 规则 8/29 条，无命中。

| ID | 检查项 | 结果 | 说明 |
|----|--------|------|------|
| A1 | 源文件格式 | ✅ | UTF-8，无 Tab（脚本已扫） |
| A2 | 源文件结构/import 顺序 | ✅ | 无 `import *`（脚本已扫）；静态/非静态分组正确 |
| A3 | 代码样式 | ✅ | 无超 120 行（脚本已扫）；大括号/缩进/运算符空格合规 |
| A4 | 命名规范 | ✅ | 类/方法/常量命名合规；⚠️ 见 §7 P2（`TodoErrorCode` 未带 Enum 后缀，与 `TodoStatusEnum` 不一致） |
| A5 | 编码实践 | ✅ | `@Override` 齐全；无空 catch；无 `finalize`（脚本已扫） |
| A6 | 特定元素样式 | ✅ | 修饰符顺序/长整型字面量合规（脚本已扫） |
| A7 | Javadoc 规范 | ✅ | public 类与 public 方法均有 Javadoc；getter/setter/`@Override` 豁免 |

---

## 5. Step 4 — 可靠性检查

> 自动化预扫：`scan-all-rules.sh` 对 `src/main/java/com/example/todo src/test/java/com/example/todo src/main/resources` 扫描，覆盖 B(25)/M(6)/I(2)+A(8)+S(7)+G(4)=52/222 条，结果 **No findings**。

| 域 | 参考 | 结果 | 等级 | 说明 |
|----|------|------|------|------|
| 可靠性 | `reliability-checklist.md` G1–G17 | ✅ | — | 单条插入独立主键自增，无并发/幂等/锁需求（G1/G2/G5 N/A）；事务为单 SQL 且无外部 I/O（G3 ✅）；`#{}` 预编译（G4 ✅）；无缓存/MQ/调度（G6/G7 N/A）；无资源句柄需释放（G8 ✅，但见 §7 P1 登录上下文注入缺口）；无 RPC（G9 N/A）；契约字段语义清晰（G10 ✅）；单测有断言（G11 ✅，边界见 §7 P2）；无资金场景（G12/G14 N/A）；表为全新建表无 DDL 不兼容（G15 ✅）；日志级别可接受，但接口埋点/功能开关未落地（G16/G17 ⚠️ 见 §7 P2） |
| 安全 | `security-checklist.md` S1–S10 | ✅ | — | SQL 全 `#{}`（S1 ✅，脚本已扫）；无命令执行/反序列化/XXE/文件操作/富文本（S2–S7 N/A）；接口鉴权依赖统一认证拦截器（S8 ⚠️ 见 §7 P1）；无硬编码密钥（S9 ✅，脚本已扫）；CSRF/CORS/跳转不适用内部 oneapi（S10 N/A） |
| Bug 模式 | `bug-pattern-checklist.md` B/M/I（120） | ✅ | — | 预扫 52 条无命中；LLM 补扫 B/M/I 其余（如 B006/B007/B076/B080、M007/M016/M020/M027、I001/I004）均无命中，详见 checklist 4.1 逐条核销 |

---

## 6. Step 5 — 自定义扩展检查

| 域 | 参考 | 结果 | 等级 | 说明 |
|----|------|------|------|------|
| 自定义扩展 | `customized-checklist.md` U* | N/A | — | `customized-checklist.md` 仅含示例项（U1.1 为示例），未启用项目自定义规则 |

---

## 7. 结论

- **合并建议**：修复后合并
- **P0**：
  1. `GlobalExceptionHandler.java:38` — `@ExceptionHandler(Exception.class)` 兜底吞掉 `@Valid` 触发的 `MethodArgumentNotValidException`，使名称/描述校验失败在 HTTP 层统一返回 `TODO_004 系统内部异常`，而非设计规定的 `TODO_001/002/003`。
- **P1**：
  1. `LoginContextHolder` 的 `set()` 在生产代码中无任何调用方（无拦截器/过滤器注入 `tenant_id/user_id`），独立部署时 `POST /api/todo/create` 恒返回 `TODO_005`，「仅创建」闭环依赖尚未落地的统一认证注入点；且 ThreadLocal 需明确 `remove()` 时机。
- **P1/P2 汇总**：P1 见上；P2 见 §8。
- **一句话**：代码结构、命名、单测与主流程实现质量良好，但参数校验的错误码在 HTTP 层被错误兜底（P0），且登录态注入点尚未落地（P1），需修复后合并。

---

## 7.1 问题片段（必填）

### P0 问题

- **P0** `功能不符` `GlobalExceptionHandler.java:38-41` — `@Valid` 触发的 `MethodArgumentNotValidException` 未被专门处理，落入 `Exception` 兜底，客户端收到的错误码为 `TODO_004` 而非 `TODO_001/002/003`。
  片段范围：`src/main/java/com/example/todo/controller/TodoController.java:35-38`

```java
L35|    @PostMapping("/create")
L36|    public Result<TodoCreateResult> create(@Valid @RequestBody TodoCreateRequest request) {
L37|        return Result.success(todoService.createTodo(request));
L38|    }
```

  片段范围：`src/main/java/com/example/todo/common/exception/GlobalExceptionHandler.java:27-41`

```java
L27|    @ExceptionHandler(BusinessException.class)
L28|    public Result<Void> handleBusinessException(BusinessException e) {
L29|        return Result.fail(e.getCode(), e.getMessage());
L30|    }
L31|
L32|    /**
L33|     * 处理其他未预期异常
L34|     *
L35|     * @param e 异常
L36|     * @return 系统内部异常响应
L37|     */
L38|    @ExceptionHandler(Exception.class)
L39|    public Result<Void> handleException(Exception e) {
L40|        LOGGER.error("系统内部异常", e);
L41|        return Result.fail(TodoErrorCode.SYSTEM_ERROR.getCode(), TodoErrorCode.SYSTEM_ERROR.getMessage());
L42|    }
```

### P1 问题

- **P1** `S8.1` / `G8.5` `TodoServiceImpl.java:48-51` — 登录上下文注入点未落地：生产代码无任何调用 `LoginContextHolder.set()`，独立运行恒返回 `TODO_005`；需补充统一认证拦截器/过滤器，并在 `finally` 中 `LoginContextHolder.clear()`。
  片段范围：`src/main/java/com/example/todo/service/impl/TodoServiceImpl.java:44-51`

```java
L44|        String title = normalizeTitle(request.getTitle());
L45|        String description = normalizeDescription(request.getDescription());
L46|        validate(title, description);
L47|
L48|        LoginContext loginContext = LoginContextHolder.get();
L49|        if (loginContext == null) {
L50|            throw new BusinessException(TodoErrorCode.NOT_LOGIN);
L51|        }
```

  片段范围：`src/main/java/com/example/todo/common/context/LoginContextHolder.java:21-39`

```java
L21|    public static void set(LoginContext context) {
L22|        HOLDER.set(context);
L23|    }
...
L37|    public static void clear() {
L38|        HOLDER.remove();
L39|    }
```

---

## 8. 修复任务列表

### P0

- [ ] **P0** `src/main/java/com/example/todo/common/exception/GlobalExceptionHandler.java:38` — 新增 `@ExceptionHandler(MethodArgumentNotValidException.class)`，按字段错误映射返回 `TODO_001`/`TODO_002`/`TODO_003`（或改为仅保留 Service 层校验、移除 `@Valid`，保证 HTTP 层错误码与 design 5.1.2 一致）。

### P1

- [ ] **P1** `src/main/java/com/example/todo/common/context/LoginContextHolder.java` — 补充统一认证拦截器/过滤器，在请求进入业务前 `LoginContextHolder.set(...)`，并在 `finally` 中 `clear()`（`remove()`），明确集成与清理时机。

### P2（可选）

- [ ] **P2** `src/main/java/com/example/todo/common/constant/TodoErrorCode.java:11` — 与 `TodoStatusEnum` 命名风格统一（考虑 `TodoErrorCodeEnum`）或修正 impl.md 中「枚举带 Enum 后缀」的表述。
- [ ] **P2** `src/main/java/com/example/todo/common/result/Result.java:40` — 统一成功文案：design 5.1.2 响应示例为「创建成功」，`SUCCESS` 枚举当前为「成功」，需与设计对齐或更新设计。
- [ ] **P2** `src/main/java/com/example/todo/service/impl/TodoServiceImpl.java:30,33` — 消除长度上限双源真值（DTO `@Size(100/1000)` 与常量 `TITLE_MAX_LENGTH/DESCRIPTION_MAX_LENGTH`），改为单一来源或集中常量。
- [ ] **P2** `src/main/resources/application.yml:8` — JDBC URL `characterEncoding=utf8` 与 `schema.sql:12` 的 `utf8mb4` 不一致，建议统一为 `utf8mb4`。
- [ ] **P2** `src/test/java/com/example/todo/service/impl/TodoServiceImplTest.java` — 补充边界值（恰好 100/1000 字符）与 Controller 层校验错误码映射的集成测试（覆盖 P0 修复）。
- [ ] **P2** `src/main/java/com/example/todo/service/impl/TodoServiceImpl.java` / `TodoController.java` — design 7.1/7.3 声明的接口调用量/耗时埋点与接口级功能开关未落地（当前仅基础日志），建议后续迭代补充。
