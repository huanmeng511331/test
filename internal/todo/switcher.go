package todo

import (
	"os"
	"strconv"
	"strings"
)

// ConfigSwitcher reads the emergency switch from a local config file on every
// call so operators can close the feature without a redeploy (design 7.3).
// Any read error falls back to enabled to avoid breaking the main flow (R01).
type ConfigSwitcher struct {
	path string
}

// NewConfigSwitcher builds a switch backed by path.
func NewConfigSwitcher(path string) *ConfigSwitcher {
	return &ConfigSwitcher{path: path}
}

// CreateEnabled returns whether creation is enabled. Supported file contents:
// "true"/"false" or "create_enabled=true|false". Missing/invalid file = true.
func (s *ConfigSwitcher) CreateEnabled(tenantID int64) bool {
	if s == nil || s.path == "" {
		return true
	}
	raw, err := os.ReadFile(s.path)
	if err != nil {
		return true // read failure falls back to enabled (design 7.3/R01)
	}
	value := strings.TrimSpace(string(raw))
	value = strings.TrimPrefix(value, "create_enabled=")
	value = strings.ToLower(strings.TrimSpace(value))
	switch value {
	case "false", "0", "off", "disabled":
		return false
	case "true", "1", "on", "enabled":
		return true
	default:
		return true
	}
}

// ParseIntEnv reads a positive integer env var with a fallback.
func ParseIntEnv(key string, fallback int) int {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return fallback
	}
	value, err := strconv.Atoi(raw)
	if err != nil || value <= 0 {
		return fallback
	}
	return value
}
