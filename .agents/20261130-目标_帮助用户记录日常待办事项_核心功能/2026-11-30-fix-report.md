# 问题修复报告（Code Review 跟进）

> **变更** `todo-item-create` ｜ **分支** `task/DEV-d885ee0d-…` ｜ **日期** `2026-11-30` ｜ **执行** AiWork
>
> **依据**：`cr_report.md`（P0 = 0，P1 = 5，P2 = 9）与 `2026-11-30-cr-checklist.md`
> **规范**：`/dtazziboot-java-coding-standards`（命名、异常日志、安全、MySQL、单元测试、格式）

---

## 1. 修复总览

| 编号 | 等级 | 问题摘要 | 结果 | 主要落点 |
|------|:----:|----------|:----:|----------|
| P1-1 | P1 | 身份/租户取自可写请求头，无信任边界声明 | ⚠️ 代码层加固 + 文档固化；部署层待确认 | `LoginInterceptor.java:17-24,48`、`WebConstants.java:6-8`、`docs/ARCHITECTURE.md` |
| P1-2 | P1 | 集群限流按实例计数，且单用户拒绝仍消耗集群额度 | ✅ 顺序修复 + 口径固化 | `TodoCreateRateLimiter.java:19-22,64-67`、`application.yml:36` |
| P1-3 | P1 | 异常/成功日志缺 traceId、tenantId、creator | ✅ 已修复 | `TraceIdFilter.java`、`TraceContextHolder.java`、`LoginInterceptor.java:48`、`GlobalExceptionHandler.java:38-46,100-104`、`TodoItemServiceImpl.java:104-107,116-118` |
| P1-4 | P1 | 指标仅进程内累加，监控无法采集 | ✅ 已修复（Micrometer + Prometheus） | `pom.xml:37-46`、`TodoCreateMetrics.java:40-101`、`application.yml:41-51` |
| P1-5 | P1 | 应急开关读本地配置，需重启 | ⚠️ 文档固化；动态刷新需配置中心接入 | `docs/ARCHITECTURE.md` §5、`TodoCreateProperties.java` |
| P2-1 | P2 | 逻辑删除后幂等键冲突 → TODO_500 | ✅ 已修复 | `todo_item.sql:17-19`、`schema-h2.sql:17` |
| P2-2 | P2 | `catch (Throwable)` 过宽 | ✅ 已修复 | `TodoCreateMetrics.java:70` |
| P2-3 | P2 | DB 口令有默认占位值 | ✅ 已修复 | `application.yml:15-16` |
| P2-4 | P2 | 405/415/404 被吞成 TODO_500 | ✅ 已修复 | `GlobalExceptionHandler.java:78-97` |
| P2-5 | P2 | `FEATURE_CLOSED` 使用 403 | ✅ 已修复（503） | `TodoErrorEnum.java:24-25` |
| P2-6 | P2 | 测试行宽 > 120 | ✅ 已修复（全仓 0 处超标） | `TodoItemServiceImplTest.java` |
| P2-7 | P2 | 限流阈值无下限校验 | ✅ 已修复 | `TodoCreateProperties.java:16,26-30` |
| P2-8 | P2 | `@Pattern` 先于服务端 trim | ✅ 已修复 | `CreateTodoItemCmd.java:22-24` |
| P2-9 | P2 | 非静态 import 未按 ASCII 排序 | ✅ 已修复（全仓统一） | 全仓 35 个 `.java` |

---

## 2. 逐项改动说明

### P1-3 链路日志（异常 + 成功）

- 新增 `common/web/TraceIdFilter`：复用网关注入的 `X-Trace-Id`（8~64 位字母/数字/下划线/中划线），缺失或非法时生成 UUID，写入 MDC 与响应头，`finally` 清理（`TraceIdFilter.java:34-47`）。
- 新增 `common/context/TraceContextHolder`：MDC key `traceId` / `tenantId` / `creator` 的读写入与清理。
- `LoginInterceptor` 校验通过后同步写入 MDC 调用者信息，`afterCompletion` 与过滤器双重清理（`LoginInterceptor.java:48-50`）。
- `GlobalExceptionHandler` 的 5xx / 4xx 告警日志补齐 `traceId`、`tenantId`、`creator`（`GlobalExceptionHandler.java:38-46,100-104`）。
- `TodoItemServiceImpl` 成功与幂等命中日志显式输出 `traceId`（`TodoItemServiceImpl.java:104-107,116-118`）。
- `application.yml` 日志模板引入 `%X{traceId}`、`%X{tenantId}`、`%X{creator}`（`application.yml:38-41`）。

### P1-4 指标接入监控

- `pom.xml` 增加 `spring-boot-starter-actuator` 与 `micrometer-registry-prometheus`（`pom.xml:37-46`）。
- `TodoCreateMetrics` 由「LongAdder + 日志」改为 Micrometer：`todo_create_total{result}`、`todo_create_cost_ms`（含百分位直方图，支撑 P95）、`todo_create_idempotent_hit_total`（`TodoCreateMetrics.java:40-101`）。
- `application.yml` 仅暴露 `health`、`prometheus` 端点，并关闭健康详情（`application.yml:43-51`）；文档声明 `/actuator/**` 仅内网采集、网关不得对外路由。
- 埋点失败仍不影响主流程，异常捕获由 `Throwable` 收窄为 `RuntimeException`（同时闭环 P2-2）。

### P1-2 限流顺序与口径

- `acquire` 改为「先单用户、后集群」：被单用户限流拒绝的请求不再消耗集群额度（`TodoCreateRateLimiter.java:64-67`）。
- 明确集群额度为**单实例**口径并在配置、架构文档固化：多副本按「200 / 副本数」配置，集群级精确限流由网关承担。
- 阈值非正数时启动打印 WARN，避免静默关闭限流（`TodoCreateRateLimiter.java:54-57`）。

### P1-1 信任边界

- 代码层补充显式声明：`WebConstants`/`LoginInterceptor` Javadoc 明确「应用仅可由网关访问，网关必须剥离外部同名头」（`WebConstants.java:6-8`、`LoginInterceptor.java:17-24`）。
- 架构文档「全局约束 / 部署形态」同步固化该约束。
- **未闭环原因**：应用侧无网关签名协议定义，自行发明签名头会与平台协议冲突；该约束属部署与网关配置项，需安全评审确认。

### P1-5 秒级开关

- 架构文档明确当前实现读取本地 `application.yml`，需接入配置中心（Nacos/Apollo + `@RefreshScope`）方可免重启生效；本次未引入配置中心依赖（避免在无服务端约定的情况下引入新中间件依赖）。**记为发布前阻塞项**。

### P2 明细

| 编号 | 改动 |
|------|------|
| P2-1 | 唯一键改为 `(tenant_id, request_id, is_deleted)`，MySQL 与 H2 同步；SQL 注释说明「同一 requestId 仅保留一条已删除记录，二次删除需改写 request_id」 |
| P2-2 | `catch (Throwable)` → `catch (RuntimeException)`，保留「埋点失败不影响主流程」语义 |
| P2-3 | `password: ${TODO_DB_PASSWORD}`，缺失环境变量时启动失败 |
| P2-4 | 新增 `HttpRequestMethodNotSupportedException`(405)、`HttpMediaTypeNotSupportedException`(415)、`NoResourceFoundException`(404) 映射，保留真实 HTTP 状态；响应体沿用 `TODO_001`（规范要求不随意新增错误码） |
| P2-5 | `FEATURE_CLOSED` 改为 503 `SERVICE_UNAVAILABLE`，错误码与文案不变 |
| P2-6 | 两处超长行折行；全仓扫描 0 处 > 120 字符 |
| P2-7 | `TodoCreateProperties` 增加 `@Validated` + `@Min(1)`，误配置在启动期失败 |
| P2-8 | 移除 `requestId` 上的 `@Pattern`，保留 `@NotBlank`，长度/字符集/全占位统一由服务端 trim 后的 `validateRequestId` 校验 |
| P2-9 | 全仓非静态 import 按 ASCII 排序、静态 import 单独成组；10 个文件重排，其余本已有序或无 import |

---

## 3. 新增/调整测试

| 测试类 | 新增用例 | 覆盖点 |
|--------|----------|--------|
| `TodoItemServiceImplTest` | `should_cleanRequestId_when_requestIdHasSurroundingSpaces` | P2-8：带首尾空白的 requestId 经服务端 trim 后正常创建 |
| `TodoItemControllerTest` | `should_returnTodo004WithServiceUnavailable_when_featureClosed` | P2-5：TODO_004 + 503 |
| `TodoItemControllerTest` | `should_returnMethodNotAllowed_when_httpMethodUnsupported` | P2-4：405 不再映射为 TODO_500 |
| `TraceIdFilterTest`（新增） | `should_reuseGatewayTraceId_when_headerValid`、`should_generateTraceId_when_headerInvalid` | P1-3：链路透传、非法值兜底、请求后清理 |

用例数由 45 → **50**。

---

## 4. 验证结果

运行环境：`/tmp/toolchain/jdk-21.0.2` + `apache-maven-3.9.9`（以 `release 17` 编译，与 `pom.xml` 一致）。

### L1 静态检查

| 检查项 | 结果 |
|--------|:----:|
| 行宽 ≤ 120（全仓 35 个 `.java` 逐行统计） | ✅ 0 处超标 |
| Tab 缩进 | ✅ 0 处 |
| 非静态 import ASCII 排序（A2.4） | ✅ 全仓统一 |
| `catch (Throwable)` / `@Pattern` / `HttpStatus.FORBIDDEN` / `TODO_DB_PASSWORD:todo` 残留 | ✅ 均 0 处 |
| Java 语法解析（semgrep Java parser，被 git 跟踪的 29 个文件） | ✅ Parsed ~100% |

### L2 编译与单元测试

```bash
export JAVA_HOME=/tmp/toolchain/jdk-21.0.2
export PATH=$JAVA_HOME/bin:/tmp/toolchain/apache-maven-3.9.9/bin:$PATH

mvn -B -DskipTests compile
# BUILD SUCCESS ｜ Compiling 29 source files with javac [debug release 17]

mvn -B test
# BUILD SUCCESS
# Tests run: 50, Failures: 0, Errors: 0, Skipped: 0
```

| 测试类 | 用例数 | 结果 |
|--------|:------:|:----:|
| `TodoItemCreateIntegrationTest`（H2 + 全链路） | 3 | ✅ |
| `TodoItemServiceImplTest` | 21 | ✅ |
| `TodoCreateRateLimiterTest` | 4 | ✅ |
| `TextUtilTest` | 12 | ✅ |
| `TodoItemControllerTest` | 8 | ✅ |
| `TraceIdFilterTest` | 2 | ✅ |

> 构建产物 `target/` 已清理，工作区仅保留源码与文档变更。

---

## 5. 未闭环项（需发布前决策）

| 编号 | 事项 | 建议动作 | 责任方 |
|------|------|----------|--------|
| P1-1 | 网关信任边界 | 网关配置剥离外部 `X-Tenant-Id`/`X-User-Id`（或增加签名校验），并在部署单中声明「应用仅网关可达」 | 网关/运维 + 安全评审 |
| P1-5 | 秒级应急开关 | 接入配置中心（Nacos/Apollo）并开启 `@RefreshScope`，覆盖 `enabled` 与 `gray-tenants` | 平台配置中心 |
| P1-2（残余） | 集群级 200 QPS | 精确集群限流下沉网关或引入集中式计数；当前按「200 / 副本数」配置，属可接受的近似 | 架构 |
| P2-1（残余） | 二次逻辑删除 | 引入删除能力时改为「删除即改写 `request_id`」或恢复原唯一键 + 查询不过滤 `is_deleted` | 后续迭代 |

---

## 6. 变更文件清单

**主代码（10）**
- `pom.xml`
- `src/main/resources/application.yml`
- `src/main/resources/db/todo_item.sql`
- `src/main/java/com/antdigital/todo/common/constant/WebConstants.java`
- `src/main/java/com/antdigital/todo/common/context/TraceContextHolder.java`（新增）
- `src/main/java/com/antdigital/todo/common/web/TraceIdFilter.java`（新增）
- `src/main/java/com/antdigital/todo/common/web/LoginInterceptor.java`
- `src/main/java/com/antdigital/todo/common/exception/GlobalExceptionHandler.java`
- `src/main/java/com/antdigital/todo/common/exception/TodoErrorEnum.java`
- `src/main/java/com/antdigital/todo/todo/config/TodoCreateProperties.java`
- `src/main/java/com/antdigital/todo/todo/model/dto/CreateTodoItemCmd.java`
- `src/main/java/com/antdigital/todo/todo/service/impl/TodoItemServiceImpl.java`
- `src/main/java/com/antdigital/todo/todo/support/TodoCreateMetrics.java`
- `src/main/java/com/antdigital/todo/todo/support/TodoCreateRateLimiter.java`

**测试（5）**
- `src/test/java/com/antdigital/todo/common/web/TraceIdFilterTest.java`（新增）
- `src/test/java/com/antdigital/todo/todo/controller/TodoItemControllerTest.java`
- `src/test/java/com/antdigital/todo/todo/service/impl/TodoItemServiceImplTest.java`
- `src/test/java/com/antdigital/todo/todo/TodoItemCreateIntegrationTest.java`（import 排序）
- `src/test/java/com/antdigital/todo/todo/support/TodoCreateRateLimiterTest.java`（import 排序）
- `src/test/resources/db/schema-h2.sql`

**文档（2）**
- `docs/ARCHITECTURE.md`
- `docs/modules/todo-item/README.md`
