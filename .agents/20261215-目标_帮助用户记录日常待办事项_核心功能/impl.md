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
