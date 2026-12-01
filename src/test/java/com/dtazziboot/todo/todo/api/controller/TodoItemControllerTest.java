package com.dtazziboot.todo.todo.api.controller;

import com.dtazziboot.todo.support.common.ErrorCode;
import com.dtazziboot.todo.support.common.Result;
import com.dtazziboot.todo.support.exception.BusinessException;
import com.dtazziboot.todo.support.identity.IdentityResolver;
import com.dtazziboot.todo.support.identity.UserContext;
import com.dtazziboot.todo.support.ratelimit.RateLimiter;
import com.dtazziboot.todo.todo.api.request.TodoCreateRequest;
import com.dtazziboot.todo.todo.api.response.TodoCreateVO;
import com.dtazziboot.todo.todo.model.dto.TodoCreateResult;
import com.dtazziboot.todo.todo.service.TodoService;
import org.junit.jupiter.api.Test;
import org.junit.jupiter.api.extension.ExtendWith;
import org.mockito.InjectMocks;
import org.mockito.Mock;
import org.mockito.junit.jupiter.MockitoExtension;

import static org.assertj.core.api.Assertions.assertThat;
import static org.assertj.core.api.Assertions.assertThatThrownBy;
import static org.mockito.ArgumentMatchers.any;
import static org.mockito.ArgumentMatchers.anyLong;
import static org.mockito.ArgumentMatchers.anyString;
import static org.mockito.Mockito.never;
import static org.mockito.Mockito.verify;
import static org.mockito.Mockito.when;

/**
 * TodoItemController 单元测试
 *
 * @author AiWork
 * @date 2026/12/01
 */
@ExtendWith(MockitoExtension.class)
class TodoItemControllerTest {

    private static final String TEST_USER_ID = "user_001";
    private static final long TEST_TENANT_ID = 0L;
    private static final long TEST_ITEM_ID = 1839204756123456789L;

    @Mock
    private TodoService todoService;

    @Mock
    private IdentityResolver identityResolver;

    @Mock
    private RateLimiter rateLimiter;

    @InjectMocks
    private TodoItemController todoItemController;

    // ==================== create 测试 ====================

    @Test
    void should_returnCreateVO_when_validRequest() {
        // Arrange
        when(identityResolver.current()).thenReturn(new UserContext(TEST_USER_ID, TEST_TENANT_ID));
        when(rateLimiter.tryAcquire(TEST_TENANT_ID, TEST_USER_ID)).thenReturn(true);
        when(todoService.create(any(TodoCreateRequest.class), any(UserContext.class)))
                .thenReturn(buildResult());

        // Act
        Result<TodoCreateVO> response = todoItemController.create(new TodoCreateRequest());

        // Assert
        assertThat(response.getResult()).isEqualTo(Result.SUCCESS_CODE);
        assertThat(response.getData().getItemId()).isEqualTo(String.valueOf(TEST_ITEM_ID));
        assertThat(response.getData().getStatus()).isEqualTo(1);
        assertThat(response.getData().getDuplicated()).isFalse();
    }

    @Test
    void should_rejectRequest_when_rateLimited() {
        // Arrange
        when(identityResolver.current()).thenReturn(new UserContext(TEST_USER_ID, TEST_TENANT_ID));
        when(rateLimiter.tryAcquire(anyLong(), anyString())).thenReturn(false);

        // Act & Assert
        assertThatThrownBy(() -> todoItemController.create(new TodoCreateRequest()))
                .isInstanceOf(BusinessException.class)
                .hasFieldOrPropertyWithValue("code", ErrorCode.TODO_RATE_LIMITED.getCode());
        verify(todoService, never()).create(any(), any());
    }

    @Test
    void should_rejectRequest_when_bodyMissing() {
        // Act & Assert
        assertThatThrownBy(() -> todoItemController.create(null))
                .isInstanceOf(BusinessException.class)
                .hasFieldOrPropertyWithValue("code", ErrorCode.COMMON_BAD_REQUEST.getCode());
    }

    /**
     * 构造创建结果
     *
     * @return 创建结果
     */
    private TodoCreateResult buildResult() {
        TodoCreateResult result = new TodoCreateResult();
        result.setItemId(TEST_ITEM_ID);
        result.setTitle("提交周报");
        result.setStatus(1);
        result.setGmtCreate("2026-12-01 10:20:31");
        result.setDuplicated(false);
        return result;
    }
}
