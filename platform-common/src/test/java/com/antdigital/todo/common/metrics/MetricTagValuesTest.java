package com.antdigital.todo.common.metrics;

import org.junit.jupiter.api.DisplayName;
import org.junit.jupiter.api.Test;

import static org.assertj.core.api.Assertions.assertThat;

/**
 * 埋点标签脱敏工具测试。
 */
class MetricTagValuesTest {

    @Test
    @DisplayName("同一标识脱敏结果稳定且为 16 位十六进制串")
    void should_returnStableMaskedValue_when_identifierProvided() {
        // Act
        String masked = MetricTagValues.maskIdentifier("U10086");
        String repeated = MetricTagValues.maskIdentifier("U10086");

        // Assert
        assertThat(masked).hasSize(MetricTagValues.MASKED_LENGTH).matches("[0-9a-f]{16}");
        assertThat(masked).isEqualTo(repeated);
        assertThat(masked).doesNotContain("U10086");
    }

    @Test
    @DisplayName("不同标识脱敏结果不同")
    void should_returnDifferentMaskedValue_when_identifierDiffers() {
        // Act & Assert
        assertThat(MetricTagValues.maskIdentifier("U10086"))
                .isNotEqualTo(MetricTagValues.maskIdentifier("U10087"));
    }

    @Test
    @DisplayName("标识为空时返回空串")
    void should_returnEmpty_when_identifierBlank() {
        // Act & Assert
        assertThat(MetricTagValues.maskIdentifier(null)).isEmpty();
        assertThat(MetricTagValues.maskIdentifier("  ")).isEmpty();
    }
}
