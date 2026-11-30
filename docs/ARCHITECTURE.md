# 架构文档

> 文档版本：v1.0 ｜ 更新时间：2026-11-30 ｜ 维护人：AiWork

## 1. 定位

`todo-service` 是内部用户记录日常待办事项的轻量服务。本期（最小闭环）仅交付「新增待办事项」能力，
后续迭代（列表、完成流转、提醒）在本期数据模型与接口规范上增量扩展。

## 2. 分层与模块

| 层 | 包路径 | 职责 |
|----|--------|------|
| 交互层 | `com.antdigital.todo.todo.controller` | oneapi REST 入口、Bean Validation 基础校验、限流、统一响应封装 |
| 核心服务层 | `com.antdigital.todo.todo.service`、`service.impl` | 业务规则、清洗、幂等判定、结果组装、埋点 |
| 数据访问层 | `com.antdigital.todo.todo.repository`、`dao.mapper` | 单表读写，MyBatis 显式 SQL（`#{}` 参数化） |
| 公共支撑层 | `com.antdigital.todo.common` | 统一响应、错误码、全局异常、登录态上下文与拦截器、文本清洗工具 |

模块清单：

| 模块 | 说明 | 文档 |
|------|------|------|
| todo-item | 待办事项模块：创建全流程 | [docs/modules/todo-item/README.md](modules/todo-item/README.md) |
| common | 公共支撑层：响应/错误码/登录态/工具 | 本文第 4 节 |

## 3. 依赖关系

```
controller → service → repository → dao.mapper → MySQL(todo_item)
     ↓            ↓            ↓
              common（统一响应、错误码、异常、上下文、工具）
```

- 依赖方向单向，下层不依赖上层，无循环依赖。
- 唯一下游为 MySQL；本期无 Redis、MQ、对象存储、外部 RPC 依赖。

## 4. 全局约束

| 约定项 | 内容 |
|--------|------|
| 统一出参 | `{result, msg, data}`；`result = "OK"` 表示成功，失败为错误码字符串 |
| 错误码 | `TODO_001` / `TODO_002` / `TODO_003` / `TODO_004` / `TODO_500` / `UNAUTHORIZED` |
| 时间格式 | 出参 `yyyy-MM-dd HH:mm:ss`，时区 GMT+8（`Clock` Bean 统一提供） |
| 长整型 | bigint 主键以字符串返回，避免前端精度丢失 |
| 登录态 | 平台网关校验后以请求头 `X-Tenant-Id` / `X-User-Id` 透传，应用侧不接受前端传参；**应用仅允许网关访问，网关必须剥离外部同名头**（信任边界，S8.1） |
| 日志 | SLF4J 占位符；MDC 注入 `traceId` / `tenantId` / `creator`，异常与成功日志均带链路信息；不打印事项描述原文 |
| 监控 | Micrometer 指标 `todo_create_total{result}` / `todo_create_cost_ms` / `todo_create_idempotent_hit_total`，经 `/actuator/prometheus` 暴露给监控采集 |
| SQL | 全部 `#{}` 参数化，禁止 `${}` 拼接；不使用 `SELECT *` |

## 5. 部署形态

- 应用无状态，可水平扩容，最小 2 副本跨可用区。
- `todo.create.cluster-qps-limit` 为**单实例**固定窗口额度，多副本部署时按「200 / 副本数」配置；集群级精确限流由网关承担。
- 数据层 MySQL 主从，创建链路只写主库；连接池 HikariCP 单实例最大 20 连接。
- 配置中心下发 `todo.create.enabled` 与 `todo.create.gray-tenants`，支持秒级关闭与按租户尾号灰度；当前工程读取本地 `application.yml`，接入动态刷新（Nacos/Apollo + `@RefreshScope`）后方可免重启生效。
- `/actuator/health`、`/actuator/prometheus` 仅内网暴露给探针与监控采集，网关不得对外路由 `/actuator/**`。

## 6. 变更影响面

本期为新增工程（新增表 + 新增接口），无既有调用方，向前兼容；回滚不涉及表结构回退。
