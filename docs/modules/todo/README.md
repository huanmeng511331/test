# todo 模块

## 职责

接收新增待办请求，完成登录态与归属校验（含网关签名校验）、参数校验、requestId 幂等与 5 秒窗口防重、落库并返回创建结果。

## 关键类

| 类 | 职责 |
|----|------|
| TodoItemController | I01 新增待办接口入口 |
| TodoItemService / TodoItemServiceImpl | 创建编排、R01~R06 业务规则 |
| TodoItemMapper / TodoItemMapper.xml | `todo_item` 写入、requestId 幂等查询与防重查询 |
| TodoItemDO / TodoItemCreateRequest / TodoItemCreateResponse | 数据对象与请求响应模型 |
| LoginInterceptor / LoginUserContext | 登录态校验与身份上下文 |
| GlobalExceptionHandler / BizException | 统一异常与结果码 |
| TodoProperties | 功能开关与防重窗口配置 |

## 依赖

- 表：`todo_item`（DDL：`src/main/resources/db/migration/V1__create_todo_item.sql`）
- 拦截器：全局登录态，请求头 `X-Tenant-Id` / `X-User-Id` + 网关签名 `X-Gateway-Signature`（HMAC-SHA256）
- 幂等：`request_id` 列 + 唯一键 `uk_todo_item_tenant_creator_request(tenant_id, creator_id, request_id)`

## API 接口列表

| 方法 | 路径 | 入参 | 出参 |
|------|------|------|------|
| POST | /api/todo/item/create | name(必填,1~100), description(≤500), requestId(可选) | `{code, msg, data:{id,name,description}}` |

## 测试

`TodoItemServiceImplTest`：正常创建、未登录、名称空/超长、描述超长、短窗防重、requestId 命中、并发唯一键冲突、requestId 超长、name 裁剪/description 缺省、开关关闭、写入失败。
