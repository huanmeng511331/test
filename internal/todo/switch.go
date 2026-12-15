package todo

import (
	"os"
	"strconv"
	"strings"
)

// createEnabledEnv 创建入口开关环境变量（系分 7.3：todo.create.enabled，秒级生效）。
const createEnabledEnv = "TODO_CREATE_ENABLED"

// CreateEnabled 读取创建入口开关：环境变量缺省视为开启；显式配置 false/0 时关闭。
// 每次调用实时读取环境变量（或配置中心下发值），支持开关免发版、秒级止血（系分 7.3 可应急）。
func CreateEnabled() bool {
	value := strings.TrimSpace(os.Getenv(createEnabledEnv))
	if value == "" {
		return true
	}
	enabled, err := strconv.ParseBool(value)
	return err == nil && enabled
}
