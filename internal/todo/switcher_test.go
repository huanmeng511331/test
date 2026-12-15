package todo

import (
	"os"
	"path/filepath"
	"testing"
)

func TestConfigSwitcherReadsFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "switch.txt")

	if err := os.WriteFile(path, []byte("false"), 0o600); err != nil {
		t.Fatalf("write switch file: %v", err)
	}
	if NewConfigSwitcher(path).CreateEnabled(0) {
		t.Fatalf("false config should disable create")
	}
	if err := os.WriteFile(path, []byte("create_enabled=true"), 0o600); err != nil {
		t.Fatalf("write switch file: %v", err)
	}
	if !NewConfigSwitcher(path).CreateEnabled(0) {
		t.Fatalf("true config should enable create")
	}
}

func TestConfigSwitcherFallsBackToEnabled(t *testing.T) {
	if !NewConfigSwitcher(filepath.Join(t.TempDir(), "missing")).CreateEnabled(0) {
		t.Fatalf("missing config must fall back to enabled")
	}
	if !NewConfigSwitcher("").CreateEnabled(0) {
		t.Fatalf("empty path must fall back to enabled")
	}
}
