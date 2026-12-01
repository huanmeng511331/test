package com.dtazziboot.todo.support.util;

import org.junit.jupiter.api.Test;

import static org.assertj.core.api.Assertions.assertThat;

/**
 * TextSanitizer 单元测试
 *
 * @author AiWork
 * @date 2026/12/01
 */
class TextSanitizerTest {

    @Test
    void should_trimAndRemoveControlChars_when_normalize() {
        // Act
        String normalized = TextSanitizer.normalize("  提交\u0000周报  ");

        // Assert
        assertThat(normalized).isEqualTo("提交周报");
    }

    @Test
    void should_returnNull_when_normalizeNull() {
        // Act & Assert
        assertThat(TextSanitizer.normalize(null)).isNull();
    }

    @Test
    void should_escapeHtmlChars_when_escapeHtml() {
        // Act
        String escaped = TextSanitizer.escapeHtml("<a href=\"x\">'&'</a>");

        // Assert
        assertThat(escaped).isEqualTo("&lt;a href=&quot;x&quot;&gt;&#39;&amp;&#39;&lt;/a&gt;");
    }

    @Test
    void should_returnEmpty_when_escapeHtmlNull() {
        // Act & Assert
        assertThat(TextSanitizer.escapeHtml(null)).isEmpty();
    }

    @Test
    void should_countByCodePoint_when_textContainsEmoji() {
        // Act
        int length = TextSanitizer.codePointLength("待办🙂");

        // Assert
        assertThat(length).isEqualTo(3);
    }
}
