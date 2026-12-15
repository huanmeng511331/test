# Todo Service

帮助内部用户记录日常待办事项。当前为最小闭环，仅支持**新增待办事项**（名称 + 描述）。

## 运行

```bash
go run .              # 默认监听 :8080
go run . -addr :9090  # 自定义监听地址
```

## 新增待办事项

```bash
curl -s -X POST http://localhost:8080/todos \
  -H 'Content-Type: application/json' \
  -d '{"name":"写周报","description":"整理本周进展并同步给团队"}'
```

成功响应 `201 Created`：

```json
{"id":"todo-000001","name":"写周报","description":"整理本周进展并同步给团队","createdAt":"2026-12-15T10:00:00Z"}
```

失败响应 `400 Bad Request`（名称缺失或仅空白、JSON 格式错误）：

```json
{"error":"name is required"}
```

## 字段说明

| 字段 | 必填 | 说明 |
|------|------|------|
| `name` | 是 | 事项名称，去除首尾空白后不得为空 |
| `description` | 否 | 事项描述 |

## 测试

```bash
go test ./internal/...
```

> 说明：数据仅保存在内存中，服务重启后清空；本阶段不提供列表 / 更新 / 删除接口（最小闭环范围）。
> 根目录 `review_test.go` 含 `func main()`，与 `go test` 在根包生成的 main 冲突，属历史遗留问题，因此测试命令限定 `./internal/...`。
