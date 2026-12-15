# Code Review Checklist（2026-12-15 · todo-create）

> 变更：`todo/` 新增待办事项（新增待办 HTTP 接口 + MySQL 持久化）
> 说明：仓库为 Go 工程，无 `.java` 文件；本清单按技能流程逐项执行，Java 规则以 Go 等价语义核对。

## Step 1 文件列表与执行队列

- [ ] `todo/internal/todo/model.go` — 模型/常量/错误码 ✅ 已审
- [ ] `todo/internal/todo/identity.go` — 网关头身份解析 ✅ 已审
- [ ] `todo/internal/todo/repository.go` — MySQL Insert ✅ 已审
- [ ] `todo/internal/todo/service.go` — 校验与归属填充 ✅ 已审
- [ ] `todo/internal/todo/controller.go` — HTTP 接入 ✅ 已审
- [ ] `todo/cmd/todo/main.go` — 启动装配 ✅ 已审
- [ ] `todo/internal/todo/service_test.go` — 单测（跳过业务缺陷判定，仅核对覆盖）已审
- [ ] `todo/internal/todo/controller_test.go` — 单测 已审
- [ ] `todo/migrations/V1__create_todo_item.sql` — 建表脚本 已审

## Step 2 功能性检查（REQ）

- [x] REQ-1 `POST /api/todo/create` 接口存在（design §5.1.2 W01）
- [x] REQ-2 `title` 去空白为空 → TODO_001；>128 → TODO_002（design §5.1.3.1 R01/R02）
- [x] REQ-3 `description` >1024 → TODO_003；`requestId` >64 → TODO_005（R03/R04）
- [x] REQ-4 JSON/Content-Type 非法 → TODO_004（R05）
- [x] REQ-5 身份缺失 → TODO_006 HTTP 401（R06）
- [x] REQ-6 默认值 status=0 / is_deleted=0 / 时间由代码写入（R08）
- [x] REQ-7 返回体 title/description HTML 转义，gmtCreate `yyyy-MM-dd HH:mm:ss`（R09）
- [x] REQ-8 校验失败不写库（R10）
- [x] REQ-9 功能开关关闭返回 TODO_503（design §7.3）

## Step 3 可读性检查（A1–A7）

- [x] A1 命名：导出/未导出分层清晰
- [x] A3 注释：关键函数/常量有中文注释
- [x] A5 编码实践：错误均显式处理，无空分支
- [ ] A（等价） 方法不允许复用 `CodeInvalidRequest` 语义偏差 ⚠️ P2
- [ ] A（等价） `ErrServiceUnavailable()` 未被使用（死代码） ⚠️ P2
- [ ] A（等价） `writeResponse` 使用 `slog.Default()` 而非注入 logger ⚠️ P2

## Step 4 可靠性 / 安全 / Bug 模式

- [x] 脚本预扫：`scan-all-rules.sh todo` → No findings（52/222 rules，仅扫 Java/XML/SQL）
- [ ] G9.2 DB 调用无超时（无 context deadline / DSN 无超时约束）❌ P0
- [ ] G16.1 核心链路指标埋点缺失（设计 §6.5/§7.1）❌ P0
- [ ] G16.2 成功请求日志（request_id/耗时/结果码）缺失 ⚠️ P1
- [ ] 就绪探针未校验 DB 可连（设计 §6.5）⚠️ P1
- [ ] HTTP Server 缺 Read/Write/Idle 超时与优雅关闭 ⚠️ P1
- [ ] S8.1 身份仅取自可伪造请求头，无网关信任校验 ⚠️ P1
- [ ] JSON 解码未校验尾随数据 ⚠️ P2
- [ ] G11.1 `mysqlTodoRepository.Insert` 无单测 ⚠️ P2
- [x] S1.1 SQL 参数化（`?` 占位）通过
- [x] S2.1 输出 HTML 转义通过
- [x] S9.1 连接串来自环境变量，无硬编码凭证

## Step 5 自定义扩展

- N/A(未启用自定义规则)
