package todo

import (
	"net/http"
	"strings"
	"testing"
)

// ==================== normalizeTitle（R01）测试 ====================

func TestNormalizeTitleShouldReturnTrimmedTitleWhenTitleHasSurroundingWhitespace(t *testing.T) {
	// Arrange
	title := "  整理季度汇报材料  "

	// Act
	got, err := normalizeTitle(title)

	// Assert
	if err != nil {
		t.Fatalf("normalizeTitle() error = %v, want nil", err)
	}
	if got != "整理季度汇报材料" {
		t.Errorf("normalizeTitle() = %q, want %q", got, "整理季度汇报材料")
	}
}

func TestNormalizeTitleShouldAcceptBoundaryLengthTitle(t *testing.T) {
	cases := []struct {
		name  string
		title string
	}{
		{"单个中文字符", "阅"},
		{"128个中文字符（按字符计数而非字节）", strings.Repeat("事", 128)},
		{"128个ASCII字符", strings.Repeat("a", 128)},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			// Act
			got, err := normalizeTitle(c.title)

			// Assert
			if err != nil {
				t.Fatalf("normalizeTitle(%s) error = %v, want nil", c.name, err)
			}
			if got != c.title {
				t.Errorf("normalizeTitle() = %q, want %q", got, c.title)
			}
		})
	}
}

func TestNormalizeTitleShouldReturnTitleInvalidWhenTitleEmptyOrTooLong(t *testing.T) {
	cases := []struct {
		name  string
		title string
	}{
		{"空字符串", ""},
		{"仅空白字符", "   "},
		{"129个中文字符（超上限1）", strings.Repeat("事", 129)},
		{"129个ASCII字符", strings.Repeat("a", 129)},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			// Act
			got, err := normalizeTitle(c.title)

			// Assert
			assertBizError(t, err, CodeTitleInvalid, http.StatusBadRequest)
			if got != "" {
				t.Errorf("normalizeTitle() = %q, want empty", got)
			}
		})
	}
}

// ==================== validateDescription（R02）测试 ====================

func TestValidateDescriptionShouldReturnNilWhenDescriptionEmpty(t *testing.T) {
	// Arrange
	description := ""

	// Act
	err := validateDescription(description)

	// Assert
	if err != nil {
		t.Errorf("validateDescription(空) error = %v, want nil（描述选填）", err)
	}
}

func TestValidateDescriptionShouldReturnNilWhenBoundaryLength(t *testing.T) {
	// Arrange
	description := strings.Repeat("描", 2048)

	// Act
	err := validateDescription(description)

	// Assert
	if err != nil {
		t.Errorf("validateDescription(2048字符) error = %v, want nil", err)
	}
}

func TestValidateDescriptionShouldReturnDescTooLongWhenExceedsLimit(t *testing.T) {
	// Arrange
	description := strings.Repeat("描", 2049)

	// Act
	err := validateDescription(description)

	// Assert
	assertBizError(t, err, CodeDescTooLong, http.StatusBadRequest)
}
