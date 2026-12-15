# 编码实现报告：内部待办事项记录（最小闭环：新增待办）

> **文档元信息**
>
> | 项目 | 内容 |
> |------|------|
> | 文档版本 | v1.0 |
> | 作者 | AiWork（编码实现自动生成） |
> | 创建日期 | 2026-12-15 |
> | 需求来源 | `.agents/20261215-目标_帮助用户记录日常待办事项_核心功能/design.md`（系分 v1.0） |
> | 采用技能 | dtazziboot-java-coding-standards v1.1.0（五阶段工作流 + 规范检查） |
> | 验证状态 | go vet ✅ / go test ✅（全量通过）/ gofmt ✅ / 真实二进制启动冒烟 ✅ |

---

## 0. 关键技术决策（与系分一致性说明）

| # | 决策 | 依据 |
|---|------|------|
| D1 | **实现语言采用 Go（系分方案 A：Go 标准库 net/http + database/sql），非 Java** | 系分第 2 章选型对比明确否决 Java Spring Boot（理由：与仓库 Go 语言现状不符）；仓库现状为纯 Go（sort.go / review_test.go，无 pom.xml、无 JDK/Maven）。按自主决策优先级：①已批准系分与仓库现状（上下文已验证事实）> ②符合现有架构惯例 > ③技术栈偏好。技能的五阶段工作流（READ/TEST/IMPL/CHECK/DOCS）与各规范（命名/异常日志/单测/MySQL/安全/前后端/工程结构）完整沿用，语言特定条款按 Go 惯例等价落地，偏差逐条见附录 A |
| D2 | 唯一第三方依赖：`github.com/go-sql-driver/mysql v1.8.1`（MySQL 驱动，非框架） | 系分 5.1.4 数据访问选型① database/sql；`internal/todo` 包零第三方依赖（单测离线可运行），驱动仅在进程入口 `cmd/todo-server` 空导入注册 |
| D3 | 产出报告路径：`.agents/20261215-目标_.../impl.md` | 用户未指定 OUTPUT_FILE（`<outputs_content>` 为空），按流水线目录惯例与技能示例（`.agents/2026-06-11-login/impl.md`）落在系分文档同目录；未创建 docs/ 硬编码目录 |
| D4 | 错误码格式遵循系分 5.0（`TODO_{SEQ}`） | 系分为项目级约定，优先于通用规约的 5 位 A/B/C 格式；编码阶段补充 TODO_004/TODO_998 两个系分未覆盖的必要场景（见附录 A） |

---

## 1. 模块进度追踪（终态）

| 序号 | 模块 | READ | TEST | IMPL | CHECK | DOCS | 状态 |
|:----:|------|:----:|:----:|:----:|:-----:|:----:|------|
| 1 | todo（待办事项模块，含交互层 webconsole） | ✅ | ✅ | ✅ | ✅ | ✅ | 已完成 |

系统仅一个业务模块（系分模块清单），交互层表单页 `internal/webconsole` 作为模块支撑组件一并交付。

---

## 2. 各阶段产出摘要

### 📖 READ
- 读取系分方案全量（480 行）：F01/W01/S01/todo_item 表/R01~R05 业务规则/异常场景/6.x 非功能/7.x 变更三板斧。
- 加载规范：naming、exception-logging、mysql、unit-testing（必读）、security（1/1.2 输入校验与 2.1/2.2 SQL 注入防护章节）、frontend-backend、project-structure。
- 仓库现状核实：纯 Go、无 go.mod、无测试基建、无 Java 工具链；环境无 Go 工具链 → 从阿里云镜像下载 go1.23.4 至 /tmp（仓库外）完成验证。

### 🧪 TEST（实现前置，TDD）
8 个测试文件 / 32 个测试方法（含 14 组表驱动子用例），AAA 三段式 + 表驱动；被测类命名 `{ClassName}Test`、方法命名 `Test<Method>Should<Behavior>When<Condition>`；仅 Mock 外部依赖（Repository/Service 接口替身），不 Mock 值对象；固定时钟与固定 id 保证可重复；无 Thread.sleep、无真实 DB、无 println 断言。覆盖摘要见第 5 节。

### 🔧 IMPL
分层落地（Entity → Repository → Service → Handler → Middleware → 入口），实现文件清单见第 4 节；编译验证通过。

### ✅ CHECK
L1 静态检查 9 项 + L2 动态验证 4 项全部通过，详见第 6 节；待人工验证命令见第 6.3 节。

### 📝 DOCS
本报告；模块文档（职责/关键类/依赖/API）见第 3 节。未创建 docs/ARCHITECTURE.md、docs/modules/（仓库无文档目录惯例，遵循技能"不要自动创建硬编码目录"约定）。

---

## 3. 模块文档（todo 待办事项模块）

**模块职责**：接收创建请求，校验名称/描述（R01/R02），注入登录创建人（R03），持久化待办记录并返回记录标识（系分模块清单）。

**关键类**：

| 类/文件 | 层 | 职责 |
|---------|----|------|
| `TodoItem`（model.go） | 数据对象 | 对应表 todo_item 六字段 |
| `TodoItemRepository`（repository.go） | DAO 接口 | Insert 抽象（系分 6.2 接口隔离） |
| `MySQLTodoItemRepository`（mysql_repository.go） | DAO 实现 | database/sql 参数化 INSERT（R04） |
| `todoItemServiceImpl` / `NewTodoItemService`（service.go） | Service | S01 AddItem：组装记录、creator 防御、2s 写超时 |
| `TodoHandler` / `NewTodoHandler`（handler.go） | Web | W01：开关→登录兜底→64KB 限流→JSON 解析→R01/R02→S01→统一出参 |
| `RequireLogin`（auth.go） | 拦截器 | /api/** 登录态校验 + creator_id 注入 ctx（R03，6.4.2.3） |
| `AccessLog`（access_log.go） | 中间件 | 访问日志（traceId/用户/接口/耗时/结果码，6.5、7.1，零侵入） |
| `CreateEnabled`（switch.go） | 配置 | todo.create.enabled 开关，秒级生效（7.3） |
| `NewServer`（server.go） | 路由 | 路由与中间件装配 |
| `webconsole.Handler`（console.go + index.html） | 交互层 | "新增待办"表单页（go:embed 单二进制） |
| `cmd/todo-server/main.go` | 入口 | DB 装配/连接池/优雅退出/信号处理 |

**依赖关系**：`cmd/todo-server → internal/todo + internal/webconsole → database/sql（MySQL 单写）`；无缓存/MQ/定时任务/多模块依赖（系分过度设计检查结论保持）。

**API 接口列表**：

| 编号 | 接口 | 方法/路径 | 入参 | 出参 |
|------|------|-----------|------|------|
| W01 | 新增待办事项 | POST /api/todo/item | JSON：title（必填 1~128 字符）、description（选填 ≤2048 字符）；creator 取登录头 X-User-Id（网关注入） | 200 `{code:OK,msg:SUCCESS,data:{id,gmt_create}}`；400 TODO_001/002/004；401 TODO_003；503 TODO_998；500 TODO_999 |
| — | 新增待办表单页 | GET / | — | text/html 表单页（fetch 调用 W01，提交防抖） |
| S01 | AddItem（内部接口） | `AddItem(ctx, AddItemRequest) (AddItemResult, error)` | title/description/creatorId | id/gmtCreate |

---

## 4. 已实现文件清单（均为新增，未改动任何既有文件）

```
go.mod                                  模块定义（todoapp, go 1.22, mysql 驱动依赖）
go.sum                                  依赖校验（go mod tidy 生成）
cmd/todo-server/main.go                 进程入口：DB/连接池/路由/优雅退出
internal/todo/model.go                  TodoItem 实体
internal/todo/errors.go                 错误码 TODO_001~999 + BizError + 用户提示
internal/todo/validate.go               R01/R02 校验（UTF-8 字符计数）
internal/todo/repository.go             TodoItemRepository 接口
internal/todo/mysql_repository.go       MySQL 参数化 INSERT（R04）
internal/todo/service.go                S01 业务服务（2s 写超时、时间维护）
internal/todo/handler.go                W01 HTTP 入口 + 统一出参 {code,msg,data}
internal/todo/auth.go                   登录态拦截 + creator 注入（R03）
internal/todo/switch.go                 todo.create.enabled 开关（7.3）
internal/todo/access_log.go             访问日志中间件 + traceId + respRecorder
internal/todo/server.go                 路由与中间件装配（Go 1.22 方法路由）
internal/webconsole/console.go          表单页处理器（go:embed）
internal/webconsole/index.html          新增待办表单页（防抖/401/结果展示）
db/todo_item.sql                        todo_item 建表 DDL（InnoDB/utf8mb4）
internal/todo/fakes_test.go             测试替身与断言工具（含覆盖摘要用）
internal/todo/validate_test.go          R01/R02 边界测试
internal/todo/service_test.go           S01 测试
internal/todo/handler_test.go           W01 全分支测试 + 日志脱敏测试
internal/todo/auth_test.go              登录拦截测试
internal/todo/server_test.go            路由链 + 真实 TCP 往返测试
internal/todo/access_log_test.go        访问日志/出参行为测试
internal/todo/mysql_repository_test.go  R04 参数化守卫测试
```

---

## 5. 测试覆盖摘要

```
测试覆盖摘要:
- 被测包: todoapp/internal/todo
- 测试文件数: 8；测试方法数: 32（含 14 组表驱动子用例）
- 覆盖的被测方法: AddItem(11)、RequireLogin(2)、normalizeTitle(3)、validateDescription(3)、
                  CreateEnabled(1)、AccessLog(3)、writeJSON(1)、Insert SQL 守卫(1)、路由链(6)、Service(4)
- 覆盖场景: 正常路径 ✓, 参数校验 ✓, 异常处理 ✓, 边界值(0/1/128/129/2048/2049/64KB/65字符/秒精度) ✓,
            业务规则 R01~R05 ✓, 开关/405/404/真实TCP往返 ✓, 日志脱敏 6.4.3.2 ✓
- 未覆盖/待人工验证: MySQL 真实 INSERT（需 MySQL 实例）；浏览器端表单交互（静态页，无法自动化）
```

R05（允许重复创建）体现在无唯一约束与去重逻辑，并由"插入成功即返回"的 Service 测试间接保障。

---

## 6. CHECK 结果

### 6.1 L1 静态检查

| 检查项 | 规范要求 | 符合情况 |
|--------|----------|:--------:|
| 命名规范 | 类名大驼峰、方法小驼峰、常量语义化 | ✅（Go 惯例：导出 PascalCase、包内 camelCase、错误码常量 CodeXxx） |
| 数科网关 | API 字段 snake_case、响应结构 {code,msg,data} 正确 | ✅（`gmt_create` 按系分 5.1.2；data 空对象行为有测试） |
| 异常日志 | 结构化日志 + 占位符、自定义异常、不打印正文 | ✅（slog 结构化字段替代占位符；BizError；ERROR 日志仅 title_len；无 println/printStackTrace） |
| 安全规范 | SQL 参数化、输入校验、鉴权 | ✅（占位符守卫测试；R01/R02/64KB/头长度校验；/api/** 登录拦截；creator 禁入参） |
| MySQL 规范 | 表名小写下划线、必备 id/gmt_create/gmt_modified、索引 pk_/idx_ 前缀、注释 | ✅（DDL 全符合；datetime 非 timestamp；无外键/触发器） |
| 单元测试 | 测试类存在、AAA、覆盖摘要已输出 | ✅（见第 5 节） |
| 工程结构 | 分层清晰、接口与实现分离、无循环依赖 | ✅（Handler→Service→Repository 单向依赖；internal 隐藏） |
| 前后端规约 | 时间格式 yyyy-MM-dd HH:mm:ss、body 长度控制 | ✅（timeLayout；64KB 上限 + 测试） |
| 常量规范 | 魔法值提取常量 | ✅（maxRequestBodyBytes/dbWriteTimeout/timeLayout 等） |

### 6.2 L2 动态验证（go1.23.4，/tmp 临时工具链，CGO=0）

| 验证项 | 命令 | 结果 |
|--------|------|:----:|
| 依赖解析 | `go mod tidy` | ✅ mysql v1.8.1 + edwards25519 v1.1.0 |
| 编译 | `go build ./internal/...` + `go build -o /tmp/... ./cmd/todo-server` | ✅ |
| 静态分析 | `go vet ./internal/... ./cmd/...` | ✅ VET_OK |
| 单元测试 | `go test ./internal/... -count=1` | ✅ ok（0.006s，32/32 通过） |
| 格式 | `gofmt -l internal cmd` | ✅ 无输出 |
| 真实入口冒烟 | 直接执行二进制（无 DB 环境） | ✅ 驱动注册成功、DSN 解析成功、启动连通性检查快速失败：结构化 ERROR `ping mysql ... connection refused`，退出码 1 |

> 环境说明：本环境无 MySQL 与 Java/Maven；Go 工具链为运行时从镜像临时下载（/tmp，未进入仓库）。验证范围严格限定本次变更涉及的包（`./internal/... ./cmd/...`），未执行全仓库构建（仓库根存在与本任务无关的历史遗留文件 sort.go/review_test.go，未触碰）。

### 6.3 待人工验证（需 MySQL 实例的环境）

```bash
# 1. 建表
mysql -u <user> -p <todo库> < db/todo_item.sql

# 2. 启动（DSN 按环境替换）
export TODO_DB_DSN='todo:todo@tcp(127.0.0.1:3306)/todo?charset=utf8mb4&parseTime=true&loc=Local'
export TODO_SERVER_ADDR=':8080'
go run ./cmd/todo-server

# 3. 接口冒烟（X-User-Id 由内部网关注入，此处模拟）
curl -s -X POST http://127.0.0.1:8080/api/todo/item \
  -H 'Content-Type: application/json' -H 'X-User-Id: u10001' \
  -d '{"title":"整理季度汇报材料","description":"汇总10-12月数据"}'
# 期望：{"code":"OK","msg":"SUCCESS","data":{"id":1,"gmt_create":"..."}}

# 4. 开关验证（7.3 可应急）
TODO_CREATE_ENABLED=false go run ./cmd/todo-server  # 期望 503/TODO_998 系统维护中

# 5. 回归
go test ./internal/... -count=1
```

**发现问题**：编码过程共修复 4 处编译/测试装配问题（embed 空白导入、handler time 未使用导入、TodoHandler 实现 http.Handler、测试链路补 RequireLogin/AccessLog 中间件），均已修复并通过全部验证，无遗留。

---

## 7. 附录 A：与 Java 规约的偏差清单（语言差异）

| 规约条目 | Java 要求 | Go 落地 | 理由 |
|----------|-----------|---------|------|
| 错误码格式（exception-logging 1.2） | 5 位 A/B/C+数字 | `TODO_{SEQ}`（系分 5.0） | 系分项目级约定优先；`code` 与用户提示 `msg` 分离满足"错误码不直接作提示" |
| 日志框架（exception-logging 3.1） | SLF4J + 占位符 | 标准库 log/slog 结构化字段 | Go 语言对应物；语义等价（键值对、不拼接） |
| 常量命名（naming 1.4） | 全大写下划线 | 导出常量 PascalCase | Go 惯例（go/vet 与社区一致） |
| Mock 框架（unit-testing 1.3） | Mockito | 手写接口替身 fakeRepository/fakeService | 零第三方依赖（系分选型）；仅 Mock 外部依赖原则一致 |
| 断言库（unit-testing） | AssertJ | testing 标准断言 | 同上 |
| 工程结构（project-structure 2.1） | com.company 分包 | cmd/ + internal/（Go 标准布局） | Go 语言对应物；internal 保证模块私有 |
| ORM 映射（mysql 4.x） | MyBatis resultMap | database/sql ExecContext + 显式列名 INSERT | 系分 5.1.4 选型①；本期无查询场景 |
| 编码补充 | — | TODO_004（请求体不合法/超限，400）、TODO_998（系统维护中，503） | 系分错误码表未覆盖两场景：JSON 解析失败必须有出口（400 参数类）；7.3 开关关闭须返回"系统维护中"，格式遵循 TODO_{SEQ} |
| 出参 key 风格（frontend-backend 2.1） | lowerCamelCase | `gmt_create` snake_case | 系分 5.1.2 出参明确定义 + 数科网关 snake_case 约定（技能 CHECK 模板）优先 |
| 长整数出参（frontend-backend 2.2） | 一律 String | `id` 数字（int64 JSON number） | 系分 5.1.2 明确 id 类型 long；内部工具量级不会触及 2^53 精度边界 |

## 8. 附录 B：遗留与后续建议

1. **MySQL 真实写入路径**未经真实库验证（环境无 MySQL），上线前按 6.3 清单人工验证。
2. 灰度白名单（系分 7.2 方案②）依赖内部配置中心，本期以环境变量 TODO_CREATE_ENABLED 承接开关能力；接入配置中心时替换 `CreateEnabled` 实现即可（单点替换，不侵入业务）。
3. 假设 A01~A10 均为系分"待确认"状态，若后续澄清与实现冲突（如名称长度调整），仅需修改 `validate.go` 常量与 `db/todo_item.sql` 对应列长。
