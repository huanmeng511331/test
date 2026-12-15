# 编码实现报告：待办事项创建（最小闭环）

## 模块进度追踪

| 序号 | 模块 | READ | TEST | IMPL | CHECK | DOCS | 状态 |
|:----:|------|:----:|:----:|:----:|:-----:|:----:|------|
| 1 | todo（待办事项模块，含 common 横切支撑） | ✅ | ✅ | ✅ | ✅ | ✅ | 已完成 |

## READ

- 读取系分方案：`.agents/20261215-目标_帮助用户记录日常待办事项_核心功能/design.md`
- 仓库基线：仅含示例 Go 文件（`sort.go`、`review_test.go`），无既有 Java 工程；按系分假设 A01 以 Java + Spring Boot + MyBatis 分层落地。
- 加载规范：`naming.md`、`exception-logging.md`、`mysql.md`、`security.md`、`unit-testing.md`（命名/异常日志/SQL 参数化/表单校验/单测要求）。

## TEST

- 测试文件：`src/test/java/com/example/todo/todo/service/impl/TodoItemServiceImplTest.java`
- 框架：JUnit 5 + Mockito（`@ExtendWith(MockitoExtension.class)`），AAA 模式。

| 方法 | 测试场景 | 状态 |
|------|----------|:----:|
| should_createTodoItem_when_validRequest | 正常路径，状态/租户/归属赋值 | ✅ |
| should_generateIdemKey_when_idemKeyBlank | 幂等键为空时服务端生成 UUID | ✅ |
| should_returnExisting_when_idemKeyHit | 幂等命中返回已存在记录 | ✅ |
| should_returnExisting_when_concurrentDuplicateKey | 唯一键并发冲突回查幂等返回 | ✅ |
| should_throwTodo001_when_titleBlank | 名称为空校验 | ✅ |
| should_throwTodo002_when_titleTooLong | 名称超长校验 | ✅ |
| should_throwTodo003_when_descriptionTooLong | 描述超长校验 | ✅ |
| should_throwTodo005_when_insertFailed | 保存失败异常转换 | ✅ |
| should_throwCommon001_when_contextMissing | 登录态缺失 | ✅ |
| should_escapeHtml_when_inputContainsSpecialChars | HTML 转义/控制字符清洗 | ✅ |

被测类：`TodoItemServiceImpl`；覆盖场景：正常路径、参数校验、异常处理、边界值、幂等。

## IMPL

已实现文件：

- `pom.xml`
- `src/main/java/com/example/todo/TodoApplication.java`
- `src/main/java/com/example/todo/common/ErrorCode.java`
- `src/main/java/com/example/todo/common/Constants.java`
- `src/main/java/com/example/todo/common/ApiResponse.java`
- `src/main/java/com/example/todo/common/BizException.java`
- `src/main/java/com/example/todo/common/UserContext.java`
- `src/main/java/com/example/todo/common/UserContextHolder.java`
- `src/main/java/com/example/todo/common/AuthInterceptor.java`
- `src/main/java/com/example/todo/common/WebMvcConfig.java`
- `src/main/java/com/example/todo/common/RateLimiter.java`
- `src/main/java/com/example/todo/common/GlobalExceptionHandler.java`
- `src/main/java/com/example/todo/todo/model/entity/TodoItemDO.java`
- `src/main/java/com/example/todo/todo/model/dto/CreateTodoItemRequest.java`
- `src/main/java/com/example/todo/todo/model/dto/TodoItemVO.java`
- `src/main/java/com/example/todo/todo/dao/mapper/TodoItemMapper.java`
- `src/main/resources/mapper/TodoItemMapper.xml`
- `src/main/java/com/example/todo/todo/service/IdempotentService.java`
- `src/main/java/com/example/todo/todo/service/TodoItemService.java`
- `src/main/java/com/example/todo/todo/service/impl/TodoItemServiceImpl.java`
- `src/main/java/com/example/todo/todo/controller/TodoItemController.java`
- `src/main/resources/application.yml`
- `src/main/resources/db/schema.sql`

接口：`POST /api/todo/item/create`，响应 `{result, msg, data}`，错误码 OK / TODO_001~TODO_005 / COMMON_001~COMMON_003；幂等基于 `(tenant_id, owner_id, idem_key)` 唯一索引，`idem_key` 为空时服务端生成 UUID。

编译验证：⚠️ 环境受限（容器内无 `java`/`mvn`），已做静态检查。

## CHECK

L1 静态检查：

| 检查项 | 规范要求 | 符合情况 |
|--------|----------|:--------:|
| 命名规范 | 类名大驼峰、方法名小驼峰、常量全大写 | ✅ |
| 网关/响应结构 | `{result, msg, data}`、错误码 `{MODULE}_{SEQ}` | ✅ |
| 异常日志 | SLF4J 占位符、业务异常 `BizException` 携带错误码 | ✅ |
| 安全规范 | SQL 参数化 `#{}`、服务端归属绑定不信任前端、输入清洗转义、限流 | ✅ |
| MySQL 规范 | 表名小写、必备字段、resultMap、逻辑删除、datetime、utf8mb4 | ✅ |
| 单元测试 | 测试类存在、覆盖正常/校验/异常/边界场景 | ✅ |

L2 动态验证：

| 验证项 | 状态 | 说明 |
|--------|:----:|------|
| 编译验证 | ⚠️ | 环境无 `java`/`mvn`，未执行 |
| 单测验证 | ⚠️ | 环境无 `java`/`mvn`，未执行 |

待人工验证命令：

```bash
mvn compile -DskipTests
mvn test -Dtest=TodoItemServiceImplTest
```

## DOCS

- 编码报告：`.agents/20261215-目标_帮助用户记录日常待办事项_核心功能/impl.md`
- 建表脚本：`src/main/resources/db/schema.sql`

## 问题修复记录（review 阶段）

按 `cr_report.md` 修复项逐条处理：

| 级别 | 问题 | 修复内容 |
|------|------|----------|
| P0 | `S8.1`/`G14.2` 身份来自可伪造请求头 | 新增 `AuthSignatureVerifier`（HMAC-SHA256 + 时间戳 + nonce 防重放），`AuthInterceptor` 校验通过后才注入上下文；签名密钥由 `AUTH_SIGN_SECRET` 注入 |
| P0 | `G2.2` 并发幂等同事务快照回查不到 | 移除服务方法级 `@Transactional`（单语句 INSERT），`IdempotentService.findExisting` 使用 `REQUIRES_NEW` 独立事务读取最新已提交记录 |
| P1 | `G10.1` 长度在转义后校验 | 先按原始字符长度校验再转义，转义结果按列宽安全截断（不截断 HTML 实体） |
| P1 | `G16.1` 无埋点 | 新增 `TodoMetrics`（调用量/耗时计数 timer，按结果码打标），暴露 actuator `metrics/prometheus` |
| P1 | `G16.2` 无 traceId | 新增 `TraceIdFilter` 写入/透传 `X-Trace-Id` 至 MDC，日志统一输出 traceId |
| P1 | `G17.1`/`G15.3` 无功能开关/灰度 | 新增 `TodoProperties` + `FeatureGate`，支持一键关闭（COMMON_004）与租户尾号灰度 |
| P1 | `G14.3`/`M016` 默认时区 | `LocalDateTime.now(Constants.ZONE_ASIA_SHANGHAI)` 显式指定时区 |
| P1 | `G9.2` DB 无超时 | JDBC URL 增加 `connectTimeout=3000&socketTimeout=5000` |
| P1 | `S9.1` DB 口令明文默认值 | 移除默认值，改为 `${DB_USERNAME}` / `${DB_PASSWORD}` 强注入 |
| P1 | `G1.1` 内存限流多副本阈值翻倍 | `RateLimiter` 按 `instance-count` 折算单实例额度，并增加窗口过期清理 |
| P1 | `G2.3` 唯一索引与回查口径不一致 | 回查 SQL 移除 `is_deleted = 0`，与唯一索引口径一致 |
| P2 | `A2.4` import 顺序 / `A3.4` 超长行 / `A7.1` Javadoc / `G8.1` 静默 catch / `A4.4` lombok | 均已修复；兜底异常改用 `COMMON_005`，补充成功操作日志 |
| P2 | `G11.2` 单测边界 | 新增 3 个用例：转义前长度校验、idemKey 超长、description=null |

编译/单测：环境无 `java`/`mvn`，仍为静态检查（XML/YAML 解析、括号平衡、行宽 ≤120 校验通过）。
