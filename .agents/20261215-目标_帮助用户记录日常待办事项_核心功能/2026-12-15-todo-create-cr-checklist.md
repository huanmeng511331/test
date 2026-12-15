# 2026-12-15 todo-create Code Review Checklist

- Change: 20261215-目标_帮助用户记录日常待办事项_核心功能
- Commit: ec8ea69（基线 de038a1 系分设计）
- 技术栈：Go（module todoapp，go 1.21）。无 `.java` 文件，按技能 Java 守卫应终止；因任务要求交付报告，沿用同套 checklist 语义核对 Go。
- 自动化预扫：`scan-all-rules.sh internal/todo docs/ARCHITECTURE.md docs/modules/todo/README.md sql/todo_item.sql go.mod` → `No findings. 52/222 rules scanned`
- 构建/单测：`go vet ./internal/todo/` ✅；`go test ./internal/todo/ -v` 9/9 PASS ✅；`go build ./...` ❌ 因仓库既有根目录 `package main` 无 `main`（变更范围外）

## 执行队列（Step 1）

| # | 文件 | 状态 |
|---|------|------|
| 1 | internal/todo/model.go | ⚠️ 已审有问题（P2-4） |
| 2 | internal/todo/errors.go | ✅ 已审 |
| 3 | internal/todo/repository.go | ⚠️ 已审有问题（P0-1/P1-3） |
| 4 | internal/todo/service.go | ⚠️ 已审有问题（P0-3/P1-1/P1-4） |
| 5 | internal/todo/controller.go | ⚠️ 已审有问题（P0-2/P1-2/P2-1/P2-2） |
| 6 | internal/todo/service_test.go | ⚠️ 已审有问题（P2-6） |
| 7 | sql/todo_item.sql | ⚠️ 已审有问题（P2-3） |
| 8 | docs/ARCHITECTURE.md | ✅ 已审（描述与当前实现一致，未覆盖缺失项见 P2-5） |
| 9 | docs/modules/todo/README.md | ✅ 已审 |
| 10 | .agents/.../impl.md | ⚠️ 已审有问题（P2-5） |

## Step 2 功能（REQ）

- [x] REQ-1 F01 新增待办事项 → 校验 R01-R03/R05 通过；R04 已实现；MySQL 落库 ❌（P0-1）
- [x] REQ-2 F02 创建结果反馈 → 出参字段/格式 ✅；code 类型 ⚠️（P1-2）；W01 HTTP 入口 ❌（P0-2）
- [x] REQ-3 异常场景与边界 → 错误码 ✅；空 body/超时 ⚠️/❌（P1-3）
- [x] REQ-4 表结构 todo_item → 字段/索引 ✅；主键约束名 ⚠️（P2-3）
- [x] REQ-5 非功能（安全/监控/变更三板斧）→ 监控 ❌（P1-4）、开关 ❌（P0-3）、登录态 ⚠️（P0-2）
- [x] REQ-6 impl.md 一致性 → ⚠️（P2-5）

## Step 3 可读性（A1-A7）

- [x] A1/A2/A3 Java 语法层 `N/A(非 Java)`；`gofmt -l` 无差异
- [x] A4 命名 ✅
- [x] A5 编码实践 ✅（无空 catch）
- [x] A6 注释/清晰度 ✅
- [x] A7 一致性 ⚠️ controller 重复校验（P2-1）；interface{} 无类型约束（P2-2）

## Step 4 可靠性（G/S/B/M/I）

- [x] G17.1 开关缺失 → ❌ P0-3
- [x] G16.2 异常无日志 → ❌ P1-1
- [x] G16.1 无埋点 → ❌ P1-4（清单 P0，评审降级 P1 跟踪）
- [x] G9.2 无超时 → ❌ P1-3
- [x] G11.2 边界等值用例缺失 → ⚠️ P2-6
- [x] G1/G2/G3/G4/G5/G6/G7/G12/G13/G15 → N/A 或未命中（G2 幂等按系分 5.1.3.1 豁免）
- [x] G8.1 错误路径无兜底可观测 → 归入 P1-1
- [x] G14.2 tenant 来源不可控 → ✅（tenant 仅来自 TenantContext；HTTP 绑定归 P0-2）
- [x] S8.1 鉴权/归属绑定 → 归入 P0-2
- [x] S1.x SQL 注入 → N/A（无 SQL 实现，P0-1 落地时复核）
- [x] S2.x/S3-S7/S9/S10 → 未命中或 N/A
- [x] B/M/I 预扫无命中（52/222），LLM 复核无新增

## Step 5 自定义扩展

- [x] N/A(未启用自定义规则)

## 计数

| P0 | P1 | P2 |
|----|----|-----|
| 3 | 4 | 6 |

> 说明：P2 计数按报告 §2 汇总口径（P2-1..P2-6 含合并项）。
