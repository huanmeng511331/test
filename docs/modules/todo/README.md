# 待办事项模块（todo）

## 模块职责
接收新增待办请求（POST /api/todo/create），完成参数校验、归属信息填充、持久化并返回创建结果。

## 关键类
- `TodoController` - HTTP 接入、请求解析与响应组装
- `TodoService` / `todoServiceImpl` - 参数校验、身份读取、默认值填充
- `TodoRepository` / `mysqlTodoRepository` - 单条 INSERT 持久化
- `IdentityProvider` / `ContextIdentityProvider` - 网关身份上下文读取
- `GatewayVerifier` / `HMACGatewayVerifier` - 网关头来源签名校验（防直连伪造）
- `Metrics` / `MemoryMetrics` - 调用量、耗时、结果码、DB 写入耗时指标
- `ApplyDSNTimeouts` - 补齐 MySQL 连接/读写超时
- `TodoItem` - todo_item 实体

## 依赖关系
MySQL（go-sql-driver/mysql）、标准库 net/http；身份信息来自网关头 X-Tenant-Id / X-Creator-Id（可选 X-Gateway-Signature 校验）。

## API 接口
| 方法 | 路径 | 说明 |
|------|------|------|
| POST | /api/todo/create | 新增待办事项（title 必填，description/requestId 选填） |
| GET | /healthz、/readyz | 存活/就绪探针（就绪校验 DB，失败返回 503） |
| GET | /metrics | 指标输出（Prometheus 文本格式） |
