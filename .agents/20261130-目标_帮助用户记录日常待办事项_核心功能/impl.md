> **文档元信息**
>
> | 项目 | 内容 |
> |------|------|
> | 文档类型 | 编码实现报告（stage: coding） |
> | 关联系分 | `.agents/20261130-目标_帮助用户记录日常待办事项_核心功能/design.md` |
> | 采用技能 | `dtazziboot-java-coding-standards` |
> | 技术栈 | Java 17 + Spring Boot 3.2.5 + MyBatis 3.0.3 + MySQL 8.0（测试用 H2 MySQL 模式） |
> | 生成日期 | 2026-11-30 ｜ 作者：AiWork |

# 待办事项创建（todo-item）编码实现报告

## 0. 结论摘要

- 仓库原**没有任何 Java 工程**（根目录仅 Go 示例文件），本次从零搭建 `todo-service` Maven 工程并落地系分 F01~F05。
- 交付范围严格对齐「最小闭环：仅创建」：新增 1 个接口 `POST /api/todo/item/create` + 1 张表 `todo_item`，未实现列表 / 详情 / 编辑 / 删除 / 状态流转。
- 验证结果：`mvn test` **45 个测试全部通过**（BUILD SUCCESS）；真实 HTTP 启动冒烟 4 项符合预期。
- 集成测试发现并修复 2 个真实缺陷：限流器多构造器导致 Spring 无法注入、集成测试数据未隔离。

## 模块进度追踪

| 序号 | 模块 | READ | TEST | IMPL | CHECK | DOCS | 状态 |
|:----:|------|:----:|:----:|:----:|:-----:|:----:|------|
| 1 | common（公共支撑层） | ✅ | ✅ | ✅ | ✅ | ✅ | 已完成 |
| 2 | todo-item（待办事项模块） | ✅ | ✅ | ✅ | ✅ | ✅ | 已完成 |

> 说明：本仓库无既有 Java 模块，`common` 与 `todo-item` 为本次新建的两个包级模块，故分两行跟踪。
> 实际执行顺序为「骨架 → 测试与实现同批交付 → 编译/单测纠偏」，不是严格的先测后码（见第 6 节偏差说明 D6）。

---

## 1. 📖 READ

### 模块职责

- **todo-item**：待办事项创建全流程——入参清洗校验、功能开关/灰度、幂等判定、落库、结果返回、埋点。
- **common**：统一响应、错误码、全局异常、登录态上下文与拦截器、文本清洗工具、时钟配置。

### 关键类列表

| 类 | 层 | 职责 |
|----|----|------|
| `TodoItemController` | 交互层 | `POST /api/todo/item/create`，`@Valid` 基础校验 → 限流 → Service |
| `CreateTodoItemCmd` | 交互层 | 入参 `itemName` / `description` / `requestId` |
| `TodoItemVO` | 交互层 | 出参 `itemId`(String) / `itemName` / `description` / `creator` / `gmtCreate` |
| `TodoItemService` / `TodoItemServiceImpl` | 服务层 | R01~R10 业务规则 |
| `TodoItemRepository` / `TodoItemRepositoryImpl` | 数据层 | `queryByRequestId` / `insert` |
| `TodoItemMapper` + `TodoItemMapper.xml` | 数据层 | 单表 SQL、`resultMap` 显式映射 |
| `TodoItemDO` | 数据对象 | 对应 `todo_item` |
| `TodoCreateProperties` | 配置 | `todo.create.*` |
| `TodoCreateRateLimiter` / `FixedWindowCounter` | 支撑 | 单用户 + 集群限流 |
| `TodoCreateMetrics` | 支撑 | 结果码/耗时/幂等命中埋点 |

### 依赖关系

`controller → service → repository → mapper → MySQL`；横切依赖 `common`；无 Redis / MQ / 外部 RPC。

### 已加载规范

- [x] naming.md
- [x] mysql.md
- [x] exception-logging.md
- [x] constants.md
- [x] frontend-backend.md
- [x] unit-testing.md
- [x] project-structure.md

---

## 2. 🧪 TEST

### 测试文件

| 测试类 | 路径 | 方法数 | 覆盖重点 |
|--------|------|:----:|----------|
| `TodoItemServiceImplTest` | `src/test/java/com/antdigital/todo/todo/service/impl/` | 20 | 正常创建、清洗、幂等命中/冲突、并发唯一键回查、R01~R04 边界、R09 开关与灰度 |
| `TodoItemControllerTest` | `src/test/java/com/antdigital/todo/todo/controller/` | 6 | HTTP 状态码与错误码映射、登录态、限流 `Retry-After`、系统异常 |
| `TodoCreateRateLimiterTest` | `src/test/java/com/antdigital/todo/todo/support/` | 4 | 单用户超限、窗口滚动、集群超限、阈值为 0 不限流 |
| `TextUtilTest` | `src/test/java/com/antdigital/todo/common/util/` | 12 | null/空白、trim、控制字符、零宽字符、码点长度 |
| `TodoItemCreateIntegrationTest` | `src/test/java/com/antdigital/todo/todo/` | 3 | 真实 Controller→Service→MyBatis→库：落库回查、重试同 ID、内容冲突 |

### 测试覆盖摘要

- 被测类：`TodoItemServiceImpl`（核心）、`TodoItemController`、`TodoCreateRateLimiter`、`TextUtil`
- 测试方法数：**45**
- 覆盖场景：正常路径 ✓、参数校验 ✓、幂等/并发 ✓、异常处理 ✓、边界值 ✓、功能开关与灰度 ✓、真实 SQL 落库 ✓
- 测试隔离：集成测试 `@BeforeEach` 清表；Mockito 严格模式无未使用 stub
- 未覆盖（有意识取舍）：分布式多实例限流、MySQL 主从切换、压测（见第 7 节）

---

## 3. 🔧 IMPL

### 已实现文件清单

工程骨架：

- `pom.xml`（Spring Boot 3.2.5 / Java 17 / MyBatis 3.0.3 / H2 test）
- `src/main/resources/application.yml`
- `src/main/resources/db/todo_item.sql`（DDL + `pk_` / `uk_` / `idx_` 索引）
- `src/main/resources/mapper/TodoItemMapper.xml`

公共支撑层（`com.antdigital.todo.common`）：

- `TodoApplication.java`
- `api/ApiResult.java`
- `constant/TodoConstants.java`、`constant/WebConstants.java`
- `context/InvokerContext.java`、`context/InvokerContextHolder.java`
- `exception/TodoErrorEnum.java`、`exception/BizException.java`、`exception/GlobalExceptionHandler.java`
- `web/LoginInterceptor.java`
- `config/WebMvcConfig.java`、`config/ClockConfig.java`
- `util/TextUtil.java`

待办事项模块（`com.antdigital.todo.todo`）：

- `controller/TodoItemController.java`、`controller/HealthController.java`
- `model/dto/CreateTodoItemCmd.java`、`model/vo/TodoItemVO.java`、`model/entity/TodoItemDO.java`
- `service/TodoItemService.java`、`service/impl/TodoItemServiceImpl.java`
- `repository/TodoItemRepository.java`、`repository/impl/TodoItemRepositoryImpl.java`
- `dao/mapper/TodoItemMapper.java`
- `config/TodoCreateProperties.java`
- `support/TodoCreateRateLimiter.java`、`support/FixedWindowCounter.java`、`support/TodoCreateMetrics.java`

测试资源：`src/test/resources/application-test.yml`、`src/test/resources/db/schema-h2.sql`

### 系分功能点落点

| 编号 | 功能 | 落点 |
|------|------|------|
| F01 | 新增待办事项 | `TodoItemController#createTodoItem` → `TodoItemServiceImpl#createTodoItem` |
| F02 | 入参校验与清洗 | `@Valid` + `TextUtil#cleanText` + `validateItemName/Description/RequestId` |
| F03 | 重复提交防护 | 先查 + `uk_todo_item_tenant_req` + `DuplicateKeyException` 回查 |
| F04 | 创建结果返回 | `TodoItemVO`（itemId 字符串、时间 `yyyy-MM-dd HH:mm:ss`） |
| F05 | 埋点与日志 | `TodoCreateMetrics`，日志不含描述原文 |

### 编译验证

✅ 通过（`mvn -B test`，BUILD SUCCESS）

---

## 4. ✅ CHECK

### L1 静态检查

| 检查项 | 规范要求 | 符合情况 | 说明 |
|--------|----------|:--------:|------|
| 命名规范 | 类大驼峰、方法/变量小驼峰、常量全大写 | ✅ | 枚举 `TodoErrorEnum`、实现类 `*Impl` 后缀、DO/VO/DTO 后缀均符合 |
| 分层与包结构 | 接口与实现分离、公共类入 `common` | ✅ | `service` / `service.impl`、`repository` / `repository.impl`；工具类 final + 私有构造 |
| 数科网关/出参 | lowerCamelCase、统一结构 | ✅ | `{result, msg, data}`，长整型转字符串 |
| 错误码 | 见偏差 D2 | ⚠️ | 采用系分定义的 `TODO_xxx`（对外契约优先），未用 `A/B/C+4 位` 规范格式 |
| 异常日志 | SLF4J 占位符、自定义异常、不吞异常 | ✅ | 业务失败 `warn`、系统异常 `error` 带堆栈；无 `System.out` / `printStackTrace` |
| 安全规范 | SQL `#{}`、入参校验、日志脱敏 | ✅ | Mapper 全部 `#{}`；不记录 `description` 原文；租户/创建人只取登录态 |
| MySQL 规范 | 小写表名、必备三字段、索引前缀、无 `SELECT *` | ✅ | `todo_item` 9 字段、`pk_`/`uk_`/`idx_` 命名、显式列清单 |
| 常量规范 | 无魔法值、类内/包内归类 | ✅ | 长度、删除标记、提示语集中于 `TodoConstants`；时间格式与正则集中在 Service |
| 并发处理 | 显式策略、无共享可变静态状态 | ✅ | `FixedWindowCounter` CAS 无锁；`InvokerContextHolder` ThreadLocal 在 `afterCompletion` 清理 |
| 单元测试 | `*Test` 命名、AAA、断言具体值、Mock 外部依赖 | ✅ | 45 个测试；仅 Mock Repository/Metrics/Service，不 Mock 值对象 |

### L2 动态验证

| 验证项 | 状态 | 说明 |
|--------|:----:|------|
| 编译验证 | ✅ | `mvn -B test` → BUILD SUCCESS |
| 单测验证 | ✅ | 45 tests, 0 failures, 0 errors（Service 20 / Controller 6 / Limiter 4 / TextUtil 12） |
| 集成验证 | ✅ | 3 个集成测试走真实 MyBatis + H2(MySQL 模式)，验证落库、唯一索引幂等、内容冲突 |
| 启动冒烟 | ✅ | 打 jar 启动后真实 HTTP 调用（详见下表） |

**真实 HTTP 冒烟结果（端口 18080，无 MySQL 环境）**

| 场景 | 期望 | 实测 |
|------|------|------|
| `GET /api/health`（免登录态） | 200 + `UP` | 200 `{"result":"OK","msg":"SUCCESS","data":"UP"}` |
| `POST` 无登录态请求头 | 401 | 401 `{"result":"UNAUTHORIZED",...}` |
| `POST` 缺 `itemName` | 400 `TODO_001` | 400 `{"result":"TODO_001","msg":"事项名称不能为空"}` |
| `POST` 合法入参（DB 未部署） | 500 `TODO_500` | 500 `{"result":"TODO_500","msg":"系统异常，请稍后重试"}` |

> 最后一项 500 为**预期结果**：本环境无 MySQL 实例，验证的是「数据库不可用时快速失败并返回受控错误码」，而非创建成功。创建成功的真实落库路径由集成测试覆盖。

### 检查中发现并修复的问题

| # | 问题 | 修复 |
|---|------|------|
| 1 | `TodoCreateRateLimiter` 存在两个构造器，Spring 无法推断，启动失败（`No default constructor found`） | 在依赖注入构造器上标注 `@Autowired` |
| 2 | 集成测试用例共享同一 `requestId` 且未清表，用例间相互污染导致 409 | 增加 `@BeforeEach` 清表，保证用例独立 |
| 3 | 限流测试存在弱断言 `assertThat(rateLimiter).isNotNull()` | 改为 `assertThatCode(...).doesNotThrowAnyException()` |

### 📋 待人工验证（本地）

```bash
# 需 JDK 17 + Maven 3.9+，默认 Maven 中央仓库
mvn compile -DskipTests
mvn test
mvn -Dtest=TodoItemServiceImplTest test
mvn -Dtest=TodoItemCreateIntegrationTest test

# MySQL 联调（先执行建表）
mysql -u root -p todo < src/main/resources/db/todo_item.sql
mvn spring-boot:run
curl -X POST http://127.0.0.1:8080/api/todo/item/create \
  -H 'Content-Type: application/json' -H 'X-Tenant-Id: TENANT0001' -H 'X-User-Id: 021337' \
  -d '{"itemName":"提交季度复盘材料","description":"整理 Q4 关键项目复盘","requestId":"3f1c9a6e-6b9e-4d0e-9a1b-2f7c5d8e4a10"}'
```

**验证环境说明**：本次执行环境预装无 JDK/Maven，且 apt 沙箱受限；为完成编译与测试验证，使用临时便携工具链（JDK 17.0.21 / Maven 3.9.9，均安装在 `/tmp`，依赖走阿里云镜像），**未向仓库写入任何环境文件**，仓库内仅包含源码、配置、DDL 与文档。

---

## 5. 📝 DOCS

| 文档 | 操作 | 内容 |
|------|------|------|
| `docs/ARCHITECTURE.md` | 新建 | 分层、模块清单、依赖方向、全局约束、部署形态、变更影响面 |
| `docs/modules/todo-item/README.md` | 新建 | 模块职责、关键类、依赖、API 与错误码、R01~R10 映射、并发策略、表结构 |
| `.agents/20261130-.../impl.md` | 新建 | 本编码报告 |

---

## 6. 偏差与取舍说明

| 编号 | 偏差 | 原因与影响 |
|------|------|------------|
| D1 | 从零新建 Maven 工程 | 仓库原无 Java 工程。按系分 A01 假设采用 Spring Boot 3 + Java 17 + MyBatis；`pom.xml`、`application.yml`、DDL 均为新增，未修改既有 Go 文件 |
| D2 | 错误码采用 `TODO_xxx` | 系分 5.1.2 已把 `TODO_001~TODO_004/500` 定为对外契约，优先于 `exception-logging.md` 的 `A/B/C` 5 位格式；已在 `TodoErrorEnum` 集中管理，后续可一对一映射 |
| D3 | 控制字符按字面全量过滤 | R07 明确「ASCII 0x00~0x1F、0x7F」，因此 `\t`/`\n`/`\r` 亦被过滤，名称与描述落库为单行文本；若产品要求描述保留换行，需修订 R07 |
| D4 | 限流为单机固定窗口 | 系分允许「网关/应用内均可」；集群阈值按单实例口径配置，多副本时需由网关或配置中心换算 |
| D5 | 灰度按租户尾号 | 对齐系分 7.2 方案 A：`gray-tenants` 为空表示全量；未命中返回 `TODO_004` |
| D6 | 测试与实现同批交付 | 本次先建骨架再补测试，非严格「先写测试再写实现」；但用例覆盖了正常/边界/异常/幂等全部分支，并额外补充真实 SQL 集成测试 |

## 7. 未完成 / 后续建议

| 项 | 说明 |
|----|------|
| MySQL 实库联调 | 本环境无 MySQL，建表脚本与 DDL 已就绪，需在测试环境执行并回归 |
| 多副本集群限流 | 当前为单实例固定窗口，集群 200 QPS 需由网关或集中式限流承接 |
| 性能压测 | 系分目标 P95 ≤ 200ms，需在测试环境压测验证 |
| 配置中心对接 | `todo.create.enabled` / `gray-tenants` 目前读本地配置，接入配置中心后支持秒级生效 |
| 监控指标上报 | `TodoCreateMetrics` 为应用内计数 + 结构化日志，接入监控系统后可替换为 Micrometer 指标 |
| 前端联调 | `requestId` 需前端在打开表单时生成并在重试中复用，需与前端确认生成时机 |
