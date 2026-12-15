package todo

import (
	"strings"
	"unicode/utf8"
)

// 参数边界常量（系分 5.1.1.1 字段长度约束）。
const (
	titleMaxLength       = 128  // title：去首尾空白后 1~128 字符（R01）
	descriptionMaxLength = 2048 // description：≤2048 字符（R02）
	creatorIDMaxLength   = 64   // creator_id：varchar(64)
)

// normalizeTitle 校验并归一化事项名称（R01）：
// 去除首尾空白后长度须为 1~128 字符（按 UTF-8 字符计数，非字节数），校验通过返回归一化后的名称。
func normalizeTitle(title string) (string, error) {
	trimmed := strings.TrimSpace(title)
	if n := utf8.RuneCountInString(trimmed); n < 1 || n > titleMaxLength {
		return "", errTitleInvalid()
	}
	return trimmed, nil
}

// validateDescription 校验事项描述（R02）：长度须 ≤2048 字符；空描述合法（选填，缺省视为空）。
func validateDescription(description string) error {
	if utf8.RuneCountInString(description) > descriptionMaxLength {
		return errDescTooLong()
	}
	return nil
}
