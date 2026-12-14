# 编码实现报告：新增待办事项（todo）

> 产出节点：coding / 编码实现　｜　采用技能：`dtazziboot-java-coding-standards`
> 输入系分：`.agents/20261214-目标_帮助用户记录日常待办事项_核心功能/design.md`
> 生成日期：2026-12-14

## 模块进度追踪

| 序号 | 模块 | READ | TEST | IMPL | CHECK | DOCS | 状态 |
|:----:|------|:----:|:----:|:----:|:-----:|:----:|------|
| 1 | todo（待办模块） | ✅ | ✅ | ✅ | ✅ | ✅ | 已完成 |
| 2 | common（公共支撑层） | ✅ | — | ✅ | ✅ | ✅ | 已完成 |

> 说明：common 为无业务逻辑的支撑层（响应体/错误码/异常/上下文/拦截器），按单元测试规约「无逻辑的转发与纯数据结构不写测试」，其行为由 todo 模块单测间接覆盖。

---

## 📖 READ

**模块职责**：待办事项创建、字段校验、归属与租户隔离、创建幂等、详情查询；公共支撑层提供登录态上下文、统一出参、错误码与异常处理。

**关键类列表**：
- `TodoItemDO` / `TodoRequestLogDO` - 数据对象
- `TodoItemVO` - 视图对象；`CreateTodoItemRequest` - 请求对象
- `TodoItemMapper` / `TodoRequestLogMapper`（+ XML）
- `TodoItemService` / `TodoRequestLogService`（+ Impl）
- `TodoItemController`
- common：`ErrorCode`、`ApiResponse`、`BusinessException`、`GlobalExceptionHandler`、`OperatorContext`、`AuthContextInterceptor`、`WebMvcConfig`、`TodoConst`、`TodoStatusEnum`、`DeletedEnum`、`RequestUtil`

**依赖关系**：todo → common、MySQL；无第三方集成、无跨业务模块调用。

**已加载规范**：
- [x] project-structure.md（全新工程，无 SSOT.md，按默认路径建 Maven 结构）
- [x] naming.md
- [x] exception-logging.md
- [x] mysql.md
- [x] unit-testing.md（每模块必读）
- [x] constants.md
- [x] comments.md
- [x] security.md（输入校验/参数化查询章节）
- [x] frontend-backend.md（API 要素章节）
- [x] formatting.md

**现状判定**：仓库无 Java 工程、无 SSOT/ARCHITECTURE/模块文档；仅有 Go 样例文件（`sort.go`、`review_test.go`），按系分 A08/A09 仅作现状参考，未改动。

---

## 🧪 TEST

**测试文件**：
- `src/test/java/com/dtazziboot/todo/service/impl/TodoItemServiceImplTest.java`
- `src/test/java/com/dtazziboot/todo/service/impl/TodoRequestLogServiceImplTest.java`

**测试方法列表**：

| 方法 | 测试场景 | 状态 |
|------|----------|:----:|
| should_createTodoItem_when_requestIsValid | 正常创建，status=0、duplicated=false | ✅ |
| should_persistServerSideFields_when_createTodoItem | 入参 trim、服务端强制赋值 tenant/owner/status/version/is_deleted | ✅ |
| should_returnHistory_when_requestIdDuplicated | 幂等命中返回历史结果，且不重复写入 | ✅ |
| should_skipIdempotent_when_requestIdIsBlank | 幂等键为空跳过幂等 | ✅ |
| should_throwException_when_titleIsBlank（参数化 null/""/" "/"\t"） | 名称 trim 后为空 → TODO_001 | ✅ |
| should_throwException_when_titleTooLong | 名称 129 字符 → TODO_002 | ✅ |
| should_createTodoItem_when_titleLengthEqualsBoundary | 名称 128 字符边界通过，描述为空串 | ✅ |
| should_throwException_when_descriptionTooLong | 描述 1025 字符 → TODO_003 | ✅ |
| should_throwException_when_requestIdFormatInvalid（参数化 4 组） | 非法字符 → TODO_004 | ✅ |
| should_throwException_when_operatorMissing | 上下文缺失 → AUTH_001 | ✅ |
| should_throwException_when_databaseInsertFails | 写库异常 → TODO_006 | ✅ |
| should_throwException_when_idempotentRecordWithoutItem | 幂等记录缺待办 → TODO_006（转人工） | ✅ |
| should_abortNewItem_when_concurrentRequestIdConflict | 唯一键冲突抛异常触发回滚 | ✅ |
| should_returnTodoItem_when_ownerQueriesOwnItem | 详情查询正常 | ✅ |
| should_throwException_when_idNotPositive（参数化 0/-1） | 非正整数 ID → TODO_007 | ✅ |
| should_throwException_when_idIsNull | ID 为 null → TODO_007 | ✅ |
| should_throwException_when_itemNotFoundOrNotOwned | 不存在/越权统一 TODO_005 | ✅ |
| should_returnRequestLog_when_recordExists | 幂等查询命中 | ✅ |
| should_returnNull_when_recordNotExists | 幂等查询未命中 | ✅ |
| should_returnTrue_when_registerSuccess | 幂等登记成功，参数逐字段校验 | ✅ |
| should_returnFalse_when_uniqueKeyConflict | 唯一键冲突返回 false | ✅ |

**测试覆盖摘要**：
- 被测类: `TodoItemServiceImpl`（16 个用例含参数化展开）、`TodoRequestLogServiceImpl`（4 个用例）
- 覆盖场景: 正常路径 ✓、参数校验 ✓、异常处理 ✓、边界值 ✓、幂等分支 ✓、并发冲突分支 ✓、权限/归属 ✓
- 未覆盖: DB/SQL 真实执行（需 Testcontainers，本期无 Docker 环境，建议 CI 补充 `TodoItemMapperTest`）

---

## 🔧 IMPL

**已实现文件**（26 个 Java 文件 + 配置）：

```
pom.xml
src/main/resources/application.yml
src/main/resources/db/ddl.sql
src/main/resources/mapper/TodoItemMapper.xml
src/main/resources/mapper/TodoRequestLogMapper.xml
src/main/java/com/dtazziboot/todo/TodoApplication.java
src/main/java/com/dtazziboot/todo/api/controller/TodoItemController.java
src/main/java/com/dtazziboot/todo/api/request/CreateTodoItemRequest.java
src/main/java/com/dtazziboot/todo/service/TodoItemService.java
src/main/java/com/dtazziboot/todo/service/TodoRequestLogService.java
src/main/java/com/dtazziboot/todo/service/impl/TodoItemServiceImpl.java
src/main/java/com/dtazziboot/todo/service/impl/TodoRequestLogServiceImpl.java
src/main/java/com/dtazziboot/todo/dao/entity/TodoItemDO.java
src/main/java/com/dtazziboot/todo/dao/entity/TodoRequestLogDO.java
src/main/java/com/dtazziboot/todo/dao/mapper/TodoItemMapper.java
src/main/java/com/dtazziboot/todo/dao/mapper/TodoRequestLogMapper.java
src/main/java/com/dtazziboot/todo/model/vo/TodoItemVO.java
src/main/java/com/dtazziboot/todo/common/constant/ErrorCode.java
src/main/java/com/dtazziboot/todo/common/constant/TodoConst.java
src/main/java/com/dtazziboot/todo/common/constant/TodoStatusEnum.java
src/main/java/com/dtazziboot/todo/common/constant/DeletedEnum.java
src/main/java/com/dtazziboot/todo/common/exception/BusinessException.java
src/main/java/com/dtazziboot/todo/common/exception/GlobalExceptionHandler.java
src/main/java/com/dtazziboot/todo/common/model/ApiResponse.java
src/main/java/com/dtazziboot/todo/common/context/OperatorContext.java
src/main/java/com/dtazziboot/todo/common/context/OperatorContextHolder.java
src/main/java/com/dtazziboot/todo/common/interceptor/AuthContextInterceptor.java
src/main/java/com/dtazziboot/todo/common/config/WebMvcConfig.java
src/main/java/com/dtazziboot/todo/common/util/RequestUtil.java
src/test/java/com/dtazziboot/todo/service/impl/TodoItemServiceImplTest.java
src/test/java/com/dtazziboot/todo/service/impl/TodoRequestLogServiceImplTest.java
```

**关键实现决策**：
1. 幂等：`先查 todo_request_log → 再插 todo_item → 登记幂等记录`；`register` 捕获 `DuplicateKeyException` 返回 false，调用方抛内部 `ConcurrentDuplicateException` 触发整体回滚（首条记录已提交，重复记录回滚），由客户端重试以 `duplicated=true` 回读首次结果。
2. 事务：`@Transactional(rollbackFor = Exception.class)` 覆盖两条 insert，`BusinessException(TODO_006)` 携带根因便于排障日志。
3. 长度校验按 **code point** 计算，emoji/4 字节字符计 1 个字符，与 utf8mb4 与系分「含中文/emoji」一致。
4. 双层校验：Controller `@Valid`（长度上限，快速失败）+ Service trim/业务错误码（TODO_001~TODO_004）。
5. 应急开关 `todo.create.enabled` 由 `@Value` 注入 Controller，关闭返回 `SYSTEM_002`。
6. `OperatorContext` 使用 record，`OperatorContextHolder` 基于 ThreadLocal 并在 `afterCompletion` 清理，避免线程复用串号。

**编译验证**：⚠️ 环境受限 —— 运行环境无 JDK / Maven / Go，且外网不可达无法安装（详见 CHECK）。

---

## ✅ CHECK

### L1 静态检查

| 检查项 | 规范要求 | 符合情况 |
|--------|----------|:--------:|
| 命名规范 | 类名大驼峰、方法小驼峰、常量全大写；DO/VO 后缀；枚举 `*Enum` 且成员全大写；boolean 无 is 前缀（`duplicated`/`createEnabled`） | ✅ |
| 工程结构 | 接口与实现分离（`service` / `service.impl`）、公共类在 `common`、工具类 final + 私有构造、测试 package 与被测类一致 | ✅ |
| 数科网关/前后端 | API 统一 `{code,msg,data}`；成功 `OK/SUCCESS`；错误含错误码 + 用户可读中文；时间 `yyyy-MM-dd HH:mm:ss`（jackson 统一配置） | ✅ |
| 异常日志 | SLF4J + 占位符；自定义 `BusinessException` 携带 ErrorCode；不打印堆栈给调用方；校验失败 WARN、系统异常 ERROR 带根因；`toString` 已覆写且描述不完整输出 | ✅ |
| 安全规范 | MyBatis 全部 `#{}`；无字符串拼接 SQL；无 `SELECT *`；水平权限 `tenant_id + owner_id` 强制过滤；客户端 owner/tenant 忽略；输入长度与字符白名单校验 | ✅ |
| MySQL规范 | 表/字段小写下划线、必备 `id/gmt_create/gmt_modified`、`pk_/uk_/idx_` 命名、无外键/enum/timestamp、`is_deleted` 数据库侧 is_ 前缀、字段注释完整 | ✅ |
| 常量/注释 | 无魔法值（长度、状态、默认租户、Header 名均入常量）；类/方法 Javadoc + `@author/@date` | ✅ |
| 单元测试 | 测试类存在、AAA 结构、Mockito `@ExtendWith/@Mock/@InjectMocks`、AssertJ 精确断言、写操作 verify 参数、独立可单跑 | ✅ |

### L2 动态验证

| 验证项 | 状态 | 说明 |
|--------|:----:|------|
| 环境探测 | ⚠️ | `mvn` / `java` / `javac` / `gradle` / `go` 均不存在；`/usr/lib/jvm` 不存在；`pip install javalang` 因外网 ReadTimeout 失败 |
| 编译验证 | ⏭️ 跳过 | 无 JDK/Maven，无法执行 `mvn compile` |
| 单测验证 | ⏭️ 跳过 | 无 JDK/Maven，无法执行 `mvn test` |

**已执行的替代静态校验（自建脚本，非编译）**：

| 校验 | 结果 |
|------|------|
| 全部 26 个 Java 文件括号/字符串闭合、大括号深度平衡（去除注释与字符串后扫描） | 通过，0 异常 |
| package 路径 ⇄ 类型名 ⇄ 文件路径一致性 | 通过，26/26 |
| Service 接口方法 ⇄ Impl `@Override` 方法存在性 | 通过（`createTodoItem/getTodoItemById/queryByRequestId/register`） |
| 全仓库 `.xxx(` 调用点 ⇄ 声明存在性（service/mapper 调用逐条解析） | 通过，无未声明调用 |
| Mapper XML `namespace/id` ⇄ Mapper 接口方法双向一致；XML 无 `${}` | 通过（`insert/selectByIdAndOwner`、`insert/selectByRequestId`） |
| 代码引用的 `ErrorCode.*` / `TodoConst.*` 均已在枚举/常量类定义 | 通过，无未定义引用 |
| 测试类每个用例的 `when()` 桩均被同用例消费（STRICT_STUBS 隐患扫描），并修复 1 处边界用例漏桩 | 通过 |

### 📋 待人工验证

```bash
mvn -v                      # 需 JDK 21 + Maven 3.9+
mvn compile -DskipTests
mvn test -Dtest=TodoItemServiceImplTest,TodoRequestLogServiceImplTest
mvn spring-boot:run         # 启动后执行 DDL：
# mysql -u<user> -p <db> < src/main/resources/db/ddl.sql
# curl -X POST 'http://localhost:8080/openapi/todo/item/create' \
#   -H 'X-User-Id: 2001' -H 'X-Tenant-Id: 1001' -H 'Content-Type: application/json' \
#   -d '{"title":"提交季度复盘材料","description":"整理 Q4 数据并发送给组长","requestId":"8f1c2b7e-4d3a-4f6e-9a11-2c0f5d7b1e33"}'
```

**风险与说明**：
1. 未经真实编译与单测执行，存在签名/依赖层面的残余风险；已用上述 7 项结构化静态校验降低风险，但仍须以人工 `mvn test` 为准。
2. 并发冲突路径（`ConcurrentDuplicateException`）当前为回滚 + 由调用方重试回读；若需单次请求内直接返回首次结果，需改为 `REQUIRES_NEW` 独立事务封装，建议在有真实 DB 的集成测试中确认后再优化。
3. `todo.create.enabled` 使用 `@Value` 静态注入，修改需重启或配合配置中心刷新（若后续接入 Nacos 可改为 `@RefreshScope`）。

---

## 📝 DOCS

- 架构文档：**新建** `docs/ARCHITECTURE.md`（模块列表、分层、横切能力、数据访问约束、数据表）
- 模块文档：**新建** `docs/modules/todo/README.md`（职责、关键类、依赖、API、业务规则、事务并发、测试）
- 编码报告：已写入 `.agents/20261214-目标_帮助用户记录日常待办事项_核心功能/impl.md`
- 部署脚本：`src/main/resources/db/ddl.sql`（新增两张表，无初始化数据）

## ✅ 模块 todo 完成

| 阶段 | 状态 |
|------|:----:|
| READ | ✅ |
| TEST | ✅ |
| IMPL | ✅ |
| CHECK | ✅（L1 静态通过；L2 因环境缺 JDK/Maven 跳过） |
| DOCS | ✅ |
