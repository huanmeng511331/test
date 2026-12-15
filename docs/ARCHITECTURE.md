# 架构文档

## 模块列表

| 模块 | 职责 | 路径 |
|------|------|------|
| todo | 待办管理：新增待办、参数校验、持久化、返回创建结果 | `internal/todo` |

## 分层约定

- Controller（`controller.go`）：接收请求、组装统一响应。
- Service（`service.go`）：业务规则校验、租户注入、结果组装。
- Repository（`repository.go`）：持久层接口与实现，隔离存储细节。
- 模型与错误码：`model.go`、`errors.go`。

## 约束

- `tenant_id` 仅取自登录态上下文，不接受客户端传入。
- 数据访问参数化，禁止拼接 SQL。
- 接口为纯新增，不修改已有接口与表。
