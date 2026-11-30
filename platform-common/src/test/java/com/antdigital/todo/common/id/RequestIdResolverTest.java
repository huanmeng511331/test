package com.antdigital.todo.common.id;

import com.antdigital.todo.common.api.ResultCodeEnum;
import com.antdigital.todo.common.exception.BusinessException;
import org.junit.jupiter.api.DisplayName;
import org.junit.jupiter.api.Test;
import org.junit.jupiter.params.ParameterizedTest;
import org.junit.jupiter.params.provider.NullAndEmptySource;
import org.junit.jupiter.params.provider.ValueSource;

import static org.assertj.core.api.Assertions.assertThat;
import static org.assertj.core.api.Assertions.assertThatThrownBy;

/**
 * 请求幂等标识解析测试。
 */
class RequestIdResolverTest {

    private static final String VALID_REQUEST_ID = "9f2c1b7a4e6d4d0f9a3c5e7b1d2f4a68";
    private static final int UUID_WITHOUT_HYPHEN_LENGTH = 32;

    private final RequestIdResolver requestIdResolver = new RequestIdResolver();

    @ParameterizedTest
    @NullAndEmptySource
    @DisplayName("未传幂等标识时生成 32 位 UUID")
    void should_generateUuid_when_requestIdIsBlank(String requestId) {
        // Act
        String resolved = requestIdResolver.resolve(requestId);

        // Assert
        assertThat(resolved).hasSize(UUID_WITHOUT_HYPHEN_LENGTH);
        assertThat(resolved).matches(RequestIdResolver.REQUEST_ID_PATTERN);
    }

    @Test
    @DisplayName("合法幂等标识原样返回")
    void should_returnSameValue_when_requestIdIsValid() {
        // Act
        String resolved = requestIdResolver.resolve(VALID_REQUEST_ID);

        // Assert
        assertThat(resolved).isEqualTo(VALID_REQUEST_ID);
    }

    @ParameterizedTest
    @ValueSource(strings = {"short", "bad id!", "任务请求标识12345"})
    @DisplayName("幂等标识格式非法时抛出 TODO_001")
    void should_throwTodo001_when_requestIdFormatInvalid(String requestId) {
        // Act & Assert
        assertThatThrownBy(() -> requestIdResolver.resolve(requestId))
                .isInstanceOf(BusinessException.class)
                .extracting(exception -> ((BusinessException) exception).getResultCode())
                .isEqualTo(ResultCodeEnum.TODO_001);
    }

    @Test
    @DisplayName("幂等标识超过 64 位时抛出 TODO_001")
    void should_throwTodo001_when_requestIdTooLong() {
        // Arrange
        String tooLongRequestId = "a".repeat(RequestIdResolver.REQUEST_ID_MAX_LENGTH + 1);

        // Act & Assert
        assertThatThrownBy(() -> requestIdResolver.resolve(tooLongRequestId))
                .isInstanceOf(BusinessException.class)
                .extracting(exception -> ((BusinessException) exception).getResultCode())
                .isEqualTo(ResultCodeEnum.TODO_001);
    }
}
