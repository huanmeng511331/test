package todo

import (
	"testing"
	"time"
)

func TestStoreAddCreatesTodo(t *testing.T) {
	s := NewStore()

	got := s.Add("写周报", "整理本周进展并同步给团队")

	if got.ID != "todo-000001" {
		t.Errorf("expected ID %q, got %q", "todo-000001", got.ID)
	}
	if got.Name != "写周报" {
		t.Errorf("expected Name %q, got %q", "写周报", got.Name)
	}
	if got.Description != "整理本周进展并同步给团队" {
		t.Errorf("expected Description %q, got %q", "整理本周进展并同步给团队", got.Description)
	}
	if got.CreatedAt.IsZero() {
		t.Error("expected non-zero CreatedAt")
	}
	if elapsed := time.Since(got.CreatedAt); elapsed < 0 || elapsed > time.Minute {
		t.Errorf("CreatedAt should be within the last minute, got %v", elapsed)
	}
}

func TestStoreAddAssignsSequentialIDs(t *testing.T) {
	s := NewStore()

	first := s.Add("买咖啡豆", "")
	second := s.Add("订会议室", "周四下午 2 点")

	if first.ID != "todo-000001" || second.ID != "todo-000002" {
		t.Errorf("expected sequential IDs todo-000001/todo-000002, got %q/%q", first.ID, second.ID)
	}
}

func TestStoreAddEmptyDescriptionAllowed(t *testing.T) {
	s := NewStore()

	got := s.Add("设置日历提醒", "")

	if got.Description != "" {
		t.Errorf("expected empty Description, got %q", got.Description)
	}
}

func TestStoreAddConcurrentHasNoDuplicateIDs(t *testing.T) {
	s := NewStore()

	const n = 50
	ids := make(chan string, n)
	for i := 0; i < n; i++ {
		go func() {
			ids <- s.Add("并发事项", "并发写入测试").ID
		}()
	}

	seen := make(map[string]bool, n)
	for i := 0; i < n; i++ {
		id := <-ids
		if seen[id] {
			t.Fatalf("duplicate ID %q under concurrent Add", id)
		}
		seen[id] = true
	}
}
