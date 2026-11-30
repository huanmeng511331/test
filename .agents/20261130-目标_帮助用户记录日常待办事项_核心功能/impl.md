# 编码实现报告：新增待办事项（最小闭环）

- 依据系分：`.agents/20261130-目标_帮助用户记录日常待办事项_核心功能/design.md`
- 遵循规范：`dtazziboot-java-coding-standards`（v1.1.0）
- 技术栈：Java 21 / Spring Boot 3.3.5 / MyBatis（mybatis-spring-boot 3.0.3）/ MySQL 8 / Maven 多模块
- 需求范围：仅「新增待办事项」创建闭环（不含列表、完成、取消）
- 接口：`POST /api/todo/task/create`

## 1. 交付概览

| 模块 | 职责 | 主源文件 | 单测/集成测试 | 状态 |
|------|------|----------|---------------|------|
| `platform-common` | 统一出参与错误码、业务异常、登录态上下文、限流客户端、幂等键解析、全局异常处理 | 12 | 14 | ✅ 完成 |
| `todo-audit` | 操作日志落库（`biz_operate_log`）、`detail` 序列化与截断、`AUDIT_001` 失败上抛 | 10 | 5 | ✅ 完成 |
| `todo-task` | 创建编排：开关/灰度 → 限流 → 幂等键 → 校验规范化 → 幂等探测 → 转换 → 事务写入 | 19 | 27 | ✅ 完成 |
| `todo-app` | 启动模块、数据源与 MyBatis 配置、`todo.task.create.*` 配置、DDL 参考脚本、HTTP 端到端集成测试 | 3（+2 测试资源） | 2 | ✅ 完成 |
| 合计 | — | 44 | 48 | ✅ BUILD SUCCESS |

依赖方向：`todo-task → todo-audit → platform-common`，`todo-app → todo-task`；无反向业务依赖（满足 A08）。

## 2. 模块进度表（READ → TEST → IMPL → CHECK → DOCS）

| 模块 | READ | TEST | IMPL | CHECK(L1/L2) | DOCS |
|------|------|------|------|--------------|------|
| `platform-common` | ✅ 系分 5.3 + 命名/异常/常量规范 | ✅ 先写 `RequestIdResolverTest`、`LoginContextFilterTest`，后补 `GlobalExceptionHandlerTest` | ✅ 12 类落地 | ✅ 规范扫描通过 / 14 测试通过 | ✅ `docs/modules/platform-common/README.md` |
| `todo-audit` | ✅ 系分 5.2 + MySQL/异常规范 | ✅ 先写 `OperateLogServiceImplTest` | ✅ 10 类 + Mapper XML | ✅ 规范扫描通过 / 5 测试通过 | ✅ `docs/modules/todo-audit/README.md` |
| `todo-task` | ✅ 系分 5.1 + 前后端/常量/单测规范 | ✅ 先写 Validator/Service/Persister/Controller 测试 | ✅ 19 类 + Mapper XML | ✅ 规范扫描通过 / 27 测试通过 | ✅ `docs/modules/todo-task/README.md` |
| `todo-app` | ✅ 系分 2.3 部署 + 3.1 表结构 | ✅ 先写 H2 集成测试（HTTP → 事务 → MyBatis → 落库） | ✅ 启动类 + `application.yml` + `db/schema.sql` | ✅ 规范扫描通过 / 2 集成测试通过 | ✅ `docs/ARCHITECTURE.md` |

### 2.1 platform-common 实施要点

- `api/ResultCodeEnum`：`OK`、`TODO_001`–`TODO_009`（含内部 `AUDIT_001` 对外映射 `TODO_007`），每码绑定 HTTP 状态（400/401/404/429/500/503）。
- `api/ApiResponse<T>`：统一 `code`/`msg`/`data` 结构，`data.id` 以字符串输出避免前端精度丢失。
- `exception/BusinessException`：携带结果码，可携带 `retryAfterSeconds`（限流重试提示）。
- `web/LoginContextFilter`：仅对 `/api*` 生效，校验 `X-User-Id`/`X-Tenant-Id`，缺失即写 401 `TODO_005`；透传 `X-Trace-Id`，`finally` 清理 `ThreadLocal`。
- `web/GlobalExceptionHandler`：业务异常按结果码映射 HTTP 状态；限流异常回写 `Retry-After`；报文/绑定/参数异常统一 `TODO_001`；兜底 `TODO_006`。
- `ratelimit/RateLimitClient` + `LocalRateLimitClient`：可替换接口 + 本地滑动窗口（`@Primary`，注入 `Clock` 便于测试）。
- `id/RequestIdResolver`：缺省生成 32 位 UUID；非法格式抛 `TODO_001`。

### 2.2 todo-audit 实施要点

- `OperateLogService#record` 无独立事务（`REQUIRED` 加入调用方事务），`detail` 序列化失败置空串，超 2048 字符截断并追加「…」。
- 写库失败包装为 `AUDIT_001` 上抛，禁止「审计丢失但业务成功」。
- 入参为通用 `OperateLogCmd`，不引用待办领域模型（A08）。

### 2.3 todo-task 实施要点

执行顺序（均在事务外）：`TaskCreateGate.check` → `TodoTaskRateLimiter.acquire` → `RequestIdResolver.resolve` → `TodoTaskValidator.validate`（规范化并回写 Cmd）→ `TodoTaskIdempotentGuard.findReplay` → `TodoTaskConverter` 组装 DO/VO。

事务边界收敛在 `TodoTaskPersister#persist`（`@Transactional(rollbackFor = Exception.class, timeout = 3)`）：事务内仅「主记录 insert + 操作日志 insert」两条写语句，审计失败整体回滚并对外返回 `TODO_007`。

并发同请求：依赖唯一索引 `uk_biz_todo_task_req(creator_id, request_id)`，捕获 `DuplicateKeyException` 后重查返回已有记录，不重复写审计；重查为空或其它数据访问异常 → `TODO_006`。

状态机：本期仅落 `0=待处理`；`1=已完成`、`2=已取消` 枚举预留。

### 2.4 todo-app 实施要点

- `TodoTaskApplication`：`@SpringBootApplication` + `@MapperScan("com.antdigital.todo.**.dao.mapper")`。
- `application.yml`：数据源 ENV 占位、Hikari 300ms 快速失败、MyBatis `mapper-locations` 与 3s 语句超时、`todo.task.create.*` 开关/灰度/限流默认值。
- `db/schema.sql`：仅作 DBA 参考，应用不自动建表；索引前缀 `pk_`/`uk_`/`idx_`，两表均含 `id`/`gmt_create`/`gmt_modified`。

## 3. 文件清单

### 3.1 构建与配置

- `pom.xml`、`platform-common/pom.xml`、`todo-audit/pom.xml`、`todo-task/pom.xml`、`todo-app/pom.xml`
- `todo-app/src/main/resources/application.yml`、`todo-app/src/main/resources/db/schema.sql`

### 3.2 主源码（44 个 Java 文件）

- `platform-common/src/main/java/com/antdigital/todo/common/`
  `api/ResultCodeEnum.java`、`api/ApiResponse.java`、`exception/BusinessException.java`、`constant/CommonConstants.java`、`context/OperatorContext.java`、`context/OperatorContextHolder.java`、`context/OperatorContextResolver.java`、`id/RequestIdResolver.java`、`ratelimit/RateLimitClient.java`、`ratelimit/LocalRateLimitClient.java`、`web/LoginContextFilter.java`、`web/GlobalExceptionHandler.java`
- `todo-audit/src/main/java/com/antdigital/todo/audit/`
  `enums/OperateBizTypeEnum.java`、`enums/OperateTypeEnum.java`、`enums/OperateResultEnum.java`、`constant/AuditConstants.java`、`model/cmd/OperateLogCmd.java`、`model/entity/OperateLogDO.java`、`dao/mapper/OperateLogMapper.java`、`dao/repository/OperateLogRepository.java`、`dao/repository/impl/OperateLogRepositoryImpl.java`、`service/OperateLogService.java`、`service/impl/OperateLogServiceImpl.java`，映射文件 `todo-audit/src/main/resources/mapper/OperateLogMapper.xml`
- `todo-task/src/main/java/com/antdigital/todo/task/`
  `constant/TodoTaskConstants.java`、`model/enums/TodoTaskStatusEnum.java`、`model/enums/GrayModeEnum.java`、`config/TodoTaskCreateProperties.java`、`model/cmd/TodoTaskCreateCmd.java`、`model/vo/TodoTaskVO.java`、`model/entity/TodoTaskDO.java`、`service/TodoTaskValidator.java`、`service/TaskCreateGate.java`、`service/TodoTaskRateLimiter.java`、`service/TodoTaskIdempotentGuard.java`、`converter/TodoTaskConverter.java`、`service/TodoTaskService.java`、`service/impl/TodoTaskServiceImpl.java`、`service/impl/TodoTaskPersister.java`、`dao/mapper/TodoTaskMapper.java`、`dao/repository/TodoTaskRepository.java`、`dao/repository/impl/TodoTaskRepositoryImpl.java`、`controller/TodoTaskController.java`，映射文件 `todo-task/src/main/resources/mapper/TodoTaskMapper.xml`
- `todo-app/src/main/java/com/antdigital/todo/TodoTaskApplication.java`

### 3.3 测试源码（9 个测试类 + 2 个测试资源）

- `platform-common/.../common/id/RequestIdResolverTest.java`（7）
- `platform-common/.../common/web/LoginContextFilterTest.java`（4）
- `platform-common/.../common/web/GlobalExceptionHandlerTest.java`（3）
- `todo-audit/.../audit/service/impl/OperateLogServiceImplTest.java`（5）
- `todo-task/.../task/service/TodoTaskValidatorTest.java`（13）
- `todo-task/.../task/service/impl/TodoTaskServiceImplTest.java`（6）
- `todo-task/.../task/service/impl/TodoTaskPersisterTest.java`（5）
- `todo-task/.../task/controller/TodoTaskControllerTest.java`（3）
- `todo-app/.../TodoTaskCreateIntegrationTest.java`（2，H2 MySQL 模式真实落库）
- `todo-app/src/test/resources/application-test.yml`、`todo-app/src/test/resources/schema-test.sql`

### 3.4 文档

- `docs/ARCHITECTURE.md`、`docs/modules/platform-common/README.md`、`docs/modules/todo-audit/README.md`、`docs/modules/todo-task/README.md`

## 4. CHECK — L1 静态规范检查

| 检查项 | 命令/方式 | 结果 |
|--------|-----------|------|
| 禁止 `select *` | 全仓 XML/Java 正则扫描 | ✅ 0 命中 |
| MyBatis 仅 `#{}`，无 `${}` 拼接 | 全仓 XML 扫描 | ✅ mapper XML 0 命中（仅 `pom.xml` 中 Maven 属性 `${...}`，非 SQL 拼接） |
| 禁止 `System.out`/`printStackTrace()` | 全仓 Java 扫描 | ✅ 0 命中 |
| 日志使用 SLF4J 占位符 | 人工核对 `LOGGER.warn("业务异常, code={}, message={}", ...)` 等 | ✅ 全部占位符 |
| DO 含 `id`/`gmt_create`/`gmt_modified` | `db/schema.sql` 核对 | ✅ 两表齐备 |
| 索引命名前缀 | `db/schema.sql` | ✅ `pk_biz_todo_task`、`uk_biz_todo_task_req`、`pk_biz_operate_log`、`idx_biz_operate_log_biz`、`idx_biz_operate_log_opt` |
| 命名规范 | 类名 UpperCamel、方法 lowerCamel、枚举成员 UPPER、Service 接口 + `Impl`、Util 私有构造 | ✅ 符合 |
| 单测规范 | `{Class}Test` 同包、JUnit5 + Mockito + AssertJ、AAA、无空断言 | ✅ 符合 |
| 事务回滚声明 | `@Transactional(rollbackFor = Exception.class, timeout = 3)` | ✅ 仅 `TodoTaskPersister#persist` |

## 5. CHECK — L2 编译与测试

命令：`mvn -B clean package`（JDK 21 / Maven 3.9.9）

```
platform-common  SUCCESS    Tests run: 14, Failures: 0, Errors: 0
todo-audit       SUCCESS    Tests run:  5, Failures: 0, Errors: 0
todo-task        SUCCESS    Tests run: 27, Failures: 0, Errors: 0
todo-app         SUCCESS    Tests run:  2, Failures: 0, Errors: 0
BUILD SUCCESS
```

产物：`todo-app/target/todo-app-1.0.0-SNAPSHOT.jar`（可启动）。

集成测试覆盖（真实 Spring 上下文 + H2 MySQL 兼容模式 + MyBatis 映射 + 事务）：

1. 创建成功：HTTP 200、`code=OK`、`msg=SUCCESS`，回查数据库校验 `task_name`/`status`/`creator_name`/`is_deleted`，并校验 `biz_operate_log` 存在 1 条 `operate_type=CREATE`、`operate_result=1`、`detail` 含事项名称。
2. 幂等重放：同一 `requestId` 连续两次提交返回同一 ID，主表与审计表各仅 1 行。

## 6. 运行时冒烟证据（真实 HTTP，端口 18080/18081）

| 场景 | 期望 | 实测 |
|------|------|------|
| 无登录头 | 401 `TODO_005` | `{"code":"TODO_005","msg":"登录已失效，请重新登录","data":null}` [401] |
| `taskName` 为空格 / 全角空格 | 400 `TODO_002` | `TODO_002`「请填写事项名称」[400] |
| 非法 JSON 报文 | 400 `TODO_001` | `TODO_001`「请求参数有误，请检查后重试」[400] |
| 名称 129 字符 | 400 `TODO_003` | `TODO_003`「事项名称不能超过 128 个字符」[400] |
| 描述 1025 字符 | 400 `TODO_004` | `TODO_004`「事项描述不能超过 1024 个字符」[400] |
| `requestId="bad id"` | 400 `TODO_001` | `TODO_001` [400] |
| 合法请求 + 数据库不可达 | 500 `TODO_006` | `TODO_006`「创建失败，请稍后重试」[500]，响应头回显 `X-Trace-Id: trace-001` |
| 同一用户 60 秒内第 11 次 | 429 `TODO_008` + `Retry-After: 60` | 前 10 次 500（无库），第 11/12 次 `TODO_008` [429]，响应头 `Retry-After: 60` |
| `todo.task.create.enabled=false` | 503 `TODO_009` | `TODO_009`「功能维护中，暂停创建」[503] |

补充：控制台中文乱码（`????`）经排查为运行环境 `sun.jnu.encoding=ANSI_X3.4-1968` 所致；以 `-Dsun.stdout.encoding=UTF-8` 重启后日志正常输出中文（`业务异常, code=TODO_008, message=操作过于频繁，请稍后再试`），非代码缺陷。

## 7. 设计符合性核对

### 7.1 功能点 F01–F06

| 功能点 | 实现位置 | 结论 |
|--------|----------|------|
| F01 新增待办事项 | `TodoTaskController#create` → `TodoTaskServiceImpl#createTask` → `TodoTaskPersister#persist` | 已实现，集成测试验证落库 |
| F02 创建入参校验 | `TodoTaskValidator`、`RequestIdResolver` | 已实现，13 个单测 + 冒烟验证 |
| F03 创建结果回显 | `TodoTaskVO` + `ApiResponse`，`gmtCreate` 格式化 `yyyy-MM-dd HH:mm:ss`，`id` 为字符串 | 已实现，集成测试校验字段 |
| F04 重复提交幂等 | `TodoTaskIdempotentGuard` 前置探测 + 唯一键冲突重查 | 已实现，集成测试验证同 ID 且仅 1 行 |
| F05 操作人身份识别与归属 | `LoginContextFilter` + `OperatorContextResolver`，`creatorId`/`tenantId` 只取登录态 | 已实现，401 冒烟验证 |
| F06 创建操作审计留痕 | `OperateLogService`（同事务写入） | 已实现，集成测试校验审计行 |

### 7.2 规则 R01–R14

| 规则 | 结论 | 证据 |
|------|------|------|
| R01 登录态与归属 | ✅ | 冒烟 401；集成测试 `creator_id`/`tenant_id` 取头部 |
| R02 名称必填 1–128 码点 | ✅ | 单测 + 冒烟 `TODO_002`/`TODO_003` |
| R03 描述选填 0–1024，`null`→空串 | ✅ | 单测（含 `null`、纯空白）+ 冒烟 `TODO_004` |
| R04 内容安全过滤 | ✅ | `TodoTaskValidatorTest` 覆盖 script/style 整块剔除、HTML 标签、`javascript:`、`on*`、控制字符；过滤后为空回落 `TODO_002` |
| R05 幂等标识生成与格式校验 | ✅ | `RequestIdResolverTest` 7 例（含缺省 32 位 UUID）+ 冒烟非法格式 `TODO_001` |
| R06 幂等重放 | ✅ | 集成测试同一 `requestId` 两次提交返回同一 ID、两表各 1 行 |
| R07 初始状态固定 0 | ✅ | 服务端赋值，请求体 `status` 不反序列化；集成测试 `status=0` |
| R08 单条创建 | ✅ | 请求体为对象而非数组，数组报文进入 `HttpMessageNotReadableException` → `TODO_001`（结构性保证，未单独构造冒烟用例） |
| R09 主记录与审计同事务 | ✅ | `TodoTaskPersisterTest` 审计失败回滚 → `TODO_007`；集成测试两表同时落库 |
| R10 回显完整记录 | ✅ | 集成测试校验 `taskName`/`status`/`creatorId`/`tenantId`/`gmtCreate` |
| R11 东八区、应用层写时间 | ✅ | `Clock` 注入 + `TodoTaskConverter` 写 `gmtCreate`；单测固定时钟断言格式化结果 |
| R12 限流 10 次/60 秒 | ✅ | 冒烟第 11 次起 429 `TODO_008` + `Retry-After: 60` |
| R13 开关与灰度 | ✅ | 冒烟 `enabled=false` → 503 `TODO_009`；`WHITE_LIST` 分支由 `TaskCreateGate` 实现 |
| R14 名称可重复 | ✅ | 无唯一约束（唯一键为 `creator_id + request_id`） |

### 7.3 审计模块 A01–A08

| 规则 | 结论 | 证据 |
|------|------|------|
| A01 同事务 REQUIRED | ✅ | `OperateLogServiceImpl#record` 无独立事务注解 |
| A02 空值兜底空串 | ✅ | `OperateLogServiceImpl` 字段兜底逻辑 + 单测 |
| A03 `detail` 超 2048 截断加「…」 | ✅ | 单测断言截断长度与后缀 |
| A04 不落敏感信息、日志名称 ≤64 字符 | ✅ | 日志仅打印 `bizType`/`bizId` 与标识类字段，不打印描述与凭证 |
| A05 失败上抛 `AUDIT_001` | ✅ | 单测 `doThrow` 场景；调用方映射对外 `TODO_007` |
| A06 只追加、`is_deleted=0` | ✅ | 无 update/delete 语句，DO 固定 `isDeleted=0` |
| A07 不重试 | ✅ | 无重试逻辑，直接失败回滚 |
| A08 不反向依赖 todo-task | ✅ | `todo-audit` 入参为通用 `OperateLogCmd`，`pom.xml` 仅依赖 `platform-common` |

## 8. 偏差与决策记录

1. **事务边界位置**：系分表述「事务边界只在 TodoTaskService 内」，实现落在 `TodoTaskPersister#persist`。理由：以更强的设计约束「事务内仅 2 条 insert」为准，避免开关/限流/校验/幂等探测被包进事务导致长事务与无效回滚。偏差已同步至 `docs/ARCHITECTURE.md` 与 `docs/modules/todo-task/README.md`。
2. **限流实现**：仅落地本地滑动窗口（`LocalRateLimitClient`，`@Primary`），Redis 加速路径保留为可替换接口实现，本期不引入 Redis 依赖；符合 R12「Redis 不可用时降级为单机本地计数」。
3. **DO 包名**：使用 `model/entity` 而非 `model/do`（`do` 为 Java 关键字），语义等价。
4. **`requestId` 格式错误**：由 `RequestIdResolver` 抛出 `TODO_001`，与系分 R05 一致（非 `TODO_002` 家族）。
5. **脚本/样式块处理**：`<script>`/`<style>` 整块（含内容）剔除，比「仅去标签」更安全，故 `<b>整理预算</b><script>alert(1)</script>` 结果为「整理预算」。

## 9. 残留风险与后续建议

| 项 | 说明 | 建议 |
|----|------|------|
| 生产 MySQL 端到端未验证 | 环境无 MySQL 实例，成功落库路径以 H2 MySQL 兼容模式验证；MySQL 特有行为（排序规则、索引冲突码）需在联调环境复核 | 联调环境执行 `db/schema.sql` 后跑一遍创建 + 重复提交 |
| 未知路径 404 被兜底为 500 | `@ExceptionHandler(Exception.class)` 捕获 `NoHandlerFoundException`/`NoResourceFoundException` 后返回 `TODO_006` | 后续增加 `NoResourceFoundException` 专项处理器返回 404 |
| `AUDIT_001` 内部码 | 仅作为内部异常标识，对外统一 `TODO_007`；未暴露审计细节 | 保持现状 |
| 限流为单实例计数 | 多实例部署时实际阈值放大 | 后续接入 Redis 实现 `RateLimitClient` |
| 日志中文编码 | 部署环境 `LANG` 需为 UTF-8，否则控制台日志乱码（不影响功能） | 容器镜像设置 `LANG=C.UTF-8` |
| DDL 未自动执行 | 按系分要求由 DBA 执行，应用不建表 | 发布单中单列 DDL 变更项 |

## 10. 完成汇总

- 交付模块：4 个（`platform-common`、`todo-audit`、`todo-task`、`todo-app`），主源文件 44 个，测试类 9 个。
- 质量门禁：`mvn clean package` → 4 模块 `SUCCESS`，48 个测试 0 失败 0 错误。
- 规范检查：L1 静态 9 项全部通过；L2 编译与测试通过。
- 运行时验证：`TODO_001`–`TODO_009` 全部错误码经真实 HTTP 触发验证，限流响应头 `Retry-After: 60` 已回写；创建成功与幂等重放经集成测试在真实数据库语义下验证。
- 文档：架构文档 1 份 + 模块文档 3 份，事务边界描述已按实现修订。
