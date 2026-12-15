package todo

import (
	"context"
	"errors"
	"net/http"
	"testing"
	"time"
)

// ==================== AddItem（S01）测试 ====================

func TestAddItemShouldReturnIDAndGmtCreateWhenInsertSucceeds(t *testing.T) {
	// Arrange
	repo := &fakeRepository{}
	svc := newFixedService(repo)
	req := AddItemRequest{Title: "整理季度汇报材料", Description: "汇总10-12月数据，输出PPT初稿", CreatorID: "u10001"}

	// Act
	result, err := svc.AddItem(context.Background(), req)

	// Assert
	if err != nil {
		t.Fatalf("AddItem() error = %v, want nil", err)
	}
	if result.ID != 10001 {
		t.Errorf("result.ID = %d, want 10001", result.ID)
	}
	wantTime := time.Date(2026, 12, 15, 10, 30, 0, 0, time.UTC)
	if !result.GmtCreate.Equal(wantTime) {
		t.Errorf("result.GmtCreate = %v, want %v", result.GmtCreate, wantTime)
	}
	if repo.insertCalls != 1 {
		t.Errorf("repo.insertCalls = %d, want 1", repo.insertCalls)
	}
	saved := repo.lastItem
	if saved.Title != req.Title {
		t.Errorf("saved.Title = %q, want %q", saved.Title, req.Title)
	}
	if saved.Description != req.Description {
		t.Errorf("saved.Description = %q, want %q", saved.Description, req.Description)
	}
	if saved.CreatorID != req.CreatorID {
		t.Errorf("saved.CreatorID = %q, want %q（登录态注入，R03）", saved.CreatorID, req.CreatorID)
	}
	if !saved.GmtCreate.Equal(wantTime) {
		t.Errorf("saved.GmtCreate = %v, want %v", saved.GmtCreate, wantTime)
	}
	if !saved.GmtModified.Equal(wantTime) {
		t.Errorf("saved.GmtModified = %v, want %v（与创建时间一致）", saved.GmtModified, wantTime)
	}
}

func TestAddItemShouldReturnUnauthorizedWhenCreatorIDBlank(t *testing.T) {
	// Arrange
	repo := &fakeRepository{}
	svc := newFixedService(repo)

	// Act
	_, err := svc.AddItem(context.Background(), AddItemRequest{Title: "买咖啡豆"})

	// Assert
	assertBizError(t, err, CodeUnauthorized, http.StatusUnauthorized)
	if repo.insertCalls != 0 {
		t.Errorf("repo.insertCalls = %d, want 0（校验失败不落库）", repo.insertCalls)
	}
}

func TestAddItemShouldReturnWrappedErrorWhenRepositoryFails(t *testing.T) {
	// Arrange
	insertErr := errors.New("dial tcp 127.0.0.1:3306: connection refused")
	repo := &fakeRepository{err: insertErr}
	svc := newFixedService(repo)

	// Act
	result, err := svc.AddItem(context.Background(), AddItemRequest{Title: "写周报", CreatorID: "u10001"})

	// Assert
	if err == nil {
		t.Fatal("AddItem() error = nil, want error")
	}
	if !errors.Is(err, insertErr) {
		t.Errorf("err = %v, want wrapped %v", err, insertErr)
	}
	var bizErr *BizError
	if errors.As(err, &bizErr) {
		t.Errorf("repository error should not be BizError, got %v", bizErr)
	}
	if result.ID != 0 {
		t.Errorf("result.ID = %d, want 0", result.ID)
	}
}

func TestAddItemShouldTruncateSubSecondPrecision(t *testing.T) {
	// Arrange
	repo := &fakeRepository{}
	svc := &todoItemServiceImpl{repository: repo, now: func() time.Time {
		return time.Date(2026, 12, 15, 10, 30, 0, 999999999, time.UTC)
	}}

	// Act
	result, err := svc.AddItem(context.Background(), AddItemRequest{Title: "对齐DATETIME秒精度", CreatorID: "u10001"})

	// Assert
	if err != nil {
		t.Fatalf("AddItem() error = %v, want nil", err)
	}
	if result.GmtCreate.Nanosecond() != 0 {
		t.Errorf("GmtCreate nanosecond = %d, want 0（截断到秒，与 DATETIME 精度一致）", result.GmtCreate.Nanosecond())
	}
}
