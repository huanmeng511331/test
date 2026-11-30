# todo-task 待办事项模块

## 模块职责

承接内部用户「新增待办事项」请求：登录态归属绑定、入参校验与规范化、幂等判定、主记录落库、同事务审计留痕与结果回显。

## 关键类

| 类 | 说明 |
|----|------|
| `task.controller.TodoTaskController` | `POST /api/todo/task/create`，取操作人后调用 Service |
| `task.service.TodoTaskService` / `impl.TodoTaskServiceImpl` | 创建编排：开关准入 → 限流 → 幂等键解析 → 校验 → 幂等前置探测 → 对象转换，均在事务外完成；`TODO_006`/`TODO_007` 映射 |
| `task.service.impl.TodoTaskPersister` | 唯一事务边界（`@Transactional`，3s 超时），事务内只做「主记录 insert + 审计日志 insert」 |
| `task.service.TodoTaskValidator` | 规范化（去空白、剔 script/HTML 标签、`javascript:`、`on*`、控制字符）并校验长度；`TODO_002`~`TODO_004` |
| `task.service.TaskCreateGate` | 功能开关与灰度判定，未通过 `TODO_009` |
| `task.service.TodoTaskRateLimiter` | 按「租户 + 用户」限流，超限 `TODO_008` |
| `task.service.TodoTaskIdempotentGuard` | 按幂等键查询已有记录（`findReplay`） |
| `task.converter.TodoTaskConverter` | `Cmd→DO`、`DO→VO`、`DO→OperateLogCmd`；时间格式 `yyyy-MM-dd HH:mm:ss` |
| `task.dao.mapper.TodoTaskMapper` + `resources/mapper/TodoTaskMapper.xml` | insert（自增主键回填）、按幂等键查询（显式列、`#{}` 参数） |
| `task.dao.repository.TodoTaskRepository` | 仓储接口与实现 |
| `task.config.TodoTaskCreateProperties` | `todo.task.create.*`：enabled、gray-mode、gray-tenants、rate-limit、rate-limit-window-seconds |
| `task.model.enums.TodoTaskStatusEnum` | 0 待处理（可达）/1 已完成/2 已取消（预留） |

## 依赖关系

`todo-task → todo-audit`、`todo-task → platform-common`；无反向依赖。外部强依赖 MySQL。

## 表结构

`biz_todo_task`：`id`、`task_name`、`task_desc`、`status`、`creator_id`、`creator_name`、`tenant_id`、`request_id`、`is_deleted`、`gmt_create`、`gmt_modified`；索引 `pk_biz_todo_task`、`uk_biz_todo_task_req(creator_id, request_id)`。

## 接口清单

| 编号 | 形态 | 说明 |
|------|------|------|
| W01 | `POST /api/todo/task/create` | 新增待办事项（本期唯一对外接口） |
| S01 | `TodoTaskService#createTask(TodoTaskCreateCmd, OperatorContext)` | 创建编排入口 |
| S02 | `TodoTaskValidator#validate(TodoTaskCreateCmd)` | 入参校验与规范化 |
| S03 | `TodoTaskIdempotentGuard#findReplay(String, String, String)` | 幂等前置探测 |
| S04 | `TodoTaskRepository#insert(TodoTaskDO)` / `#selectByRequestId(...)` | 持久化与幂等键查询 |

## 关键规则

- 创建人、租户、状态只由服务端赋值，请求体同名字段不反序列化。
- 主记录与操作日志同事务；审计失败整体回滚并返回 `TODO_007`。
- 并发同请求由唯一键冲突兜底：冲突后重查返回已有记录，不重复写审计。
