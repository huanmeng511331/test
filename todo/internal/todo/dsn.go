package todo

import (
	"time"

	"github.com/go-sql-driver/mysql"
)

// ApplyDSNTimeouts 为 MySQL DSN 补齐连接、读、写超时，避免数据库卡死阻塞请求。
// 若 DSN 解析失败或已显式配置对应超时，则保留原值。
func ApplyDSNTimeouts(dsn string, timeout time.Duration) string {
	cfg, err := mysql.ParseDSN(dsn)
	if err != nil {
		return dsn
	}
	if cfg.Timeout == 0 {
		cfg.Timeout = timeout
	}
	if cfg.ReadTimeout == 0 {
		cfg.ReadTimeout = timeout
	}
	if cfg.WriteTimeout == 0 {
		cfg.WriteTimeout = timeout
	}
	return cfg.FormatDSN()
}
