# 编码实现报告：新增待办事项（todo 最小闭环）

> 任务：底座变更——帮助用户记录日常待办事项 ｜ 阶段：coding ｜ 日期：2026/12/01
> 依据：`design.md` v1.0 ｜ 技能：dtazziboot-java-coding-standards v1.1.0

## 1. 模块进度追踪表

| 阶段 | 状态 | 说明 |
| --- | --- | --- |
| READ | ✅ | 已读系分全文与 9 个编码规范 references |
| TEST | ✅ | TDD 先行：TodoServiceImplTest（8 用例）+ TodoItemControllerTest |
| IMPL | ✅ | 脚手架 + common 基础设施 + todo 模块（20 主代码文件） |
| CHECK | ✅（L1）/ ⚠️（L2 降级） | L1 静态 198 项断言全通过；L2 因环境无 JDK/Maven 降级 |
| DOCS | ✅ | 架构文档 + 模块文档 + 本报告 |

## 2. 交付物清单（31 文件）

**工程脚手架（5）**：`pom.xml`（Spring Boot 3.2.5/Java 17/MyBatis 3.0.3）、`.gitignore`、
`src/main/resources/application.yml`、`src/main/resources/mapper/TodoItemMapper.xml`、
`src/main/resources/db/todo_item.sql`。

**应用入口（1）**：`TodoBaseApplication.java`。

**common 基础设施（10）**：`CommonConstants`、`ApiResponse`、`ErrorCode`、`BizException`、
`CommonErrorCodeEnum`、`GlobalExceptionHandler`、`LoginUser`、`UserContextHolder`、
`LoginStateInterceptor`、`WebMvcConfig`。

**todo 模块（9）**：`TodoErrorCodeEnum`、`TodoItemConsts`、`TodoService`、`TodoServiceImpl`、
`TodoCreateRequest`、`TodoCreateResult`、`TodoItemController`、`TodoItemMapper`、`TodoItemDO`。

**单测（2）**：`TodoServiceImplTest`（Service 契约 8 用例）、`TodoItemControllerTest`（W01 MockMvc 契约）。

**文档（3）**：`docs/ARCHITECTURE.md`、`docs/modules/todo/README.md`、本报告。

## 3. 设计规则落实（R01–R06）

| 规则 | 落实位置 |
| --- | --- |
| R01 名称必填（trim 后非空） | `TodoItemController.checkCreateRequest` → TODO_001 |
| R02 长度上限 64/512（trim 后判定） | Controller → TODO_002/003；常量 `TodoItemConsts` |
| R03/R04 归属仅登录态注入 | `UserContextHolder` ← `LoginStateInterceptor`，`TodoServiceImpl` 注入 tenantId/creatorId |
| R05 仅去首尾空白，内部空白保留 | `StringUtils.trimToEmpty`（Service 落库前） |
| R06 同名允许重复创建 | 无唯一约束，单测 times(2) 验证 |

其他硬约束：错误码 `{MODULE}_{SEQ}`（TODO_001~005、999）；出参 `{code,msg,data}` 成功 `code="OK"`；
`gmt_create/gmt_modified` 由 Service `LocalDateTime.now()` 维护；utf8mb4 + InnoDB + `pk_/idx_` 命名；
MyBatis 全量 `#{}` 参数化；日志只记 ID 与 nameLen/descLen 不落全量内容（系分 6.4.3.2）；
应急开关 `todo.create.enabled`（默认 true，关闭返回 TODO_005，系分 7.3）。

## 4. CHECK 结果

### L1 静态检查（已执行，全部通过）

| 检查项 | 方式 | 结果 |
| --- | --- | --- |
| pom.xml / Mapper XML 良构 | python3 xml.etree 解析 | ✅ |
| application.yml 可解析、开关默认 true、mapper-locations | python3 yaml | ✅ |
| Mapper namespace/resultMap type 与 Java FQN 一致、insert 全列、useGeneratedKeys | 脚本断言 | ✅ |
| 22 个 Java 文件：包路径对齐、大括号/圆括号配平、无 tab、行宽 ≤120、类声明、@author/@date | 脚本断言 | ✅（161 项） |
| DDL utf8mb4、pk_/idx_ 命名、无外键/触发器 | 脚本断言 | ✅ |
| 日志脱敏（不落全量内容，仅长度）、异常类型与测试契约交叉核对 | 脚本断言 | ✅ |
| 测试引用符号（构造器/错误码/常量/拦截器）与实现交叉核对 | 脚本断言（33 项，2 项脚本断言笔误已修正复验通过） | ✅ |

### [降级说明] L2 动态检查未执行

原因：当前环境无 `java`/`mvn` 命令、无 `/root/.m2` 本地仓库（已探测确认）。
安装 JDK 17 + Maven 并拉取依赖远超 5 分钟验证预算（并且涉及外部下载），按测试验证降级协议
切换为静态代码审查；编译/测试未运行，不伪造运行结果。

**待人工验证命令**（在有 JDK17+Maven 的环境、仓库根目录执行）：

```bash
mvn compile -DskipTests
mvn test -Dtest=TodoServiceImplTest
mvn test -Dtest=TodoItemControllerTest
```

数据库准备：先执行 `src/main/resources/db/todo_item.sql` 建表；集成启动需注入 `MYSQL_*` 环境变量。

## 5. 设计偏离与补充标注

| 项 | 说明 |
| --- | --- |
| TODO_005 | 系分 7.3 要求应急开关「不报系统错误」，错误码表（5.1.2）未含此码，按 `{MODULE}_{SEQ}` 规则补充 |
| COMMON_400 / COMMON_500 | 框架层参数绑定/兜底错误码，系分未定义模块前缀，按惯例自造，需评审确认 |
| 灰度放量 | 按租户尾号灰度属网关层策略，应用内仅实现总开关（设计 7.2/7.3 归属一致） |
| 依赖锁版本 | Spring Boot 3.2.5、MyBatis 3.0.3、Java 17 为结合底座现状的选型，系分未锁定版本号 |

## 6. 风险与后续建议

1. L2 未运行：编译期问题（如 Lombok 注解处理、jakarta 包路径）需人工 `mvn compile` 确认。
2. 演进项：列表/查询接口落地时，DAO 查询必须强制携带 `tenant_id` 条件（租户隔离）。
3. 网关注入头 `X-Tenant-Id`/`X-User-Id` 的字段名需与 oneapi 网关实际约定对齐。
