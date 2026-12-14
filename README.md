Hello World
511331
test

## 人力资源管理（hrm）

本仓库在 `hrm/` 子包中以纯标准库（Go 1.21）实现一套内存版人力资源管理系统，模块名为 `hrm-demo`。

### 包结构

| 文件 | 说明 |
| --- | --- |
| `hrm/errors.go` | 导出哨兵错误（`ErrNotFound`、`ErrDuplicateNo`、`ErrInvalidInput`、`ErrLeaveOverlap` 等），调用方用 `errors.Is` 判断 |
| `hrm/employee.go` | 员工模型与 CRUD 服务 `EmployeeService` |
| `hrm/department.go` | 部门树与 `DepartmentService`（含 `Tree`/`Ancestors`/`EmployeesIn`） |
| `hrm/personnel.go` | 人事异动服务 `PersonnelService`（入职 `Hire`、调岗 `Transfer`、晋升 `Promote`、离职 `Resign` 及异动历史） |
| `hrm/attendance.go` | 打卡与考勤服务 `AttendanceService`（`PunchIn`/`PunchOut`/`Daily`/`Month`） |
| `hrm/leave.go` | 请假服务 `LeaveService`（申请、审批、驳回、撤销、年假余额） |
| `hrm/payroll.go` | 薪资服务 `PayrollService`（薪资结构、工资条生成、月度结算） |
| `hrm/cmd/hrmdemo/main.go` | 端到端演示 CLI，串联全部服务 |

### 核心服务

| 服务 | 构造函数 | 主要能力 |
| --- | --- | --- |
| `EmployeeService` | `NewEmployeeService()` | 员工增删改查、按部门/状态/关键字筛选 |
| `DepartmentService` | `NewDepartmentService()` | 部门树维护、移动、删除校验、祖先查询、递归成员查询 |
| `PersonnelService` | `NewPersonnelService(employees, departments)` | 入职、调岗、晋升、离职与异动历史 |
| `AttendanceService` | `NewAttendanceService(employees, workStart, workEnd)` | 上下班打卡、单日考勤、月度汇总（迟到/早退/缺勤） |
| `LeaveService` | `NewLeaveService(employees, annualAllowanceDays)` | 请假申请与审批、重叠校验、年假余额 |
| `PayrollService` | `NewPayrollService(employees, leaves)` | 薪资结构设置、工资条生成、月度薪资批量结算 |

所有服务均为并发安全（内部 `sync.RWMutex`），返回值均为副本，ID 由服务内部自增生成。

### 运行方式

```bash
# 运行全部 HRM 单元测试
go test ./hrm/...

# 运行端到端演示（确定性输出，固定日期）
go run ./hrm/cmd/hrmdemo
```

> 注意：根目录 `review_test.go` 含故意的除零错误，会导致根包 `go test ./...` 失败；这是仓库既有状态，验证 HRM 时请只运行 `./hrm/...`。

### 金额与日期约定

- **金额**：统一使用 `int64` 表示**分（cents）**，字段名以 `Cents` 结尾，薪资计算全程不发生浮点运算。演示中按 `Gross - Deduction - Tax` 得出 `Net`。
- **日期**：所有业务日期使用 `time.Time` 的 **UTC 日粒度**（`time.Date(y, m, d, 0, 0, 0, 0, time.UTC)`），由内部 `dayOf` 归一化；打卡时间才保留具体时分。
- **薪资规则（演示用）**：个税为固定 3% 简化税率（`Taxable * 3 / 100`，向下取整），不是真实累进税率；请假/加班不参与折算。`PayrollService` 形参 `leaves` 仅用于依赖校验，当前计算不使用请假数据。真实薪资核算需替换该规则。
