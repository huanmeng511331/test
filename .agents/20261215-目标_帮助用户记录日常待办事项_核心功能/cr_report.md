# Code Review Report

## Review Metadata
- **Task**: 目标：帮助用户记录日常待办事项（核心功能：新增待办事项；最小闭环：仅创建）
- **Review Date**: 2026-12-15
- **Reviewer**: AI Code Review（skill: dtazziboot-java-code-review）
- **Spec**: `.agents/20261215-目标_帮助用户记录日常待办事项_核心功能/design.md`
- **变更范围**（commit `af3b2a0`，10 个文件，+501 行）：
  - `cmd/server/main.go`
  - `go.mod`
  - `internal/todo/errors.go`
  - `internal/todo/handler.go`
  - `internal/todo/identity.go`
  - `internal/todo/model.go`
  - `internal/todo/repository.go`
  - `internal/todo/service.go`
  - `internal/todo/service_test.go`
  - `migrations/todo_item.sql`

> 说明：本技能以 Java 审查清单为基准，本次变更为 Go 语言实现。按流水线要求继续完成评审，并按等价语义套用可读性/可靠性/安全/Bug 模式清单；自动化预扫 `scan-all-rules.sh internal/todo cmd/server` 基于 Java 规则未命中（`No findings. 52/222 rules scanned`），以下结论以人工逐文件核对为主。
> 环境限制：当前运行环境未安装 `go`（`go: command not found`），未能执行 `go test ./...` / `go vet ./...`，以下为静态审查结论。

## 1. Requirement Compliance（Step 2 功能性检查）

| 编号 | 需求/spec 原文 | 关联文件 | 结论 | 证据 |
|------|----------------|----------|------|------|
| REQ-01 | F01「用户提交事项名称 + 描述，系统校验后落库并返回新记录 ID」 | `service.go`, `handler.go`, `repository.go` | ⚠️ 部分符合：创建、校验、返回 ID 已实现；但默认装配为内存仓储，重启即丢失，未真正“落库” | `cmd/server/main.go:11-14`, `repository.go:14-24` |
| REQ-02 | R01/R02「itemName 必填 trim 后非空；长度 ≤ 100 字符（按 Unicode 字符计）」 | `service.go:31-37` | ✅ 符合 | `utf8.RuneCountInString` + `TrimSpace` |
| REQ-03 | R03「itemDesc 选填，长度 ≤ 1000 字符」 | `service.go:38-47` | ✅ 符合 | trim 后按 rune 计数，空串归一为 NULL |
| REQ-04 | R04「tenant_id/user_id 必须来自受信网关头，缺失返回 SUPPORT_001，忽略请求体同名字段」 | `identity.go:16-30`, `handler.go:38-42`, `model.go:12-15` | ✅ 符合 | `createTodoBody` 不含身份字段 |
| REQ-05 | R05「初始 status=0，is_deleted=0，服务端赋值」 | `service.go:49-58` | ✅ 符合 | — |
| REQ-06 | R06「允许同一用户重复创建同名待办」 | `service.go`, `repository.go` | ✅ 符合 | 无唯一性拦截 |
| REQ-07 | W01 `POST /api/todo/create`，出参 `{code,msg,data:{id,itemName,itemDesc,status,gmtCreate}}` | `handler.go:28-58`, `model.go:17-23` | ✅ 符合 | 字段名与 design 第 317-327 行一致 |
| REQ-08 | W02 `GET /api/todo/get?id=`，仅可查询本租户数据，id≤0 返回 TODO_003，逻辑删除视为不存在 | `handler.go:60-81`, `service.go:73-90`, `repository.go:37-45` | ✅ 符合（租户过滤与逻辑删除过滤均已实现） | `repository.go:41` |
| REQ-09 | 「统一时间格式：yyyy-MM-dd HH:mm:ss（东八区，接口层展示时区固定）」 | `service.go:10,48` | ❌ **不符合** | 代码直接 `time.Now().Format(...)`，使用进程本地时区；部署环境为 UTC 时返回时间将比东八区早 8 小时 |
| REQ-10 | 「错误码 `{MODULE}_{SEQ}`；DB 异常返回 TODO_004 并记录错误日志」 | `errors.go`, `service.go:59-62,77-80`, `handler.go:83-92` | ⚠️ 部分符合：错误码正确；但 `service.go` 将底层 err 丢弃并替换为固定文案，日志仅打印固定 msg，丢失根因 | `service.go:61`, `service.go:79`, `handler.go:85-88` |
| REQ-11 | 表结构 `todo_item` 与索引 `pk_todo_item` / `idx_todo_item_tenant_user` / `idx_todo_item_tenant_id` | `migrations/todo_item.sql` | ⚠️ 字段与普通索引一致；主键未显式命名 `pk_todo_item`（`PRIMARY KEY (id)`） | `migrations/todo_item.sql:11` |

## 2. Readability（Step 3 可读性检查）

| 项 | 结论 | 说明 / 定位 |
|----|------|-------------|
| A1 命名 | ✅ | 包内标识符语义清晰（`TodoHandler`/`TodoServiceImpl`/`MemoryTodoRepository`） |
| A2 注释 | ✅ | 导出类型、方法、错误码均有中文注释；`errors.go` 常量为裸常量未用 iota，可接受 |
| A3 函数长度/复杂度 | ✅ | 单函数最长约 40 行，分支清晰 |
| A4 魔法值 | ⚠️ P2 | `handler.go:44` `1<<20` 请求体上限为魔法值，建议抽为常量；`service.go:35,41` 使用常量已良好 |
| A5 重复代码 | ⚠️ P2 | `handler.go:35,46,62,72` 多处直接构造 `Result{...}` 错误响应，与 `writeErr` 存在风格不一致，可统一封装 |
| A6 格式 | ✅ | gofmt 风格正常 |
| A7 日志 | ⚠️ P2 | 成功路径无访问日志/埋点（design 第 156 行要求接口耗时与异常监控） |

## 3. Reliability（Step 4 可靠性检查 G）

| 编号 | 等级 | 结论 | 定位 | 说明 |
|------|------|------|------|------|
| G-01 | P0 | ❌ | `service.go:48` | 创建时间未固定东八区，违反 design 第 254 行；容器/宿主为 UTC 时 `gmtCreate` 偏移 8 小时，并写入 `gmtCreate/gmtModified` 字段，影响所有记录 |
| G-02 | P1 | ⚠️ | `cmd/server/main.go:11-17` | HTTP Server 使用 `http.ListenAndServe`，无 `ReadHeaderTimeout/ReadTimeout/WriteTimeout/IdleTimeout`，存在慢连接资源耗尽风险，亦无法满足 P99≤200ms 的约束治理 |
| G-03 | P1 | ⚠️ | `cmd/server/main.go:11-17` | 无优雅停机（`signal.NotifyContext` + `Server.Shutdown`），进程退出时在途请求被直接终止 |
| G-04 | P1 | ⚠️ | `service.go:59-62,77-80` | 仓储错误被丢弃为固定文案，handler 日志只打印 `BizError.Msg`，违反 design 第 465 行“记录错误日志”，线上无法定位存储异常根因 |
| G-05 | P1 | ⚠️ | `cmd/server/main.go:11`, `repository.go:14-24` | 默认装配为内存仓储：进程重启/多实例部署时数据丢失且各实例数据不一致，与 F01「落库」及 `migrations/todo_item.sql` 不匹配；若 MySQL 不可用应显式降级说明并告警 |
| G-06 | P2 | ⚠️ | `repository.go:15-19` | 内存 map 无界增长，作为默认存储长期运行存在内存泄漏风险 |
| G-07 | P2 | ⚠️ | `service.go:30-70` | `CreateTodo` 未校验 `identity.UserID/TenantID > 0`，服务层被内部调用时可能写入 tenant_id=0 的脏数据（校验仅存在于 HTTP 层） |
| G-08 | P2 | ⚠️ | `service_test.go` | 仅有 service 层单测；无 handler/路由/JSON 解析/Method 校验测试，也无时间格式时区断言，G-01 未被测试发现 |
| G-09 | P2 | ⚠️ | `service.go` | 无 context 超时/取消传播（`repo.Insert` 未处理 `ctx.Err()`，内存实现可接受，替换 MySQL 实现时需传递 ctx 与超时） |
| G-10 | N/A | ✅ | — | 幂等：design 第 472-473 行明确本期不强制幂等、允许同名多条，实现符合 |
| G-11 | N/A | ✅ | `repository.go:27-45` | 并发安全：读写均加互斥锁；`CreateTodo` 返回的 `desc` 指针指向局部副本，无共享可变状态 |

## 4. Security（Step 4 安全检查 S）

| 编号 | 等级 | 结论 | 定位 | 说明 |
|------|------|------|------|------|
| S-01 | ✅ | `identity.go:16-30` | 身份取自受信请求头，缺失/非正整数拒绝；请求体不接收 tenant_id/user_id |
| S-02 | ✅ | `repository.go:41` | 查询强制 `tenant_id` 过滤，跨租户不可见 |
| S-03 | P1 | ⚠️ | `repository.go:41`, `service.go:73-90` | design 第 21 行“按用户/租户隔离数据”，但查询仅校验租户，同租户内任意用户可读取他人待办（越权读）。design 第 395 行仅写 tenant 过滤，二者矛盾，建议确认后补齐 `user_id` 过滤或明确接受 |
| S-04 | ✅ | `handler.go:44` | 使用 `http.MaxBytesReader` 限制请求体 1MB，可防大 body 攻击 |
| S-05 | P2 | ⚠️ | `handler.go:45` | JSON 解码未使用 `DisallowUnknownFields` 且未校验尾部多余内容，虽符合“忽略额外字段”但不做严格校验 |
| S-06 | ✅ | `errors.go`, `handler.go:91` | 未向调用方暴露内部错误细节，无硬编码密钥；依赖仅标准库（`go.mod` 无第三方依赖） |

## 5. Customized / Bug Pattern（Step 4 B/M/I + Step 5 自定义）

- `scan-all-rules.sh`：对 `internal/todo`、`cmd/server` 预扫无命中（脚本按 Java 规则匹配，Go 代码需人工复核）。
- 人工核对典型缺陷模式：未发现 nil 解引用（`ItemDesc` 指针判空完整，`service.go:39,44-46`）；未发现整数溢出（`strconv.ParseInt(...,64)` 有错误判断）；未发现资源泄漏（无手动打开文件/连接）；未发现竞态（锁覆盖完整）。
- Step 5 自定义扩展：`N/A(未启用自定义规则)`。

## 6. Severity Breakdown

| 等级 | 数量 | 明细 |
|------|------|------|
| 🔴 P0 阻塞 | 1 | G-01 创建时间未按东八区（design 第 254 行） |
| 🟡 P1 推荐 | 4 | G-02 HTTP 超时、G-03 优雅停机、G-04 错误日志丢失根因、G-05 内存仓储未落库；S-03 同租户越权读（需确认口径） |
| 🟢 P2 参考 | 9 | G-06/G-07/G-08/G-09、S-05、A4/A5/A7、REQ-11 主键命名 |

## 7. Overall Conclusion

- 功能主路径（W01 创建 / W02 查询、校验规则 R01~R08、错误码、租户隔离）实现完整，结构清晰，单测覆盖 service 主要分支。
- 存在 1 个阻塞项（G-01 时间时区）需修复；P1 项建议在合并前处理，尤其是内存仓储默认装配与 HTTP 超时配置。
- 因环境缺少 Go 工具链，未执行 `go test`/`go vet`，建议在具备 Go 的环境补跑并补充 handler 层测试。

## 8. 修复任务列表

- [ ] **[P0]** `internal/todo/service.go:48`：按 design 第 254 行固定东八区时间（如 `time.LoadLocation("Asia/Shanghai")` + `s.now().In(loc).Format(timeLayout)`，或统一由可注入时钟提供），并补充时区单测。
- [ ] **[P1]** `cmd/server/main.go:11-17`：为 `http.Server` 配置 `ReadHeaderTimeout/ReadTimeout/WriteTimeout/IdleTimeout`。
- [ ] **[P1]** `cmd/server/main.go:11-17`：增加信号监听与 `Server.Shutdown` 优雅停机。
- [ ] **[P1]** `internal/todo/service.go:59-62,77-80`：保留并记录底层 `err`（日志输出 `%v`），对外仍返回固定文案与 TODO_004。
- [ ] **[P1]** `cmd/server/main.go:11`：补齐 MySQL 仓储实现并在有 MySQL 环境时装配；内存实现仅作为明确标注的降级方案。
- [ ] **[P1]** `internal/todo/repository.go:41` / `service.go:73-90`：确认 design 第 21 行与第 395 行的隔离口径；若需用户级隔离则补充 `user_id` 过滤。
- [ ] **[P2]** `internal/todo/service.go:30-70`：服务层补充 `identity.UserID/TenantID > 0` 校验。
- [ ] **[P2]** `internal/todo/handler.go:44`：抽取请求体大小上限常量；统一错误响应构造方式。
- [ ] **[P2]** `internal/todo/service_test.go`：补充 handler 层 HTTP 测试（方法校验、非法 JSON、缺失身份头、时区格式）。
- [ ] **[P2]** `migrations/todo_item.sql:11`：显式命名主键约束 `CONSTRAINT pk_todo_item PRIMARY KEY (id)` 以符合 design 索引命名。
- [ ] **[P2]** `internal/todo/repository.go:15-19`：内存仓储增加容量上限或淘汰策略，或限定仅测试使用；增加接口耗时/异常埋点日志。
