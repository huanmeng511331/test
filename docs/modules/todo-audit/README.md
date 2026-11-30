# todo-audit 操作审计模块

## 模块职责

提供通用操作留痕能力，按「业务类型 + 业务 ID」泛化建模。本期仅服务待办的创建动作，后续其他模块可直接复用。

## 关键类

| 类 | 说明 |
|----|------|
| `audit.service.OperateLogService` / `impl.OperateLogServiceImpl` | `record(OperateLogCmd)` 同事务写入日志；失败抛 `AUDIT_001`；`detail` 序列化失败置空，超 2048 字符时截断并追加「…」（截断后总长仍为 2048，不越列宽） |
| 埋点（`OperateLogServiceImpl`） | 写入计数 `audit.write.total`、失败计数 `audit.write.fail`，维度均为 `biz_type`；失败即代表业务事务回滚，按设计 §6.5 触发告警 |
| `audit.model.cmd.OperateLogCmd` | 通用命令对象，不引用待办领域模型 |
| `audit.model.entity.OperateLogDO` | 对应 `biz_operate_log` |
| `audit.dao.mapper.OperateLogMapper` + `resources/mapper/OperateLogMapper.xml` | 单条 insert（自增主键回填） |
| `audit.dao.repository.OperateLogRepository` | 仓储接口，影响行数异常时抛数据完整性异常 |
| `audit.enums.OperateBizTypeEnum` / `OperateTypeEnum` / `OperateResultEnum` | 审计枚举唯一来源 |
| `audit.constant.AuditConstants` | `DETAIL_MAX_LENGTH=2048`、`DETAIL_PREVIEW_LENGTH=64`、`AUDIT_RETENTION_DAYS=180` |

## 依赖关系

依赖 `platform-common`（错误码、异常、常量、指标名）；被 `todo-task` 依赖；不依赖 `todo-task`。

## 表结构

`biz_operate_log`：`id`、`biz_type`、`biz_id`、`operate_type`、`operator_id`、`operator_name`、`tenant_id`、`request_id`、`operate_result`、`detail`、`client_ip`、`is_deleted`、`gmt_create`、`gmt_modified`；索引 `pk_biz_operate_log`、`idx_biz_operate_log_biz(biz_id, biz_type)`、`idx_biz_operate_log_opt(tenant_id, operator_id, gmt_create)`。

## 接口清单

| 方法 | 说明 |
|------|------|
| `OperateLogService#record(OperateLogCmd)` | 在调用方事务内写入一条操作日志，无独立 HTTP 入口 |
