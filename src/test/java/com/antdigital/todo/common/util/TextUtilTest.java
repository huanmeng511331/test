package com.antdigital.todo.common.util;

import org.junit.jupiter.api.Test;
import org.junit.jupiter.params.ParameterizedTest;
import org.junit.jupiter.params.provider.CsvSource;
import org.junit.jupiter.params.provider.NullAndEmptySource;
import org.junit.jupiter.params.provider.ValueSource;

import static org.assertj.core.api.Assertions.assertThat;

/**
 * {@link TextUtil} 单元测试：覆盖清洗规则 R03 / R07。
 *
 * @author AiWork
 */
class TextUtilTest {

    // ==================== cleanText 测试 ====================

    @Test
    void should_returnEmpty_when_textIsNull() {
        // Act
        String cleaned = TextUtil.cleanText(null);

        // Assert
        assertThat(cleaned).isEmpty();
    }

    @ParameterizedTest
    @NullAndEmptySource
    @ValueSource(strings = {"   ", "\u3000\u3000"})
    void should_returnEmpty_when_textIsBlank(String text) {
        // Act
        String cleaned = TextUtil.cleanText(text);

        // Assert
        assertThat(cleaned).isEmpty();
    }

    @Test
    void should_trimSurroundingWhitespace_when_textHasPadding() {
        // Act
        String cleaned = TextUtil.cleanText("  提交季度复盘材料  ");

        // Assert
        assertThat(cleaned).isEqualTo("提交季度复盘材料");
    }

    @Test
    void should_removeControlCharacters_when_textContainsAsciiControlChars() {
        // Act
        String cleaned = TextUtil.cleanText("\u0001提交\u0007复盘\u007F材料\u0000");

        // Assert
        assertThat(cleaned).isEqualTo("提交复盘材料");
    }

    @Test
    void should_removeZeroWidthCharacters_when_textContainsInvisibleChars() {
        // Act
        String cleaned = TextUtil.cleanText("\u200B提交\u200C复盘\u200D材料\uFEFF");

        // Assert
        assertThat(cleaned).isEqualTo("提交复盘材料");
    }

    // ==================== codePointLength 测试 ====================

    @ParameterizedTest
    @CsvSource({
            "abc, 3",
            "提交复盘, 4",
            "'', 0"
    })
    void should_countCharacters_when_textHasChineseAndAscii(String text, int expectedLength) {
        // Act
        int length = TextUtil.codePointLength(text);

        // Assert
        assertThat(length).isEqualTo(expectedLength);
    }

    @Test
    void should_countByCodePoint_when_textContainsEmoji() {
        // Act
        int length = TextUtil.codePointLength("复盘\uD83D\uDE00");

        // Assert
        assertThat(length).isEqualTo(3);
    }
}
