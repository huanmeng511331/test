# todo-task 待办事项模块

## 模块职责

承接内部用户「新增待办事项」请求：登录态归属绑定、入参校验与规范化、幂等判定、
主记录落库、同事务审计留痕与结果回显，并上报创建链路的调用量/结果/耗时/幂等/限流指标。

## 关键类

| 类 | 说明 |
|----|------|
| `task.controller.TodoTaskController` | `POST /api/todo/task/create`，取操作人、上报 `todo.task.create.total` 后调用 Service |
| `task.service.TodoTaskService` / `impl.TodoTaskServiceImpl` | 创建编排：开关准入 → 限流 → 幂等键解析 → 校验 → 幂等前置探测 → 对象转换，均在事务外完成；`TODO_006`/`TODO_007` 映射 |
| `task.service.TodoTaskServiceImpl`（出口埋点） | 上报 `todo.task.create.result`/`.rt`（维度 `code`）；幂等命中计 `idempotent_hit`，限流计 `rate_limited` |
| `task.service.impl.TodoTaskPersister` | 唯一事务边界（`@Transactional`，3s 超时），事务内只做「主记录 insert + 审计日志 insert」；审计任何运行时异常统一转 `TODO_007` |
| `task.service.TodoTaskValidator` | 先编程执行 `TodoTaskCreateCmd` 上的约束注解（必填 → `TODO_002`），再做规范化（去空白、剔 script/HTML 标签、`javascript:`、`on*`、控制字符）与码点长度校验（`TODO_002`~`TODO_004`） |
| `task.service.TaskCreateGate` | 功能开关与灰度判定，未通过 `TODO_009` |
| `task.service.TodoTaskRateLimiter` | 按「租户 + 用户」限流，超限 `TODO_008` |
| `task.service.TodoTaskIdempotentGuard` | 按幂等键查询已有记录（`findReplay`）；查询列与唯一索引一致（不含 `tenant_id`），命中记录归属其他租户时拒绝复用并抛 `TODO_006` |
| `task.converter.TodoTaskConverter` | `Cmd→DO`、`DO→VO`、`DO→OperateLogCmd`；时间格式 `yyyy-MM-dd HH:mm:ss`，时钟绑定 `Asia/Shanghai` |
| `task.dao.mapper.TodoTaskMapper` + `resources/mapper/TodoTaskMapper.xml` | insert（自增主键回填）、按幂等键查询（显式列、`#{}` 参数） |
| `task.dao.repository.TodoTaskRepository` | 仓储接口与实现 |
| `task.config.TodoTaskCreateProperties` | `todo.task.create.*`：enabled、gray-mode、gray-tenants、rate-limit、rate-limit-window-seconds |
| `task.model.enums.TodoTaskStatusEnum` | 0 待处理（可达）/1 已完成/2 已取消（预留） |

## 依赖关系

`todo-task → todo-audit`、`todo-task → platform-common`；无反向依赖。外部强依赖 MySQL。

## 表结构

`biz_todo_task`：`id`、`task_name`、`task_desc`、`status`、`creator_id`、`creator_name`、`tenant_id`、`request_id`、`is_deleted`、`gmt_create`、`gmt_modified`；索引 `pk_biz_todo_task`、`uk_biz_todo_task_req(creator_id, request_id)`。

> 幂等重查的 SQL 查询列与该唯一索引严格一致：唯一键冲突后不会因附加 `tenant_id` 过滤而查不到记录（否则会把幂等命中错报成 `TODO_006`）。

## 接口清单

| 编号 | 形态 | 说明 |
|------|------|------|
| W01 | `POST /api/todo/task/create` | 新增待办事项（本期唯一对外接口） |
| S01 | `TodoTaskService#createTask(TodoTaskCreateCmd, OperatorContext)` | 创建编排入口 |
| S02 | `TodoTaskValidator#validate(TodoTaskCreateCmd)` | 入参校验与规范化 |
| S03 | `TodoTaskIdempotentGuard#findReplay(String, String, String)` | 幂等前置探测（含租户归属校验） |
| S04 | `TodoTaskRepository#insert(TodoTaskDO)` / `#selectByRequestId(String, String)` | 持久化与幂等键查询（`creator_id` + `request_id`） |

## 关键规则

- 创建人、租户、状态只由服务端赋值，请求体同名字段不反序列化。
- 主记录与操作日志同事务；审计失败（含非 `BusinessException` 的运行时异常）整体回滚并返回 `TODO_007`。
- 并发同请求由唯一键冲突兜底：冲突后重查返回已有记录，不重复写审计。
- 出口埋点覆盖异常路径：`code` 标签取实际结果码（`OK` / `TODO_0xx`）。
