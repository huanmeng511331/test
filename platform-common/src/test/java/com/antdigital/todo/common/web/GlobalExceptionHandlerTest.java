package com.antdigital.todo.common.web;

import com.antdigital.todo.common.api.ApiResponse;
import com.antdigital.todo.common.api.ResultCodeEnum;
import com.antdigital.todo.common.exception.BusinessException;
import org.junit.jupiter.api.DisplayName;
import org.junit.jupiter.api.Test;
import org.springframework.http.HttpHeaders;
import org.springframework.http.HttpStatus;
import org.springframework.http.ResponseEntity;

import static org.assertj.core.api.Assertions.assertThat;

/**
 * 全局异常处理单元测试。
 */
class GlobalExceptionHandlerTest {

    private final GlobalExceptionHandler handler = new GlobalExceptionHandler();

    @Test
    @DisplayName("限流异常返回 429 并携带 Retry-After 响应头")
    void should_writeRetryAfterHeader_when_rateLimited() {
        // Act
        ResponseEntity<ApiResponse<Void>> response =
                handler.handleBusinessException(new BusinessException(ResultCodeEnum.TODO_008, 60));

        // Assert
        assertThat(response.getStatusCode()).isEqualTo(HttpStatus.TOO_MANY_REQUESTS);
        assertThat(response.getHeaders().getFirst(HttpHeaders.RETRY_AFTER)).isEqualTo("60");
        assertThat(response.getBody()).isNotNull();
        assertThat(response.getBody().getCode()).isEqualTo("TODO_008");
    }

    @Test
    @DisplayName("普通业务异常不携带 Retry-After 响应头")
    void should_notWriteRetryAfterHeader_when_normalBusinessException() {
        // Act
        ResponseEntity<ApiResponse<Void>> response =
                handler.handleBusinessException(new BusinessException(ResultCodeEnum.TODO_006));

        // Assert
        assertThat(response.getStatusCode()).isEqualTo(HttpStatus.INTERNAL_SERVER_ERROR);
        assertThat(response.getHeaders().containsKey(HttpHeaders.RETRY_AFTER)).isFalse();
        assertThat(response.getBody()).isNotNull();
        assertThat(response.getBody().getCode()).isEqualTo("TODO_006");
    }

    @Test
    @DisplayName("未预期异常兜底转换为系统错误码")
    void should_returnSystemError_when_unexpectedException() {
        // Act
        ResponseEntity<ApiResponse<Void>> response =
                handler.handleSystemException(new IllegalStateException("boom"));

        // Assert
        assertThat(response.getStatusCode()).isEqualTo(HttpStatus.INTERNAL_SERVER_ERROR);
        assertThat(response.getBody()).isNotNull();
        assertThat(response.getBody().getCode()).isEqualTo("TODO_006");
    }
}
