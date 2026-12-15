# todo 模块

## 模块职责

待办事项管理，本期实现新增待办事项最小闭环：校验事项名称与描述，写入 `todo_item`，返回主键与创建时间。

## 关键类

- `Todo`（`internal/todo/model.go`）：待办实体，字段对应 `todo_item`。
- `TodoService` / `todoServiceImpl`（`internal/todo/service.go`）：创建待办业务逻辑。
- `TodoController`（`internal/todo/controller.go`）：W01 接口入口与统一响应组装。
- `Repository` / `MySQLRepository` / `MemoryRepository`（`internal/todo/repository.go`）：持久层接口；`MySQLRepository` 参数化 INSERT `todo_item`，`MemoryRepository` 仅作单测替身。
- `NewHTTPHandler`（`internal/todo/handler.go`）：W01 路由与 JSON 请求体解析（空/非法请求体返回参数错误码 `10000`）。
- `WithTenantContext` / `WithTraceID`（`internal/todo/context.go`）：登录态租户与请求追踪标识上下文。
- `EnvFeatureSwitch`（`internal/todo/switch.go`）：应急开关 `todo.create.enabled`（环境变量 `TODO_CREATE_ENABLED`，默认开启）。
- `MetricsRecorder` / `MemoryMetrics`（`internal/todo/metrics.go`）：调用量、结果码、耗时埋点契约与内存实现。
- `BizError`（`internal/todo/errors.go`）：业务错误码与异常。

## 依赖关系

- 数据库：`todo_item`（`sql/todo_item.sql`）。
- 登录态：全局拦截器通过 `WithTenantContext` 提供 `TenantContext`。
- 无外部系统依赖。

## API 接口列表

| 编号 | 方法 | 路径 | 说明 |
|------|------|------|------|
| W01 | POST | /api/todo/create | 新增待办事项，入参 title、description；返回 id、title、description、gmtCreate |

响应：`{code,msg,data}`，`code` 为 Integer（0 成功）；错误码映射：`TODO_000` 参数错误(10000)、`TODO_001` 名称为空(10001)、`TODO_002` 名称超长(10002)、`TODO_003` 描述超长(10003)、`TODO_004` 租户无效(10004)、`TODO_500` 系统异常(10500)。
