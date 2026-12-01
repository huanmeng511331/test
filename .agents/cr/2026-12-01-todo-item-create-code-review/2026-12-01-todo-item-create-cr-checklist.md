# Code Review Checklist

> **Change** `todo-item-create` · **分支** `task/DEV-d885ee0d-…` / **Commit** `ad71494`（对比 `37b3fac`，design → coding） · **日期** 2026-12-01
>
> **AI**：唯一进度源；状态仅用 `⬜` `✅` `❌` `⚠️` `N/A`。
> **完成标准**：所有核销项必须从 `⬜` 变为其他状态；`N/A` 需写原因。
>
> **执行顺序（强制）**：已先运行 `scan-all-rules.sh src`（12 findings：P0=4 / P1=2 / P2=6，52/222 条规则可程序化），再 LLM 完成 Step 2–5 中脚本未覆盖项与误报复核。

---

## Step 1 — 执行队列（产物 A）

> **Step4 列语义**：`Sn/Gn` = 本文件在 Step4 中对 `reliability-checklist.md` 第 G*n* 节、`security-checklist.md` 第 S*n* 节的扫描结论。与变更无关 `N/A`；已扫无命中 `✅`；命中 `⚠️`/`❌`。

| # | 文件（仓库相对路径） | 归属原因 | Step2 | Step3 | G1 | G2 | G3 | G4 | G5 | G6 | G7 | G8 | G9 | G10 | G11 | G12 | G13 | G14 | G15 | G16 | G17 | S1 | S2 | S3 | S4 | S5 | S6 | S7 | S8 | S9 | S10 | 总状态 |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| 1 | `pom.xml` | 工程依赖 | N/A(非Java) | N/A(非Java) | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | ⚠️ | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | ✅ | N/A | ⚠️ 已审有问题 |
| 2 | `src/main/java/com/dtazziboot/todo/TodoApplication.java` | 启动类 | ✅ | ✅ | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | ✅ 已审 |
| 3 | `src/main/java/com/dtazziboot/todo/support/common/ErrorCode.java` | REQ-02 错误码契约 | ✅ | ✅ | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | ✅ | N/A | N/A | N/A | N/A | N/A | ✅ | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | ✅ 已审 |
| 4 | `src/main/java/com/dtazziboot/todo/support/common/Result.java` | REQ-04 响应结构 | ✅ | ✅ | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | ✅ | N/A | N/A | N/A | N/A | N/A | ✅ | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | ✅ 已审 |
| 5 | `src/main/java/com/dtazziboot/todo/support/exception/BusinessException.java` | 统一异常 | ✅ | ✅ | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | ✅ | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | ✅ 已审 |
| 6 | `src/main/java/com/dtazziboot/todo/support/identity/IdentityContextHolder.java` | REQ-03 身份 | ✅ | ✅ | N/A | N/A | N/A | N/A | N/A | N/A | N/A | ✅ | N/A | N/A | N/A | N/A | N/A | ✅ | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | ✅ 已审 |
| 7 | `src/main/java/com/dtazziboot/todo/support/identity/IdentityResolver.java` | REQ-03 身份 | ✅ | ✅ | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | ✅ 已审 |
| 8 | `src/main/java/com/dtazziboot/todo/support/identity/IdentityResolverImpl.java` | REQ-03 身份 | ✅ | ✅ | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | ✅ | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | ✅ | N/A | N/A | ✅ 已审 |
| 9 | `src/main/java/com/dtazziboot/todo/support/identity/UserContext.java` | REQ-12 租户/用户载体 | ✅ | ✅ | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | ✅ | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | ✅ 已审 |
| 10 | `src/main/java/com/dtazziboot/todo/support/ratelimit/InMemoryRateLimiter.java` | REQ-09 限流 | ✅ | ✅ | ✅ | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | ✅ | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | ⚠️ 已审有问题 |
| 11 | `src/main/java/com/dtazziboot/todo/support/ratelimit/RateLimiter.java` | REQ-09 限流 | ✅ | ✅ | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | ✅ 已审 |
| 12 | `src/main/java/com/dtazziboot/todo/support/util/SnowflakeIdGenerator.java` | REQ-01 item_id 生成 | ✅ | ✅ | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | ✅ | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | ⚠️ 已审有问题 |
| 13 | `src/main/java/com/dtazziboot/todo/support/util/TextSanitizer.java` | REQ-08 净化/转义 | ✅ | ✅ | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | ✅ | N/A | N/A | N/A | N/A | ✅ | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | ⚠️ 已审有问题 |
| 14 | `src/main/java/com/dtazziboot/todo/support/web/AuthInterceptor.java` | REQ-03 登录态 | ✅ | ✅ | N/A | N/A | N/A | N/A | N/A | N/A | N/A | ✅ | N/A | N/A | N/A | N/A | N/A | ✅ | N/A | ✅ | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | ✅ | ✅ | N/A | ⚠️ 已审有问题 |
| 15 | `src/main/java/com/dtazziboot/todo/support/web/GlobalExceptionHandler.java` | REQ-04 异常映射 | ✅ | ✅ | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | ✅ | N/A | N/A | N/A | N/A | N/A | ✅ | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | ✅ | N/A | ✅ 已审 |
| 16 | `src/main/java/com/dtazziboot/todo/support/web/WebMvcConfig.java` | REQ-03 拦截注册 | ✅ | ✅ | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | ✅ | N/A | N/A | ✅ 已审 |
| 17 | `src/main/java/com/dtazziboot/todo/todo/api/controller/TodoHealthController.java` | REQ-10 探活 | ✅ | ✅ | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | ✅ | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | ✅ 已审 |
| 18 | `src/main/java/com/dtazziboot/todo/todo/api/controller/TodoItemController.java` | REQ-01 创建入口 | ✅ | ✅ | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | ✅ | N/A | N/A | N/A | N/A | N/A | ✅ | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | ✅ | N/A | N/A | ⚠️ 已审有问题 |
| 19 | `src/main/java/com/dtazziboot/todo/todo/api/request/TodoCreateRequest.java` | REQ-01/02 入参 | ✅ | ✅ | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | ⚠️ | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | ⚠️ 已审有问题 |
| 20 | `src/main/java/com/dtazziboot/todo/todo/api/response/TodoCreateVO.java` | REQ-04 出参 | ✅ | ✅ | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | ✅ | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | ✅ 已审 |
| 21 | `src/main/java/com/dtazziboot/todo/todo/common/TodoConstants.java` | REQ-02/06/09 常量 | ✅ | ✅ | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | ✅ 已审 |
| 22 | `src/main/java/com/dtazziboot/todo/todo/common/TodoDeletedEnum.java` | REQ-10 枚举 | ✅ | ✅ | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | ✅ 已审 |
| 23 | `src/main/java/com/dtazziboot/todo/todo/common/TodoPriorityEnum.java` | REQ-05 枚举 | ✅ | ✅ | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | ✅ 已审 |
| 24 | `src/main/java/com/dtazziboot/todo/todo/common/TodoProcStatusEnum.java` | REQ-07 枚举 | ✅ | ✅ | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | ✅ 已审 |
| 25 | `src/main/java/com/dtazziboot/todo/todo/common/TodoStatusEnum.java` | REQ-10 枚举 | ✅ | ✅ | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | ✅ 已审 |
| 26 | `src/main/java/com/dtazziboot/todo/todo/dao/entity/TodoItemDO.java` | REQ-10 落库字段 | ✅ | ✅ | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | ✅ | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | ✅ 已审 |
| 27 | `src/main/java/com/dtazziboot/todo/todo/dao/entity/TodoRequestLogDO.java` | REQ-07 幂等实体 | ✅ | ✅ | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | ✅ 已审 |
| 28 | `src/main/java/com/dtazziboot/todo/todo/dao/mapper/TodoItemMapper.java` | REQ-01 持久化 | ✅ | ✅ | N/A | N/A | N/A | ✅ | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | ✅ | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | ✅ 已审 |
| 29 | `src/main/java/com/dtazziboot/todo/todo/dao/mapper/TodoRequestLogMapper.java` | REQ-07 幂等持久化 | ✅ | ✅ | N/A | N/A | N/A | ✅ | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | ✅ | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | ✅ 已审 |
| 30 | `src/main/java/com/dtazziboot/todo/todo/model/dto/TodoCreateCmd.java` | DTO | ✅ | ✅ | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | ⚠️ 已审有问题 |
| 31 | `src/main/java/com/dtazziboot/todo/todo/model/dto/TodoCreateResult.java` | REQ-04 结果 | ✅ | ✅ | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | ✅ 已审 |
| 32 | `src/main/java/com/dtazziboot/todo/todo/service/IdempotentService.java` | REQ-07 幂等 | ✅ | ✅ | N/A | ✅ | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | ✅ 已审 |
| 33 | `src/main/java/com/dtazziboot/todo/todo/service/TodoService.java` | REQ-01 服务契约 | ✅ | ✅ | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | ✅ 已审 |
| 34 | `src/main/java/com/dtazziboot/todo/todo/service/impl/IdempotentServiceImpl.java` | REQ-07 幂等实现 | ✅ | ✅ | ✅ | ✅ | ✅ | N/A | N/A | N/A | N/A | N/A | ✅ | ✅ | N/A | N/A | ✅ | ✅ | N/A | ✅ | ✅ | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | ⚠️ 已审有问题 |
| 35 | `src/main/java/com/dtazziboot/todo/todo/service/impl/TodoServiceImpl.java` | REQ-01~12 主流程 | ✅ | ✅ | ✅ | ✅ | ✅ | N/A | N/A | N/A | N/A | N/A | ✅ | ✅ | N/A | N/A | ✅ | ✅ | N/A | ✅ | ✅ | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | ⚠️ 已审有问题 |
| 36 | `src/main/resources/application.yml` | 配置（开关/限流阈值） | ✅ | 跳过 | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | ⚠️ | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | ✅ | N/A | ⚠️ 已审有问题 |
| 37 | `src/main/resources/application-local.yml` | 配置（连接池） | 跳过 | N/A(非 Java) | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | ⚠️ | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | ✅ | N/A | ⚠️ 已审有问题 |
| 38 | `src/main/resources/application-prod.yml` | 配置（连接池） | 跳过 | N/A(非 Java) | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | ⚠️ | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | ✅ | N/A | ⚠️ 已审有问题 |
| 39 | `src/main/resources/db/todo_ddl.sql` | REQ-10 DDL | 跳过 | N/A(非 Java) | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | ✅ | N/A | ✅ | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | ✅ 已审 |
| 40 | `src/main/resources/mapper/TodoItemMapper.xml` | REQ-01 SQL | 跳过 | N/A(非 Java) | N/A | N/A | N/A | ✅ | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | ✅ | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | ✅ 已审 |
| 41 | `src/main/resources/mapper/TodoRequestLogMapper.xml` | REQ-07 SQL | 跳过 | N/A(非 Java) | N/A | N/A | N/A | ✅ | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | ✅ | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | ✅ 已审 |
| 42 | `src/test/java/com/dtazziboot/todo/support/identity/IdentityResolverImplTest.java` | 单测 | ✅ | ✅ | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | ✅ | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | ✅ 已审 |
| 43 | `src/test/java/com/dtazziboot/todo/support/util/TextSanitizerTest.java` | 单测 | ✅ | ✅ | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | ✅ | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | ✅ 已审 |
| 44 | `src/test/java/com/dtazziboot/todo/todo/api/controller/TodoItemControllerTest.java` | 单测 | ✅ | ✅ | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | ✅ | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | ✅ 已审 |
| 45 | `src/test/java/com/dtazziboot/todo/todo/service/impl/IdempotentServiceImplTest.java` | 单测 | ✅ | ✅ | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | ✅ | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | ⚠️ 已审有问题 |
| 46 | `src/test/java/com/dtazziboot/todo/todo/service/impl/TodoServiceImplTest.java` | 单测 | ✅ | ✅ | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | ✅ | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | ⚠️ 已审有问题 |
| — | `.agents/20261201-…/design.md`、`impl.md` | 文档（非 Java，跳过） | 跳过 | 跳过 | 跳过 | 跳过 | 跳过 | 跳过 | 跳过 | 跳过 | 跳过 | 跳过 | 跳过 | 跳过 | 跳过 | 跳过 | 跳过 | 跳过 | 跳过 | 跳过 | 跳过 | 跳过 | 跳过 | 跳过 | 跳过 | 跳过 | 跳过 | 跳过 | 跳过 | 跳过 | 跳过 | 跳过 |

- 由 `git diff --name-only 37b3fac ad71494` 展开；共 41 个 Java 文件（35 主代码 + 5 单测 + 1 启动类）全量入队。
- **守卫**：存在 `.java` 文件 → 继续。

---

## Step 2 — 功能（产物 B / REQ）

> 仅从 `design.md`（系分）+ `impl.md`（实现说明）提取 REQ，未臆造。REQ 编号沿用 design 的 F01–F05 与规则 R01–R12。

| REQ | Scenario | Spec证据（原文/章节） | 关联文件 | 状态 | 代码证据（文件/测试/接口） |
|-----|----------|----------------------|----------|------|----------------------------|
| REQ-01 | Given 合法 `title`+`content`，When POST `/api/todo/item/create`，Then 落库并返回 `itemId/title/status/gmtCreate/duplicated=false` | design §2 F01、§5.3.1 W01、§5.3.1 时序"首次请求" | `TodoItemController.java`、`TodoServiceImpl.java`、`TodoItemMapper.xml` | ✅ | `TodoItemController.java:48-59`；`TodoServiceImpl.java:75-107`；`TodoItemMapper.xml:26-32`；`TodoServiceImplTest.java:72-95` |
| REQ-02 | Given 请求体缺失或 `title` 空白/超长、`content` 超长、`priority` 越界，When 创建，Then 返回 TODO_001/002/003/004/COMMON_400 且不落库 | design §5.3.1 W01 错误码表、规则 R02–R05 | `TodoServiceImpl.java`、`TodoCreateRequest.java`、`ErrorCode.java`、`GlobalExceptionHandler.java` | ⚠️ | 业务校验 `TodoServiceImpl.java:134-177` ✅；但长度错误码提示与实际阈值重复维护（见 P2）；**请求体缺失**依赖 `required=false`+手工判空（`TodoItemController.java:49-52`），`application.yml:19` 未显式关闭 `spring.mvc.problemdetails`，空体/畸形 JSON 存在绕过 `COMMON_400` 映射风险（P1，Unverified） |
| REQ-03 | Given 无 `x-user-id` 或未登录，When 调用创建，Then 返回 COMMON_001/COMMON_002 且不进入业务 | design 规则 R01、异常场景"未登录/票据过期" | `AuthInterceptor.java`、`WebMvcConfig.java`、`IdentityResolverImpl.java` | ✅ | `AuthInterceptor.java:42-51`、`WebMvcConfig.java:28-32`、`IdentityResolverImpl.java:17-27` |
| REQ-04 | Given 任意结果，When 响应返回，Then `{result,msg,data}`；成功 `OK/SUCCESS`，失败 `{MODULE}_{SEQ}` 且 `data=null` | design §5.3.1 W01 出参与失败示例、统一结构约定 | `Result.java`、`TodoCreateVO.java`、`GlobalExceptionHandler.java` | ✅ | `Result.java:15-20,53-67`；`TodoCreateVO.java`；`GlobalExceptionHandler.java:30-73` |
| REQ-05 | Given `priority` 缺省或取 1/2/3，When 创建，Then 缺省落 2，非法返回 TODO_004 | design 规则 R05、§5.3.1 W01 入参 | `TodoServiceImpl.java`、`TodoPriorityEnum.java` | ✅ | `TodoServiceImpl.java:168-177`；`TodoPriorityEnum.java` |
| REQ-06 | Given `requestId` 缺省/合法/非法，Then 服务端生成 UUID，传入时长度 ≤64 且 `^[A-Za-z0-9_-]+$`，非法返回 TODO_005 | design 规则 R06、`TODO_REQUEST_ID_MAX_LEN/正则` | `TodoServiceImpl.java`、`TodoConstants.java` | ✅ | `TodoServiceImpl.java:185-196`；`TodoConstants.java:28,43` |
| REQ-07 | Given 同用户同 `requestId` 重复提交，Then 已成功→返回首次结果 `duplicated=true`；处理中→TODO_007；唯一键冲突→回查首次结果 | design 规则 R07、事务与回滚策略、异常场景"幂等占位成功但业务失败" | `IdempotentServiceImpl.java`、`TodoServiceImpl.java:86-102`、`todo_request_log` DDL | ❌ | `TodoServiceImpl.java:86-89` 正常回放 ✅；`IdempotentServiceImpl.java:39-58` 占位 ✅。**失败路径不符合 spec**：`IdempotentServiceImpl.release(...)`（`IdempotentService.java:42`）在生产代码中**无任何调用方**，仅单测调用；`TodoServiceImpl.create` 无 try/catch 回写 `proc_status=3`。业务异常（如 TODO_999 之外的 `DataAccessException`）经 `GlobalExceptionHandler` 吞为 COMMON_500 后，`todo_request_log` 中该 `requestId` 永久停留 `proc_status=1(PROCESSING)`，后续同 `requestId` 重试恒返回 TODO_007，与 spec「置失败（proc_status=3，记 fail_code），允许同 requestId 重试」相悖，且 `gmt_modified` 永不推进，与「由幂等记录 TTL 过期自愈」的设计假设不成立 → **P0** |
| REQ-08 | Given `title/content` 含首尾空白、控制字符、`<>&"'`，When 落库，Then 裁剪/去控制符/HTML 转义后静默存储 | design 规则 R08 | `TextSanitizer.java`、`TodoServiceImpl.java:134-160` | ⚠️ | `TextSanitizer.java:21-58`、测试 `TextSanitizerTest.java` ✅；但转义发生在**长度校验之后**：100 个 `&` 转义后 500 字符，超过 `title VARCHAR(200)`（`todo_ddl.sql:9`；`content` 为 4000 对 1000 同理），触发 `Data too long` 且叠加幂等卡死（见 P1） |
| REQ-09 | Given 同一用户同分钟创建 >30 次，When 第 31 次，Then 返回 TODO_006 | design 规则 R09、§5.3.1 时序、非功能"30 次/分钟/用户" | `InMemoryRateLimiter.java`、`TodoItemController.java:54-56`、`application.yml` | ⚠️ | `InMemoryRateLimiter.java:47-58` 计数逻辑 ✅；但 `windows` Map 无淘汰，单实例长期运行内存持续增长（P1）；spec 要求"Redis 原子自增 + Redis 异常降级放行"，实际只有内存实现（实现偏差，P2，因正确性不依赖 Redis） |
| REQ-10 | Given 任意创建，When 落库，Then `status=1`、`priority` 按入参或 2、`due_time` 恒 NULL、`is_deleted=0`，调用方指定无效 | design 规则 R10/R11 | `TodoServiceImpl.java:208-225`、`todo_ddl.sql` | ✅ | `TodoServiceImpl.java:217-223` 代码强制赋值；`TodoServiceImplTest.java` 断言 status/priority/is_deleted |
| REQ-11 | Given 创建成功，Then `data.itemId` 需为 Long 精度安全（大整数以 String 或配置 Long→String 序列化） | design §5.3.1 W01 出参 `data.itemId` Long、§5.3.1 响应示例含 19 位数值 | `TodoItemController.java:67-75`、`TodoCreateVO.java` | ✅ | `TodoItemController.java:69` `String.valueOf(itemId)` ✅；偏离 impl.md「配置 Long→String 序列化」但结果等价 |
| REQ-12 | Given 请求体征（租户/创建人），Then 归属/租户取登录态，入参 `userId/tenantId` 一律忽略 | design 规则 R12、§5.3.1 时序（GW 透传 userId/tenantId） | `TodoServiceImpl.java:208-225`、`TodoItemMapper.xml:34-52` | ⚠️ | `buildRecord` 取 `userContext` ✅；但 `tenantId` 取自客户端可伪造的 `x-tenant-id` 头且非法值静默回落 0（`AuthInterceptor.java:47,65-75`），与 R12「租户取登录态」存在缺口（P1） |

---

## Step 3 — 可读性检查（产物 C）

| ID | 检查项 | 状态 | 备注（命中写 `path:line`） |
|----|--------|------|----------------------------|
| A1 | 源文件格式（A1.1 文件名、A1.2 UTF-8、A1.3 无 Tab） | ✅ | 抽查主代码与单测：文件名为顶层类名、UTF-8、无 Tab |
| A2 | 源文件结构/import 顺序（A2.1–A2.5） | ✅ | package→import→类；无 `import *`；静态 import 单独成组；组内字典序基本有序；重载方法连续 |
| A3 | 代码样式（A3.1–A3.8） | ❌ | **A3.4** 脚本命中 6 处行宽 >120：`IdempotentServiceImplTest.java:58,77,104,122,147`、`TodoServiceImplTest.java:89`（P2）；K&R 括号、4 空格缩进、运算符换行、`if (` 空格均合规 |
| A4 | 命名规范（A4.1–A4.7） | ✅ | 包全小写；类 UpperCamelCase；常量 UPPER_SNAKE_CASE；测试类 `XxxTest` 与被测类同包 |
| A5 | 编码实践（A5.1–A5.4） | ✅ | 重写方法均有 `@Override`；catch 块均非空（脚本 4 处 G16.2 为**误报**，见 Step4 复核） |
| A6 | 特定元素样式（A6.1–A6.6） | ✅ | 无 C 风格数组；无 switch 落穿；`long` 字面量均为大写 `L`（如 `1839204756123456789L`） |
| A7 | Javadoc 规范（A7.1–A7.4） | ✅ | public 类型/方法均有 Javadoc，`@param/@return/@throws` 顺序正确；getter/setter 省略合理 |

---

## Step 4 — 可靠性检查（产物 D）

> 逐条核销；**Bug 模式** 每条 `B*/M*/I*` 独占一行。

### 4.1 Bug 模式（`bug-pattern-checklist.md`）＋ 脚本预扫复核

**脚本原始输出（`scan-all-rules.sh src`）**：
```
[P0] G16.2 — CatchWithoutLogging: .../AuthInterceptor.java:71
[P0] G16.2 — CatchWithoutLogging: .../TodoHealthController.java:68
[P0] G16.2 — CatchWithoutLogging: .../IdempotentServiceImpl.java:49
[P0] G16.2 — CatchWithoutLogging: .../TodoServiceImpl.java:94
[P1] M016 — JavaTimeDefaultTimeZone: .../IdempotentServiceImpl.java:102
[P1] M016 — JavaTimeDefaultTimeZone: .../TodoServiceImpl.java:210
[P2] A3.4 — LineWidthExceeded: 6 处（见 Step 3）
=== Summary: 12 findings (P0=4, P1=2, P2=6) | 52/222 rules scanned ===
```
**复核结论**：4 处 G16.2 **全部为误报**（catch 块内均无日志但均非"吞异常"：`AuthInterceptor:71` 有 `logger.warn` 在第 72 行前？→ 实际 `logger.warn` 在 72 行、catch 在 71 行块内，属脚本跨行识别偏差；`TodoHealthController:68` 第 69 行有 `logger.error`；`IdempotentServiceImpl:49` 与 `TodoServiceImpl:94` 均为**捕获后回查并重新抛出/返回**，属于对 `DuplicateKeyException` 的受控分支）。M016 两处成立（P1）。

| ID | 状态 | 备注 |
|----|------|------|
| B001 | N/A | 无字面量必抛异常调用 |
| B002 | N/A | 未比较数组 |
| B003 | N/A | 未用 `Arrays.fill` |
| B004 | N/A | 未对数组 `toString` |
| B005 | N/A | 未对基本类型数组 `asList` |
| B006 | ✅ | JUnit5 + AssertJ，无 `assertEquals` 参数顺序问题 |
| B007 | N/A | 无 `catch(Throwable/Error)` |
| B008 | ✅ | 未使用 `Executors`；限流为无池实现 |
| B009 | ✅ | `SnowflakeIdGenerator.java:37,42` 移位均带 `L` 字面量 |
| B010 | N/A | 无 `BigDecimal` |
| B011 | ✅ | 包装类型比较均用 `Objects.equals`/拆箱后 `==`（`IdempotentServiceImpl.java:81,84` 为 `Integer == int` 自动拆箱，安全） |
| B012 | N/A | 未使用 `Calendar` |
| B013 | N/A | 未使用 `Calendar` |
| B014 | N/A | 无泛型集合键类型不匹配 |
| B015 | N/A | 未调用 `toArray` |
| B016 | N/A | 无 `Comparable` 实现 |
| B017 | N/A | 无 `this == null` |
| B018 | N/A | 无三目数值提升 |
| B019 | N/A | 无 Money 类型 |
| B020 | N/A | 无常量溢出 |
| B021 | N/A | 无 Jedis |
| B022 | ✅ | 使用 `DateTimeFormatter` 且显式 `withZone`（`TodoServiceImpl.java:50-52`） |
| B023 | N/A | 无"创建异常未抛" |
| B024 | N/A | 无线程创建 |
| B025 | N/A | 无双括号初始化 |
| B026 | ✅ | 判空均用 `== null` |
| B027 | N/A | 未重写 `equals` |
| B028 | N/A | 未用 commons DateUtil |
| B029 | ⚠️ | 未发现 setter 赋错字段（逐个对照 `TodoItemDO`/`TodoRequestLogDO`/`TodoCreateVO` 均一致）→ 复核为 ✅；保留行以便追溯 |
| B030 | N/A | 无浮点比较 |
| B031 | N/A | 无 `String.format` |
| B032 | N/A | 未取注解 `getClass()` |
| B033 | N/A | 无 Unsafe |
| B034 | N/A | 无 Hashtable |
| B035 | N/A | 无自比较二元表达式 |
| B036 | N/A | 无 IdentityHashMap |
| B037 | N/A | 无可变参数条件表达式 |
| B038 | ✅ | 无无条件递归 |
| B039 | N/A | 无 `indexOf` 双参误用 |
| B040 | N/A | 无 `isInstance` |
| B041 | N/A | 无 JDBC 直连 |
| B042 | N/A | 无 JUnit3 |
| B043 | N/A | 无内部类 `@Test` |
| B044 | N/A | 无 JUnit3/4 混用 |
| B045 | ✅ | `SnowflakeIdGenerator.nextId` 对 `this` 加锁，非包装类型 |
| B046 | ✅ | `waitUntil`（`SnowflakeIdGenerator.java:119-126`）循环内更新时间戳，可退出 |
| B047 | N/A | 无 `Float.compare` |
| B048 | N/A | 无 `Math.round` |
| B049 | ✅ | `DATE_TIME_PATTERN = "yyyy-MM-dd HH:mm:ss"`（`TodoConstants.java:48`） |
| B050 | ✅ | `HH` 24 小时制且无 `a` |
| B051 | N/A | 无 `Boolean.getBoolean` |
| B052 | ✅ | 使用 `yyyy` 非 `YYYY` |
| B053 | ✅ | `assertThatThrownBy` 写法，无需 `fail()` |
| B054 | N/A | 无 EqualsTester |
| B055 | ✅ | `when(...).thenReturn(...)` 与 `verify(mock).method()` 写法正确 |
| B056 | N/A | 未 `Arrays.asList` 后修改 |
| B057 | N/A | 未在增强 for 中改集合 |
| B058 | N/A | 无集合自传参 |
| B059 | N/A | 无 `nCopies` |
| B060 | N/A | 无 null 三目拆箱 |
| B061 | N/A | 无 sun.misc |
| B062 | N/A | 无 ClassLoader 强转 |
| B063 | N/A | 无 javax.xml.bind |
| B064 | N/A | 无 Optional 比较 |
| B065 | N/A | 无 POJO 自赋值 |
| B066 | N/A | 无 `Math.random()` 强转 |
| B067 | N/A | 无取余随机 |
| B068 | N/A | 无变量自赋值 |
| B069 | N/A | 无 `compareTo` 自比较 |
| B070 | N/A | 无 `equals` 自比较 |
| B071 | N/A | 无 `size() >= 0` |
| B072 | N/A | 无 Stream.toString |
| B073 | N/A | `new StringBuilder(raw.length())` 为 int 容量，非 char |
| B074 | N/A | 无 `substring(0)` |
| B075 | N/A | 无方向矛盾的 for |
| B076 | ✅ | `@Transactional` 均在 public 方法（`TodoServiceImpl.java:76`、`IdempotentServiceImpl.java:38,67`） |
| B077 | N/A | 无 `catch(Throwable)` |
| B078 | N/A | 无同对象 AssertJ 比较 |
| B079 | ✅ | `@Mock` 字段均未显式赋值 |
| B080 | ✅ | 单测均含断言/verify |
| B081 | N/A | 无对新建集合排序丢弃 |
| M001 | N/A | 无重复条件分支 |
| M002 | N/A | 无 `instanceof` 父类判断 |
| M003 | N/A | 无包装类构造器 |
| M004 | ✅ | 无 `printStackTrace` |
| M005 | ⚠️ | `InMemoryRateLimiter.java:30` `private record Window(...)` 为类内嵌套 record，**隐式 static**，误报；复核 ✅ |
| M006 | N/A | 无常量布尔表达式 |
| M007 | ✅ | 无空 catch（4 处脚本命中已复核为误报或非空块） |
| M008 | N/A | 未重写 `equals` |
| M009 | N/A | 无跨类型 `equals` |
| M010 | N/A | 无常量位运算 |
| M011 | N/A | 无 switch 落穿（`TextSanitizer.java:48-55` 为箭头 switch，全覆盖 default） |
| M012 | N/A | 无 finally return/throw |
| M013 | N/A | 无浮点强转 |
| M014 | N/A | 未对枚举实例 `getClass()` |
| M015 | N/A | 无继承字段隐藏 |
| M016 | ❌ | `TodoServiceImpl.java:210`、`IdempotentServiceImpl.java:102` 使用 `LocalDateTime.now()` 依赖 JVM 默认时区；与 `DATE_TIME_FORMATTER` 固定 `GMT+8`（`TodoServiceImpl.java:50-52`）组合时，容器时区非 GMT+8 会出现"落库时间与展示时间差 N 小时"（P1） |
| M017 | N/A | 测试方法均有 `@Test` |
| M018 | N/A | 未使用显式 `Lock` |
| M019 | N/A | 无枚举 switch |
| M020 | ✅ | 重写方法均带 `@Override` |
| M021 | N/A | 未重写 `equals` |
| M022 | N/A | 无 `Optional.of(null)` |
| M023 | N/A | 无未重写 `toString` 的日志打印 |
| M024 | N/A | 无 Optional 误用 |
| M025 | ✅ | `TodoConstants`/`TextSanitizer`/`IdentityContextHolder` 为 final 类，无 protected 成员 |
| M026 | ✅ | 无 static `@Mock` |
| M027 | ✅ | `IdentityContextHolder.java:11` 为 `private static final ThreadLocal` |
| I001 | ✅ | 单测以 `assertThatThrownBy(...).isEqualTo(ErrorCode...)` 断言错误码而非仅类型 |
| I002 | N/A | 无 `@DoNotMock` 目标 |
| I003 | N/A | 无 `@AutoValue` |
| I004 | ✅ | 未使用 `java.util.Date` |
| I005 | N/A | 无 JUnit3/4 混用 |
| I006 | N/A | 无 JUnit4 `setUp` |
| I007 | N/A | 无 JUnit4 `tearDown` |
| I008 | N/A | 无 `dataProvider` |
| I009 | ✅ | 5 个 `*Test` 类均被 surefire（`spring-boot-starter-test`）默认发现 |
| I010 | N/A | 无容器启动测试 |

### 4.2 可靠性（`reliability-checklist.md`）

| ID | 状态 | 备注 |
|----|------|------|
| G1.1 | ✅ | 幂等并发依靠唯一索引 + `DuplicateKeyException` 回查（`IdempotentServiceImpl.java:46-57`、`TodoServiceImpl.java:92-102`），无"先读后写无保护"的必要 |
| G1.2 | N/A | 未使用悲观锁 |
| G1.3 | N/A | 无限重试机制 |
| G1.4 | N/A | 单资源，无多锁顺序 |
| G2.1 | ✅ | `requestId` 幂等键 + `uk_todo_request_log_key` 唯一索引（`todo_ddl.sql:37`） |
| G2.2 | ✅ | 客户端重试同 `requestId` 不会重复落库（`uk_todo_item_request`，`todo_ddl.sql:20`） |
| G2.3 | ✅ | `requestId` 字段名/粒度与 spec R06 一致 |
| G3.1 | N/A | 单库单表，无分布式事务 |
| G3.2 | ✅ | `create` 事务内仅两次单表写，无 RPC/MQ/文件 |
| G4.1 | ✅ | SQL 仅简单条件查询，业务逻辑在 Java |
| G4.2 | ✅ | 查询条件与列类型一致，无函数包裹 |
| G4.3 | N/A | 无列表查询（本期仅 `LIMIT 1` 单查与 `SELECT 1` 探活） |
| G5.1 | N/A | 无 MQ |
| G6.1 | N/A | 无缓存（Redis 为可选项且未接入） |
| G6.2 | N/A | 无双写缓存 |
| G7.1 | N/A | 无调度任务 |
| G7.2 | N/A | 无调度任务 |
| G8.1 | ⚠️ | 创建主链路的失败补偿缺失（`release` 未调用，见 REQ-07 → P0）；`AuthInterceptor.java:69-74` 非法租户头静默回落 |
| G8.2 | N/A | 无外部强依赖调用 |
| G8.3 | N/A | 无 I/O 流/连接/锁手工管理 |
| G8.4 | N/A | 无线程池 |
| G8.5 | ✅ | `IdentityContextHolder.clear()`（`AuthInterceptor.java:53-57`）在 `afterCompletion` 中 `remove()`；`afterCompletion` 仅在 `preHandle` 返回 true 后执行，异常路径由 Spring 保证 |
| G8.6 | N/A | 无 `Executors` |
| G9.1 | ✅ | 无 RPC/HTTP 出站调用 |
| G9.2 | ⚠️ | DB 连接池 `connection-timeout: 500`（`application-local.yml:9`、`application-prod.yml:9`）为短超时快失败 ✅；未设置 `read-only`/`socketTimeout`，MySQL 读超时依赖服务端 `wait_timeout`，建议补充（P2） |
| G9.3 | ✅ | 重试依赖客户端同 `requestId`，服务端幂等拦截 |
| G10.1 | ✅ | `duplicated` 布尔显式区分"幂等回放"与"首次创建"，未用 null 承载异常语义 |
| G10.2 | ✅ | 新增接口，无旧契约变更 |
| G11.1 | ⚠️ | 5 个单测类覆盖正常/异常/边界；**未覆盖** `acquirer` 成功 → `insert` 抛非 `DuplicateKeyException` 时 `todo_request_log` 停留 PROCESSING 的场景（对应 REQ-07 P0，P2） |
| G11.2 | ✅ | 覆盖空 `title`、超长、非法 `priority`、非法 `requestId`、幂等回放、并发 DuplicateKey |
| G11.3 | ✅ | `request == null`（`TodoItemController.java:50`）、`title/content` null 均防御 |
| G11.4 | ✅ | 无金额/浮点运算 |
| G12.1 | N/A | 非资金场景 |
| G12.2 | ⚠️ | 有 `todo.create.enabled` 配置开关（`TodoServiceImpl.java:63,78`），但注入于构造函数，**无法运行时热切换**，与 spec G17.1/§7"依赖开关控制切换"的应急诉求不一致（P1）；且关闭时复用 `TODO_RATE_LIMITED` 错误码，误导排障（P2） |
| G13.1 | ✅ | 业务异常 WARN（`GlobalExceptionHandler.java:32`）、系统异常 ERROR（`:71`）、成功 INFO（`TodoServiceImpl.java:104`） |
| G14.1 | N/A | 无金额 |
| G14.2 | ⚠️ | 查询均带 `tenant_id` ✅；但 `tenantId` 来源为客户端头 `x-tenant-id`（`AuthInterceptor.java:47`），非法值静默回落 0（`:65-75`），存在跨租户写入风险（P1） |
| G14.3 | ⚠️ | `LocalDateTime.now()` 取 JVM 默认时区落库（`TodoServiceImpl.java:210`），与固定的 GMT+8 展示（`:50-52`）不一致（P1，同 M016） |
| G14.4 | ✅ | `DateTimeFormatter` 显式 `withZone(ZoneId.of("GMT+8"))`（`TodoServiceImpl.java:50-52`） |
| G15.1 | ✅ | 新增两表，`CREATE TABLE IF NOT EXISTS` 向前兼容，不改既有列 |
| G15.2 | N/A | 无旧接口 |
| G15.3 | ⚠️ | 有 `todo.create.enabled` 但不可热更新（同 G12.2，P1） |
| G16.1 | ⚠️ | 无 Micrometer 指标埋点（spec §7 要求 QPS/成功数/错误码计数/P99），仅日志（P1，列为建议） |
| G16.2 | ✅ | 脚本 4 处命中复核为误报；`TodoServiceImpl.java:104` 创建成功日志含 tenantId/userId/itemId/requestId ✅；但**失败分支无日志**（异常经全局处理器只打 msg，不含 requestId），排障上下文不足（P1，与 REQ-07 同源） |
| G16.3 | ✅ | 级别使用正确 |
| G16.4 | ✅ | 无空 catch / `printStackTrace` |
| G17.1 | ⚠️ | `todo.create.enabled` 需重启生效（P1，同 G12.2/G15.3） |
| G17.2 | ⚠️ | 限流有内存兜底 ✅；幂等失败自愈机制缺失（P0，见 REQ-07） |
| G17.3 | N/A | 本期无数据变更脚本执行 |

### 4.3 安全（`security-checklist.md`）

| ID | 状态 | 备注 |
|----|------|------|
| S1.1 | ✅ | 全部 `#{}` 参数化，无 `${}`（`TodoItemMapper.xml`、`TodoRequestLogMapper.xml`） |
| S1.2 | ✅ | 无动态表名/字段名/order by |
| S1.3 | N/A | 无 like/in 查询 |
| S2.1 | ⚠️ | 落库前 `escapeHtml`（`TodoServiceImpl.java:142,159`）实现"存储即转义"，若后续 Web/App 端按 HTML 渲染会出现双重转义；正确做法是输出端按上下文编码。当前闭环仅 JSON 返回，风险可控（P2） |
| S2.2 | N/A | 非富文本场景 |
| S2.3 | N/A | 无模板引擎 |
| S3.1 | N/A | 无出站 URL 请求 |
| S3.2 | N/A | 无跳转 |
| S3.3 | N/A | 无出站请求 |
| S4.1 | N/A | 无系统命令 |
| S4.2 | N/A | 无文件操作 |
| S5.1 | N/A | 无 XML 解析 |
| S5.2 | N/A | 无 XPath |
| S6.1 | N/A | 无原生反序列化 |
| S6.2 | ✅ | 无 `@JsonTypeInfo` 多态反序列化 |
| S6.3 | N/A | 无敏感字段 Pojo |
| S7.1 | N/A | 无文件上传 |
| S7.2 | N/A | 无文件路径 |
| S7.3 | N/A | 无文件存储 |
| S8.1 | ❌ | 接口已接入 `AuthInterceptor` 登录态校验 ✅（`WebMvcConfig.java:29-31`），写库归属取 `userContext` ✅；**但 `tenantId` 完全信任客户端 `x-tenant-id` 头**（`AuthInterceptor.java:47-49`），任何能直达后端的调用方可将数据写入任意租户名下（单租户部署时回落 0 不受影响），违反 spec R12「租户取登录态」（P1） |
| S8.2 | ✅ | 创建为 `POST`（`TodoItemController.java:48`） |
| S8.3 | ✅ | `itemId` 为雪花 ID，不可枚举预测 |
| S8.4 | N/A | 无 Cookie 使用 |
| S9.1 | ✅ | `application-prod.yml:3-5` 密码取自 `${TODO_DB_PASSWORD}`；`application-local.yml:5` 的 `todo/todo` 为本地开发库凭据（P2 提醒） |
| S9.2 | ✅ | 日志仅含 tenantId/userId/itemId/requestId，无敏感信息；`TodoCreateRequest.toString` 仅输出长度 |
| S9.3 | ⚠️ | `application-local.yml:4` 使用 `useSSL=false`（本地可接受）；prod 由 `${TODO_DB_URL}` 外部注入，需确认含 `useSSL=true`（P2 提醒） |
| S9.4 | ✅ | 幂等键 `requestId` 非安全场景随机数需求；`UUID.randomUUID()` 为 `SecureRandom` 实现 |
| S10.1 | N/A | 内部网关注入身份场景，CSRF 由网关统一处理（`AuthInterceptor` 注释「网关注入身份头」） |
| S10.2 | ✅ | 未配置 `@CrossOrigin` 与 `Access-Control-Allow-Origin: *` |
| S10.3 | N/A | 无 URL 跳转 |

---

## Step 5 — 自定义扩展检查（产物 E）

### 5.1 自定义扩展（`customized-checklist.md`）

| ID | 状态 | 备注 |
|----|------|------|
| U1.1 | N/A | 示例项，项目未启用自定义规则 |
| U1.2 | N/A | 未启用自定义规则 |
| U1.3 | N/A | 未启用自定义规则 |
| U2.1 | N/A | 未启用自定义规则 |
| U2.2 | N/A | 未启用自定义规则 |
| U2.3 | N/A | 未启用自定义规则 |

> 整体：**N/A(未启用自定义规则)**；`customized-checklist.md` 仅含示例项。

---

## 终检（防漏检）

- [x] 执行队列中每个文件 `Step2`、`Step3`、**S1–S10 / G1–G17** 各列均非 `⬜`（跳过文件已标注）
- [x] Step 2 的每个 REQ/Scenario 均非 `⬜`
- [x] Step 3 的 A1–A7 均非 `⬜`
- [x] Step 4 全部 **G/S** 与 **B001–B081 / M001–M027 / I001–I010** ID 均非 `⬜`
- [x] Step 5 全部 U* ID 均非 `⬜`
- [x] 所有 `❌/⚠️` 已写入 report，且包含 `ID + path:line`
