// Package todo 实现待办事项模块（系分 5.1）：
// 最小闭环仅提供“新增待办事项”（F01），分层为 Handler → Service → Repository。
// 交互层表单页见 internal/webconsole，进程入口见 cmd/todo-server。
package todo

import "time"

// TodoItem 待办事项记录，对应数据表 todo_item（系分 5.1.1.1）。
type TodoItem struct {
	ID          int64     // id：系统自增主键
	Title       string    // title：事项名称，去除首尾空白后 1~128 字符（R01）
	Description string    // description：事项描述，选填，≤2048 字符，缺省视为空（R02）
	CreatorID   string    // creator_id：创建人内部用户标识，取自登录态（R03）
	GmtCreate   time.Time // gmt_create：创建时间，服务端逻辑维护
	GmtModified time.Time // gmt_modified：修改时间，服务端逻辑维护
}
