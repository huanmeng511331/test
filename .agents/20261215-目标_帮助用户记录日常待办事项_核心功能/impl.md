# 待办事项记录 编码实现报告

## 模块进度追踪

| 序号 | 模块 | READ | TEST | IMPL | CHECK | DOCS | 状态 |
|:----:|------|:----:|:----:|:----:|:-----:|:----:|------|
| 1 | todo | ✅ | ✅ | ✅ | ✅ | ✅ | 已完成 |

## READ: todo

- 读取系分：`.agents/20261215-目标_帮助用户记录日常待办事项_核心功能/design.md`
- 仓库无 SSOT.md、无既有 Java 工程；按系分新建最小 Spring Boot + MyBatis 工程。
- 已加载规范：naming.md、exception-logging.md、mysql.md、unit-testing.md
- 关键类：TodoItemController / TodoItemService(Impl) / TodoItemMapper / TodoItemDO / TodoItemCreateRequest / TodoItemCreateResponse / TodoProperties / LoginInterceptor

## TEST: todo

测试文件：`src/test/java/com/dtazziboot/todo/service/impl/TodoItemServiceImplTest.java`

| 方法 | 测试场景 |
|------|----------|
| should_createSuccessfully_when_validRequest | 正常路径，校验归属/默认字段 |
| should_throwUnauthorized_when_loginContextAbsent | 未登录 TODO_002 |
| should_throwParamInvalid_when_nameBlank | 名称空白 TODO_001 |
| should_throwParamInvalid_when_nameTooLong | 名称超长 TODO_001 |
| should_throwParamInvalid_when_descriptionTooLong | 描述超长 TODO_001 |
| should_returnExisting_when_duplicateInWindow | 5 秒短窗防重 |
| should_throwFeatureDisabled_when_switchOff | 功能开关关闭 |
| should_throwSystemError_when_insertReturnsZero | 写入失败 TODO_999 |

## IMPL: todo

- 构建：`pom.xml`
- 配置：`src/main/resources/application.yml`
- DDL：`src/main/resources/db/migration/V1__create_todo_item.sql`
- Mapper XML：`src/main/resources/mapper/todo/TodoItemMapper.xml`
- 源码：
  - `src/main/java/com/dtazziboot/todo/TodoApplication.java`
  - `common/Result.java`、`common/ResultCode.java`
  - `exception/BizException.java`、`exception/GlobalExceptionHandler.java`
  - `auth/LoginUser.java`、`auth/LoginUserContext.java`、`auth/LoginInterceptor.java`
  - `config/TodoProperties.java`、`config/WebMvcConfig.java`
  - `model/entity/TodoItemDO.java`、`model/dto/TodoItemCreateRequest.java`、`model/dto/TodoItemCreateResponse.java`
  - `model/enums/TodoStatusEnum.java`、`model/enums/DeleteFlagEnum.java`
  - `mapper/TodoItemMapper.java`
  - `service/TodoItemService.java`、`service/impl/TodoItemServiceImpl.java`
  - `controller/TodoItemController.java`
- 编译验证：⚠️ 环境无 JDK/Maven（`java`/`mvn` 均不存在），无法执行 `mvn compile`/`mvn test`，改为静态审查。

## CHECK: todo

### L1 静态检查

| 检查项 | 规范要求 | 符合情况 |
|--------|----------|:--------:|
| 命名规范 | 类名大驼峰、方法小驼峰、常量全大写 | ✅ |
| 异常日志 | SLF4J 占位符、自定义异常 BizException | ✅ |
| 安全规范 | MyBatis `#{}` 参数化、`@Valid` 入参校验、归属取上下文 | ✅ |
| MySQL 规范 | 表名/字段小写下划线、必备 id/gmt_create/gmt_modified、小写索引 | ✅ |
| 结果结构 | `{code, msg, data}` | ✅ |
| 单元测试 | 测试类存在，覆盖正常/校验/异常/边界 | ✅ |

### L2 动态验证

| 验证项 | 状态 | 说明 |
|--------|:----:|------|
| 编译验证 | ⚠️ | 跳过：环境无 JDK/Maven |
| 单测验证 | ⚠️ | 跳过：环境无 JDK/Maven |

待人工验证命令：

```bash
mvn compile -DskipTests
mvn test -Dtest=TodoItemServiceImplTest
```

## DOCS: todo

- 架构文档：新建 `docs/ARCHITECTURE.md`
- 模块文档：新建 `docs/modules/todo/README.md`
- 编码报告：本文件

## 已知差异说明

- 系分中的 `requestId` Redis 幂等键：当前仓库无 Redis 依赖，按系分"Redis 不可用时降级为数据库内容查询防重"实现，requestId 仅记录日志、参与参数校验。
- `getter/setter` 采用手写（未引入 Lombok）以减少依赖。

## 修复轮次（review / 问题修复）

依据 `cr_report.md` 的 P1/P2 任务完成修复：

| 规则 | 定位 | 修复方式 |
|------|------|----------|
| P1 `G2.1` | `TodoItemServiceImpl.java` | 新增 `request_id` 列、`selectByRequestId` 查询与 `(tenant_id, creator_id, request_id)` 唯一键；`requestId` 非空时先按幂等键查询，命中直接返回首次结果 |
| P1 `G1.1` | `TodoItemServiceImpl.java` / `TodoItemMapper.xml` / `V1__create_todo_item.sql` | 唯一键兜底并发重复提交，捕获 `DuplicateKeyException` 后回查并返回首次记录；事务隔离级别调整为 `READ_COMMITTED`，避免快照读误判 |
| P1 `G14.3`/`M016` | `TodoItemServiceImpl.java` | 防重窗口时间显式使用 `ZoneId.of("Asia/Shanghai")`，与 JDBC `serverTimezone=Asia/Shanghai` 口径一致 |
| P1 `G16.2` | `GlobalExceptionHandler.java` | 所有异常日志补充 `traceId`（MDC）+ `tenantId`/`creatorId`（登录上下文）上下文 |
| P1 `S8.1` | `LoginInterceptor.java` / `TodoProperties.java` / `WebMvcConfig.java` / `application.yml` | 新增 `X-Gateway-Signature` HMAC-SHA256 签名校验（密钥 `TODO_GATEWAY_SIGNATURE_SECRET` 环境变量注入），校验失败返回 `TODO_002`；拦截器改为构造注入 `TodoProperties` |
| P2 `A3.4` | `LoginInterceptor.java` / `TodoItemServiceImpl.java` | 拆分超 120 字符行 |
| P2 `G11.2` | `TodoItemServiceImplTest.java` | 新增 requestId 命中幂等、并发唯一键冲突、requestId 超长、name 首尾空白裁剪 + description=null 四个用例 |

文档同步：`docs/ARCHITECTURE.md`（网关签名安全约束、配置项）、`docs/modules/todo/README.md`（幂等键、签名、单测清单）。
验证：`scan-all-rules.sh src/main/java src/test/java` → No findings；行宽检查无 >120 行；XML/YAML 解析通过；环境仍无 JDK/Maven，编译与单测未执行。

未处理项：P2 `G16.1`（接口级指标埋点）与 P2 `G17.1`（功能开关动态刷新）需引入监控/配置中心组件，超出本仓库当前依赖范围，保持为后续改进项。
