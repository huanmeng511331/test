package com.example.todo.service.impl;

import com.example.todo.common.constant.TodoErrorCode;
import com.example.todo.common.context.LoginContext;
import com.example.todo.common.context.LoginContextHolder;
import com.example.todo.common.enums.TodoStatusEnum;
import com.example.todo.common.exception.BusinessException;
import com.example.todo.dao.mapper.TodoMapper;
import com.example.todo.model.do.TodoDO;
import com.example.todo.model.dto.TodoCreateRequest;
import com.example.todo.model.dto.TodoCreateResult;
import org.junit.jupiter.api.AfterEach;
import org.junit.jupiter.api.Test;
import org.junit.jupiter.api.extension.ExtendWith;
import org.mockito.ArgumentCaptor;
import org.mockito.InjectMocks;
import org.mockito.Mock;
import org.mockito.junit.jupiter.MockitoExtension;

import static org.assertj.core.api.Assertions.assertThat;
import static org.assertj.core.api.Assertions.assertThatThrownBy;
import static org.mockito.ArgumentMatchers.any;
import static org.mockito.Mockito.times;
import static org.mockito.Mockito.verify;
import static org.mockito.Mockito.when;

/**
 * 待办事项业务服务实现类单元测试
 *
 * @author AiWork
 * @date 2026/12/01
 */
@ExtendWith(MockitoExtension.class)
class TodoServiceImplTest {

    private static final String TENANT_ID = "tenant-001";
    private static final String USER_ID = "user-001";

    @Mock
    private TodoMapper todoMapper;

    @InjectMocks
    private TodoServiceImpl todoService;

    @AfterEach
    void tearDown() {
        LoginContextHolder.clear();
    }

    // ==================== createTodo 测试 ====================

    @Test
    void should_returnNewId_when_requestIsValid() {
        // Arrange (Given)
        LoginContext loginContext = new LoginContext();
        loginContext.setTenantId(TENANT_ID);
        loginContext.setUserId(USER_ID);
        LoginContextHolder.set(loginContext);

        when(todoMapper.insert(any(TodoDO.class))).thenAnswer(invocation -> {
            TodoDO todoDO = invocation.getArgument(0);
            todoDO.setId(1001L);
            return 1;
        });

        TodoCreateRequest request = new TodoCreateRequest();
        request.setTitle("  准备周会材料  ");
        request.setDescription(" 整理本周项目进展与风险 ");

        // Act (When)
        TodoCreateResult result = todoService.createTodo(request);

        // Assert (Then)
        assertThat(result.getId()).isEqualTo(1001L);

        ArgumentCaptor<TodoDO> captor = ArgumentCaptor.forClass(TodoDO.class);
        verify(todoMapper, times(1)).insert(captor.capture());
        TodoDO captured = captor.getValue();
        assertThat(captured.getTenantId()).isEqualTo(TENANT_ID);
        assertThat(captured.getUserId()).isEqualTo(USER_ID);
        assertThat(captured.getTitle()).isEqualTo("准备周会材料");
        assertThat(captured.getDescription()).isEqualTo("整理本周项目进展与风险");
        assertThat(captured.getStatus()).isEqualTo(TodoStatusEnum.PENDING.getCode());
    }

    @Test
    void should_throwTitleEmpty_when_titleIsBlank() {
        // Arrange (Given)
        LoginContext loginContext = new LoginContext();
        loginContext.setTenantId(TENANT_ID);
        loginContext.setUserId(USER_ID);
        LoginContextHolder.set(loginContext);

        TodoCreateRequest request = new TodoCreateRequest();
        request.setTitle("   ");

        // Act & Assert (When & Then)
        assertThatThrownBy(() -> todoService.createTodo(request))
                .isInstanceOf(BusinessException.class)
                .extracting("code")
                .isEqualTo(TodoErrorCode.TITLE_EMPTY.getCode());
    }

    @Test
    void should_throwTitleEmpty_when_titleIsNull() {
        // Arrange (Given)
        LoginContext loginContext = new LoginContext();
        loginContext.setTenantId(TENANT_ID);
        loginContext.setUserId(USER_ID);
        LoginContextHolder.set(loginContext);

        TodoCreateRequest request = new TodoCreateRequest();
        request.setTitle(null);

        // Act & Assert (When & Then)
        assertThatThrownBy(() -> todoService.createTodo(request))
                .isInstanceOf(BusinessException.class)
                .extracting("code")
                .isEqualTo(TodoErrorCode.TITLE_EMPTY.getCode());
    }

    @Test
    void should_throwTitleTooLong_when_titleExceedsLimit() {
        // Arrange (Given)
        LoginContext loginContext = new LoginContext();
        loginContext.setTenantId(TENANT_ID);
        loginContext.setUserId(USER_ID);
        LoginContextHolder.set(loginContext);

        TodoCreateRequest request = new TodoCreateRequest();
        request.setTitle("a".repeat(101));

        // Act & Assert (When & Then)
        assertThatThrownBy(() -> todoService.createTodo(request))
                .isInstanceOf(BusinessException.class)
                .extracting("code")
                .isEqualTo(TodoErrorCode.TITLE_TOO_LONG.getCode());
    }

    @Test
    void should_throwDescriptionTooLong_when_descriptionExceedsLimit() {
        // Arrange (Given)
        LoginContext loginContext = new LoginContext();
        loginContext.setTenantId(TENANT_ID);
        loginContext.setUserId(USER_ID);
        LoginContextHolder.set(loginContext);

        TodoCreateRequest request = new TodoCreateRequest();
        request.setTitle("准备周会材料");
        request.setDescription("a".repeat(1001));

        // Act & Assert (When & Then)
        assertThatThrownBy(() -> todoService.createTodo(request))
                .isInstanceOf(BusinessException.class)
                .extracting("code")
                .isEqualTo(TodoErrorCode.DESCRIPTION_TOO_LONG.getCode());
    }

    @Test
    void should_accept_when_titleExactlyAtLimit() {
        // Arrange (Given)
        LoginContext loginContext = new LoginContext();
        loginContext.setTenantId(TENANT_ID);
        loginContext.setUserId(USER_ID);
        LoginContextHolder.set(loginContext);

        when(todoMapper.insert(any(TodoDO.class))).thenAnswer(invocation -> {
            TodoDO todoDO = invocation.getArgument(0);
            todoDO.setId(2001L);
            return 1;
        });

        TodoCreateRequest request = new TodoCreateRequest();
        request.setTitle("a".repeat(100));

        // Act (When)
        TodoCreateResult result = todoService.createTodo(request);

        // Assert (Then)
        assertThat(result.getId()).isEqualTo(2001L);
    }

    @Test
    void should_accept_when_descriptionExactlyAtLimit() {
        // Arrange (Given)
        LoginContext loginContext = new LoginContext();
        loginContext.setTenantId(TENANT_ID);
        loginContext.setUserId(USER_ID);
        LoginContextHolder.set(loginContext);

        when(todoMapper.insert(any(TodoDO.class))).thenAnswer(invocation -> {
            TodoDO todoDO = invocation.getArgument(0);
            todoDO.setId(2002L);
            return 1;
        });

        TodoCreateRequest request = new TodoCreateRequest();
        request.setTitle("准备周会材料");
        request.setDescription("a".repeat(1000));

        // Act (When)
        TodoCreateResult result = todoService.createTodo(request);

        // Assert (Then)
        assertThat(result.getId()).isEqualTo(2002L);
    }

    @Test
    void should_throwNotLogin_when_loginContextMissing() {
        // Arrange (Given)
        TodoCreateRequest request = new TodoCreateRequest();
        request.setTitle("准备周会材料");

        // Act & Assert (When & Then)
        assertThatThrownBy(() -> todoService.createTodo(request))
                .isInstanceOf(BusinessException.class)
                .extracting("code")
                .isEqualTo(TodoErrorCode.NOT_LOGIN.getCode());
    }

    @Test
    void should_throwSystemError_when_insertAffectsZeroRow() {
        // Arrange (Given)
        LoginContext loginContext = new LoginContext();
        loginContext.setTenantId(TENANT_ID);
        loginContext.setUserId(USER_ID);
        LoginContextHolder.set(loginContext);

        when(todoMapper.insert(any(TodoDO.class))).thenReturn(0);

        TodoCreateRequest request = new TodoCreateRequest();
        request.setTitle("准备周会材料");

        // Act & Assert (When & Then)
        assertThatThrownBy(() -> todoService.createTodo(request))
                .isInstanceOf(BusinessException.class)
                .extracting("code")
                .isEqualTo(TodoErrorCode.SYSTEM_ERROR.getCode());
    }
}
