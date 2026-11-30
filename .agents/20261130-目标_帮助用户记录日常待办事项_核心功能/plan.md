# 待办事项「新增」最小闭环 Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** 用 Python 3 标准库实现一个可真实运行、可自动化验证的「新增待办事项」后端能力：`POST /todos` 接收 `title` + `description`，校验后写入 SQLite 并返回 201 与完整实体。

**Architecture:** 四层单向依赖，全部落在新增目录 `todo/`：`domain.py`（实体 + 校验，唯一持有业务规则）← `storage.py`（SQLite 建表与写入，唯一持有 SQL）← `api.py`（HTTP 路由 / JSON 编解码 / 状态码与统一错误体，唯一持有 HTTP 语义）← `app.py`（依赖组装 + 参数解析 + 启动/优雅退出）。`api.make_handler(store)` 通过参数注入存储实现，因此端到端测试可注入临时库或故障桩，无全局状态。HTTP 服务使用标准库 `HTTPServer`（单线程串行处理），与 SQLite 单文件串行写入语义天然一致。

**Tech Stack:** Python 3.12（实测 3.12.3）；仅标准库 `http.server` / `json` / `sqlite3` / `dataclasses` / `uuid` / `datetime` / `argparse` / `logging` / `unittest` / `urllib`。**零第三方依赖，不引入 pytest / flask / fastapi，不建 CI。**

## Global Constraints

- 语言与运行时：Python 3（仅标准库，**禁止**引入任何三方依赖，禁止 `pip install`）。
- 代码落位：只允许新增 `todo/` 目录（`__init__.py`、`app.py`、`api.py`、`domain.py`、`storage.py`、`test_todo.py`）与根目录 `.gitignore`。
- 禁止改动：`sort.go`、`review_test.go`、`README.md`、`test0817.md`、`test2.md`、`.agents/` 下既有产物。
- 接口契约（不可自行变更）：`POST /todos` → `201` + `{id, title, description, created_at}`；`400`（`VALIDATION_FAILED` / `INVALID_JSON`）；`404`（`NOT_FOUND`）；`405`（`METHOD_NOT_ALLOWED`）；`500`（`STORAGE_ERROR`）。错误体统一为 `{"error": {"code": ..., "message": ..., "fields": [...]}}`（`fields` 仅在校验失败时出现）。
- 校验规则：`title` 必填、trim 后长度 1–100；`description` 选填、trim 后长度 0–1000，缺省为 `""`；未知 JSON 字段忽略；请求体上限 64KB。
- 系统字段：`id` = 服务端生成的 UUID4 字符串；`created_at` = 服务端生成的 UTC ISO-8601 秒级（`2026-11-30T07:12:33Z`）。客户端不可指定这两个字段。
- 数据模型：SQLite 单文件 `todo/todos.db`，表 `todos(id TEXT PRIMARY KEY, title TEXT NOT NULL, description TEXT NOT NULL DEFAULT '', created_at TEXT NOT NULL)`，首次启动自动建表；允许 `title` 重复（无唯一约束）。
- 启动方式：`python3 -m todo.app --port 8000`，默认监听 `127.0.0.1`（内网/本地，不对外暴露）。
- 验证命令：一律在**仓库根目录**执行 `python3 -m unittest todo.test_todo -v`；单次验证预算 ≤ 5 分钟，只验证本次变更涉及的文件，禁止全量构建。
- 环境事实：`sqlite3` **命令行工具缺失**（实测 MISSING），所有数据库核验必须用 `python3 -c` 调标准库 `sqlite3` 模块；`go` / `node` / `java` 均缺失，不得规划任何依赖它们的步骤。
- Git 约束（本流水线硬约束，优先于本技能的 commit 惯例）：执行节点**不得**自行运行任何 Git 写操作（`commit` / `push` / `merge` / `reset` / `rebase` / `checkout`）。下文各任务的 “Commit” 步骤给出的是**建议提交信息与文件清单**，由流水线统一提交；执行者只需把变更留在工作区并在该步骤输出一行待提交清单（可用只读的 `git status --porcelain` 核对）。
- 范围（YAGNI）：不实现查询/分页/搜索/详情、编辑、删除、完成状态、截止时间、优先级、标签、鉴权、多租户、前端页面、提醒通知、容器化、CI/CD、监控、导入导出、批量新增、幂等键。

---

## 上游契约速查（摘自 dima.md v1.0，第 6 / 8 / 10.1 节）

| 项 | 锁定值 |
| --- | --- |
| 交付形态 | 仅后端接口，无 HTML / 静态资源 |
| 唯一业务路由 | `POST /todos` |
| 持久化 | SQLite `todo/todos.db`，表 `todos` |
| 成功响应 | `201 Created` + 完整实体 |
| 校验失败 | `400` + `error.code=VALIDATION_FAILED` + `error.fields` |
| 非法 JSON | `400` + `error.code=INVALID_JSON` |
| 未知路径 | `404` + `error.code=NOT_FOUND` |
| 方法不允许 | `405` + `error.code=METHOD_NOT_ALLOWED` |
| 存储异常 | `500` + `error.code=STORAGE_ERROR`（堆栈只进日志，不进响应） |
| 验收标准 | AC-1 … AC-8（见文末 Self-Review 的覆盖映射表） |

## File Structure

| 文件 | 动作 | 唯一职责 | 产出任务 |
| --- | --- | --- | --- |
| `todo/__init__.py` | Create | 包标识（1 行 docstring），使 `python3 -m unittest todo.test_todo` 可导入 | Task 1 |
| `todo/domain.py` | Create | `Todo` 实体、`ValidationError`、`validate()`、`utc_now_iso()`：全部业务规则与字段校验 | Task 1 |
| `todo/storage.py` | Create | `TodoStorage` Protocol + `TodoStore`：建表 DDL、INSERT、连接生命周期；全部 SQL | Task 2 |
| `todo/api.py` | Create | `make_handler(store)`、`error_body()`、`BodyError`：路由分发、JSON 编解码、状态码、统一错误体、请求体读取与限额 | Task 3 |
| `todo/app.py` | Create | `build_parser()`、`create_server()`、`main(argv)`：依赖组装、参数解析、启动与优雅退出 | Task 4 |
| `todo/test_todo.py` | Create + 逐任务追加 | 单元测试（domain / storage）+ 端到端测试（api）+ 启动装配测试（app）；跨任务共享 `start_server` / `stop_server` / `send_request` 三个测试工具函数 | Task 1–4 |
| `.gitignore` | Create | 忽略运行时产物 `todo/todos.db` 与 `__pycache__/`（仓库当前无 `.gitignore`） | Task 4 |
| `sort.go` / `review_test.go` / `*.md` | **不改动** | 与本需求无关，避免无关重构与 Go `main()` 冲突 | — |

依赖方向（单向、无环）：`app → api → domain`，`app → storage → domain`，`api → storage(Protocol)`。`domain` 不依赖任何其他模块，可最先独立测试。

## 关键设计决策（自主决策记录）

| # | 决策 | 理由（按优先级：已验证事实 > 最小改动/风险 > 行业惯例） |
| --- | --- | --- |
| D1 | 数据库核验统一用 `python3 -c`，不使用 `sqlite3` CLI | **已验证事实**：实测 `command -v sqlite3` 为 MISSING，而 `python3 -c "import sqlite3"` 可用（3.45.1）。AC-2 若写 CLI 命令会直接执行失败 |
| D2 | 用 `HTTPServer`（单线程），不用 `ThreadingHTTPServer`；`TodoStore.init()` 显式传 `check_same_thread=False` | dima A9 明确「单进程内 SQLite 串行写入即可，不做分布式锁」，单线程串行访问连接，风险最低、代码最少。但「串行」不等于「同线程」：连接在 `app.main()` 主线程（或测试 `setUp` 线程）创建，而 `save()` 在 `serve_forever()` 所在线程执行，sqlite3 默认的同线程检查会直接抛 `ProgrammingError` 并被 `api` 转成 500。**已实测**：不加该参数时 3 条 201 用例全部变 500，加上后 47/47 通过 |
| D3 | 不设置 `protocol_version`（沿用父类默认 `HTTP/1.0`，每请求关连接） | 避免 HTTP/1.1 keep-alive 下「未读完的请求体污染下一条请求」这一类隐性缺陷（尤其 404/405 提前返回与 64KB 超限分支）。内部用户低并发，keep-alive 收益可忽略 |
| D4 | `Content-Type` 存在且非 `application/json` → `400 INVALID_JSON`；**缺失则放行**并按 JSON 解析 | dima 6.5 要求「Content-Type 非 JSON 按 400 处理」；缺失场景规范未定义，放行可保持对 `curl --json`、内网脚本的宽容，降低误伤 |
| D5 | 新增根目录 `.gitignore`（仅 2 行） | dima R5 的应对措施。仓库当前无 `.gitignore`；新增文件而非修改既有文件，属最小必要配置改动，防止运行时 `todos.db` 被提交 |
| D6 | `api.py` 用 `make_handler(store)` 工厂注入，不用全局单例 | 端到端测试可为每个用例注入独立临时库与故障桩，测试互不干扰；也符合「替换持久化不需改 api」的边界自检 |
| D7 | 测试只用标准库 `unittest`，与被测代码同目录（`todo/test_todo.py`） | dima A12：仓库原本无任何测试与框架，按「不向无测试代码库强加测试体系」原则只补与本功能直接相关的最小测试，不引入 pytest / CI |
| D8 | 计划中的 Commit 步骤不实际执行 Git 写操作 | 本流水线「Git 只读」硬约束优先级高于技能默认惯例；提交由流水线统一完成 |

---

## Task 1: 领域层 —— `Todo` 实体与校验规则

**Files:**
- Create: `todo/__init__.py`
- Create: `todo/domain.py`
- Test: `todo/test_todo.py`

**Interfaces:**
- Consumes: 无（本任务是依赖链起点，只用标准库）。
- Produces:
  - `class Todo`（`@dataclass(frozen=True)`，字段顺序 `id: str, title: str, description: str, created_at: str`；方法 `to_dict() -> dict[str, str]`）
  - `class ValidationError(Exception)`：类属性 `code = "VALIDATION_FAILED"`；构造 `ValidationError(field: str, message: str)`；实例属性 `.field` / `.message`；方法 `to_fields() -> list[dict[str, str]]`
  - `def validate(payload: object) -> Todo`（入参是**已反序列化**的 JSON 对象；不合法抛 `ValidationError`）
  - `def utc_now_iso() -> str`
  - 常量 `TITLE_MAX_LENGTH = 100`、`DESCRIPTION_MAX_LENGTH = 1000`、`TITLE_RULE = "必填，trim 后长度 1-100"`、`DESCRIPTION_RULE = "选填，trim 后长度 0-1000"`
  - 后续任务依赖的精确错误文案：`title` 校验失败的 `message` 恒等于 `TITLE_RULE`，`description` 校验失败的 `message` 恒等于 `DESCRIPTION_RULE`，非对象请求体的 `field` 恒等于 `"body"`。

- [ ] **Step 1: 写失败测试**

创建 `todo/test_todo.py`，内容如下（本任务只含 domain 用例；Task 2–4 会在 `if __name__` 之前追加新类）：

```python
"""待办「新增」最小闭环的单元与端到端测试（仅标准库 unittest）。"""

from __future__ import annotations

import re
import unittest

from todo.domain import Todo, ValidationError, validate

UUID4_RE = re.compile(r"^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$")
CREATED_AT_RE = re.compile(r"^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}Z$")


class DomainValidateTest(unittest.TestCase):
    def test_valid_payload_returns_todo_with_generated_system_fields(self):
        todo = validate({"title": "  写周报  ", "description": "汇总进展"})

        self.assertIsInstance(todo, Todo)
        self.assertEqual(todo.title, "写周报")
        self.assertEqual(todo.description, "汇总进展")
        self.assertRegex(todo.id, UUID4_RE)
        self.assertRegex(todo.created_at, CREATED_AT_RE)
        self.assertEqual(
            todo.to_dict(),
            {
                "id": todo.id,
                "title": "写周报",
                "description": "汇总进展",
                "created_at": todo.created_at,
            },
        )

    def test_missing_description_defaults_to_empty_string(self):
        todo = validate({"title": "买牛奶"})

        self.assertEqual(todo.description, "")

    def test_duplicate_titles_get_different_ids(self):
        first = validate({"title": "同名"})
        second = validate({"title": "同名"})

        self.assertNotEqual(first.id, second.id)

    def test_blank_title_raises_validation_error(self):
        with self.assertRaises(ValidationError) as ctx:
            validate({"title": "   ", "description": "x"})

        self.assertEqual(ctx.exception.field, "title")
        self.assertEqual(ctx.exception.code, "VALIDATION_FAILED")
        self.assertEqual(
            ctx.exception.to_fields(),
            [{"field": "title", "message": "必填，trim 后长度 1-100"}],
        )

    def test_missing_title_raises_validation_error(self):
        with self.assertRaises(ValidationError) as ctx:
            validate({"description": "x"})

        self.assertEqual(ctx.exception.field, "title")

    def test_non_string_title_raises_validation_error(self):
        with self.assertRaises(ValidationError) as ctx:
            validate({"title": 123})

        self.assertEqual(ctx.exception.field, "title")

    def test_title_over_max_length_raises_validation_error(self):
        with self.assertRaises(ValidationError) as ctx:
            validate({"title": "a" * 101})

        self.assertEqual(ctx.exception.field, "title")

    def test_title_at_max_length_is_accepted(self):
        todo = validate({"title": "a" * 100})

        self.assertEqual(len(todo.title), 100)

    def test_description_over_max_length_raises_validation_error(self):
        with self.assertRaises(ValidationError) as ctx:
            validate({"title": "ok", "description": "d" * 1001})

        self.assertEqual(ctx.exception.field, "description")
        self.assertEqual(ctx.exception.message, "选填，trim 后长度 0-1000")

    def test_description_at_max_length_is_accepted(self):
        todo = validate({"title": "ok", "description": "d" * 1000})

        self.assertEqual(len(todo.description), 1000)

    def test_non_string_description_raises_validation_error(self):
        with self.assertRaises(ValidationError) as ctx:
            validate({"title": "ok", "description": 7})

        self.assertEqual(ctx.exception.field, "description")

    def test_unknown_fields_are_ignored(self):
        todo = validate({"title": "ok", "done": True, "priority": "high"})

        self.assertEqual(todo.to_dict()["title"], "ok")
        self.assertNotIn("done", todo.to_dict())

    def test_non_object_payload_raises_body_error(self):
        with self.assertRaises(ValidationError) as ctx:
            validate(["title"])

        self.assertEqual(ctx.exception.field, "body")

    def test_utc_now_iso_matches_contract_format(self):
        from todo.domain import utc_now_iso

        self.assertRegex(utc_now_iso(), CREATED_AT_RE)


if __name__ == "__main__":
    unittest.main()
```

- [ ] **Step 2: 运行测试，确认因缺模块而失败**

Run（仓库根目录）: `python3 -m unittest todo.test_todo -v`
Expected: 失败，退出码非 0，报错 `ModuleNotFoundError: No module named 'todo'`（收集阶段即 ERROR，无任何用例通过）。

- [ ] **Step 3: 创建包标识 `todo/__init__.py`**

```python
"""待办事项最小闭环（仅创建）：POST /todos。"""
```

- [ ] **Step 4: 写最小实现 `todo/domain.py`**

```python
"""待办事项的实体与校验规则：业务规则只存在于本模块（不含 HTTP 与 SQL）。"""

from __future__ import annotations

import uuid
from dataclasses import dataclass
from datetime import datetime, timezone

TITLE_MAX_LENGTH = 100
DESCRIPTION_MAX_LENGTH = 1000

TITLE_RULE = "必填，trim 后长度 1-100"
DESCRIPTION_RULE = "选填，trim 后长度 0-1000"


class ValidationError(Exception):
    """字段级校验失败；携带可直接序列化为统一错误体的明细。"""

    code = "VALIDATION_FAILED"

    def __init__(self, field: str, message: str) -> None:
        super().__init__(f"{field}: {message}")
        self.field = field
        self.message = message

    def to_fields(self) -> list[dict[str, str]]:
        """返回统一错误体中 error.fields 所需的结构。"""
        return [{"field": self.field, "message": self.message}]


@dataclass(frozen=True)
class Todo:
    """一条待办事项。id 与 created_at 是服务端生成的系统字段。"""

    id: str
    title: str
    description: str
    created_at: str

    def to_dict(self) -> dict[str, str]:
        """201 响应体的字段与顺序来源。"""
        return {
            "id": self.id,
            "title": self.title,
            "description": self.description,
            "created_at": self.created_at,
        }


def utc_now_iso() -> str:
    """UTC ISO-8601 秒级时间戳，如 2026-11-30T07:12:33Z。"""
    return datetime.now(timezone.utc).strftime("%Y-%m-%dT%H:%M:%SZ")


def validate(payload: object) -> Todo:
    """把已反序列化的 JSON 请求体转换为 Todo；任何不合法输入抛 ValidationError。

    规则：title 必填、trim 后 1-100 字符；description 选填、trim 后 0-1000 字符，
    缺省或显式 null 视为空串；未知字段忽略；id / created_at 一律服务端生成。
    """
    if not isinstance(payload, dict):
        raise ValidationError("body", "请求体必须是 JSON 对象")

    raw_title = payload.get("title")
    if not isinstance(raw_title, str):
        raise ValidationError("title", TITLE_RULE)
    title = raw_title.strip()
    if not title or len(title) > TITLE_MAX_LENGTH:
        raise ValidationError("title", TITLE_RULE)

    if "description" not in payload or payload["description"] is None:
        description = ""
    elif isinstance(payload["description"], str):
        description = payload["description"].strip()
    else:
        raise ValidationError("description", DESCRIPTION_RULE)
    if len(description) > DESCRIPTION_MAX_LENGTH:
        raise ValidationError("description", DESCRIPTION_RULE)

    return Todo(
        id=str(uuid.uuid4()),
        title=title,
        description=description,
        created_at=utc_now_iso(),
    )
```

- [ ] **Step 5: 运行测试，确认全部通过**

Run: `python3 -m unittest todo.test_todo -v`
Expected: `Ran 14 tests ... OK`，退出码 0（14 = DomainValidateTest 的 14 个用例）。

- [ ] **Step 6: Commit（由流水线执行；本节点只列清单）**

```bash
git add todo/__init__.py todo/domain.py todo/test_todo.py
git commit -m "feat(todo): add Todo entity and validation rules"
```

---

## Task 2: 持久化层 —— `TodoStore`（SQLite 建表 + 写入）

**Files:**
- Create: `todo/storage.py`
- Modify: `todo/test_todo.py`（替换顶部 import 区块；在 `if __name__ == "__main__":` 之前插入 `StorageTest`）

**Interfaces:**
- Consumes: `todo.domain.Todo`（`@dataclass(frozen=True)`，属性 `id` / `title` / `description` / `created_at`，均为 `str`）；`todo.domain.validate(payload: object) -> Todo`（测试中用它造数据）。
- Produces:
  - `class TodoStorage(Protocol)`：`def save(self, todo: Todo) -> None`（`@runtime_checkable`，供 `isinstance` 断言与 `api` 层类型标注）
  - `class TodoStore`：`TodoStore(db_path: str)`；`init() -> "TodoStore"`（建连接 + 建表，返回自身以便链式调用）；`save(todo: Todo) -> None`（未 `init()` 时抛 `RuntimeError`）；`close() -> None`；属性 `db_path: str`
  - 模块常量 `SCHEMA: str`（`CREATE TABLE IF NOT EXISTS todos (...)`）、`INSERT_SQL: str`
  - Task 3 的 `make_handler(store)` 只依赖 `store.save(todo)`，因此任何实现了 `save` 的对象（含测试故障桩）都可注入。

- [ ] **Step 1: 写失败测试**

把 `todo/test_todo.py` 顶部的 import 区块整体替换为：

```python
"""待办「新增」最小闭环的单元与端到端测试（仅标准库 unittest）。"""

from __future__ import annotations

import os
import re
import sqlite3
import tempfile
import unittest

from todo.domain import Todo, ValidationError, validate
from todo.storage import TodoStorage, TodoStore
```

并在 `if __name__ == "__main__":` **之前**插入：

```python
class StorageTest(unittest.TestCase):
    """每个用例使用独立临时库文件，互不干扰（AC-2 的持久化依据）。"""

    def setUp(self):
        self._tmp = tempfile.TemporaryDirectory()
        self.addCleanup(self._tmp.cleanup)
        self.db_path = os.path.join(self._tmp.name, "todos.db")
        self.store = TodoStore(self.db_path).init()
        self.addCleanup(self.store.close)

    def _rows(self, sql: str, params: tuple = ()) -> list:
        with sqlite3.connect(self.db_path) as conn:
            return conn.execute(sql, params).fetchall()

    def test_init_creates_todos_table(self):
        rows = self._rows("SELECT name FROM sqlite_master WHERE type = 'table' AND name = 'todos'")

        self.assertEqual(rows, [("todos",)])

    def test_init_creates_contract_columns(self):
        rows = self._rows("PRAGMA table_info(todos)")
        columns = {row[1]: row[2] for row in rows}

        self.assertEqual(columns, {"id": "TEXT", "title": "TEXT", "description": "TEXT", "created_at": "TEXT"})

    def test_init_is_idempotent_on_existing_db(self):
        TodoStore(self.db_path).init().close()

        rows = self._rows("SELECT COUNT(*) FROM todos")
        self.assertEqual(rows, [(0,)])

    def test_save_persists_all_fields(self):
        todo = validate({"title": "写周报", "description": "汇总进展"})

        self.store.save(todo)

        self.assertEqual(
            self._rows("SELECT id, title, description, created_at FROM todos WHERE id = ?", (todo.id,)),
            [(todo.id, "写周报", "汇总进展", todo.created_at)],
        )

    def test_duplicate_titles_are_allowed(self):
        self.store.save(validate({"title": "同名"}))
        self.store.save(validate({"title": "同名"}))

        self.assertEqual(self._rows("SELECT COUNT(*) FROM todos WHERE title = '同名'"), [(2,)])

    def test_empty_description_is_stored_as_empty_string(self):
        todo = validate({"title": "买牛奶"})

        self.store.save(todo)

        self.assertEqual(self._rows("SELECT description FROM todos WHERE id = ?", (todo.id,)), [("",)])

    def test_save_without_init_raises_runtime_error(self):
        store = TodoStore(os.path.join(self._tmp.name, "other.db"))

        with self.assertRaises(RuntimeError):
            store.save(validate({"title": "x"}))

    def test_store_satisfies_storage_protocol(self):
        self.assertIsInstance(self.store, TodoStorage)
```

- [ ] **Step 2: 运行测试，确认新增用例失败**

Run: `python3 -m unittest todo.test_todo -v`
Expected: 失败，退出码非 0，报错 `ModuleNotFoundError: No module named 'todo.storage'`（import 阶段即 ERROR）。

- [ ] **Step 3: 写最小实现 `todo/storage.py`**

```python
"""SQLite 持久化：只负责建表与写入。SQL 只存在于本模块。"""

from __future__ import annotations

import sqlite3
from typing import Protocol, runtime_checkable

from todo.domain import Todo

SCHEMA = """
CREATE TABLE IF NOT EXISTS todos (
    id          TEXT PRIMARY KEY,
    title       TEXT NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    created_at  TEXT NOT NULL
)
"""

INSERT_SQL = "INSERT INTO todos (id, title, description, created_at) VALUES (?, ?, ?, ?)"


@runtime_checkable
class TodoStorage(Protocol):
    """存储抽象。替换为内存 / JSON 实现时，domain 与 api 无需改动。"""

    def save(self, todo: Todo) -> None:
        """持久化一条待办；失败时抛出异常由上层转 500。"""
        ...


class TodoStore:
    """基于标准库 sqlite3 的单文件存储。

    单连接 + 串行写入，适配「内部用户、低并发」（dima A9）；
    由 HTTPServer 单线程服务模型保证不会并发进入 save()。
    """

    def __init__(self, db_path: str) -> None:
        self.db_path = db_path
        self._conn: sqlite3.Connection | None = None

    def init(self) -> "TodoStore":
        """打开连接并建表（首次自动建，已存在则幂等）。

        check_same_thread=False：连接的创建线程（app 主线程 / 测试 setUp 线程）
        与实际使用线程（HTTPServer 的 serve_forever 线程）可能不同。
        服务是单线程串行模型（计划 D2），同一时刻只有一个线程访问该连接，故安全。
        """
        self._conn = sqlite3.connect(self.db_path, check_same_thread=False)
        self._conn.execute(SCHEMA)
        self._conn.commit()
        return self

    def save(self, todo: Todo) -> None:
        conn = self._require_conn()
        conn.execute(INSERT_SQL, (todo.id, todo.title, todo.description, todo.created_at))
        conn.commit()

    def close(self) -> None:
        if self._conn is not None:
            self._conn.close()
            self._conn = None

    def _require_conn(self) -> sqlite3.Connection:
        if self._conn is None:
            raise RuntimeError("TodoStore 未初始化：请先调用 init()")
        return self._conn
```

- [ ] **Step 4: 运行测试，确认全部通过**

Run: `python3 -m unittest todo.test_todo -v`
Expected: `Ran 22 tests ... OK`，退出码 0（14 domain + 8 storage）。

- [ ] **Step 5: 手工核验落库（不依赖 sqlite3 CLI，见 D1）**

Run:
```bash
python3 - <<'PY'
import os, sqlite3, tempfile
from todo.domain import validate
from todo.storage import TodoStore

db = os.path.join(tempfile.mkdtemp(), "todos.db")
store = TodoStore(db).init()
todo = validate({"title": "写周报", "description": "汇总进展"})
store.save(todo)
store.close()

store2 = TodoStore(db).init()  # 重新打开，证明已持久化
with sqlite3.connect(db) as conn:
    print(conn.execute("SELECT id, title, description, created_at FROM todos").fetchall())
store2.close()
PY
```
Expected: 打印 1 行元组，字段与写入一致（`id` 为 UUID4，`created_at` 形如 `2026-11-30T07:12:33Z`）。

- [ ] **Step 6: Commit（由流水线执行；本节点只列清单）**

```bash
git add todo/storage.py todo/test_todo.py
git commit -m "feat(todo): persist created todos in SQLite"
```

---

## Task 3: HTTP 层 —— `POST /todos` 路由、编解码与统一错误体

**Files:**
- Create: `todo/api.py`
- Modify: `todo/test_todo.py`（再次替换顶部 import 区块；在 `if __name__ == "__main__":` 之前插入 `ApiEndToEndTest`、`StorageErrorTest` 与 3 个模块级测试工具函数）

**Interfaces:**
- Consumes: `todo.domain.validate(payload: object) -> Todo`；`todo.domain.ValidationError`（属性 `.code` / `.field` / `.message`，方法 `.to_fields()`）；`Todo.to_dict() -> dict[str, str]`；`todo.storage.TodoStorage`（只需 `save(todo) -> None`）。
- Produces:
  - `def make_handler(store: TodoStorage) -> type[BaseHTTPRequestHandler]`（返回注入了 store 的 handler 类；Task 4 的 `create_server()` 直接把它交给 `HTTPServer`）
  - `def error_body(code: str, message: str, fields: list[dict[str, str]] | None = None) -> dict`
  - `class BodyError(Exception)`：构造 `BodyError(code: str, message: str)`
  - 常量 `RESOURCE_PATH = "/todos"`、`MAX_BODY_BYTES = 65536`、`JSON_CONTENT_TYPE = "application/json"`
  - handler 支持的方法：`do_POST`（唯一业务路径）、`do_GET` / `do_PUT` / `do_PATCH` / `do_DELETE`（→ 405 或 404）。未实现的方法（如 `HEAD`）由父类返回 501，不在契约内。

- [ ] **Step 1: 写失败测试（端到端：真实起服务 + urllib 真实请求）**

把 `todo/test_todo.py` 顶部的 import 区块整体替换为：

```python
"""待办「新增」最小闭环的单元与端到端测试（仅标准库 unittest）。"""

from __future__ import annotations

import json
import os
import re
import sqlite3
import tempfile
import threading
import unittest
import urllib.error
import urllib.request
from http.server import BaseHTTPRequestHandler, HTTPServer

from todo.api import make_handler
from todo.domain import Todo, ValidationError, validate
from todo.storage import TodoStorage, TodoStore
```

并在 `if __name__ == "__main__":` **之前**插入（工具函数放在测试类之前，供 Task 4 复用）：

```python
def start_server(store: object) -> tuple[HTTPServer, threading.Thread, str]:
    """在随机可用端口上起真实服务（127.0.0.1），返回 (server, thread, base_url)。"""
    handler = make_handler(store)  # type: ignore[arg-type]
    server = HTTPServer(("127.0.0.1", 0), handler)
    thread = threading.Thread(target=server.serve_forever, daemon=True)
    thread.start()
    host, port = server.server_address[0], server.server_address[1]
    return server, thread, f"http://{host}:{port}"


def stop_server(server: HTTPServer, thread: threading.Thread) -> None:
    server.shutdown()
    thread.join(timeout=5)
    server.server_close()


def send_request(
    method: str,
    url: str,
    body: str | None = None,
    content_type: str = "application/json",
) -> tuple[int, dict]:
    """发真实 HTTP 请求，返回 (status_code, 已解析的 JSON 响应体)。"""
    data = body.encode("utf-8") if body is not None else None
    request = urllib.request.Request(url, data=data, method=method)
    if data is not None:
        request.add_header("Content-Type", content_type)
    try:
        with urllib.request.urlopen(request, timeout=5) as response:
            return response.status, json.loads(response.read().decode("utf-8"))
    except urllib.error.HTTPError as exc:
        return exc.code, json.loads(exc.read().decode("utf-8"))


class ApiEndToEndTest(unittest.TestCase):
    """覆盖 AC-1 / AC-3 / AC-4 / AC-5 / AC-6：真实进程内 HTTP 往返。"""

    def setUp(self):
        self._tmp = tempfile.TemporaryDirectory()
        self.addCleanup(self._tmp.cleanup)
        self.db_path = os.path.join(self._tmp.name, "todos.db")
        self.store = TodoStore(self.db_path).init()
        self.addCleanup(self.store.close)
        self.server, self.thread, self.base_url = start_server(self.store)
        self.addCleanup(stop_server, self.server, self.thread)

    def _post(self, body: str, content_type: str = "application/json") -> tuple[int, dict]:
        return send_request("POST", self.base_url + "/todos", body=body, content_type=content_type)

    def _count_rows(self) -> int:
        with sqlite3.connect(self.db_path) as conn:
            return conn.execute("SELECT COUNT(*) FROM todos").fetchone()[0]

    def test_post_valid_todo_returns_201_with_full_entity(self):
        status, body = self._post(json.dumps({"title": "写周报", "description": "汇总进展"}))

        self.assertEqual(status, 201)
        self.assertEqual(sorted(body), ["created_at", "description", "id", "title"])
        self.assertEqual(body["title"], "写周报")
        self.assertEqual(body["description"], "汇总进展")
        self.assertRegex(body["id"], UUID4_RE)
        self.assertRegex(body["created_at"], CREATED_AT_RE)

    def test_post_valid_todo_is_persisted(self):
        _, body = self._post(json.dumps({"title": "写周报", "description": "汇总进展"}))

        with sqlite3.connect(self.db_path) as conn:
            row = conn.execute(
                "SELECT title, description, created_at FROM todos WHERE id = ?", (body["id"],)
            ).fetchone()

        self.assertEqual(row, ("写周报", "汇总进展", body["created_at"]))

    def test_post_without_description_returns_201_and_stores_empty_string(self):
        status, body = self._post(json.dumps({"title": "买牛奶"}))

        self.assertEqual(status, 201)
        self.assertEqual(body["description"], "")
        self.assertEqual(self._count_rows(), 1)

    def test_post_blank_title_returns_400_and_does_not_persist(self):
        status, body = self._post(json.dumps({"title": "  ", "description": "x"}))

        self.assertEqual(status, 400)
        self.assertEqual(body["error"]["code"], "VALIDATION_FAILED")
        self.assertEqual(
            body["error"]["fields"], [{"field": "title", "message": "必填，trim 后长度 1-100"}]
        )
        self.assertEqual(self._count_rows(), 0)

    def test_post_missing_title_returns_400(self):
        status, body = self._post(json.dumps({"description": "x"}))

        self.assertEqual(status, 400)
        self.assertEqual(body["error"]["fields"][0]["field"], "title")
        self.assertEqual(self._count_rows(), 0)

    def test_post_over_length_title_returns_400(self):
        status, body = self._post(json.dumps({"title": "a" * 101}))

        self.assertEqual(status, 400)
        self.assertEqual(body["error"]["code"], "VALIDATION_FAILED")
        self.assertEqual(self._count_rows(), 0)

    def test_post_over_length_description_returns_400(self):
        status, _ = self._post(json.dumps({"title": "ok", "description": "d" * 1001}))

        self.assertEqual(status, 400)
        self.assertEqual(self._count_rows(), 0)

    def test_post_non_string_title_returns_400(self):
        status, body = self._post(json.dumps({"title": 123}))

        self.assertEqual(status, 400)
        self.assertEqual(body["error"]["code"], "VALIDATION_FAILED")

    def test_post_invalid_json_returns_400_invalid_json(self):
        status, body = self._post("not-json")

        self.assertEqual(status, 400)
        self.assertEqual(body["error"]["code"], "INVALID_JSON")
        self.assertNotIn("fields", body["error"])
        self.assertEqual(self._count_rows(), 0)

    def test_post_json_array_returns_400_validation_failed(self):
        status, body = self._post(json.dumps(["title"]))

        self.assertEqual(status, 400)
        self.assertEqual(body["error"]["code"], "VALIDATION_FAILED")
        self.assertEqual(body["error"]["fields"][0]["field"], "body")

    def test_post_empty_body_returns_400_invalid_json(self):
        status, body = self._post("")

        self.assertEqual(status, 400)
        self.assertEqual(body["error"]["code"], "INVALID_JSON")

    def test_post_wrong_content_type_returns_400_invalid_json(self):
        status, body = self._post(
            json.dumps({"title": "x"}), content_type="application/x-www-form-urlencoded"
        )

        self.assertEqual(status, 400)
        self.assertEqual(body["error"]["code"], "INVALID_JSON")
        self.assertEqual(self._count_rows(), 0)

    def test_post_oversized_body_returns_400_invalid_json(self):
        status, body = self._post(json.dumps({"title": "ok", "description": "d" * 70000}))

        self.assertEqual(status, 400)
        self.assertEqual(body["error"]["code"], "INVALID_JSON")
        self.assertEqual(self._count_rows(), 0)

    def test_post_unknown_path_returns_404(self):
        status, body = send_request("POST", self.base_url + "/nope", body="{}")

        self.assertEqual(status, 404)
        self.assertEqual(body["error"]["code"], "NOT_FOUND")

    def test_get_todos_returns_405(self):
        status, body = send_request("GET", self.base_url + "/todos")

        self.assertEqual(status, 405)
        self.assertEqual(body["error"]["code"], "METHOD_NOT_ALLOWED")

    def test_delete_todos_returns_405(self):
        status, body = send_request("DELETE", self.base_url + "/todos")

        self.assertEqual(status, 405)
        self.assertEqual(body["error"]["code"], "METHOD_NOT_ALLOWED")

    def test_get_unknown_path_returns_404(self):
        status, body = send_request("GET", self.base_url + "/nope")

        self.assertEqual(status, 404)
        self.assertEqual(body["error"]["code"], "NOT_FOUND")

    def test_error_responses_use_unified_envelope(self):
        for method, path in (("GET", "/todos"), ("GET", "/nope")):
            status, body = send_request(method, self.base_url + path)

            self.assertIn(status, (404, 405))
            self.assertEqual(sorted(body), ["error"])
            self.assertIn("code", body["error"])
            self.assertIn("message", body["error"])

    def test_handler_is_baserequesthandler_subclass(self):
        self.assertTrue(issubclass(make_handler(self.store), BaseHTTPRequestHandler))


class StorageErrorTest(unittest.TestCase):
    """存储层异常必须转 500，且不泄露内部细节（dima 6.4 / 6.5）。"""

    def test_save_failure_returns_500_storage_error(self):
        class BrokenStore:
            def save(self, todo: Todo) -> None:
                raise RuntimeError("disk on fire")

        server, thread, base_url = start_server(BrokenStore())
        self.addCleanup(stop_server, server, thread)

        status, body = send_request("POST", base_url + "/todos", body=json.dumps({"title": "x"}))

        self.assertEqual(status, 500)
        self.assertEqual(body["error"]["code"], "STORAGE_ERROR")
        self.assertNotIn("disk on fire", json.dumps(body, ensure_ascii=False))
        self.assertNotIn("Traceback", json.dumps(body, ensure_ascii=False))

    def test_server_survives_storage_failure(self):
        class BrokenStore:
            def save(self, todo: Todo) -> None:
                raise RuntimeError("boom")

        server, thread, base_url = start_server(BrokenStore())
        self.addCleanup(stop_server, server, thread)

        first_status, _ = send_request("POST", base_url + "/todos", body=json.dumps({"title": "x"}))
        second_status, _ = send_request("POST", base_url + "/todos", body=json.dumps({"title": "y"}))

        self.assertEqual((first_status, second_status), (500, 500))
```

- [ ] **Step 2: 运行测试，确认因缺模块而失败**

Run: `python3 -m unittest todo.test_todo -v`
Expected: 失败，退出码非 0，报错 `ModuleNotFoundError: No module named 'todo.api'`。

- [ ] **Step 3: 写最小实现 `todo/api.py`**

```python
"""HTTP 层：路由分发、JSON 编解码、状态码与统一错误体。不含业务规则与 SQL。"""

from __future__ import annotations

import json
import logging
from http import HTTPStatus
from http.server import BaseHTTPRequestHandler

from todo.domain import ValidationError, validate
from todo.storage import TodoStorage

RESOURCE_PATH = "/todos"
MAX_BODY_BYTES = 64 * 1024
JSON_CONTENT_TYPE = "application/json"

log = logging.getLogger("todo.api")


class BodyError(Exception):
    """请求体不可用：非法 JSON、空体、超限、Content-Type 错误。"""

    def __init__(self, code: str, message: str) -> None:
        super().__init__(message)
        self.code = code
        self.message = message


def error_body(code: str, message: str, fields: list[dict[str, str]] | None = None) -> dict:
    """统一错误体：{"error": {"code", "message"[, "fields"]}}。"""
    error: dict[str, object] = {"code": code, "message": message}
    if fields:
        error["fields"] = fields
    return {"error": error}


def make_handler(store: TodoStorage) -> type[BaseHTTPRequestHandler]:
    """把存储实现注入 handler 类（无全局状态，便于端到端测试注入临时库或故障桩）。"""

    class TodoRequestHandler(BaseHTTPRequestHandler):
        server_version = "todo/1.0"
        # 不设置 protocol_version：沿用父类默认 HTTP/1.0，每请求关连接（见计划 D3）。

        def do_POST(self) -> None:
            if self.path != RESOURCE_PATH:
                self._send_json(HTTPStatus.NOT_FOUND, error_body("NOT_FOUND", f"未知路径: {self.path}"))
                return

            try:
                payload = self._read_json_body()
            except BodyError as exc:
                self._send_json(HTTPStatus.BAD_REQUEST, error_body(exc.code, exc.message))
                return

            try:
                todo = validate(payload)
            except ValidationError as exc:
                self._send_json(
                    HTTPStatus.BAD_REQUEST,
                    error_body(exc.code, exc.message, exc.to_fields()),
                )
                return

            try:
                store.save(todo)
            except Exception:  # 存储异常统一转 500，堆栈只进日志，不进响应体
                log.exception("保存待办失败")
                self._send_json(
                    HTTPStatus.INTERNAL_SERVER_ERROR,
                    error_body("STORAGE_ERROR", "存储失败，请稍后重试"),
                )
                return

            self._send_json(HTTPStatus.CREATED, todo.to_dict())

        def do_GET(self) -> None:
            self._reject_non_post()

        def do_PUT(self) -> None:
            self._reject_non_post()

        def do_PATCH(self) -> None:
            self._reject_non_post()

        def do_DELETE(self) -> None:
            self._reject_non_post()

        def _reject_non_post(self) -> None:
            """路径优先于方法：未知路径 404，已知路径的非 POST 方法 405。"""
            if self.path != RESOURCE_PATH:
                self._send_json(HTTPStatus.NOT_FOUND, error_body("NOT_FOUND", f"未知路径: {self.path}"))
                return
            self._send_json(
                HTTPStatus.METHOD_NOT_ALLOWED,
                error_body("METHOD_NOT_ALLOWED", f"{RESOURCE_PATH} 仅支持 POST"),
            )

        def _read_json_body(self) -> object:
            content_type = (self.headers.get("Content-Type") or "").split(";")[0].strip().lower()
            if content_type and content_type != JSON_CONTENT_TYPE:
                raise BodyError("INVALID_JSON", f"Content-Type 必须为 {JSON_CONTENT_TYPE}")

            raw_length = self.headers.get("Content-Length")
            try:
                length = int(raw_length) if raw_length else 0
            except ValueError:
                raise BodyError("INVALID_JSON", "Content-Length 非法") from None
            if length <= 0:
                raise BodyError("INVALID_JSON", "请求体为空")
            if length > MAX_BODY_BYTES:
                # 先把请求体读干净再回 400，避免客户端写入时收到 RST 而拿不到响应（见计划 D3）。
                self._drain(length)
                raise BodyError("INVALID_JSON", f"请求体超过 {MAX_BODY_BYTES} 字节上限")

            raw = self.rfile.read(length)
            try:
                return json.loads(raw.decode("utf-8"))
            except (UnicodeDecodeError, json.JSONDecodeError) as exc:
                raise BodyError("INVALID_JSON", "请求体不是合法 JSON") from exc

        def _drain(self, length: int) -> None:
            remaining = length
            while remaining > 0:
                chunk = self.rfile.read(min(65536, remaining))
                if not chunk:
                    break
                remaining -= len(chunk)

        def _send_json(self, status: HTTPStatus, body: dict) -> None:
            payload = json.dumps(body, ensure_ascii=False).encode("utf-8")
            self.send_response(status)
            self.send_header("Content-Type", f"{JSON_CONTENT_TYPE}; charset=utf-8")
            self.send_header("Content-Length", str(len(payload)))
            self.end_headers()
            self.wfile.write(payload)

        def log_message(self, format: str, *args: object) -> None:  # 覆盖父类：访问日志走 logging
            log.info("%s %s", self.address_string(), format % args)

    return TodoRequestHandler
```

- [ ] **Step 4: 运行测试，确认全部通过**

Run: `python3 -m unittest todo.test_todo -v`
Expected: `Ran 43 tests ... OK`，退出码 0（14 domain + 8 storage + 19 端到端 + 2 存储故障）。

- [ ] **Step 5: 失败排查清单（仅当 Step 4 未通过时使用，禁止改测试来迁就实现）**

| 症状 | 首先检查 |
| --- | --- |
| `test_post_valid_todo_returns_201_with_full_entity` 收到 501 | `do_POST` 是否定义在 `make_handler` 内部的 handler 类里（而非模块级） |
| 收到 405 而不是 201 | `RESOURCE_PATH` 是否恰为 `"/todos"`；`self.path` 比较不要用 `startswith` |
| `INVALID_JSON` 用例收到 500 | `_read_json_body` 是否在 `validate()` **之前**被调用；`json.JSONDecodeError` 是否被捕获 |
| 正常 POST 收到 500（日志见 `SQLite objects created in a thread can only be used in that same thread`） | `TodoStore.init()` 的 `sqlite3.connect(...)` 是否带 `check_same_thread=False`（见 D2） |
| 超限用例客户端报 `ConnectionResetError` | `_drain(length)` 是否在抛 `BodyError` 之前调用 |
| `test_save_failure_returns_500_storage_error` 进程崩溃 | `store.save()` 的 `except Exception` 是否覆盖整个调用，且 `log.exception` 在响应之前 |
| 端到端用例卡住直到超时 | `start_server` 的线程是否 `daemon=True`；`stop_server` 是否先 `shutdown()` 再 `join()` |

- [ ] **Step 6: Commit（由流水线执行；本节点只列清单）**

```bash
git add todo/api.py todo/test_todo.py
git commit -m "feat(todo): expose POST /todos with unified error envelope"
```

---

## Task 4: 启动入口 `todo/app.py` + `.gitignore` + 真实启动冒烟

**Files:**
- Create: `todo/app.py`
- Create: `.gitignore`（仓库当前无该文件，见 D5）
- Modify: `todo/test_todo.py`（追加 `AppTest`；import 区块加入 `from todo.app import ...`）

**Interfaces:**
- Consumes: `todo.api.make_handler(store) -> type[BaseHTTPRequestHandler]`；`todo.storage.TodoStore(db_path).init()`；`TodoStore.close()`。
- Produces:
  - `def build_parser() -> argparse.ArgumentParser`（选项 `--host`（默认 `DEFAULT_HOST`）、`--port`（`int`，默认 `DEFAULT_PORT`）、`--db`（默认 `DEFAULT_DB`））
  - `def create_server(host: str, port: int, db_path: str) -> tuple[HTTPServer, TodoStore]`（**返回二元组**：已绑定的服务器 + 已 `init()` 的存储；调用方负责 `server_close()` 与 `store.close()`）
  - `def main(argv: list[str] | None = None) -> int`（成功/中断均返回 `0`）
  - 常量 `DEFAULT_HOST = "127.0.0.1"`、`DEFAULT_PORT = 8000`、`DEFAULT_DB`（= `todo/` 目录下的 `todos.db` 绝对路径）
  - 命令行契约：`python3 -m todo.app --port 8000`（Task 5 的 AC-1 直接依赖此入口）

- [ ] **Step 1: 写失败测试**

在 `todo/test_todo.py` 顶部 import 区块的 `from todo.api import make_handler` 之后加一行：

```python
from todo.app import DEFAULT_DB, DEFAULT_HOST, DEFAULT_PORT, build_parser, create_server
```

并在 `if __name__ == "__main__":` **之前**插入：

```python
class AppTest(unittest.TestCase):
    """启动装配：默认值符合交付契约，且真实绑定端口后可完成一次 POST。"""

    def test_parser_defaults_match_delivery_contract(self):
        args = build_parser().parse_args([])

        self.assertEqual((DEFAULT_HOST, DEFAULT_PORT), ("127.0.0.1", 8000))
        self.assertEqual((args.host, args.port, args.db), (DEFAULT_HOST, DEFAULT_PORT, DEFAULT_DB))
        self.assertTrue(os.path.isabs(DEFAULT_DB))
        # 测试文件与 app.py 同在 todo/ 下，故默认库路径必须是 <repo>/todo/todos.db
        self.assertEqual(DEFAULT_DB, os.path.join(os.path.dirname(os.path.abspath(__file__)), "todos.db"))

    def test_parser_accepts_overrides(self):
        args = build_parser().parse_args(["--host", "0.0.0.0", "--port", "9001", "--db", "/tmp/x.db"])

        self.assertEqual((args.host, args.port, args.db), ("0.0.0.0", 9001, "/tmp/x.db"))

    def test_create_server_binds_and_creates_table(self):
        with tempfile.TemporaryDirectory() as tmp:
            db_path = os.path.join(tmp, "todos.db")
            server, store = create_server("127.0.0.1", 0, db_path)
            self.addCleanup(store.close)
            self.addCleanup(server.server_close)

            self.assertEqual(server.server_address[0], "127.0.0.1")
            self.assertNotEqual(server.server_address[1], 0)
            with sqlite3.connect(db_path) as conn:
                tables = conn.execute(
                    "SELECT name FROM sqlite_master WHERE type = 'table' AND name = 'todos'"
                ).fetchall()
            self.assertEqual(tables, [("todos",)])

    def test_create_server_serves_post_todo_end_to_end(self):
        with tempfile.TemporaryDirectory() as tmp:
            db_path = os.path.join(tmp, "todos.db")
            server, store = create_server("127.0.0.1", 0, db_path)
            thread = threading.Thread(target=server.serve_forever, daemon=True)
            thread.start()
            self.addCleanup(stop_server, server, thread)
            self.addCleanup(store.close)
            base_url = f"http://127.0.0.1:{server.server_address[1]}"

            status, body = send_request("POST", base_url + "/todos", body=json.dumps({"title": "写周报"}))

            self.assertEqual(status, 201)
            self.assertEqual(body["title"], "写周报")
            self.assertEqual(body["description"], "")
            with sqlite3.connect(db_path) as conn:
                count = conn.execute("SELECT COUNT(*) FROM todos").fetchone()[0]
            self.assertEqual(count, 1)
```

- [ ] **Step 2: 运行测试，确认新增用例失败**

Run: `python3 -m unittest todo.test_todo -v`
Expected: 失败，退出码非 0，报错 `ModuleNotFoundError: No module named 'todo.app'`。

- [ ] **Step 3: 写最小实现 `todo/app.py`**

```python
"""启动入口：python3 -m todo.app --port 8000（默认监听 127.0.0.1）。"""

from __future__ import annotations

import argparse
import logging
import os
from http.server import HTTPServer

from todo.api import make_handler
from todo.storage import TodoStore

DEFAULT_HOST = "127.0.0.1"
DEFAULT_PORT = 8000
DEFAULT_DB = os.path.join(os.path.dirname(os.path.abspath(__file__)), "todos.db")

log = logging.getLogger("todo.app")


def build_parser() -> argparse.ArgumentParser:
    parser = argparse.ArgumentParser(
        prog="todo.app",
        description="待办事项新增服务（最小闭环：仅创建，POST /todos）",
    )
    parser.add_argument("--host", default=DEFAULT_HOST, help=f"监听地址（默认 {DEFAULT_HOST}）")
    parser.add_argument("--port", type=int, default=DEFAULT_PORT, help=f"监听端口（默认 {DEFAULT_PORT}）")
    parser.add_argument("--db", default=DEFAULT_DB, help="SQLite 数据库文件路径（默认 todo/todos.db）")
    return parser


def create_server(host: str, port: int, db_path: str) -> tuple[HTTPServer, TodoStore]:
    """组装依赖：初始化存储 -> 注入 handler -> 绑定端口。单线程 HTTPServer（见计划 D2）。"""
    store = TodoStore(db_path).init()
    server = HTTPServer((host, port), make_handler(store))
    return server, store


def main(argv: list[str] | None = None) -> int:
    logging.basicConfig(
        level=logging.INFO,
        format="%(asctime)s %(levelname)s %(name)s %(message)s",
    )
    args = build_parser().parse_args(argv)
    server, store = create_server(args.host, args.port, args.db)
    log.info("待办服务已启动: POST http://%s:%d/todos (db=%s)", args.host, args.port, args.db)
    try:
        server.serve_forever()
    except KeyboardInterrupt:
        log.info("收到中断信号，正在关闭")
    finally:
        server.server_close()
        store.close()
        log.info("已关闭")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
```

- [ ] **Step 4: 创建 `.gitignore`（根目录，新文件）**

```gitignore
# Python 运行时产物
__pycache__/
*.pyc

# 待办服务的 SQLite 运行时数据库（dima R5）
todo/todos.db
```

- [ ] **Step 5: 运行全量测试，确认通过**

Run: `python3 -m unittest todo.test_todo -v`
Expected: `Ran 47 tests ... OK`，退出码 0（14 + 8 + 19 + 2 + 4）。

- [ ] **Step 6: 真实启动冒烟（证明 `python3 -m todo.app` 可用，AC-1 的入口）**

Run（仓库根目录，逐条执行）:
```bash
python3 -m todo.app --help
python3 -m todo.app --port 8123 --db /tmp/todo-task4.db > /tmp/todo-task4.log 2>&1 &
echo $! > /tmp/todo-task4.pid
sleep 1
curl -sS -i -X POST http://127.0.0.1:8123/todos \
  -H 'Content-Type: application/json' \
  -d '{"title":"冒烟","description":"task4"}'
kill "$(cat /tmp/todo-task4.pid)"
rm -f /tmp/todo-task4.db /tmp/todo-task4.log /tmp/todo-task4.pid
```
Expected:
- `--help` 打印 `--host` / `--port` / `--db` 三个选项与默认值 `127.0.0.1` / `8000`；
- curl 输出首行 `HTTP/1.0 201 Created`，含 `Content-Type: application/json; charset=utf-8`，响应体为含 `id`/`title`/`description`/`created_at` 的 JSON；
- 日志文件含一行 `待办服务已启动: POST http://127.0.0.1:8123/todos`；
- 清理后仓库工作区无残留（`todo/todos.db` 未被创建，因为用了 `--db /tmp/...`）。

- [ ] **Step 7: Commit（由流水线执行；本节点只列清单）**

```bash
git add todo/app.py todo/test_todo.py .gitignore
git commit -m "feat(todo): add service entrypoint and ignore runtime db"
```

---

## Task 5: 验收回归 —— AC-1…AC-8 全量客观核验 + 交付清理

**Files:**
- Create: 无（本任务只验证；如发现缺陷，回到对应 Task 的实现文件修复后重跑）
- Modify: 无（**禁止**为了让验收通过而修改既有 `sort.go` / `review_test.go` / `*.md`）

**Interfaces:**
- Consumes: Task 1–4 的全部产物，命令行入口 `python3 -m todo.app`，测试入口 `python3 -m unittest todo.test_todo`。
- Produces: 一份可复核的验收证据（命令 + 实际输出），供代码评审节点引用。

- [ ] **Step 1: AC-7 全量自动化测试**

Run（仓库根目录）: `python3 -m unittest todo.test_todo -v`
Expected: `Ran 47 tests ... OK`，退出码 0。若失败：先修实现再重跑，**不得删改测试用例**；同一模块连续 2 次失败或单次 >120s 则按流水线降级协议转静态审查并记录 `[降级说明]`。

- [ ] **Step 2: 用交付契约的默认库与默认端口起真实服务**

```bash
rm -f todo/todos.db
python3 -m todo.app --port 8000 > /tmp/todo-ac.log 2>&1 &
echo $! > /tmp/todo-ac.pid
sleep 1
cat /tmp/todo-ac.log
```
Expected: 日志含 `待办服务已启动: POST http://127.0.0.1:8000/todos (db=<repo>/todo/todos.db)`；进程仍在运行（`kill -0 "$(cat /tmp/todo-ac.pid)"` 返回 0）。

- [ ] **Step 3: AC-1 / AC-3 / AC-4 / AC-5 / AC-6 逐条打点**

```bash
echo "== AC-1 新增成功 =="
curl -sS -o /tmp/ac1.json -w 'HTTP %{http_code}\n' -X POST http://127.0.0.1:8000/todos \
  -H 'Content-Type: application/json' -d '{"title":"写周报","description":"汇总进展"}'; cat /tmp/ac1.json; echo

echo "== AC-3 名称必填 =="
curl -sS -o /tmp/ac3.json -w 'HTTP %{http_code}\n' -X POST http://127.0.0.1:8000/todos \
  -H 'Content-Type: application/json' -d '{"title":"   ","description":"x"}'; cat /tmp/ac3.json; echo

echo "== AC-4 长度上限（title 101） =="
curl -sS -o /tmp/ac4a.json -w 'HTTP %{http_code}\n' -X POST http://127.0.0.1:8000/todos \
  -H 'Content-Type: application/json' -d "{\"title\":\"$(printf 'a%.0s' $(seq 101))\"}"; cat /tmp/ac4a.json; echo

echo "== AC-4 长度上限（description 1001） =="
curl -sS -o /tmp/ac4b.json -w 'HTTP %{http_code}\n' -X POST http://127.0.0.1:8000/todos \
  -H 'Content-Type: application/json' -d "{\"title\":\"ok\",\"description\":\"$(printf 'd%.0s' $(seq 1001))\"}"; cat /tmp/ac4b.json; echo

echo "== AC-5 非法 JSON =="
curl -sS -o /tmp/ac5.json -w 'HTTP %{http_code}\n' -X POST http://127.0.0.1:8000/todos \
  -H 'Content-Type: application/json' -d 'not-json'; cat /tmp/ac5.json; echo

echo "== AC-6 方法不允许 / 未知路径 =="
curl -sS -o /tmp/ac6a.json -w 'HTTP %{http_code}\n' http://127.0.0.1:8000/todos; cat /tmp/ac6a.json; echo
curl -sS -o /tmp/ac6b.json -w 'HTTP %{http_code}\n' http://127.0.0.1:8000/nope; cat /tmp/ac6b.json; echo

echo "== 进程存活（AC-5 不应打挂服务） =="
kill -0 "$(cat /tmp/todo-ac.pid)" && echo ALIVE
```

Expected（逐条判据）:
- AC-1：`HTTP 201`；`/tmp/ac1.json` 含非空 `id`（UUID4）、回显 `title`=`写周报`、`description`=`汇总进展`、`created_at` 形如 `2026-11-30T07:12:33Z`；**无** `error` 字段。
- AC-3：`HTTP 400`；`error.code`=`VALIDATION_FAILED`；`error.message` 与 `error.fields` 同为 `必填，trim 后长度 1-100`，即完整响应体为 `{"error": {"code": "VALIDATION_FAILED", "message": "必填，trim 后长度 1-100", "fields": [{"field": "title", "message": "必填，trim 后长度 1-100"}]}}`。
- AC-4（两条）：均 `HTTP 400`，`error.code`=`VALIDATION_FAILED`。
- AC-5：`HTTP 400`，`error.code`=`INVALID_JSON`；随后 `ALIVE` 必须打印。
- AC-6：`GET /todos` → `HTTP 405` + `error.code`=`METHOD_NOT_ALLOWED`；`GET /nope` → `HTTP 404` + `error.code`=`NOT_FOUND`；两者响应体均为 `{"error":{...}}` 结构。

- [ ] **Step 4: 校验失败不得污染数据库（AC-3 / AC-4 的“不落库”判据）**

```bash
python3 -c "import sqlite3;print(sqlite3.connect('todo/todos.db').execute('SELECT COUNT(*) FROM todos').fetchone()[0])"
```
Expected: 打印 `1`（只有 AC-1 那一条成功记录）。

- [ ] **Step 5: AC-2 重启后数据仍在（用 python3，不用 sqlite3 CLI，见 D1）**

```bash
kill "$(cat /tmp/todo-ac.pid)"; sleep 1
python3 -c "import sqlite3;print(sqlite3.connect('todo/todos.db').execute('SELECT id,title,description,created_at FROM todos').fetchall())"
python3 -m todo.app --port 8000 >> /tmp/todo-ac.log 2>&1 &
echo $! > /tmp/todo-ac.pid
sleep 1
curl -sS -o /dev/null -w 'restart-smoke HTTP %{http_code}\n' http://127.0.0.1:8000/todos
```
Expected: 第一次 `python3 -c` 打印的元组与 `/tmp/ac1.json` 的四个字段完全一致（证明已落盘）；重启后 `GET /todos` 仍稳定返回 `HTTP 405`（服务恢复且路由契约不变）。

- [ ] **Step 6: AC-8 既有代码零影响**

Run: `git status --porcelain`
Expected: 只出现新增项，形如
```
?? .gitignore
?? .agents/20261130-目标_帮助用户记录日常待办事项_核心功能/plan.md
?? todo/
```
（`.agents/…/dima.md` 与 `run_context.json` 由上游节点产生，可能显示为已提交或修改，均不属本计划改动。）
必须确认 `sort.go`、`review_test.go`、`README.md`、`test0817.md`、`test2.md` **不在**列表中；另跑 `git diff --stat -- sort.go review_test.go README.md` 应输出为空。

- [ ] **Step 7: 清理运行时产物（保留源码与测试）**

```bash
kill "$(cat /tmp/todo-ac.pid)" 2>/dev/null
rm -f todo/todos.db /tmp/ac1.json /tmp/ac3.json /tmp/ac4a.json /tmp/ac4b.json /tmp/ac5.json /tmp/ac6a.json /tmp/ac6b.json /tmp/todo-ac.log /tmp/todo-ac.pid
find . -name '__pycache__' -type d -prune -exec rm -rf {} +
git status --porcelain
```
Expected: 无遗留进程占用 8000 端口；`git status --porcelain` 中不再出现 `todo/todos.db`（该文件已被删除且已 gitignore）。

- [ ] **Step 8: Commit（由流水线执行；本节点只列清单）**

```bash
git add todo/ .gitignore
git commit -m "test(todo): verify create-todo acceptance criteria AC-1..AC-8"
```

---

## Self-Review

### 1. Spec coverage（dima.md v1.0 每条要求 → 对应任务）

| 规格来源 | 要求 | 实现任务 / 步骤 | 自动化证据 |
| --- | --- | --- | --- |
| 6.2 / A11 | `domain.py`：实体 + 校验 + 系统字段生成 | Task 1 Step 4 | `DomainValidateTest`（14 例） |
| 6.2 / A2 | `storage.py`：SQLite 建表 + 写入，屏蔽 SQL | Task 2 Step 3 | `StorageTest`（8 例） |
| 6.2 / A8 | `api.py`：路由、JSON 编解码、统一错误体、无业务规则 | Task 3 Step 3 | `ApiEndToEndTest`（19 例） |
| 6.2 / A10 | `app.py`：组装 + `--port/--db` + 启动/优雅退出 | Task 4 Step 3 | `AppTest`（4 例）+ Step 6 curl 冒烟 |
| 6.3 | 表结构 `todos(id, title, description, created_at)`，首次自动建表 | Task 2 Step 3 `SCHEMA` | `test_init_creates_todos_table` / `test_init_creates_contract_columns` / `test_init_is_idempotent_on_existing_db` |
| 6.4 | `POST /todos` → 201 + 完整实体 | Task 3 Step 3 `do_POST` | `test_post_valid_todo_returns_201_with_full_entity`；AC-1（Task 5 Step 3） |
| 6.4 | 400 `VALIDATION_FAILED` + `fields` | Task 3 `validate` 分支 | `test_post_blank_title_returns_400_and_does_not_persist`；AC-3 / AC-4 |
| 6.4 | 400 `INVALID_JSON`（非法 JSON / 空体 / 超限 / Content-Type） | Task 3 `_read_json_body` | `test_post_invalid_json…` / `test_post_empty_body…` / `test_post_oversized_body…` / `test_post_wrong_content_type…`；AC-5 |
| 6.4 | 404 `NOT_FOUND`、405 `METHOD_NOT_ALLOWED` | Task 3 `_reject_non_post` + `do_POST` 路径判断 | `test_post_unknown_path_returns_404` / `test_get_todos_returns_405` / `test_delete_todos_returns_405` / `test_get_unknown_path_returns_404`；AC-6 |
| 6.4 / 6.5 | 500 `STORAGE_ERROR`，堆栈只进日志、进程不退出 | Task 3 `except Exception` 分支 | `StorageErrorTest`（2 例） |
| 6.5 | 先校验后落库，无脏数据 | Task 3 顺序：`_read_json_body` → `validate` → `save` | 所有 400 用例均断言 `_count_rows() == 0`；Task 5 Step 4 |
| 6.5 | 未知 JSON 字段忽略、`description` 缺省为空串 | Task 1 `validate` | `test_unknown_fields_are_ignored` / `test_missing_description_defaults_to_empty_string` |
| A4 / A5 | `id` = UUID4；`created_at` = UTC ISO-8601，服务端生成 | Task 1 `validate` / `utc_now_iso` | `UUID4_RE` / `CREATED_AT_RE` 断言；`test_duplicate_titles_get_different_ids` |
| A6 | 允许 `title` 重复（无唯一约束） | Task 2 `SCHEMA`（仅 `id` 为 PK） | `test_duplicate_titles_are_allowed` |
| A7 | 不引入 `done/status/deadline/priority/tag` | Task 2 `SCHEMA` 四列固定 | `test_init_creates_contract_columns` 断言列集合恰为 4 列 |
| A9 | 单进程串行写入，不做分布式锁 | Task 4 `HTTPServer`（单线程，D2） | `AppTest` 走真实 `create_server` 路径 |
| A10 / 10.1 | `python3 -m todo.app --port 8000`，默认 `127.0.0.1` | Task 4 `DEFAULT_HOST/DEFAULT_PORT/main` | `test_parser_defaults_match_delivery_contract`；Task 4 Step 6、Task 5 Step 2 |
| A12 | 标准库 `unittest`，单元 + 端到端 | Task 1–4 `todo/test_todo.py` | AC-7：`python3 -m unittest todo.test_todo -v` → `Ran 47 tests ... OK` |
| R5 | `todo/todos.db` 不入库 | Task 4 Step 4 `.gitignore` | Task 5 Step 6/7 的 `git status --porcelain` 判据 |
| S5 / 10.1 | 不改动既有文件 | Global Constraints + Task 5 Step 6 | `git diff --stat -- sort.go review_test.go README.md` 输出为空（AC-8） |
| 第 7 节 | Out of Scope 全部不做 | 各任务均未出现 GET 列表 / PUT / DELETE / 鉴权 / 前端 | `test_get_todos_returns_405`、`test_delete_todos_returns_405` 反向锁定范围 |

**缺口检查结论：无缺口。** dima.md 第 8 节 AC-1…AC-8 全部有对应步骤（AC-1→T5S3、AC-2→T5S5、AC-3→T5S3、AC-4→T5S3、AC-5→T5S3、AC-6→T5S3、AC-7→T5S1、AC-8→T5S6），且每条都同时具备「自动化测试」与「真实 HTTP 冒烟」双重证据。

### 2. Placeholder scan

- 占位表述扫描（已逐行核对）：全文不存在任何「待定 / 后续补充 / 稍后实现 / 参照某任务同理」这类中英文占位写法，也不存在「只说要做什么却不给代码」的步骤。
- 全文出现的 `todo` / `Todo` / `todos` 均为**业务标识符与目录名**（`todo/domain.py`、`class Todo`、表 `todos`），不是待办占位符。
- 每个改代码的步骤都给出了完整可粘贴的实现/测试代码；每个验证步骤都给出了精确命令与预期输出（含具体状态码、具体错误码、具体用例数）。
- 所有被引用的符号都在某个任务中定义（见下表），无“凭空出现的类型/函数”。

### 3. Type consistency（跨任务符号一致性核对）

| 符号 | 定义处 | 使用处 | 一致性 |
| --- | --- | --- | --- |
| `Todo(id: str, title: str, description: str, created_at: str)`（frozen dataclass） | T1 `domain.py` | T2 `storage.save` 取 4 个属性；T3 `api` 调 `to_dict()`；T1–T4 测试 | ✅ 字段名与顺序全程一致 |
| `Todo.to_dict() -> dict[str, str]` | T1 | T3 `do_POST` 201 响应体 | ✅ |
| `ValidationError(field: str, message: str)`，`.code`、`.to_fields()` | T1 | T3 `except ValidationError` → `error_body(exc.code, exc.message, exc.to_fields())` | ✅ 属性名与返回结构一致 |
| `validate(payload: object) -> Todo` | T1 | T3 `do_POST`；T2/T3/T4 测试造数据 | ✅ 入参是已反序列化对象（不是原始字节） |
| `TITLE_RULE = "必填，trim 后长度 1-100"` / `DESCRIPTION_RULE = "选填，trim 后长度 0-1000"` | T1 | T1 单测、T3 端到端断言、Task 5 AC-3 预期输出 | ✅ 三处字面量完全相同 |
| `utc_now_iso() -> str`（`%Y-%m-%dT%H:%M:%SZ`） | T1 | T1 `validate`；测试 `CREATED_AT_RE` | ✅ |
| `TodoStorage` Protocol：`save(todo: Todo) -> None` | T2 | T3 `make_handler(store: TodoStorage)`；T3 `BrokenStore` 故障桩 | ✅ 仅需 `save`，桩对象满足结构化子类型 |
| `TodoStore(db_path).init() -> "TodoStore"` / `.save()` / `.close()` / `.db_path` | T2 | T2 测试、T3 `ApiEndToEndTest.setUp`、T4 `create_server` | ✅ `init()` 返回自身，可链式 |
| `SCHEMA` / `INSERT_SQL` | T2 | 仅 `storage.py` 内部 | ✅ SQL 不外泄到 api/domain |
| `make_handler(store) -> type[BaseHTTPRequestHandler]` | T3 | T3 测试 `start_server`、T4 `create_server` | ✅ |
| `error_body(code, message, fields=None) -> dict` | T3 | 仅 `api.py` 内部（NOT_FOUND / METHOD_NOT_ALLOWED / INVALID_JSON / VALIDATION_FAILED / STORAGE_ERROR） | ✅ 五个 code 与 dima 6.4 表格逐一对应 |
| `BodyError(code, message)`；`RESOURCE_PATH="/todos"`；`MAX_BODY_BYTES=65536` | T3 | 仅 `api.py` 内部 | ✅ 64KB 上限与 dima 6.5 一致 |
| `create_server(host, port, db_path) -> tuple[HTTPServer, TodoStore]` | T4 | T4 `main`、`AppTest`（均以二元组解包） | ✅ 返回元数一致 |
| `build_parser()` / `DEFAULT_HOST` / `DEFAULT_PORT` / `DEFAULT_DB` / `main(argv) -> int` | T4 | T4 测试与命令行契约 | ✅ |
| 测试工具 `start_server(store) -> (server, thread, base_url)` / `stop_server(server, thread)` / `send_request(method, url, body=None, content_type=...) -> (int, dict)` | T3 Step 1 | T3 `ApiEndToEndTest`、`StorageErrorTest`；T4 `AppTest` | ✅ T4 直接复用，未重复定义 |
| 测试正则 `UUID4_RE` / `CREATED_AT_RE` | T1 Step 1（模块级） | T1、T3 用例 | ✅ 模块级定义，后续任务不需重复声明 |

用例计数复核：Task 1 后 14 → Task 2 后 22 → Task 3 后 43 → Task 4 后 47，与各 Step 的 `Ran N tests` 预期一致。

### 4. 已知风险与应对（执行时注意）

| # | 风险 | 应对 |
| --- | --- | --- |
| P1 | 8000 端口被占用 | Task 5 Step 2 前先 `python3 -c "import socket;s=socket.socket();print(s.connect_ex(('127.0.0.1',8000)))"`；非 0 表示空闲。若被占用，改用 `--port 8123` 并同步替换该任务内所有 URL（不影响契约） |
| P2 | `curl` 不可用 | 用 Step 3 的等价 `python3 -c` + `urllib.request` 替代；`ApiEndToEndTest` 已覆盖同样断言，AC 判据不变 |
| P3 | `sqlite3` CLI 缺失 | 已规避：全计划一律用 `python3 -c` / heredoc 读库（D1） |
| P4 | 端到端用例偶发端口/线程时序问题 | `start_server` 用端口 0 由 OS 分配；线程 `daemon=True`；`stop_server` 先 `shutdown()` 再 `join(timeout=5)` |
| P5 | 验证耗时超预算 | 全量单测预期 < 10s；若同模块连续 2 次失败或单次 >120s，按流水线降级协议转静态审查并输出 `[降级说明]`，禁止反复换参重试 |

### 5. 计划可执行性实测（本节点已完成的 dry-run 证据）

本计划的全部代码块已被机械抽取到仓库外的临时目录 `/tmp/plancheck/repo4`（**未在本仓库创建任何 `todo/` 文件**，符合只读节点约束），按 Task 1→4 的顺序逐阶段真实执行：

| 阶段 | 命令 | 实测结果 |
| --- | --- | --- |
| Task 1 后 | `python3 -m unittest todo.test_todo -v` | `Ran 14 tests ... OK`，退出码 0 ✅ |
| Task 2 后 | 同上 | `Ran 22 tests ... OK`，退出码 0 ✅ |
| Task 3 后 | 同上 | `Ran 43 tests ... OK`，退出码 0 ✅ |
| Task 4 后 | 同上 | `Ran 47 tests ... OK`，退出码 0 ✅（耗时约 11–14s） |
| Task 5 冒烟 | `python3 -m todo.app --port 8000` + `curl`（curl 8.5.0 实测可用） | AC-1 → `HTTP 201` + `{"id": "<uuid4>", "title": "写周报", "description": "汇总进展", "created_at": "2026-11-30T07:39:20Z"}`；AC-3 → `HTTP 400` `VALIDATION_FAILED`；AC-4（title 101 / description 1001）→ 均 `HTTP 400`；AC-5 → `HTTP 400` `INVALID_JSON` 且进程 `ALIVE`；AC-6 → `GET /todos` `HTTP 405`、`GET /nope` `HTTP 404`；库中行数恰为 `1`；kill 后重启，`python3 -c` 查回同一行（AC-2 ✅），重启后 `GET /todos` 仍 `HTTP 405` ✅ |

dry-run 中发现并已修正的**真实缺陷 1 处**：`TodoStore.init()` 若按常规写法 `sqlite3.connect(db_path)`，则连接创建线程与 `serve_forever()` 线程不一致，`save()` 会抛 `sqlite3.ProgrammingError`，被 `api` 的 `except Exception` 吞成 500 —— 实测表现为 3 条 201 用例（Task 3 两条 + Task 4 一条）全部失败。修正方式：连接时显式传 `check_same_thread=False`（单线程串行访问，安全；已写入 Task 2 Step 3 代码、决策 D2 与 Task 3 Step 5 排查表）。修正后 47/47 全通过。

结论：本计划中的代码、命令与预期输出**均为实测值**，下游节点可直接照抄执行，无需再做设计决策。

---

## Execution Handoff（流水线全自动模式：已代为决策，不提问）

计划已保存至 `.agents/20261130-目标_帮助用户记录日常待办事项_核心功能/plan.md`。

本节点是「实施计划」节点，**不执行任何编码**；下游编码实现节点按下列既定方式推进：

1. **执行方式（默认）**：Inline Execution（`superpowers:executing-plans`），按 Task 1 → 2 → 3 → 4 → 5 顺序执行，每个 Task 以其 “运行测试并确认通过” 步骤作为检查点；若调度器支持子代理，可等价切换为 `superpowers:subagent-driven-development`（每 Task 派发新 subagent，Task 间做两阶段评审）。两种方式的验收判据完全相同。
2. **Git 策略**：计划中的 Commit 步骤仅给出建议提交信息与文件清单；执行节点**不得**自行执行任何 Git 写操作，提交由流水线统一完成（硬约束优先于技能惯例，见 D8）。
3. **变更红线**：只允许新增 `todo/` 与 `.gitignore`；`sort.go`、`review_test.go`、`README.md`、`test0817.md`、`test2.md` 保持字节不变。
4. **完成定义**：`python3 -m unittest todo.test_todo -v` 输出 `Ran 47 tests ... OK` 且退出码 0，并在 Task 5 Step 3–Step 6 取得 AC-1…AC-8 的真实命令输出证据（不允许仅凭“看起来对”声明通过）。
5. **遇分歧的处理**：若实现过程中发现 dima.md 第 10.1 节锁定值与现实冲突（例如必须引入三方依赖才能完成），**停止并回到需求澄清节点补充澄清**，不得自行变更接口契约或扩大范围。

---

## 变更记录

| 日期 | 版本 | 内容 |
| --- | --- | --- |
| 2026-11-30 | v1.0 | 基于 dima.md v1.0（用户已确认 Python 3 标准库 + SQLite + 仅后端接口）产出实施计划：Global Constraints、上游契约速查、File Structure、8 条设计决策（D1–D8）、5 个 TDD 任务（domain / storage / api / app+gitignore / AC 回归）共 47 个自动化用例与全部 AC-1…AC-8 的真实验证命令，附 Self-Review（覆盖映射、占位符扫描、类型一致性）与 5 项执行风险应对。 |
| 2026-11-30 | **v1.1（定稿）** | 完成计划可执行性 dry-run（仓库外临时目录，未在仓库内生成任何代码文件）：4 个阶段单测实测 `Ran 14 / 22 / 43 / 47 tests ... OK`，Task 5 的 curl 冒烟实测 AC-1…AC-6 状态码与响应体、AC-2 重启持久化全部符合预期。修正 1 处真实缺陷：`TodoStore.init()` 需 `sqlite3.connect(db_path, check_same_thread=False)`，否则连接跨线程导致 201 路径全部退化为 500（已同步更新 Task 2 Step 3 代码、决策 D2、Task 3 Step 5 排查表）；补充 Task 5 Step 3 中 AC-3 完整响应体字面量与 Self-Review 第 5 节 dry-run 证据。 |
