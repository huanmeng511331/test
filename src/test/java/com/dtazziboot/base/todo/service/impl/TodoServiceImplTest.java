package com.dtazziboot.base.todo.service.impl;

import com.dtazziboot.base.common.exception.BizException;
import com.dtazziboot.base.common.web.LoginUser;
import com.dtazziboot.base.common.web.UserContextHolder;
import com.dtazziboot.base.todo.constant.TodoErrorCodeEnum;
import com.dtazziboot.base.todo.dao.entity.TodoItemDO;
import com.dtazziboot.base.todo.dao.mapper.TodoItemMapper;
import com.dtazziboot.base.todo.service.dto.TodoCreateRequest;
import com.dtazziboot.base.todo.service.dto.TodoCreateResult;
import org.junit.jupiter.api.AfterEach;
import org.junit.jupiter.api.BeforeEach;
import org.junit.jupiter.api.Test;
import org.junit.jupiter.api.extension.ExtendWith;
import org.mockito.ArgumentCaptor;
import org.mockito.Mock;
import org.mockito.junit.jupiter.MockitoExtension;
import org.springframework.dao.DataAccessResourceFailureException;

import static org.assertj.core.api.Assertions.assertThat;
import static org.assertj.core.api.Assertions.assertThatThrownBy;
import static org.mockito.ArgumentMatchers.any;
import static org.mockito.Mockito.doAnswer;
import static org.mockito.Mockito.never;
import static org.mockito.Mockito.times;
import static org.mockito.Mockito.verify;
import static org.mockito.Mockito.verifyNoInteractions;
import static org.mockito.Mockito.when;

/**
 * {@link TodoServiceImpl} 单元测试：覆盖新增待办事项（F01）的正常路径、归属注入、
 * 登录态缺失、存储异常、应急开关等场景
 *
 * @author AiWork
 * @date 2026/12/01
 */
@ExtendWith(MockitoExtension.class)
class TodoServiceImplTest {

    private static final Long TENANT_ID = 8001L;
    private static final Long USER_ID = 10001L;
    private static final Long GENERATED_ID = 90001L;
    private static final String NAME = "整理周会纪要";
    private static final String DESCRIPTION = "周五 18:00 前完成";

    @Mock
    private TodoItemMapper todoItemMapper;

    private TodoServiceImpl todoService;

    @BeforeEach
    void setUp() {
        UserContextHolder.clear();
        todoService = new TodoServiceImpl(todoItemMapper, true);
    }

    @AfterEach
    void tearDown() {
        UserContextHolder.clear();
    }

    private void givenLoginUser() {
        UserContextHolder.set(new LoginUser(TENANT_ID, USER_ID));
    }

    private TodoCreateRequest buildRequest(String name, String description) {
        TodoCreateRequest request = new TodoCreateRequest();
        request.setName(name);
        request.setDescription(description);
        return request;
    }

    // ==================== createTodo 测试 ====================

    @Test
    void should_returnCreatedIdAndInjectOwnership_when_validRequest() {
        // Arrange
        givenLoginUser();
        doAnswer(invocation -> {
            TodoItemDO record = invocation.getArgument(0);
            record.setId(GENERATED_ID);
            return 1;
        }).when(todoItemMapper).insert(any(TodoItemDO.class));

        // Act
        TodoCreateResult result = todoService.createTodo(buildRequest(NAME, DESCRIPTION));

        // Assert
        assertThat(result.getId()).as("应返回自增主键回填后的记录ID").isEqualTo(GENERATED_ID);
        ArgumentCaptor<TodoItemDO> captor = ArgumentCaptor.forClass(TodoItemDO.class);
        verify(todoItemMapper, times(1)).insert(captor.capture());
        TodoItemDO persisted = captor.getValue();
        assertThat(persisted.getTenantId()).as("归属租户应取自登录态").isEqualTo(TENANT_ID);
        assertThat(persisted.getCreatorId()).as("创建人应取自登录态").isEqualTo(USER_ID);
        assertThat(persisted.getName()).isEqualTo(NAME);
        assertThat(persisted.getDescription()).isEqualTo(DESCRIPTION);
        assertThat(persisted.getGmtCreate()).as("创建时间应由服务端维护").isNotNull();
        assertThat(persisted.getGmtModified()).as("修改时间应由服务端维护").isNotNull();
    }

    @Test
    void should_trimNameAndDescription_when_surroundingWhitespaceExists() {
        // Arrange (R05：仅去除首尾空白，内部空白保留)
        givenLoginUser();
        when(todoItemMapper.insert(any(TodoItemDO.class))).thenReturn(1);

        // Act
        todoService.createTodo(buildRequest("  " + NAME + "  ", "  " + DESCRIPTION + " "));

        // Assert
        ArgumentCaptor<TodoItemDO> captor = ArgumentCaptor.forClass(TodoItemDO.class);
        verify(todoItemMapper).insert(captor.capture());
        assertThat(captor.getValue().getName()).isEqualTo(NAME);
        assertThat(captor.getValue().getDescription()).isEqualTo(DESCRIPTION);
    }

    @Test
    void should_storeEmptyDescription_when_descriptionIsNull() {
        // Arrange (描述选填，空存 '')
        givenLoginUser();
        when(todoItemMapper.insert(any(TodoItemDO.class))).thenReturn(1);

        // Act
        todoService.createTodo(buildRequest(NAME, null));

        // Assert
        ArgumentCaptor<TodoItemDO> captor = ArgumentCaptor.forClass(TodoItemDO.class);
        verify(todoItemMapper).insert(captor.capture());
        assertThat(captor.getValue().getDescription()).isEqualTo("");
    }

    @Test
    void should_allowSameName_when_userCreatesTwice() {
        // Arrange (R06：允许同名待办，不做查重)
        givenLoginUser();
        when(todoItemMapper.insert(any(TodoItemDO.class))).thenReturn(1);

        // Act
        todoService.createTodo(buildRequest(NAME, null));
        todoService.createTodo(buildRequest(NAME, null));

        // Assert
        verify(todoItemMapper, times(2)).insert(any(TodoItemDO.class));
    }

    @Test
    void should_throwLoginRequired_when_loginContextMissing() {
        // Arrange (TODO_004：登录态缺失，且不得落库)

        // Act & Assert
        assertThatThrownBy(() -> todoService.createTodo(buildRequest(NAME, null)))
                .isInstanceOfSatisfying(BizException.class, ex ->
                        assertThat(ex.getCode()).isEqualTo(TodoErrorCodeEnum.LOGIN_REQUIRED.getCode()));
        verify(todoItemMapper, never()).insert(any(TodoItemDO.class));
    }

    @Test
    void should_throwSystemError_when_dbInsertFails() {
        // Arrange (TODO_999：存储层异常快速失败，不自动重试)
        givenLoginUser();
        when(todoItemMapper.insert(any(TodoItemDO.class)))
                .thenThrow(new DataAccessResourceFailureException("db connection lost"));

        // Act & Assert
        assertThatThrownBy(() -> todoService.createTodo(buildRequest(NAME, null)))
                .isInstanceOfSatisfying(BizException.class, ex ->
                        assertThat(ex.getCode()).isEqualTo(TodoErrorCodeEnum.SYSTEM_ERROR.getCode()));
        verify(todoItemMapper, times(1)).insert(any(TodoItemDO.class));
    }

    @Test
    void should_throwSystemError_when_insertAffectsNoRow() {
        // Arrange (受影响行数异常同样视为系统错误)
        givenLoginUser();
        when(todoItemMapper.insert(any(TodoItemDO.class))).thenReturn(0);

        // Act & Assert
        assertThatThrownBy(() -> todoService.createTodo(buildRequest(NAME, null)))
                .isInstanceOfSatisfying(BizException.class, ex ->
                        assertThat(ex.getCode()).isEqualTo(TodoErrorCodeEnum.SYSTEM_ERROR.getCode()));
    }

    @Test
    void should_throwCreateDisabled_when_emergencySwitchOff() {
        // Arrange (TODO_005：应急开关关闭，返回"功能未开放"而非系统错误)
        TodoServiceImpl disabledService = new TodoServiceImpl(todoItemMapper, false);

        // Act & Assert
        assertThatThrownBy(() -> disabledService.createTodo(buildRequest(NAME, null)))
                .isInstanceOfSatisfying(BizException.class, ex ->
                        assertThat(ex.getCode()).isEqualTo(TodoErrorCodeEnum.CREATE_DISABLED.getCode()));
        verifyNoInteractions(todoItemMapper);
    }
}
