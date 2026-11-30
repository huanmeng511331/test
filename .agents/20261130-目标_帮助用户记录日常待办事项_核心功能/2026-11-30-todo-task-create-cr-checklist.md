# Code Review Checklist

> **Change** `20261130-目标_帮助用户记录日常待办事项_核心功能 / 新增待办事项（仅创建）` · **分支/Commit** `task/DEV-d885ee0d-78e2-11f1-8f3f-75954cb1c56f...` / `ccbb3ad` · **日期** `2026-11-30`
>
> **AI**：唯一进度源；状态仅用 `⬜` `✅` `❌` `⚠️` `N/A`。
> **自动化预扫**：已执行 `references/script/scan-all-rules.sh platform-common/src todo-task/src todo-audit/src todo-app/src`，输出 5 条 `[P0] G16.2 — CatchWithoutLogging`（`OperateLogServiceImpl.java:64,100`、`TodoTaskPersister.java:63,68,80`）；**逐条人工复核全部为误报**（对应 catch 块内均有 `LOGGER.warn/error`，见下方 4.2 G16.2 备注与报告 §5）。脚本覆盖 52/222 条规则，未覆盖项由人工按 B/M/I、G、S 逐条核销。

---

## Step 1 — 执行队列（产物 A）

`git show --name-status ccbb3ad` → 52 个 `.java` 文件（全部为新增）。

| # | 文件（仓库相对路径） | 归属原因 | Step2 | Step3 | G1 | G2 | G3 | G4 | G5 | G6 | G7 | G8 | G9 | G10 | G11 | G12 | G13 | G14 | G15 | G16 | G17 | S1 | S2 | S3 | S4 | S5 | S6 | S7 | S8 | S9 | S10 | 总状态 |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| 1 | `platform-common/src/main/java/com/antdigital/todo/common/api/ApiResponse.java` | REQ-3/design 5.0 统一出参 | ✅ | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | ✅ 已审 |
| 2 | `platform-common/src/main/java/com/antdigital/todo/common/api/ResultCodeEnum.java` | REQ-1..7/design 5.0 错误码 | ✅ | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | ✅ 已审 |
| 3 | `platform-common/src/main/java/com/antdigital/todo/common/constant/CommonConstants.java` | REQ-5/design 5.3 S06 | ✅ | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | ✅ 已审 |
| 4 | `platform-common/src/main/java/com/antdigital/todo/common/context/OperatorContext.java` | REQ-5/design 5.3 S06 | ✅ | ✅ | N/A(无共享状态) | N/A | N/A | N/A | N/A(无MQ) | N/A(无缓存) | N/A(无调度任务) | ✅ | N/A | ✅ | ✅ | N/A(无资金链路) | ✅ | ✅ | N/A | ✅ | N/A | N/A | N/A | N/A(无外部URL调用) | N/A(无命令执行) | N/A(无XML解析) | N/A(无多态反序列化) | N/A(无文件读写) | ✅ | ✅ | N/A(无Cookie会话) | ✅ 已审 |
| 5 | `platform-common/src/main/java/com/antdigital/todo/common/context/OperatorContextHolder.java` | REQ-5/design 5.3 S06 | ✅ | ✅ | N/A(请求级ThreadLocal) | N/A | N/A | N/A | N/A(无MQ) | N/A(无缓存) | N/A(无调度任务) | ✅ | N/A | ✅ | ✅ | N/A(无资金链路) | ✅ | ✅ | N/A | ✅ | N/A | N/A | N/A | N/A(无外部URL调用) | N/A(无命令执行) | N/A(无XML解析) | N/A(无多态反序列化) | N/A(无文件读写) | ✅ | ✅ | N/A(无Cookie会话) | ✅ 已审 |
| 6 | `platform-common/src/main/java/com/antdigital/todo/common/context/OperatorContextResolver.java` | REQ-5/design 5.3 S06 | ✅ | ✅ | N/A | N/A | N/A | N/A | N/A(无MQ) | N/A(无缓存) | N/A(无调度任务) | ✅ | N/A | ✅ | ✅ | N/A(无资金链路) | ✅ | ✅ | N/A | ✅ | N/A | N/A | N/A | N/A(无外部URL调用) | N/A(无命令执行) | N/A(无XML解析) | N/A(无多态反序列化) | N/A(无文件读写) | ✅ | ✅ | N/A(无Cookie会话) | ✅ 已审 |
| 7 | `platform-common/src/main/java/com/antdigital/todo/common/exception/BusinessException.java` | REQ-1..7/design 5.0 异常 | ✅ | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | ✅ 已审 |
| 8 | `platform-common/src/main/java/com/antdigital/todo/common/id/RequestIdResolver.java` | REQ-4/design 5.1.3.1 R05 | ✅ | ✅ | N/A | ✅ | N/A | N/A | N/A(无MQ) | N/A(无缓存) | N/A(无调度任务) | ✅ | ✅ | ✅ | ✅ | N/A(无资金链路) | ✅ | ✅ | N/A | ✅ | N/A | N/A | N/A | N/A(无外部URL调用) | N/A(无命令执行) | N/A(无XML解析) | N/A(无多态反序列化) | N/A(无文件读写) | ✅ | ✅ | N/A(无Cookie会话) | ✅ 已审 |
| 9 | `platform-common/src/main/java/com/antdigital/todo/common/ratelimit/LocalRateLimitClient.java` | REQ-7/design 5.3 I03 | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | N/A(无MQ) | N/A(无缓存) | N/A(无调度) | ✅ | ✅ | ✅ | ⚠️(P2 计数键无淘汰) | N/A(无资金链路) | ✅ | ✅ | ✅ | ✅ | ✅ | N/A | N/A | N/A(无外部URL调用) | N/A(无命令执行) | N/A(无XML解析) | N/A(无多态反序列化) | N/A(无文件读写) | ✅ | ✅ | N/A(无Cookie会话) | ⚠️ 已审有问题 |
| 10 | `platform-common/src/main/java/com/antdigital/todo/common/ratelimit/RateLimitClient.java` | REQ-7/design 5.3 I03 | ✅ | ✅ | N/A(仅契约) | N/A(仅契约) | N/A(仅契约) | N/A(仅契约) | N/A(仅契约) | N/A(仅契约) | N/A(仅契约) | N/A(仅契约) | N/A(仅契约) | N/A(仅契约) | N/A(仅契约) | N/A(仅契约) | N/A(仅契约) | N/A(仅契约) | N/A(仅契约) | N/A(仅契约) | N/A(仅契约) | N/A(仅契约) | N/A(仅契约) | N/A(仅契约) | N/A(仅契约) | N/A(仅契约) | N/A(仅契约) | N/A(仅契约) | N/A(仅契约) | N/A(仅契约) | N/A(仅契约) | ✅ 已审 |
| 11 | `platform-common/src/main/java/com/antdigital/todo/common/web/GlobalExceptionHandler.java` | REQ-1..7/design 5.0 错误码映射 | ✅ | ✅ | N/A | N/A | ✅ | N/A | N/A(无MQ) | N/A(无缓存) | N/A(无调度任务) | ✅ | N/A | ✅ | ✅ | N/A(无资金链路) | ✅ | ✅ | N/A | ✅ | N/A | N/A | ✅ | N/A(无外部URL调用) | N/A(无命令执行) | N/A(无XML解析) | N/A(无多态反序列化) | N/A(无文件读写) | N/A | ✅ | N/A(无Cookie会话) | ✅ 已审 |
| 12 | `platform-common/src/main/java/com/antdigital/todo/common/web/LoginContextFilter.java` | REQ-5/design 6.4.2.3 | ✅ | ✅ | N/A | N/A | ✅ | N/A | N/A(无MQ) | N/A(无缓存) | N/A(无调度任务) | ✅ | N/A | ✅ | ✅ | N/A(无资金链路) | ✅ | ✅ | N/A | ✅ | N/A | N/A | N/A | N/A(无外部URL调用) | N/A(无命令执行) | N/A(无XML解析) | N/A(无多态反序列化) | N/A(无文件读写) | ✅ | ✅ | N/A(无Cookie会话) | ✅ 已审 |
| 13 | `platform-common/src/test/java/com/antdigital/todo/common/id/RequestIdResolverTest.java` | REQ-4 单测 | ✅ | ✅ | N/A(单测) | ✅ | ✅ | ✅ | N/A(单测) | N/A(单测) | N/A(单测) | ✅ | ✅ | ✅ | ✅ | N/A(单测) | N/A(单测) | ✅ | N/A(单测) | N/A(单测) | N/A(单测) | N/A(单测) | N/A(单测) | N/A(单测) | N/A(单测) | N/A(单测) | N/A(单测) | N/A(单测) | N/A(单测) | N/A(单测) | N/A(单测) | ✅ 已审 |
| 14 | `platform-common/src/test/java/com/antdigital/todo/common/web/GlobalExceptionHandlerTest.java` | REQ-1..7 错误码映射单测 | ✅ | ✅ | N/A(单测) | ✅ | ✅ | ✅ | N/A(单测) | N/A(单测) | N/A(单测) | ✅ | ✅ | ✅ | ✅ | N/A(单测) | N/A(单测) | ✅ | N/A(单测) | N/A(单测) | N/A(单测) | N/A(单测) | N/A(单测) | N/A(单测) | N/A(单测) | N/A(单测) | N/A(单测) | N/A(单测) | N/A(单测) | N/A(单测) | N/A(单测) | ✅ 已审 |
| 15 | `platform-common/src/test/java/com/antdigital/todo/common/web/LoginContextFilterTest.java` | REQ-5 登录态单测 | ✅ | ✅ | N/A(单测) | ✅ | ✅ | ✅ | N/A(单测) | N/A(单测) | N/A(单测) | ✅ | ✅ | ✅ | ✅ | N/A(单测) | N/A(单测) | ✅ | N/A(单测) | N/A(单测) | N/A(单测) | N/A(单测) | N/A(单测) | N/A(单测) | N/A(单测) | N/A(单测) | N/A(单测) | N/A(单测) | N/A(单测) | N/A(单测) | N/A(单测) | ✅ 已审 |
| 16 | `todo-app/src/main/java/com/antdigital/todo/TodoTaskApplication.java` | 启动装配 | ✅ | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | ✅ 已审 |
| 17 | `todo-app/src/test/java/com/antdigital/todo/TodoTaskCreateIntegrationTest.java` | REQ-1/3/4/6 端到端 | ✅ | ✅ | N/A(单测) | ✅ | ✅ | ✅ | N/A(单测) | N/A(单测) | N/A(单测) | ✅ | ✅ | ✅ | ✅ | N/A(单测) | N/A(单测) | ✅ | N/A(单测) | N/A(单测) | N/A(单测) | N/A(单测) | N/A(单测) | N/A(单测) | N/A(单测) | N/A(单测) | N/A(单测) | N/A(单测) | N/A(单测) | N/A(单测) | N/A(单测) | ✅ 已审 |
| 18 | `todo-audit/src/main/java/com/antdigital/todo/audit/constant/AuditConstants.java` | REQ-6/design 5.2.1.2 | ✅ | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | ✅ 已审 |
| 19 | `todo-audit/src/main/java/com/antdigital/todo/audit/dao/mapper/OperateLogMapper.java` | REQ-6/design 5.2 S05 | ✅ | ✅ | N/A(仅契约) | N/A(仅契约) | N/A(仅契约) | N/A(仅契约) | N/A(仅契约) | N/A(仅契约) | N/A(仅契约) | N/A(仅契约) | N/A(仅契约) | N/A(仅契约) | N/A(仅契约) | N/A(仅契约) | N/A(仅契约) | N/A(仅契约) | N/A(仅契约) | N/A(仅契约) | N/A(仅契约) | N/A(仅契约) | N/A(仅契约) | N/A(仅契约) | N/A(仅契约) | N/A(仅契约) | N/A(仅契约) | N/A(仅契约) | N/A(仅契约) | N/A(仅契约) | N/A(仅契约) | ✅ 已审 |
| 20 | `todo-audit/src/main/java/com/antdigital/todo/audit/dao/repository/OperateLogRepository.java` | REQ-6/design 5.2 S05 | ✅ | ✅ | N/A(仅契约) | N/A(仅契约) | N/A(仅契约) | N/A(仅契约) | N/A(仅契约) | N/A(仅契约) | N/A(仅契约) | N/A(仅契约) | N/A(仅契约) | N/A(仅契约) | N/A(仅契约) | N/A(仅契约) | N/A(仅契约) | N/A(仅契约) | N/A(仅契约) | N/A(仅契约) | N/A(仅契约) | N/A(仅契约) | N/A(仅契约) | N/A(仅契约) | N/A(仅契约) | N/A(仅契约) | N/A(仅契约) | N/A(仅契约) | N/A(仅契约) | N/A(仅契约) | N/A(仅契约) | ✅ 已审 |
| 21 | `todo-audit/src/main/java/com/antdigital/todo/audit/dao/repository/impl/OperateLogRepositoryImpl.java` | REQ-6/design 5.2 S05 | ✅ | ✅ | N/A | N/A | ✅ | ✅ | N/A(无MQ) | N/A(无缓存) | N/A(无调度任务) | ✅ | ✅ | ✅ | ✅ | N/A(无资金链路) | ✅ | ✅ | N/A | ✅ | N/A | ✅ | N/A | N/A(无外部URL调用) | N/A(无命令执行) | N/A(无XML解析) | N/A(无多态反序列化) | N/A(无文件读写) | N/A | ✅ | N/A(无Cookie会话) | ✅ 已审 |
| 22 | `todo-audit/src/main/java/com/antdigital/todo/audit/enums/OperateBizTypeEnum.java` | REQ-6/design 5.2.1.2 | ✅ | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | ✅ 已审 |
| 23 | `todo-audit/src/main/java/com/antdigital/todo/audit/enums/OperateResultEnum.java` | REQ-6/design 5.2.1.2 | ✅ | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | ✅ 已审 |
| 24 | `todo-audit/src/main/java/com/antdigital/todo/audit/enums/OperateTypeEnum.java` | REQ-6/design 5.2.1.2 | ✅ | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | ✅ 已审 |
| 25 | `todo-audit/src/main/java/com/antdigital/todo/audit/model/cmd/OperateLogCmd.java` | REQ-6/design 5.2.2 S05 入参 | ✅ | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | ✅ 已审 |
| 26 | `todo-audit/src/main/java/com/antdigital/todo/audit/model/entity/OperateLogDO.java` | REQ-6/design 5.2.1.1 | ✅ | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | ✅ 已审 |
| 27 | `todo-audit/src/main/java/com/antdigital/todo/audit/service/OperateLogService.java` | REQ-6/design 5.2.2 S05 | ✅ | ✅ | N/A(仅契约) | N/A(仅契约) | N/A(仅契约) | N/A(仅契约) | N/A(仅契约) | N/A(仅契约) | N/A(仅契约) | N/A(仅契约) | N/A(仅契约) | N/A(仅契约) | N/A(仅契约) | N/A(仅契约) | N/A(仅契约) | N/A(仅契约) | N/A(仅契约) | N/A(仅契约) | N/A(仅契约) | N/A(仅契约) | N/A(仅契约) | N/A(仅契约) | N/A(仅契约) | N/A(仅契约) | N/A(仅契约) | N/A(仅契约) | N/A(仅契约) | N/A(仅契约) | N/A(仅契约) | ✅ 已审 |
| 28 | `todo-audit/src/main/java/com/antdigital/todo/audit/service/impl/OperateLogServiceImpl.java` | REQ-6/design 5.2.3.1 A01-A08 | ✅ | ✅ | N/A | N/A | ✅ | N/A | N/A(无MQ) | N/A(无缓存) | N/A(无调度任务) | ✅ | ✅ | ✅ | ⚠️(P1 截断溢出) | N/A(无资金链路) | ✅ | ✅ | N/A | ✅ | N/A | N/A | ✅ | N/A(无外部URL调用) | N/A(无命令执行) | N/A(无XML解析) | N/A(无多态反序列化) | N/A(无文件读写) | N/A | ✅ | N/A(无Cookie会话) | ⚠️ 已审有问题 |
| 29 | `todo-audit/src/test/java/com/antdigital/todo/audit/service/impl/OperateLogServiceImplTest.java` | REQ-6 单测 | ✅ | ✅ | N/A(单测) | ✅ | ✅ | ✅ | N/A(单测) | N/A(单测) | N/A(单测) | ✅ | ✅ | ✅ | ⚠️(P1 断言固化了错误边界) | N/A(单测) | N/A(单测) | ✅ | N/A(单测) | N/A(单测) | N/A(单测) | N/A(单测) | N/A(单测) | N/A(单测) | N/A(单测) | N/A(单测) | N/A(单测) | N/A(单测) | N/A(单测) | N/A(单测) | N/A(单测) | ⚠️ 已审有问题 |
| 30 | `todo-task/src/main/java/com/antdigital/todo/task/config/TodoTaskCreateProperties.java` | REQ-7/REQ-8/design 5.1.1.2、7.2 | ✅ | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | ✅ 已审 |
| 31 | `todo-task/src/main/java/com/antdigital/todo/task/constant/TodoTaskConstants.java` | design 5.1.1.2 常量 | ✅ | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | ✅ 已审 |
| 32 | `todo-task/src/main/java/com/antdigital/todo/task/controller/TodoTaskController.java` | REQ-1/design 5.1.2 W01 | ✅ | ✅ | N/A | N/A | ✅ | N/A | N/A(无MQ) | N/A(无缓存) | N/A(无调度任务) | ✅ | N/A | ✅ | ✅ | N/A(无资金链路) | ✅ | ✅ | N/A | ✅ | N/A | N/A | ✅ | N/A(无外部URL调用) | N/A(无命令执行) | N/A(无XML解析) | N/A(无多态反序列化) | N/A(无文件读写) | ✅ | ✅ | N/A(无Cookie会话) | ✅ 已审 |
| 33 | `todo-task/src/main/java/com/antdigital/todo/task/converter/TodoTaskConverter.java` | REQ-3/REQ-6/design 5.1.2 出参、5.2.2 detail | ✅ | ✅ | N/A | N/A | ✅ | N/A | N/A(无MQ) | N/A(无缓存) | N/A(无调度任务) | ✅ | N/A | ✅ | ✅ | N/A(无资金链路) | ✅ | ⚠️(P1 时区) | N/A | ✅ | N/A | N/A | ✅ | N/A(无外部URL调用) | N/A(无命令执行) | N/A(无XML解析) | N/A(无多态反序列化) | N/A(无文件读写) | ✅ | ✅ | N/A(无Cookie会话) | ⚠️ 已审有问题 |
| 34 | `todo-task/src/main/java/com/antdigital/todo/task/dao/mapper/TodoTaskMapper.java` | REQ-1/REQ-4/design 5.1.3.1 S04 | ✅ | ✅ | N/A(仅契约) | N/A(仅契约) | N/A(仅契约) | ✅ | N/A(仅契约) | N/A(仅契约) | N/A(仅契约) | N/A(仅契约) | N/A(仅契约) | N/A(仅契约) | N/A(仅契约) | N/A(仅契约) | N/A(仅契约) | N/A(仅契约) | N/A(仅契约) | N/A(仅契约) | N/A(仅契约) | ✅ | N/A(仅契约) | N/A(仅契约) | N/A(仅契约) | N/A(仅契约) | N/A(仅契约) | N/A(仅契约) | N/A(仅契约) | N/A(仅契约) | N/A(仅契约) | ✅ 已审 |
| 35 | `todo-task/src/main/java/com/antdigital/todo/task/dao/repository/TodoTaskRepository.java` | design 5.1.3.1 S04 | ✅ | ✅ | N/A(仅契约) | N/A(仅契约) | N/A(仅契约) | N/A(仅契约) | N/A(仅契约) | N/A(仅契约) | N/A(仅契约) | N/A(仅契约) | N/A(仅契约) | N/A(仅契约) | N/A(仅契约) | N/A(仅契约) | N/A(仅契约) | N/A(仅契约) | N/A(仅契约) | N/A(仅契约) | N/A(仅契约) | N/A(仅契约) | N/A(仅契约) | N/A(仅契约) | N/A(仅契约) | N/A(仅契约) | N/A(仅契约) | N/A(仅契约) | N/A(仅契约) | N/A(仅契约) | N/A(仅契约) | ✅ 已审 |
| 36 | `todo-task/src/main/java/com/antdigital/todo/task/dao/repository/impl/TodoTaskRepositoryImpl.java` | REQ-1/design 5.1.3.1 S04 | ✅ | ✅ | N/A | N/A | ✅ | ✅ | N/A(无MQ) | N/A(无缓存) | N/A(无调度任务) | ✅ | ✅ | ✅ | ✅ | N/A(无资金链路) | ✅ | ✅ | N/A | ✅ | N/A | ✅ | N/A | N/A(无外部URL调用) | N/A(无命令执行) | N/A(无XML解析) | N/A(无多态反序列化) | N/A(无文件读写) | N/A | ✅ | N/A(无Cookie会话) | ✅ 已审 |
| 37 | `todo-task/src/main/java/com/antdigital/todo/task/model/cmd/TodoTaskCreateCmd.java` | REQ-2/design 5.1.2 入参 | ✅ | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | ✅ 已审 |
| 38 | `todo-task/src/main/java/com/antdigital/todo/task/model/entity/TodoTaskDO.java` | REQ-1/design 5.1.1.1 | ✅ | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | ✅ 已审 |
| 39 | `todo-task/src/main/java/com/antdigital/todo/task/model/enums/GrayModeEnum.java` | REQ-8/design 5.1.1.2 | ✅ | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | ✅ 已审 |
| 40 | `todo-task/src/main/java/com/antdigital/todo/task/model/enums/TodoTaskStatusEnum.java` | REQ-1/design 5.1.1.2 | ✅ | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | ✅ 已审 |
| 41 | `todo-task/src/main/java/com/antdigital/todo/task/model/vo/TodoTaskVO.java` | REQ-3/design 5.1.2 出参 | ✅ | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | N/A(无逻辑) | ✅ 已审 |
| 42 | `todo-task/src/main/java/com/antdigital/todo/task/service/TaskCreateGate.java` | REQ-8/design 5.1.3.1 R13 | ✅ | ✅ | N/A | N/A | ✅ | N/A | N/A(无MQ) | N/A(无缓存) | N/A(无调度任务) | ✅ | N/A | ✅ | ✅ | N/A(无资金链路) | ✅ | ✅ | ✅ | ✅ | ✅ | N/A | N/A | N/A(无外部URL调用) | N/A(无命令执行) | N/A(无XML解析) | N/A(无多态反序列化) | N/A(无文件读写) | ✅ | ✅ | N/A(无Cookie会话) | ✅ 已审 |
| 43 | `todo-task/src/main/java/com/antdigital/todo/task/service/TodoTaskIdempotentGuard.java` | REQ-4/design 5.1.3.1 S03、R06 | ✅ | ✅ | N/A | ⚠️(P1 幂等键粒度) | ✅ | ✅ | N/A(无MQ) | N/A(无缓存) | N/A(无调度任务) | ✅ | ✅ | ✅ | ✅ | N/A(无资金链路) | ✅ | ✅ | N/A | ✅ | N/A | ✅ | N/A | N/A(无外部URL调用) | N/A(无命令执行) | N/A(无XML解析) | N/A(无多态反序列化) | N/A(无文件读写) | ✅ | ✅ | N/A(无Cookie会话) | ⚠️ 已审有问题 |
| 44 | `todo-task/src/main/java/com/antdigital/todo/task/service/TodoTaskRateLimiter.java` | REQ-7/design 5.1.3.1 R12 | ✅ | ✅ | N/A | N/A | ✅ | N/A | N/A(无MQ) | N/A(无缓存) | N/A(无调度任务) | ✅ | N/A | ✅ | ✅ | N/A(无资金链路) | ✅ | ✅ | ✅ | ✅ | ✅ | N/A | N/A | N/A(无外部URL调用) | N/A(无命令执行) | N/A(无XML解析) | N/A(无多态反序列化) | N/A(无文件读写) | ✅ | ✅ | N/A(无Cookie会话) | ✅ 已审 |
| 45 | `todo-task/src/main/java/com/antdigital/todo/task/service/TodoTaskService.java` | design 5.1.3.1 S01 | ✅ | ✅ | N/A(仅契约) | N/A(仅契约) | N/A(仅契约) | N/A(仅契约) | N/A(仅契约) | N/A(仅契约) | N/A(仅契约) | N/A(仅契约) | N/A(仅契约) | N/A(仅契约) | N/A(仅契约) | N/A(仅契约) | N/A(仅契约) | N/A(仅契约) | N/A(仅契约) | N/A(仅契约) | N/A(仅契约) | N/A(仅契约) | N/A(仅契约) | N/A(仅契约) | N/A(仅契约) | N/A(仅契约) | N/A(仅契约) | N/A(仅契约) | N/A(仅契约) | N/A(仅契约) | N/A(仅契约) | ✅ 已审 |
| 46 | `todo-task/src/main/java/com/antdigital/todo/task/service/TodoTaskValidator.java` | REQ-2/design 5.1.3.1 R02-R04 | ✅ | ✅ | N/A | N/A | ✅ | N/A | N/A(无MQ) | N/A(无缓存) | N/A(无调度任务) | ✅ | N/A | ✅ | ✅ | N/A(无资金链路) | ✅ | ✅ | N/A | ✅ | N/A | N/A | ⚠️(P2 正则过滤非白名单) | N/A(无外部URL调用) | N/A(无命令执行) | N/A(无XML解析) | N/A(无多态反序列化) | N/A(无文件读写) | ✅ | ✅ | N/A(无Cookie会话) | ⚠️ 已审有问题 |
| 47 | `todo-task/src/main/java/com/antdigital/todo/task/service/impl/TodoTaskPersister.java` | REQ-1/REQ-6/design 5.1.3.1 R09 事务边界 | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | N/A(无MQ) | N/A(无缓存) | N/A(无调度任务) | ✅ | ✅ | ✅ | ✅ | N/A(无资金链路) | ✅ | ✅ | ✅ | ⚠️(P1 审计异常映射) | ✅ | ✅ | ✅ | N/A(无外部URL调用) | N/A(无命令执行) | N/A(无XML解析) | N/A(无多态反序列化) | N/A(无文件读写) | ✅ | ✅ | N/A(无Cookie会话) | ⚠️ 已审有问题 |
| 48 | `todo-task/src/main/java/com/antdigital/todo/task/service/impl/TodoTaskServiceImpl.java` | REQ-1..4/design 5.1.3.1 S01 编排 | ✅ | ✅ | ✅ | ✅ | ✅ | N/A | N/A(无MQ) | N/A(无缓存) | N/A(无调度任务) | ✅ | N/A | ✅ | ✅ | N/A(无资金链路) | ✅ | ✅ | ✅ | ⚠️(P0 无埋点/P1 无traceId) | ✅ | N/A | ✅ | N/A(无外部URL调用) | N/A(无命令执行) | N/A(无XML解析) | N/A(无多态反序列化) | N/A(无文件读写) | ✅ | ✅ | N/A(无Cookie会话) | ⚠️ 已审有问题 |
| 49 | `todo-task/src/test/java/com/antdigital/todo/task/controller/TodoTaskControllerTest.java` | REQ-1/3/REQ-2 接口单测 | ✅ | ✅ | N/A(单测) | ✅ | ✅ | ✅ | N/A(单测) | N/A(单测) | N/A(单测) | ✅ | ✅ | ✅ | ✅ | N/A(单测) | N/A(单测) | ✅ | N/A(单测) | N/A(单测) | N/A(单测) | N/A(单测) | N/A(单测) | N/A(单测) | N/A(单测) | N/A(单测) | N/A(单测) | N/A(单测) | N/A(单测) | N/A(单测) | N/A(单测) | ✅ 已审 |
| 50 | `todo-task/src/test/java/com/antdigital/todo/task/service/TodoTaskValidatorTest.java` | REQ-2 单测 | ✅ | ✅ | N/A(单测) | ✅ | ✅ | ✅ | N/A(单测) | N/A(单测) | N/A(单测) | ✅ | ✅ | ✅ | ✅ | N/A(单测) | N/A(单测) | ✅ | N/A(单测) | N/A(单测) | N/A(单测) | N/A(单测) | N/A(单测) | N/A(单测) | N/A(单测) | N/A(单测) | N/A(单测) | N/A(单测) | N/A(单测) | N/A(单测) | N/A(单测) | ✅ 已审 |
| 51 | `todo-task/src/test/java/com/antdigital/todo/task/service/impl/TodoTaskPersisterTest.java` | REQ-1/4/6 单测 | ✅ | ✅ | N/A(单测) | ✅ | ✅ | ✅ | N/A(单测) | N/A(单测) | N/A(单测) | ✅ | ✅ | ✅ | ✅ | N/A(单测) | N/A(单测) | ✅ | N/A(单测) | N/A(单测) | N/A(单测) | N/A(单测) | N/A(单测) | N/A(单测) | N/A(单测) | N/A(单测) | N/A(单测) | N/A(单测) | N/A(单测) | N/A(单测) | N/A(单测) | ✅ 已审 |
| 52 | `todo-task/src/test/java/com/antdigital/todo/task/service/impl/TodoTaskServiceImplTest.java` | REQ-1..4 编排单测 | ✅ | ✅ | N/A(单测) | ✅ | ✅ | ✅ | N/A(单测) | N/A(单测) | N/A(单测) | ✅ | ✅ | ✅ | ✅ | N/A(单测) | N/A(单测) | ✅ | N/A(单测) | N/A(单测) | N/A(单测) | N/A(单测) | N/A(单测) | N/A(单测) | N/A(单测) | N/A(单测) | N/A(单测) | N/A(单测) | N/A(单测) | N/A(单测) | N/A(单测) | ✅ 已审 |

> 跳过项：无（52 个文件全部为 `.java`，均在审查范围内；`target/` 下的 `.class` 与报告产物非 Java 源码，按二进制/非源码跳过）。

---

## Step 2 — 功能（产物 B）

| REQ | Scenario | Spec证据（原文/章节） | 关联文件 | 状态 | 代码证据（文件/测试/接口） |
|-----|----------|----------------------|----------|------|----------------------------|
| REQ-1 新增待办 F01 | Given 已登录内部用户，When POST `/api/todo/task/create` 提交名称+描述，Then 落库一条 `status=0` 记录并返回 200/code=OK | design §1.5 F01「新增待办事项…单条同步创建，落库并返回记录」；§4.1 W01；§5.1.2 | `TodoTaskController.java` / `TodoTaskServiceImpl.java` / `TodoTaskPersister.java` / `TodoTaskMapper.xml` | ✅ | `TodoTaskController.java:40-44`；`TodoTaskServiceImpl.java:62-79`；`TodoTaskPersister.java:58-75`；`TodoTaskCreateIntegrationTest#should_persistTaskAndAuditLog_when_createSuccess`（回查 DB status=0） |
| REQ-2 入参校验 F02 | Given 名称缺失/超长或描述超长，Then 分别返回 TODO_002/TODO_003/TODO_004 且不落库；名称/描述剔除 HTML 与控制字符 | design §1.5 F02「名称必填 1–128 字符；描述选填 0–1024 字符；校验失败不落库」；§5.1.3.1 R02–R04 | `TodoTaskValidator.java` / `TodoTaskCreateCmd.java` | ⚠️ | `TodoTaskValidator.java:40-52`（码点计数、去首尾空白）、`72-79`（标签/脚本/控制字符过滤）；`TodoTaskValidatorTest` 9 个用例全绿。**差异**：design §5.1.4 选型 A 为「Bean Validation 注解 + Validator」，`TodoTaskCreateCmd` 无任何约束注解，`TodoTaskController.java:41` 的 `@Valid` 实为空操作（P2） |
| REQ-3 创建结果回显 F03 | Given 创建成功，Then 响应 data 含 id(String)/taskName/taskDesc/status/creatorId/creatorName/tenantId/gmtCreate | design §1.5 F03；§5.1.2 出参表；§5.1.3.1 R10「创建成功必须回显完整记录」 | `TodoTaskVO.java` / `TodoTaskConverter.java` | ✅ | `TodoTaskConverter.java:72-84`；`TodoTaskVO.java:9-30`（不含 request_id/is_deleted，符合 §6.4.3.2）；`TodoTaskControllerTest#should_returnOkWithRecord_when_createSuccess` |
| REQ-4 重复提交幂等 F04 | Given 同一 creator_id+requestId 重复提交，Then 返回首次记录、不产生重复数据；并发冲突由唯一键兜底重查 | design §1.5 F04；§5.1.3.1 R06；§5.1.3.1「并发控制 方案 A」 | `TodoTaskIdempotentGuard.java` / `TodoTaskPersister.java` / `db/schema.sql` | ⚠️ | `TodoTaskIdempotentGuard.java:37-40`；`TodoTaskPersister.java:63-67`；`schema.sql:25` `uk_biz_todo_task_req(creator_id, request_id)`；`TodoTaskCreateIntegrationTest#should_returnSameTask_when_sameRequestIdSubmittedTwice`（taskCount=1/auditCount=1）。**差异**：唯一键不含 `tenant_id`，而重查条件含 `tenant_id`，跨租户同创建人同 requestId 会命中 `TODO_006`（P1） |
| REQ-5 操作人识别与归属 F05 | Given 请求携带网关注入登录态，Then 创建人/租户只取登录态，请求体同名字段被忽略；未登录返回 TODO_005 | design §1.5 F05；§5.1.3.1 R01；§6.4.2.1；§6.4.2.3 | `LoginContextFilter.java` / `OperatorContext*.java` / `TodoTaskCreateCmd.java` | ✅ | `LoginContextFilter.java:44-63`（`/api/**` 拦截、401 输出）；`OperatorContextResolver.java:21-27`；`TodoTaskCreateCmd` 仅含 taskName/taskDesc/requestId（无 creator/tenant/status 字段）；`LoginContextFilterTest` 4 用例全绿 |
| REQ-6 操作审计留痕 F06 | Given 创建成功，Then 同一本地事务内写入一条 biz_operate_log；审计失败整体回滚并返回 TODO_007，禁止吞异常 | design §1.5 F06；§5.2.3.1 A01–A08；§5.0 `TODO_007` | `OperateLogServiceImpl.java` / `TodoTaskPersister.java` | ⚠️ | `TodoTaskPersister.java:58`（`@Transactional(rollbackFor=Exception.class, timeout=3)`）、`77-84`；`OperateLogServiceImpl.java:59`（`Propagation.REQUIRED`）；`TodoTaskPersisterTest#should_throwTodo007_when_auditFailed`。**差异**：仅捕获 `BusinessException`，审计抛出其他运行时异常时对外映射为 `TODO_006`（接口层 `IllegalArgumentException` 甚至映射 400）（P1） |
| REQ-7 创建限流 R12 | Given 同一创建人 60 秒内超过 10 次，Then 返回 TODO_008（429）+ `Retry-After: 60` | design §5.1.3.1 R12；§5.0 HTTP 映射 | `TodoTaskRateLimiter.java` / `LocalRateLimitClient.java` | ⚠️ | `TodoTaskRateLimiter.java:34-41`；`GlobalExceptionHandler.java:37-40`（Retry-After）；`GlobalExceptionHandlerTest#should_writeRetryAfterHeader_when_rateLimited`。**差异**：仅有本地滑动窗口实现（`@Primary LocalRateLimitClient`），无 Redis 分布式计数，多副本下限流阈值为实例数×10（P2） |
| REQ-8 开关与灰度 R13 | Given `todo.task.create.enabled=false` 或租户不在白名单，Then 返回 TODO_009（503）且不产生脏数据 | design §5.1.3.1 R13；§7.2；§7.3 | `TaskCreateGate.java` / `TodoTaskCreateProperties.java` / `application.yml` | ✅ | `TaskCreateGate.java:32-43`；`TodoTaskCreateProperties.java:20-32`；`application.yml:34-42`；`TodoTaskServiceImplTest#should_throwTodo009_when_switchClosed` |
| REQ-9 可监控（变更三板斧） | Given 设计 §6.5/§7.1 要求埋点，Then 调用量/成功率/耗时/幂等命中/限流/审计失败均有指标上报 | design §6.5 指标表；§7.1 埋点表（`todo.task.create.total`/`result`/`rt`/`idempotent_hit`/`rate_limited`、`audit.write.fail`） | `TodoTaskServiceImpl.java` / `TodoTaskController.java` / `OperateLogServiceImpl.java` | ❌ | 全仓库检索 `MeterRegistry` / `Counter` / `Micrometer` / `metrics` 无任何命中（仅 `LoginContextFilter.java:66-71` 回显 `X-Trace-Id`）；业务日志仅 `TodoTaskServiceImpl.java:71-77` 两条 INFO，无 `traceId`、无 `rt`、无结果码分布（P0 见 §5 G16.1） |

---

## Step 3 — 可读性检查（产物 C）

| ID | 检查项 | 状态 | 备注（命中写 `path:line`） |
|----|--------|------|----------------------------|
| A1 | 源文件格式 | ✅ | 52 个文件均为 UTF-8、文件名=类名、无 Tab（脚本核查 `\t` 无命中） |
| A2 | 源文件结构/import 顺序 | ✅ | 无 `import *`（脚本核查无命中）；静态 import 单独成组；组内按 ASCII 升序 |
| A3 | 代码样式 | ⚠️ | **A3.4** 行宽 > 120 共 12 处（6 处代码行、6 处注释/文本块）：`GlobalExceptionHandler.java:53`(125)、`TodoTaskServiceImpl.java:77`(124)、`TodoTaskPersister.java:69`(122)/`:81`(133)、`OperateLogServiceImpl.java:65`(126)、`OperatorContextHolder.java:6`(136,注释)、`TodoTaskServiceImpl.java:23`(121,注释)、`TodoTaskPersister.java:23`(121,注释)、`TodoTaskValidator.java:16`(121,注释)、`TodoTaskCreateProperties.java:13`(125,注释)、`TodoTaskControllerTest.java:32`(148,文本块)、`TodoTaskCreateIntegrationTest.java:35`(148,文本块)（P2） |
| A4 | 命名规范 | ✅ | 包全小写；类 UpperCamelCase；常量 UPPER_SNAKE_CASE（`TodoTaskConstants`/`AuditConstants`/`RequestIdResolver`）；测试类=被测类+Test |
| A5 | 编码实践 | ✅ | 所有重写方法均有 `@Override`（`A5.1`）；无空 catch（`A5.2`）；无 `finalize` |
| A6 | 特定元素样式 | ✅ | 无 switch/fall-through；无 long 小写字面量；修饰符顺序正确 |
| A7 | Javadoc 规范 | ⚠️ | **A7.1** `BusinessException.java:18/24/30` 三个 public 构造器与 `ApiResponse.java:19` public 无参构造器缺 Javadoc（P2）；其余 public 类/方法均有类级/方法级说明 |

---

## Step 4 — 可靠性检查（产物 D）

### 4.1 Bug 模式（`bug-pattern-checklist.md`，120 条逐条）

> 预扫：`scan-all-rules.sh` 覆盖 B/M/I 可程序化子集（0 条 B/M/I 命中）；其余由人工按 ID 逐条核对。

| ID | 状态 | 备注（命中写 `path:line`） |
|----|------|----------------------------|
| B001 | ✅ | ✅ 已扫无命中 |
| B002 | ✅ | ✅ 已扫无命中 |
| B003 | ✅ | ✅ 已扫无命中 |
| B004 | ✅ | 无数组 toString |
| B005 | ✅ | ✅ 已扫无命中 |
| B006 | ✅ | 测试使用 AssertJ，无 assertEquals 参数序问题 |
| B007 | ✅ | ✅ 已扫无命中 |
| B008 | ✅ | ✅ 已扫无命中 |
| B009 | ✅ | ✅ 已扫无命中 |
| B010 | ✅ | ✅ 已扫无命中 |
| B011 | ✅ | 无包装类型 `==` 比较（`TodoTaskPersisterTest` 用 assertThat） |
| B012 | ✅ | ✅ 已扫无命中 |
| B013 | ✅ | ✅ 已扫无命中 |
| B014 | ✅ | ✅ 已扫无命中 |
| B015 | ✅ | ✅ 已扫无命中 |
| B016 | ✅ | ✅ 已扫无命中 |
| B017 | ✅ | ✅ 已扫无命中 |
| B018 | ✅ | ✅ 已扫无命中 |
| B019 | ✅ | ✅ 已扫无命中 |
| B020 | ✅ | ✅ 已扫无命中 |
| B021 | ✅ | ✅ 已扫无命中 |
| B022 | ✅ | 使用 `DateTimeFormatter` 静态常量，非 `SimpleDateFormat` |
| B023 | ✅ | ✅ 已扫无命中 |
| B024 | ✅ | ✅ 已扫无命中 |
| B025 | ✅ | ✅ 已扫无命中 |
| B026 | ✅ | ✅ 已扫无命中 |
| B027 | ✅ | ✅ 已扫无命中 |
| B028 | ✅ | ✅ 已扫无命中 |
| B029 | ✅ | ✅ 已扫无命中 |
| B030 | ✅ | ✅ 已扫无命中 |
| B031 | ✅ | 日志使用 SLF4J 占位符，参数数量与占位符一致 |
| B032 | ✅ | ✅ 已扫无命中 |
| B033 | ✅ | ✅ 已扫无命中 |
| B034 | ✅ | ✅ 已扫无命中 |
| B035 | ✅ | ✅ 已扫无命中 |
| B036 | ✅ | ✅ 已扫无命中 |
| B037 | ✅ | ✅ 已扫无命中 |
| B038 | ✅ | ✅ 已扫无命中 |
| B039 | ✅ | ✅ 已扫无命中 |
| B040 | ✅ | ✅ 已扫无命中 |
| B041 | ✅ | ✅ 已扫无命中 |
| B042 | ✅ | ✅ 已扫无命中 |
| B043 | ✅ | ✅ 已扫无命中 |
| B044 | ✅ | ✅ 已扫无命中 |
| B045 | ✅ | ✅ 已扫无命中 |
| B046 | ✅ | ✅ 已扫无命中 |
| B047 | ✅ | ✅ 已扫无命中 |
| B048 | ✅ | ✅ 已扫无命中 |
| B049 | ✅ | 日期格式 `yyyy-MM-dd HH:mm:ss`（`TodoTaskConstants.java:21`） |
| B050 | ✅ | ✅ 已扫无命中 |
| B051 | ✅ | ✅ 已扫无命中 |
| B052 | ✅ | 使用 `yyyy` 非 `YYYY` |
| B053 | ✅ | 测试统一使用 `assertThatThrownBy`，无吞异常断言 |
| B054 | ✅ | ✅ 已扫无命中 |
| B055 | ✅ | Mockito `when(...).thenReturn(...)`、`verify(mock).method(...)` 用法正确 |
| B056 | ✅ | ✅ 已扫无命中 |
| B057 | ✅ | ✅ 已扫无命中 |
| B058 | ✅ | ✅ 已扫无命中 |
| B059 | ✅ | ✅ 已扫无命中 |
| B060 | ✅ | ✅ 已扫无命中 |
| B061 | ✅ | ✅ 已扫无命中 |
| B062 | ✅ | ✅ 已扫无命中 |
| B063 | ✅ | ✅ 已扫无命中 |
| B064 | ✅ | ✅ 已扫无命中 |
| B065 | ✅ | ✅ 已扫无命中 |
| B066 | ✅ | ✅ 已扫无命中 |
| B067 | ✅ | ✅ 已扫无命中 |
| B068 | ✅ | ✅ 已扫无命中 |
| B069 | ✅ | ✅ 已扫无命中 |
| B070 | ✅ | ✅ 已扫无命中 |
| B071 | ✅ | ✅ 已扫无命中 |
| B072 | ✅ | ✅ 已扫无命中 |
| B073 | ✅ | ✅ 已扫无命中 |
| B074 | ✅ | ✅ 已扫无命中 |
| B075 | ✅ | ✅ 已扫无命中 |
| B076 | ✅ | `@Transactional` 均标注在 public 方法（`TodoTaskPersister.java:58`、`OperateLogServiceImpl.java:59`） |
| B077 | ✅ | ✅ 已扫无命中 |
| B078 | ✅ | ✅ 已扫无命中 |
| B079 | ✅ | ✅ 已扫无命中 |
| B080 | ✅ | 9 个测试类共 48 个用例，均含断言 |
| B081 | ✅ | ✅ 已扫无命中 |
| M001 | ✅ | ✅ 已扫无命中 |
| M002 | ✅ | ✅ 已扫无命中 |
| M003 | ✅ | ✅ 已扫无命中 |
| M004 | ✅ | 无 `printStackTrace()` |
| M005 | ✅ | ✅ 已扫无命中 |
| M006 | ✅ | ✅ 已扫无命中 |
| M007 | ✅ | 无空 catch 块 |
| M008 | ✅ | 未重写 `equals()` |
| M009 | ✅ | ✅ 已扫无命中 |
| M010 | ✅ | ✅ 已扫无命中 |
| M011 | ✅ | ✅ 已扫无命中 |
| M012 | ✅ | ✅ 已扫无命中 |
| M013 | ✅ | ✅ 已扫无命中 |
| M014 | ✅ | ✅ 已扫无命中 |
| M015 | ✅ | ✅ 已扫无命中 |
| M016 | ❌ | ❌ **命中**：依赖 JVM 默认时区的 `Clock.systemDefaultZone()` —— `TodoTaskConverter.java:35`、`OperateLogServiceImpl.java:49`、`LocalRateLimitClient.java:27`（Major→P1，见 §5） |
| M017 | ✅ | ✅ 已扫无命中 |
| M018 | ✅ | ✅ 已扫无命中 |
| M019 | ✅ | ✅ 已扫无命中 |
| M020 | ✅ | 所有重写方法均有 `@Override` |
| M021 | ✅ | ✅ 已扫无命中 |
| M022 | ✅ | ✅ 已扫无命中 |
| M023 | ✅ | ✅ 已扫无命中 |
| M024 | ✅ | ✅ 已扫无命中 |
| M025 | ✅ | ✅ 已扫无命中 |
| M026 | ✅ | ✅ 已扫无命中 |
| M027 | ✅ | `OperatorContextHolder.java:10` `ThreadLocal` 为 `private static final` |
| I001 | ✅ | ✅ 已扫无命中 |
| I002 | ✅ | ✅ 已扫无命中 |
| I003 | ✅ | ✅ 已扫无命中 |
| I004 | ✅ | ✅ 已扫无命中 |
| I005 | ✅ | ✅ 已扫无命中 |
| I006 | ✅ | ✅ 已扫无命中 |
| I007 | ✅ | ✅ 已扫无命中 |
| I008 | ✅ | ✅ 已扫无命中 |
| I009 | ✅ | ✅ 已扫无命中 |
| I010 | ✅ | ✅ 已扫无命中 |

### 4.2 可靠性（`reliability-checklist.md`）

| ID | 状态 | 备注 |
|----|------|------|
| G1.1 | ✅ | 事务内先读后写仅在唯一键冲突兜底分支，正确性由 `uk_biz_todo_task_req` 保证 |
| G1.2 | ✅ | 无「锁后未二次校验即更新」场景（本期无更新） |
| G1.3 | N/A | 无乐观锁 |
| G1.4 | N/A | 无多资源加锁 |
| G2.1 | ✅ | 写接口以 `creator_id+request_id` 为幂等键：`TodoTaskIdempotentGuard.java:37-40` + 唯一索引 `schema.sql:25` |
| G2.2 | ✅ | 唯一键冲突后重查不重写：`TodoTaskPersister.java:63-67` |
| G2.3 | ❌ | 幂等键粒度不一致：唯一索引 `(creator_id, request_id)`（`schema.sql:25`）vs 重查条件 `tenant_id+creator_id+request_id`（`TodoTaskMapper.xml:40-42`），跨租户同键命中唯一冲突后重查为空 → `TODO_006`（P1） |
| G3.1 | N/A | 单库本地事务，无分布式事务 |
| G3.2 | ✅ | 事务内仅两条 INSERT，无限流/幂等探测等外部 I/O（`TodoTaskPersister.java:58-75`） |
| G4.1 | ✅ | 业务逻辑在 Java 层，SQL 为单条 INSERT/SELECT |
| G4.2 | ✅ | `selectByRequestId` 无列函数与隐式转换，命中 `uk_(creator_id, request_id)` 最左列 |
| G4.3 | N/A | 本期无列表查询/分页 |
| G5.1 | N/A | 无 MQ |
| G6.1 | N/A | 无业务数据缓存 |
| G6.2 | N/A | 无缓存双写 |
| G7.1 | N/A | 无调度任务 |
| G7.2 | N/A | 无调度任务 |
| G8.1 | ✅ | 异常均记录并转换错误码；序列化失败按设计 A03 降级为空摘要并 warn |
| G8.2 | ✅ | MySQL 强依赖已配快速失败：`application.yml:16-20` 连接/校验超时 300ms、`default-statement-timeout: 3` |
| G8.3 | ✅ | 无显式 I/O 流/连接需手工释放（MyBatis 与 Servlet 容器托管） |
| G8.4 | N/A | 无自建线程池 |
| G8.5 | ✅ | `LoginContextFilter.java:59-63` finally 中 `OperatorContextHolder.clear()` → `ThreadLocal.remove()` |
| G8.6 | N/A | 无 `Executors` 线程池（脚本核实无命中） |
| G9.1 | ✅ | DB 异常按 `DataAccessException`/`DuplicateKeyException` 分类处理；无三态未区分的外部 RPC |
| G9.2 | ✅ | 连接/校验超时 300ms、语句超时 3s、事务超时 3s |
| G9.3 | ✅ | 写操作显式不重试（设计 R09 一致），重试由用户携带同一 requestId 触发幂等 |
| G10.1 | ✅ | 失败响应 `data=null` 且 `code` 明确区分业务/系统异常 |
| G10.2 | ✅ | 本期纯新增接口，无存量契约变更 |
| G11.1 | ✅ | 9 个测试类、48 个用例，均含断言（既有 surefire 报告 48 run / 0 failure / 0 error，本次未重跑） |
| G11.2 | ❌ | 边界缺陷：`OperateLogServiceImpl.java:106-111` 超长时 `substring(0,2048)+"…"` = 2049 字符 > `detail VARCHAR(2048)`（`schema.sql:41`），落库将抛 Data too long → AUDIT_001 → TODO_007 回滚；`OperateLogServiceImplTest.java:109` 反而断言 2049（P1） |
| G11.3 | ✅ | 入参空值防御：`TodoTaskValidator.java:54-70`、`OperateLogServiceImpl.java:113-115`、`OperatorContext` 紧凑构造器 |
| G11.4 | N/A | 无金额/数值运算 |
| G12.1 | N/A | 无资金场景 |
| G12.2 | ✅ | 止血手段齐备：开关 `todo.task.create.enabled` + 灰度白名单 + 限流阈值（`TaskCreateGate.java:32-43`） |
| G13.1 | ✅ | 业务异常 WARN（`GlobalExceptionHandler.java:35`）、系统异常 ERROR（`:66`）、正常流程 INFO |
| G14.1 | N/A | 无金额 |
| G14.2 | ✅ | 租户来自登录态（`TodoTaskConverter.java:58`），查询带 `tenant_id`（`TodoTaskMapper.xml:40`） |
| G14.3 | ✅ | 库内 `datetime` 存本地时间，符合设计 A11；JDBC 串显式 `serverTimezone=Asia/Shanghai`（`application.yml:13`） |
| G14.4 | ❌ | `DateTimeFormatter` 未绑定 ZoneId，且时基取自 `Clock.systemDefaultZone()`（`TodoTaskConverter.java:27-35`）：JVM 默认时区非东八区时 `gmtCreate` 偏移，违反设计 A11/§5.0 时间格式约定（P1） |
| G15.1 | ✅ | 仅新增 2 张表，不改存量表（`schema.sql`） |
| G15.2 | N/A | 无新旧接口共存 |
| G15.3 | ✅ | 不兼容逻辑由开关+白名单控制（`TaskCreateGate`） |
| G16.1 | ❌ | **P0**：核心链路无任何指标埋点。设计 §6.5/§7.1 要求 `todo.task.create.total/result/rt`、`idempotent_hit`、`rate_limited`、`audit.write.total/fail`；全仓库无 `MeterRegistry`/`Counter`/Micrometer 依赖，仅 `TodoTaskServiceImpl.java:71-77` 两条 INFO 日志（P0） |
| G16.2 | ⚠️ | 业务日志含 id/requestId/creatorId，但**不含 traceId**；`X-Trace-Id` 只在 `LoginContextFilter.java:66-71` 回显未带入日志上下文。脚本 5 条 CatchWithoutLogging 复核为**误报**（`OperateLogServiceImpl.java:64/100`、`TodoTaskPersister.java:63/68/80` 均有日志）（P1） |
| G16.3 | ✅ | WARN/ERROR/INFO 分级正确 |
| G16.4 | ✅ | 无空 catch、无 `printStackTrace()`（脚本核实） |
| G17.1 | ✅ | `todo.task.create.enabled` 支持配置中心紧急关闭，无需发版（`TaskCreateGate.java:33-35`） |
| G17.2 | ✅ | Redis/配置中心不可用时按本地默认值降级（`LocalRateLimitClient`、`TodoTaskCreateProperties` 默认值） |
| G17.3 | N/A | 本期无数据变更，回滚不涉及数据脚本（设计 §7.3） |

### 4.3 安全（`security-checklist.md`）

| ID | 状态 | 备注 |
|----|------|------|
| S1.1 | ✅ | 全部 `#{}` 预编译（`TodoTaskMapper.xml:33-44`、`OperateLogMapper.xml:31-32`），无 `${}` |
| S1.2 | N/A | 无动态 order by / 表名拼接 |
| S1.3 | N/A | 无 like / in 查询 |
| S2.1 | ⚠️ | 响应为 JSON（`application/json`），无服务端 HTML 渲染点；入参按设计 R04 做正则过滤（`TodoTaskValidator.java:72-79`）。建议过渡到 HTML 转义/白名单库，正则剔除对 `<svg/onload=>` 等变体不完备（P2） |
| S2.2 | N/A | 不支持富文本（设计 A10） |
| S2.3 | N/A | 无模板引擎 |
| S3.1 | N/A | 无外部 URL 请求 |
| S3.2 | N/A | 无跳转 |
| S3.3 | N/A | 无外部调用 |
| S4.1 | ✅ | 无系统命令拼接 |
| S4.2 | ✅ | 无文件操作 |
| S5.1 | N/A | 无 XML 解析（MyBatis mapper 为静态配置） |
| S5.2 | N/A | 无 XPath |
| S6.1 | N/A | 无反序列化入口（仅 Jackson 反序列化请求体到 POJO） |
| S6.2 | ✅ | `TodoTaskCreateCmd` 无 `@JsonTypeInfo` 多态反序列化，未知字段（如 status）被忽略 |
| S6.3 | N/A | 无敏感字段 |
| S7.1 | N/A | 无文件上传/下载 |
| S7.2 | N/A | 无文件路径 |
| S7.3 | N/A | 无文件存储 |
| S8.1 | ✅ | `/api/**` 全量登录态校验（`LoginContextFilter.java:44-57`）；写入归属由服务端赋值（`TodoTaskConverter.java:56-58`） |
| S8.2 | ✅ | 仅 POST 写接口，无 GET 写操作 |
| S8.3 | ✅ | 本期无查询接口，自增 id 不可被枚举读取；后续读接口须按归属过滤（设计 §6.4.2.1） |
| S8.4 | N/A | 应用不设置 Cookie（登录态由网关 Header 注入） |
| S9.1 | ✅ | 无真实凭证入库；`application.yml:14-15` 为本地占位默认值，生产须由环境变量注入（建议后续移除默认口令） |
| S9.2 | ✅ | 日志不打印完整描述与请求体：`TodoTaskConverter.java:109-118` 名称截 64 字符进入 detail；`TodoTaskServiceImpl` 仅打印 id/creatorId |
| S9.3 | ✅ | 网关 HTTPS 终结；本期无敏感数据存储 |
| S9.4 | ✅ | `UUID.randomUUID()`（基于 SecureRandom）生成幂等键（`RequestIdResolver.java:36`） |
| S10.1 | N/A | 无 Cookie 会话，身份由网关 Header 注入，不存在浏览器自动携带凭证的 CSRF 载体 |
| S10.2 | N/A | 无 CORS 配置 |
| S10.3 | N/A | 无跳转 |

---

## Step 5 — 自定义扩展检查（产物 E）

| ID | 状态 | 备注 |
|----|------|------|
| U1.1 | N/A | 未启用自定义规则（`customized-checklist.md` 仅含示例项）。参考核查：`TodoTaskController.java:41` 已使用 `@Valid`，但 `TodoTaskCreateCmd` 无约束注解，实际校验落在 `TodoTaskValidator` |
| U2.1 | N/A | 未启用自定义规则（U2 业务红线为空） |

---

## 终检（防漏检）

- [x] 执行队列中每个文件 `Step2`、`Step3`、**S1–S10 / G1–G17** 各列均非 `⬜`（无跳过文件）；
- [x] Step 2 的 9 个 REQ 均非 `⬜`；
- [x] Step 3 的 A1–A7 均非 `⬜`；
- [x] Step 4 全部 **G/S** 与 **B001–B081 / M001–M027 / I001–I010** ID 均非 `⬜`（`N/A` 均附原因）；
- [x] Step 5 全部 U* ID 为非 `⬜`（`N/A(未启用自定义规则)`）；
- [x] 所有 `❌/⚠️` 已写入 `cr_report.md`，且包含 `ID + path:line`。

## 汇总计数

| 等级 | 数量 | 明细 |
|------|------|------|
| P0 | 1 | G16.1 无埋点（`TodoTaskServiceImpl.java`、`TodoTaskController.java`、`OperateLogServiceImpl.java`） |
| P1 | 5 | M016/G14.4 时区；G11.2 detail 截断溢出；G2.3 幂等键粒度；G16.2 日志缺 traceId；REQ-6 审计异常映射 |
| P2 | 5 | A3.4 行宽；A7.1 Javadoc；REQ-2 `@Valid` 空操作；REQ-7 仅本地限流；S2.1 正则过滤 |

