package todo

import "strings"

// SwitchTodoCreateEnabled 新增待办接口应急开关，见系分 7.3。
const SwitchTodoCreateEnabled = "todo.create.enabled"

// EnvTodoCreateEnabled 应急开关对应的环境变量名，值为 false/0/off/no 时关闭。
const EnvTodoCreateEnabled = "TODO_CREATE_ENABLED"

// FeatureSwitch 应急开关接口，后续可替换为平台统一开关框架实现。
type FeatureSwitch interface {
	// Enabled 返回指定开关是否开启。
	Enabled(key string) bool
}

// EnvFeatureSwitch 基于环境变量的开关实现，未配置时默认开启。
type EnvFeatureSwitch struct {
	Lookup func(string) (string, bool)
}

// Enabled 实现 FeatureSwitch。
func (s EnvFeatureSwitch) Enabled(key string) bool {
	if key != SwitchTodoCreateEnabled {
		return true
	}
	var raw string
	if s.Lookup != nil {
		raw, _ = s.Lookup(EnvTodoCreateEnabled)
	}
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "false", "0", "off", "no":
		return false
	default:
		return true
	}
}
