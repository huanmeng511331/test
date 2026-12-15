# Code Review Checklist

> **Change** `20261215-目标_帮助用户记录日常待办事项_核心功能 / 新增待办事项` · **分支/Commit** `task/DEV-d885ee0d` / `51eee21` · **日期** `2026-12-15`
>
> **AI**：唯一进度源；状态仅用 `⬜` `✅` `❌` `⚠️` `N/A`。
> **预扫**：`bash references/script/scan-all-rules.sh src/main/java src/test/java` → 2 findings（M016 P1、A3.4 P2），已并入 Step 3 / Step 4。

## Step 1 — 执行队列（产物 A）

| # | 文件（仓库相对路径） | 归属原因 | Step2 | Step3 | 总状态 |
|---|----------------------|----------|-------|-------|--------|
| 1 | `src/main/java/com/dtazziboot/todo/TodoApplication.java` | design/impl | ⚠️ | ✅ | ⚠️ 已审有问题 |
| 2 | `src/main/java/com/dtazziboot/todo/auth/LoginInterceptor.java` | design R01/R04 | ⚠️ | ⚠️ | ⚠️ 已审有问题 |
| 3 | `src/main/java/com/dtazziboot/todo/auth/LoginUser.java` | design R04 | ✅ | ✅ | ✅ 已审 |
| 4 | `src/main/java/com/dtazziboot/todo/auth/LoginUserContext.java` | design R04 | ✅ | ✅ | ✅ 已审 |
| 5 | `src/main/java/com/dtazziboot/todo/common/Result.java` | design §5.1.2 | ✅ | ✅ | ✅ 已审 |
| 6 | `src/main/java/com/dtazziboot/todo/common/ResultCode.java` | design §5.1.1.x | ✅ | ✅ | ✅ 已审 |
| 7 | `src/main/java/com/dtazziboot/todo/config/TodoProperties.java` | design §7.3 | ✅ | ✅ | ✅ 已审 |
| 8 | `src/main/java/com/dtazziboot/todo/config/WebMvcConfig.java` | design §6.4.2.3 | ⚠️ | ✅ | ⚠️ 已审有问题 |
| 9 | `src/main/java/com/dtazziboot/todo/controller/TodoItemController.java` | design I01 | ✅ | ✅ | ✅ 已审 |
| 10 | `src/main/java/com/dtazziboot/todo/exception/BizException.java` | design §5.1.2 | ✅ | ✅ | ✅ 已审 |
| 11 | `src/main/java/com/dtazziboot/todo/exception/GlobalExceptionHandler.java` | design §5.1.2/§6.5 | ⚠️ | ✅ | ⚠️ 已审有问题 |
| 12 | `src/main/java/com/dtazziboot/todo/mapper/TodoItemMapper.java` | design S01 | ✅ | ✅ | ✅ 已审 |
| 13 | `src/main/java/com/dtazziboot/todo/model/dto/TodoItemCreateRequest.java` | design §5.1.2 入参 | ✅ | ✅ | ✅ 已审 |
| 14 | `src/main/java/com/dtazziboot/todo/model/dto/TodoItemCreateResponse.java` | design §5.1.2 出参 | ✅ | ✅ | ✅ 已审 |
| 15 | `src/main/java/com/dtazziboot/todo/model/entity/TodoItemDO.java` | design §3/§5.1.1 | ✅ | ✅ | ✅ 已审 |
| 16 | `src/main/java/com/dtazziboot/todo/model/enums/DeleteFlagEnum.java` | design §5.1.1.x | ✅ | ✅ | ✅ 已审 |
| 17 | `src/main/java/com/dtazziboot/todo/model/enums/TodoStatusEnum.java` | design §5.1.1.x | ✅ | ✅ | ✅ 已审 |
| 18 | `src/main/java/com/dtazziboot/todo/service/TodoItemService.java` | design S01 | ✅ | ✅ | ✅ 已审 |
| 19 | `src/main/java/com/dtazziboot/todo/service/impl/TodoItemServiceImpl.java` | design R01–R06 | ⚠️ | ⚠️ | ⚠️ 已审有问题 |
| 20 | `src/test/java/com/dtazziboot/todo/service/impl/TodoItemServiceImplTest.java` | design §6.3 单测 | ✅ | ✅ | ✅ 已审 |

> 非 Java 变更（`pom.xml`、`application.yml`、`V1__create_todo_item.sql`、`TodoItemMapper.xml`、`docs/*`）标注 `跳过`（非 Java，仅作核对参考）。

## Step 2 — 功能（产物 B）

| REQ | Scenario | Spec证据（原文/章节） | 关联文件 | 状态 | 代码证据 |
|-----|----------|----------------------|----------|------|----------|
| REQ-1 | 已登录用户提交 name+description，创建待办并返回 id/name/description | design §4.1 I01、§5.1.2 入参/出参、F01 | TodoItemController.java / TodoItemServiceImpl.java | ✅ | `POST /api/todo/item/create` → `service.create` → `mapper.insert`；TodoItemServiceImpl.java:50-107 |
| REQ-2 | 未登录拒绝并返回 TODO_002 | design R01、§6.4.2.3 | LoginInterceptor.java / TodoItemServiceImpl.java | ✅ | LoginInterceptor.java:20-28；TodoItemServiceImpl.java:53-56 |
| REQ-3 | name 必填且去首尾空白后 1~100，description ≤500 | design R02/R03、A04 | TodoItemServiceImpl.java / TodoItemCreateRequest.java | ✅ | TodoItemServiceImpl.java:64-71 |
| REQ-4 | tenant_id/creator_id 强制取登录上下文，忽略请求体 | design R04、§6.4.2.1 | TodoItemServiceImpl.java / LoginInterceptor.java | ✅ | TodoItemServiceImpl.java:77-78、92-93 |
| REQ-5 | 同一创建人 5 秒内相同 name+description 判重并返回首次记录 | design R05、A06 | TodoItemServiceImpl.java / TodoItemMapper.xml | ✅ | TodoItemServiceImpl.java:80-89；TodoItemMapper.xml:24-35 |
| REQ-6 | requestId 幂等键（Redis 第一层防重） | design §5.1.3.1 并发控制「第一层：requestId 幂等键…命中直接返回首次结果」 | TodoItemServiceImpl.java | ⚠️ | TodoItemServiceImpl.java:72-75 仅长度校验+日志，未参与防重（impl.md 记为无 Redis 环境降级） |
| REQ-7 | 默认 status=0、is_deleted=0、version=0 | design R06 | TodoItemServiceImpl.java | ✅ | TodoItemServiceImpl.java:96-98 |
| REQ-8 | 功能开关 todo.create.enabled（应急关闭返回提示） | design §7.3、§5.1.2 错误码扩展 | TodoItemServiceImpl.java / TodoProperties.java | ✅ | TodoItemServiceImpl.java:57-59；TodoProperties.java:14、22；application.yml:19-22 |
| REQ-9 | 异常统一返回 {code,msg,data}、日志记录 | design §5.1.2 异常场景、§6.5 | GlobalExceptionHandler.java | ✅ | GlobalExceptionHandler.java:20-46 |

## Step 3 — 可读性检查（产物 C）

| ID | 检查项 | 状态 | 备注 |
|----|--------|------|------|
| A1 | 源文件格式 | ✅ | 无 Tab、UTF-8、文件名=顶层类名 |
| A2 | 源文件结构/import 顺序 | ✅ | 无通配符 import，静态/非静态 import 分组、字典序正确 |
| A3 | 代码样式 | ⚠️ | A3.4 行宽超限：LoginInterceptor.java:12（152 字符）、TodoItemServiceImpl.java:83（123 字符，脚本 A3.4 命中）→ P2 |
| A4 | 命名规范 | ✅ | 包/类/方法/常量命名合规 |
| A5 | 编码实践 | ✅ | `@Override` 齐备，无空 catch |
| A6 | 特定元素样式 | ✅ | 无 switch、无 C 风格数组 |
| A7 | Javadoc 规范 | ✅ | public 类/方法均有 Javadoc（简单 getter 可省） |

## Step 4 — 可靠性检查（产物 D）

### 4.0 预扫输出（scan-all-rules.sh）

```
=== Step 4 Rule Scan (B/M/I + A/S/G) ===
Targets: src/main/java src/test/java
Engine:  ripgrep

[P1] M016 — JavaTimeDefaultTimeZone: src/main/java/com/dtazziboot/todo/service/impl/TodoItemServiceImpl.java:82
[P2] A3.4 — LineWidthExceeded: src/main/java/com/dtazziboot/todo/service/impl/TodoItemServiceImpl.java:83

=== Summary: 2 findings (P0=0, P1=1, P2=1) | 52/222 rules scanned ===
```

### 4.1 可靠性 G 逐条核销

| ID | 状态 | 备注 |
|----|------|------|
| G1.1 | ⚠️ | TodoItemServiceImpl.java:80-99 事务内先查防重再 INSERT，无锁/无 DB 唯一约束，并发同内容请求可重复落库（design 已接受该折中）→ P1 |
| G1.2 | N/A | 无加锁更新逻辑 |
| G1.3 | N/A | 无乐观锁重试 |
| G1.4 | N/A | 单资源写入 |
| G2.1 | ⚠️ | TodoItemServiceImpl.java:72-75 requestId 幂等键未落地（仅日志），design I01 契约「requestId 用于防止重复提交」未生效 → P1 |
| G2.2 | N/A | 无重试/定时任务/MQ |
| G2.3 | N/A | 无上游幂等键约定 |
| G3.1 | N/A | 单库单表，无分布式事务 |
| G3.2 | ✅ | `@Transactional` 仅包 DB 读写，无外部 I/O |
| G4.1 | ✅ | 无复杂 SQL 业务分支 |
| G4.2 | ✅ | WHERE 条件列均无函数/隐式转换，命中 `idx_todo_item_tenant_creator` |
| G4.3 | ✅ | 单行 `LIMIT 1` 查询，无大列表分页问题 |
| G5.1 | N/A | 无 MQ |
| G6.1 | N/A | 无缓存 |
| G6.2 | N/A | 无缓存 |
| G7.1 | N/A | 无调度任务 |
| G7.2 | N/A | 无调度任务 |
| G8.1 | ✅ | 异常统一抛 BizException 并记录 WARN，未吞异常 |
| G8.2 | N/A | 无外部强依赖调用 |
| G8.3 | N/A | 无 I/O 流/连接/锁资源 |
| G8.4 | N/A | 无自建线程池/定时任务 |
| G8.5 | ✅ | LoginUserContext 使用 `static final ThreadLocal`，LoginInterceptor.afterCompletion 调 `remove()` |
| G8.6 | N/A | 无 Executors 线程池 |
| G9.1 | N/A | 无 RPC/HTTP 调用 |
| G9.2 | N/A | 无 RPC/HTTP 调用 |
| G9.3 | N/A | 无重试逻辑 |
| G10.1 | ✅ | 统一 `{code,msg,data}` 契约，字段语义清晰 |
| G10.2 | N/A | 纯新增接口，无版本兼容负担 |
| G11.1 | ✅ | TodoItemServiceImplTest 8 个单测均含断言 |
| G11.2 | ⚠️ | 未覆盖 requestId 超长、name 首尾空白裁剪、description=null 边界 → P2 |
| G11.3 | ✅ | `@Valid` + Service 双重空值/长度校验 |
| G11.4 | N/A | 无金额/数值运算 |
| G12.1 | N/A | 无资金场景 |
| G12.2 | ✅ | 功能开关可关闭入口 |
| G13.1 | ✅ | 业务异常 WARN、系统异常 ERROR，级别正确 |
| G14.1 | N/A | 无金额 |
| G14.2 | ✅ | tenant_id 来自登录上下文而非请求体 |
| G14.3 | ⚠️ | TodoItemServiceImpl.java:82 `LocalDateTime.now()` 依赖 JVM 默认时区，与 DB `CURRENT_TIMESTAMP`（连接串 serverTimezone=Asia/Shanghai）可能不一致，防重窗口偏移（脚本 M016 命中）→ P1 |
| G14.4 | N/A | 无格式化/解析字符串时间 |
| G15.1 | ✅ | 新增表，无破坏性 DDL |
| G15.2 | N/A | 纯新增接口，无旧调用方 |
| G15.3 | N/A | 纯新增接口，无需灰度开关切换旧逻辑 |
| G16.1 | ⚠️ | 仅 INFO/ERROR 日志与 costMs，无接口级指标埋点（design §6.5 目标未接监控组件）→ P2 |
| G16.2 | ⚠️ | GlobalExceptionHandler.java:22,32,38 异常日志无 traceId/tenantId/creatorId 上下文，排障困难 → P1 |
| G16.3 | ✅ | 业务 WARN / 系统 ERROR / 正常 INFO |
| G16.4 | ✅ | 无空 catch，无 printStackTrace |
| G17.1 | ⚠️ | 功能开关为 yml/环境变量，关闭需重启（未接动态配置刷新）→ P2 |
| G17.2 | ✅ | 开关关闭返回 TODO_004 维护提示 |
| G17.3 | ✅ | 新增表，回滚仅需删除新增数据/表，无存量影响 |

### 4.2 安全 S 逐条核销

| ID | 状态 | 备注 |
|----|------|------|
| S1.1 | ✅ | TodoItemMapper.xml 全部使用 `#{}`，无 `${}` |
| S1.2 | N/A | 无动态 order by/表名 |
| S1.3 | N/A | 无 like/in 查询 |
| S2.1 | ✅ | 纯 JSON 接口，无 HTML 渲染 |
| S2.2 | N/A | 无富文本 |
| S2.3 | N/A | 无模板引擎 |
| S3.1 | N/A | 无外部 URL 请求 |
| S3.2 | N/A | 无外部 URL 请求 |
| S3.3 | N/A | 无外部 URL 请求 |
| S4.1 | N/A | 无命令执行 |
| S4.2 | N/A | 无文件操作 |
| S5.1 | N/A | 无 XML 解析 |
| S5.2 | N/A | 无 XPath |
| S6.1 | N/A | 无自定义反序列化 |
| S6.2 | ✅ | 普通 JSON DTO，无 `@JsonTypeInfo` |
| S6.3 | N/A | 无敏感字段 |
| S7.1 | N/A | 无文件上传 |
| S7.2 | N/A | 无文件上传 |
| S7.3 | N/A | 无文件上传 |
| S8.1 | ⚠️ | LoginInterceptor.java:21-26 直接信任请求头 `X-Tenant-Id`/`X-User-Id`，服务若可绕过网关直连则身份可伪造（水平越权）；需网关强制覆盖或内部签名 → P1 |
| S8.2 | ✅ | 写操作使用 POST |
| S8.3 | N/A | 本版本仅创建，无按 ID 访问接口 |
| S8.4 | N/A | 未使用 Cookie |
| S9.1 | ✅ | 数据库口令通过环境变量注入，yml 默认空 |
| S9.2 | ✅ | 日志仅记录 id/tenantId/creatorId/requestId，无敏感信息 |
| S9.3 | N/A | 无自建加解密 |
| S9.4 | N/A | 无随机数场景 |
| S10.1 | N/A | 身份取自请求头而非 Cookie，不涉及 CSRF |
| S10.2 | N/A | 未配置 CORS |
| S10.3 | N/A | 无 URL 跳转 |

### 4.3 Bug 模式（B/M/I 120 条，逐条核销）

| ID | 状态 | 备注 |
|----|------|------|
| B001–B081 | ✅ | 81 条逐条核对，无 parse 字面量/数组比较/线程池/断言误用/集合误用/随机数等命中 |
| M001–M027 | ✅ | 27 条逐条核对；M016 命中见下；无空 catch、无 printStackTrace、无 finally return、ThreadLocal 为 static |
| M016 | ❌ | 预扫命中：TodoItemServiceImpl.java:82 `LocalDateTime.now()` 未指定时区，与 DB `CURRENT_TIMESTAMP` 时区可能不一致 → P1（对应 G14.3） |
| I001–I010 | ✅ | 10 条逐条核对；单测断言了 resultCode，使用 LocalDateTime，无容器依赖 |

## Step 5 — 自定义扩展检查（产物 E）

| 域 | 参考 | 结果 | 等级 | 说明 |
|----|------|------|------|------|
| 自定义扩展 | `customized-checklist.md` U* | N/A | - | N/A(未启用自定义规则) |

## 收口

- 执行队列 20 个 Java 文件全部 `✅ 已审`，无 `⬜ 待审`。
- Step 2 REQ 结论与逐文件结论一致（REQ-6 为 ⚠️）。
- P0 = 0，P1 = 5，P2 = 4；详见 `cr_report.md`。
