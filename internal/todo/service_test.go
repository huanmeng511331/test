package todo

import (
	"context"
	"errors"
	"strings"
	"testing"
)

type fakeRepository struct {
	inserted []*TodoItemDO
	nextID   int64
	err      error
}

func (f *fakeRepository) Insert(_ context.Context, item *TodoItemDO) (int64, error) {
	if f.err != nil {
		return 0, f.err
	}
	f.nextID++
	item.ID = f.nextID
	snapshot := *item
	f.inserted = append(f.inserted, &snapshot)
	return item.ID, nil
}

func (f *fakeRepository) last() *TodoItemDO {
	if len(f.inserted) == 0 {
		return nil
	}
	return f.inserted[len(f.inserted)-1]
}

func newTestService(repo *fakeRepository) *TodoServiceImpl {
	var items []*TodoItemDO
	repo.inserted = items
	return NewTodoServiceImpl(repo)
}

func TestCreateTodo_should_createTodo_when_requestValid(t *testing.T) {
	// Arrange
	repo := &fakeRepository{}
	svc := newTestService(repo)
	request := CreateTodoRequest{
		Title:       "提交周报",
		Description: "整理本周项目进展与下周计划",
		Operator:    Operator{TenantID: 1001, UserID: 2001},
	}

	// Act
	resp, err := svc.CreateTodo(context.Background(), request)

	// Assert
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.ID != 1 {
		t.Fatalf("expected id 1, got %d", resp.ID)
	}
	item := repo.last()
	if item == nil {
		t.Fatal("expected repository insert to be called")
	}
	if item.Title != "提交周报" || item.Description != "整理本周项目进展与下周计划" {
		t.Fatalf("unexpected stored content: %+v", item)
	}
	if item.TenantID != 1001 || item.UserID != 2001 {
		t.Fatalf("expected tenant/user from operator, got %+v", item)
	}
	if item.IsDeleted != 0 {
		t.Fatalf("expected is_deleted 0, got %d", item.IsDeleted)
	}
	if item.GmtCreate.IsZero() || item.GmtModified.IsZero() {
		t.Fatalf("expected gmt_create and gmt_modified to be filled")
	}
}

func TestCreateTodo_should_trimTitle_when_titleHasSurroundingSpaces(t *testing.T) {
	// Arrange
	repo := &fakeRepository{}
	svc := newTestService(repo)
	request := CreateTodoRequest{Title: "  提交周报  ", Operator: Operator{TenantID: 1, UserID: 1}}

	// Act
	_, err := svc.CreateTodo(context.Background(), request)

	// Assert
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got := repo.last().Title; got != "提交周报" {
		t.Fatalf("expected trimmed title, got %q", got)
	}
}

func TestCreateTodo_should_returnTodo001_when_titleBlank(t *testing.T) {
	cases := []string{"", "   ", "\t\n"}
	for _, title := range cases {
		// Arrange
		repo := &fakeRepository{}
		svc := newTestService(repo)
		request := CreateTodoRequest{Title: title, Operator: Operator{TenantID: 1, UserID: 1}}

		// Act
		_, err := svc.CreateTodo(context.Background(), request)

		// Assert
		assertBizCode(t, err, CodeTitleEmpty)
		if len(repo.inserted) != 0 {
			t.Fatalf("repository must not be called for blank title %q", title)
		}
	}
}

func TestCreateTodo_should_acceptTitleOf128Chars_and_reject129Chars(t *testing.T) {
	// Arrange
	repo := &fakeRepository{}
	svc := newTestService(repo)
	okReq := CreateTodoRequest{Title: strings.Repeat("待", MaxTitleLength), Operator: Operator{TenantID: 1, UserID: 1}}

	// Act
	_, err := svc.CreateTodo(context.Background(), okReq)

	// Assert
	if err != nil {
		t.Fatalf("128-char title should pass, got %v", err)
	}

	// Arrange
	tooLong := CreateTodoRequest{Title: strings.Repeat("待", MaxTitleLength+1), Operator: Operator{TenantID: 1, UserID: 1}}

	// Act
	_, err = svc.CreateTodo(context.Background(), tooLong)

	// Assert
	assertBizCode(t, err, CodeTitleTooLong)
}

func TestCreateTodo_should_acceptDescriptionOf1000Chars_and_reject1001Chars(t *testing.T) {
	// Arrange
	repo := &fakeRepository{}
	svc := newTestService(repo)
	okReq := CreateTodoRequest{
		Title:       "事项",
		Description: strings.Repeat("描", MaxDescriptionLength),
		Operator:    Operator{TenantID: 1, UserID: 1},
	}

	// Act
	_, err := svc.CreateTodo(context.Background(), okReq)

	// Assert
	if err != nil {
		t.Fatalf("1000-char description should pass, got %v", err)
	}

	// Arrange
	tooLong := CreateTodoRequest{
		Title:       "事项",
		Description: strings.Repeat("描", MaxDescriptionLength+1),
		Operator:    Operator{TenantID: 1, UserID: 1},
	}

	// Act
	_, err = svc.CreateTodo(context.Background(), tooLong)

	// Assert
	assertBizCode(t, err, CodeDescriptionTooLong)
}

func TestCreateTodo_should_storeEmptyString_when_descriptionAbsent(t *testing.T) {
	// Arrange
	repo := &fakeRepository{}
	svc := newTestService(repo)

	// Act
	_, err := svc.CreateTodo(context.Background(), CreateTodoRequest{Title: "事项", Operator: Operator{TenantID: 1, UserID: 1}})

	// Assert
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if repo.last().Description != "" {
		t.Fatalf("expected empty description stored as empty string, got %q", repo.last().Description)
	}
}

func TestCreateTodo_should_returnTodo999_when_repositoryFails(t *testing.T) {
	// Arrange
	repo := &fakeRepository{err: errors.New("db connection lost")}
	svc := newTestService(repo)
	request := CreateTodoRequest{Title: "事项", Operator: Operator{TenantID: 1, UserID: 1}}

	// Act
	_, err := svc.CreateTodo(context.Background(), request)

	// Assert
	assertBizCode(t, err, CodeInternalError)
}

func assertBizCode(t *testing.T, err error, expectedCode string) {
	t.Helper()
	if err == nil {
		t.Fatalf("expected error code %s, got nil", expectedCode)
	}
	var bizErr *BizError
	if !errors.As(err, &bizErr) {
		t.Fatalf("expected BizError, got %T: %v", err, err)
	}
	if bizErr.Code != expectedCode {
		t.Fatalf("expected error code %s, got %s", expectedCode, bizErr.Code)
	}
}
