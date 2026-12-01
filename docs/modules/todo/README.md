# 模块文档：待办事项（todo）

> 版本：v1.0 ｜ 日期：2026/12/01 ｜ 依据系分：`.agents/20261201-底座变更_目标_帮助用户记录日常待办事项/design.md`

## 1. 模块定位

帮助内部用户记录日常待办事项。本期最小闭环：**新增待办事项（仅创建）**。
归属（租户/创建人）由服务端登录态注入，前端不传。

## 2. 对外接口

### W01 创建待办事项：`POST /api/todo/items`

入参（JSON body）：

| 字段 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| name | String | 是 | 事项名称，trim 后 1~64 字符 |
| description | String | 否 | 事项描述，trim 后 ≤512 字符，空存 `''` |

出参（统一结构，HTTP 200）：`{code, msg, data}`，成功 `code="OK"`，`data.id` 为新建记录 ID。

错误码：TODO_001 名称不能为空 ｜ TODO_002 名称超长 ｜ TODO_003 描述超长 ｜
TODO_004 登录态缺失 ｜ TODO_005 功能未开放（应急开关关闭）｜ TODO_999 系统内部错误。
请求体非 JSON / 缺 body → HTTP 400 + `COMMON_400`。

示例：

```bash
curl -X POST http://localhost:8080/api/todo/items \
  -H 'Content-Type: application/json' \
  -H 'X-Tenant-Id: 8001' -H 'X-User-Id: 10001' \
  -d '{"name":"整理周会纪要","description":"周五 18:00 前完成"}'
# => {"code":"OK","msg":"SUCCESS","data":{"id":1}}
```

## 3. 代码结构

```
todo
├── api/controller/TodoItemController.java   W01 入口 + R01/R02 参数校验
├── service/TodoService.java                 接口：createTodo(TodoCreateRequest)
├── service/impl/TodoServiceImpl.java        开关→登录态→trim→insert（gmt 代码维护）
├── service/dto/TodoCreateRequest.java       入参（name/description）
├── service/dto/TodoCreateResult.java        出参（id）
├── dao/mapper/TodoItemMapper.java           insert（useGeneratedKeys 回填 id）
├── dao/entity/TodoItemDO.java               表 todo_item 实体
└── constant/TodoErrorCodeEnum.java / TodoItemConsts.java
```

## 4. 数据模型

表 `todo_item`（DDL：`src/main/resources/db/todo_item.sql`，InnoDB/utf8mb4）：

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| id | BIGINT 自增 PK | `pk_todo_item` |
| tenant_id | BIGINT NOT NULL | 租户 ID（登录态注入） |
| creator_id | BIGINT NOT NULL | 创建人 ID（登录态注入），`idx_todo_item_creator(creator_id, gmt_create)` |
| name | VARCHAR(64) NOT NULL | trim 后 1~64 |
| description | VARCHAR(512) NOT NULL DEFAULT '' | 选填，空存 `''` |
| gmt_create / gmt_modified | DATETIME | 服务端代码维护 |

规则：R01 名称必填 trim 校验；R02 长度上限；R03 归属服务端注入；R04 仅登录用户可创建（TODO_004）；
R05 仅去除首尾空白，内部空白保留；R06 同名允许重复创建（业务允许，不做唯一约束）。

## 5. 配置

| 配置项 | 默认值 | 说明 |
| --- | --- | --- |
| `todo.create.enabled` | true | 创建功能应急开关；关闭时 W01 返回 TODO_005 |
| `MYSQL_*` | 本地默认 | 数据源连接信息，部署层注入 |

## 6. 测试

- 单测：`TodoServiceImplTest`（8 用例）、`TodoItemControllerTest`（W01 契约）。
- 待人工验证命令（本环境无 JDK/Maven，未能执行）：

```bash
mvn test -Dtest=TodoServiceImplTest
mvn test -Dtest=TodoItemControllerTest
```
