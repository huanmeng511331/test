package com.dtazziboot.todo.todo.service.impl;

import java.time.LocalDateTime;

import com.dtazziboot.todo.support.common.ErrorCode;
import com.dtazziboot.todo.support.exception.BusinessException;
import com.dtazziboot.todo.support.identity.UserContext;
import com.dtazziboot.todo.support.util.SnowflakeIdGenerator;
import com.dtazziboot.todo.todo.api.request.TodoCreateRequest;
import com.dtazziboot.todo.todo.common.TodoConstants;
import com.dtazziboot.todo.todo.common.TodoPriorityEnum;
import com.dtazziboot.todo.todo.common.TodoStatusEnum;
import com.dtazziboot.todo.todo.dao.entity.TodoItemDO;
import com.dtazziboot.todo.todo.dao.mapper.TodoItemMapper;
import com.dtazziboot.todo.todo.model.dto.TodoCreateResult;
import com.dtazziboot.todo.todo.service.IdempotentService;
import org.junit.jupiter.api.Test;
import org.junit.jupiter.api.extension.ExtendWith;
import org.mockito.ArgumentCaptor;
import org.mockito.Mock;
import org.mockito.junit.jupiter.MockitoExtension;
import org.springframework.core.env.Environment;
import org.springframework.dao.DataAccessResourceFailureException;
import org.springframework.dao.DuplicateKeyException;

import static org.assertj.core.api.Assertions.assertThat;
import static org.assertj.core.api.Assertions.assertThatThrownBy;
import static org.mockito.ArgumentMatchers.any;
import static org.mockito.ArgumentMatchers.anyLong;
import static org.mockito.ArgumentMatchers.anyString;
import static org.mockito.ArgumentMatchers.eq;
import static org.mockito.Mockito.never;
import static org.mockito.Mockito.times;
import static org.mockito.Mockito.doThrow;
import static org.mockito.Mockito.verify;
import static org.mockito.Mockito.when;

/**
 * TodoServiceImpl 单元测试
 *
 * @author AiWork
 * @date 2026/12/01
 */
@ExtendWith(MockitoExtension.class)
class TodoServiceImplTest {

    private static final long TEST_TENANT_ID = 0L;
    private static final String TEST_USER_ID = "user_001";
    private static final String TEST_REQUEST_ID = "req-0001";
    private static final long TEST_ITEM_ID = 1839204756123456789L;

    @Mock
    private TodoItemMapper todoItemMapper;

    @Mock
    private IdempotentService idempotentService;

    @Mock
    private SnowflakeIdGenerator idGenerator;

    @Mock
    private Environment environment;

    /**
     * 按开关状态构造被测服务（开关每次请求从 Environment 实时读取）
     *
     * @param createEnabled 创建入口开关
     * @return 被测服务
     */
    private TodoServiceImpl newService(boolean createEnabled) {
        when(environment.getProperty(TodoConstants.CREATE_ENABLED_KEY, Boolean.TRUE.toString()))
                .thenReturn(String.valueOf(createEnabled));
        return new TodoServiceImpl(todoItemMapper, idempotentService, idGenerator, environment);
    }

    // ==================== create 测试 ====================

    @Test
    void should_createTodo_when_validRequest() {
        // Arrange
        when(idempotentService.acquire(any(UserContext.class), eq(TodoConstants.BIZ_TYPE_TODO_CREATE),
                eq(TEST_REQUEST_ID))).thenReturn(null);
        when(idGenerator.nextId()).thenReturn(TEST_ITEM_ID);
        when(todoItemMapper.insert(any(TodoItemDO.class))).thenReturn(1);

        // Act
        TodoCreateResult result = newService(true)
                .create(buildRequest("提交周报", "整理本周研发进展"), buildUserContext());

        // Assert
        assertThat(result.getItemId()).isEqualTo(TEST_ITEM_ID);
        assertThat(result.getTitle()).isEqualTo("提交周报");
        assertThat(result.getStatus()).isEqualTo(TodoStatusEnum.PENDING.getCode());
        assertThat(result.getDuplicated()).isFalse();
        assertThat(result.getGmtCreate()).isNotNull();
        verify(idempotentService, times(1))
                .confirm(any(UserContext.class), eq(TodoConstants.BIZ_TYPE_TODO_CREATE),
                        eq(TEST_REQUEST_ID), eq(TEST_ITEM_ID));
    }

    @Test
    void should_persistServerControlledFields_when_createSuccess() {
        // Arrange
        when(idempotentService.acquire(any(UserContext.class), anyString(), anyString())).thenReturn(null);
        when(idGenerator.nextId()).thenReturn(TEST_ITEM_ID);
        when(todoItemMapper.insert(any(TodoItemDO.class))).thenReturn(1);
        ArgumentCaptor<TodoItemDO> captor = ArgumentCaptor.forClass(TodoItemDO.class);

        // Act
        newService(true).create(buildRequest("提交周报", null), buildUserContext());

        // Assert
        verify(todoItemMapper).insert(captor.capture());
        TodoItemDO saved = captor.getValue();
        assertThat(saved.getTenantId()).isEqualTo(TEST_TENANT_ID);
        assertThat(saved.getUserId()).isEqualTo(TEST_USER_ID);
        assertThat(saved.getStatus()).isEqualTo(TodoStatusEnum.PENDING.getCode());
        assertThat(saved.getPriority()).isEqualTo(TodoPriorityEnum.MEDIUM.getCode());
        assertThat(saved.getContent()).isEmpty();
        assertThat(saved.getDueTime()).isNull();
        assertThat(saved.getDeleted()).isZero();
        assertThat(saved.getGmtCreate()).isNotNull();
        assertThat(saved.getGmtModified()).isNotNull();
    }

    @Test
    void should_trimAndEscapeTitle_when_titleHasWhitespaceAndSpecialChars() {
        // Arrange
        when(idempotentService.acquire(any(UserContext.class), anyString(), anyString())).thenReturn(null);
        when(idGenerator.nextId()).thenReturn(TEST_ITEM_ID);
        when(todoItemMapper.insert(any(TodoItemDO.class))).thenReturn(1);
        ArgumentCaptor<TodoItemDO> captor = ArgumentCaptor.forClass(TodoItemDO.class);

        // Act
        newService(true).create(buildRequest("  提交<script>  ", "  描述  "), buildUserContext());

        // Assert
        verify(todoItemMapper).insert(captor.capture());
        assertThat(captor.getValue().getTitle()).isEqualTo("提交&lt;script&gt;");
        assertThat(captor.getValue().getContent()).isEqualTo("描述");
    }

    @Test
    void should_throwException_when_titleIsBlank() {
        // Arrange
        TodoCreateRequest request = buildRequest("   ", "描述");

        // Act & Assert
        assertThatThrownBy(() -> newService(true).create(request, buildUserContext()))
                .isInstanceOf(BusinessException.class)
                .hasFieldOrPropertyWithValue("code", ErrorCode.TODO_TITLE_REQUIRED.getCode());
        verify(todoItemMapper, never()).insert(any(TodoItemDO.class));
    }

    @Test
    void should_throwException_when_titleExceedsMaxLength() {
        // Arrange
        String longTitle = "待".repeat(TodoConstants.TITLE_MAX_LEN + 1);

        // Act & Assert
        assertThatThrownBy(() -> newService(true).create(buildRequest(longTitle, null), buildUserContext()))
                .isInstanceOf(BusinessException.class)
                .hasFieldOrPropertyWithValue("code", ErrorCode.TODO_TITLE_TOO_LONG.getCode());
    }

    @Test
    void should_acceptTitle_when_titleExactlyMaxLength() {
        // Arrange
        String title = "待".repeat(TodoConstants.TITLE_MAX_LEN);
        when(idempotentService.acquire(any(UserContext.class), anyString(), anyString())).thenReturn(null);
        when(idGenerator.nextId()).thenReturn(TEST_ITEM_ID);
        when(todoItemMapper.insert(any(TodoItemDO.class))).thenReturn(1);

        // Act
        TodoCreateResult result = newService(true).create(buildRequest(title, null), buildUserContext());

        // Assert
        assertThat(result.getTitle()).hasSize(TodoConstants.TITLE_MAX_LEN);
    }

    @Test
    void should_throwException_when_contentExceedsMaxLength() {
        // Arrange
        String longContent = "描".repeat(TodoConstants.CONTENT_MAX_LEN + 1);

        // Act & Assert
        assertThatThrownBy(() -> newService(true).create(buildRequest("提交周报", longContent), buildUserContext()))
                .isInstanceOf(BusinessException.class)
                .hasFieldOrPropertyWithValue("code", ErrorCode.TODO_CONTENT_TOO_LONG.getCode());
    }

    @Test
    void should_throwException_when_priorityIllegal() {
        // Arrange
        TodoCreateRequest request = buildRequest("提交周报", null);
        request.setPriority(5);

        // Act & Assert
        assertThatThrownBy(() -> newService(true).create(request, buildUserContext()))
                .isInstanceOf(BusinessException.class)
                .hasFieldOrPropertyWithValue("code", ErrorCode.TODO_PRIORITY_INVALID.getCode());
    }

    @Test
    void should_throwException_when_requestIdHasIllegalChars() {
        // Arrange
        TodoCreateRequest request = buildRequest("提交周报", null);
        request.setRequestId("bad id$");

        // Act & Assert
        assertThatThrownBy(() -> newService(true).create(request, buildUserContext()))
                .isInstanceOf(BusinessException.class)
                .hasFieldOrPropertyWithValue("code", ErrorCode.TODO_REQUEST_ID_INVALID.getCode());
    }

    @Test
    void should_throwException_when_requestIdTooLong() {
        // Arrange
        TodoCreateRequest request = buildRequest("提交周报", null);
        request.setRequestId("a".repeat(TodoConstants.REQUEST_ID_MAX_LEN + 1));

        // Act & Assert
        assertThatThrownBy(() -> newService(true).create(request, buildUserContext()))
                .isInstanceOf(BusinessException.class)
                .hasFieldOrPropertyWithValue("code", ErrorCode.TODO_REQUEST_ID_INVALID.getCode());
    }

    @Test
    void should_generateRequestId_when_requestIdAbsent() {
        // Arrange
        when(idempotentService.acquire(any(UserContext.class), anyString(), anyString())).thenReturn(null);
        when(idGenerator.nextId()).thenReturn(TEST_ITEM_ID);
        when(todoItemMapper.insert(any(TodoItemDO.class))).thenReturn(1);
        TodoCreateRequest request = buildRequest("提交周报", null);
        request.setRequestId(null);
        ArgumentCaptor<String> requestIdCaptor = ArgumentCaptor.forClass(String.class);

        // Act
        newService(true).create(request, buildUserContext());

        // Assert
        verify(idempotentService).acquire(any(UserContext.class), eq(TodoConstants.BIZ_TYPE_TODO_CREATE),
                requestIdCaptor.capture());
        assertThat(requestIdCaptor.getValue()).isNotBlank().hasSize(36);
    }

    @Test
    void should_rejectCreate_when_switchDisabled() {
        // Arrange
        TodoCreateRequest request = buildRequest("提交周报", null);

        // Act & Assert
        assertThatThrownBy(() -> newService(false).create(request, buildUserContext()))
                .isInstanceOf(BusinessException.class)
                .hasFieldOrPropertyWithValue("code", ErrorCode.TODO_FEATURE_DISABLED.getCode());
        verify(todoItemMapper, never()).insert(any(TodoItemDO.class));
    }

    @Test
    void should_allowCreate_when_switchTurnedOnAtRuntime() {
        // Arrange
        when(environment.getProperty(TodoConstants.CREATE_ENABLED_KEY, Boolean.TRUE.toString()))
                .thenReturn(Boolean.FALSE.toString(), Boolean.TRUE.toString());
        when(idempotentService.acquire(any(UserContext.class), anyString(), anyString())).thenReturn(null);
        when(idGenerator.nextId()).thenReturn(TEST_ITEM_ID);
        when(todoItemMapper.insert(any(TodoItemDO.class))).thenReturn(1);
        TodoServiceImpl service = new TodoServiceImpl(todoItemMapper, idempotentService, idGenerator, environment);

        // Act & Assert
        assertThatThrownBy(() -> service.create(buildRequest("提交周报", null), buildUserContext()))
                .isInstanceOf(BusinessException.class)
                .hasFieldOrPropertyWithValue("code", ErrorCode.TODO_FEATURE_DISABLED.getCode());
        TodoCreateResult result = service.create(buildRequest("提交周报", null), buildUserContext());
        assertThat(result.getDuplicated()).isFalse();
    }

    @Test
    void should_releaseIdempotentAndRethrow_when_insertFailsWithoutDuplicateKey() {
        // Arrange
        when(idempotentService.acquire(any(UserContext.class), anyString(), anyString())).thenReturn(null);
        when(idGenerator.nextId()).thenReturn(TEST_ITEM_ID);
        when(todoItemMapper.insert(any(TodoItemDO.class)))
                .thenThrow(new DataAccessResourceFailureException("db down"));

        // Act & Assert
        assertThatThrownBy(() -> newService(true).create(buildRequest("提交周报", null), buildUserContext()))
                .isInstanceOf(DataAccessResourceFailureException.class);
        verify(idempotentService, times(1)).release(any(UserContext.class), eq(TodoConstants.BIZ_TYPE_TODO_CREATE),
                eq(TEST_REQUEST_ID), eq(ErrorCode.TODO_STORAGE_ERROR.getCode()));
        verify(idempotentService, never()).confirm(any(UserContext.class), anyString(), anyString(), anyLong());
    }

    @Test
    void should_releaseIdempotent_when_businessFailureOccurs() {
        // Arrange
        when(idempotentService.acquire(any(UserContext.class), anyString(), anyString())).thenReturn(null);
        when(idGenerator.nextId()).thenThrow(new BusinessException(ErrorCode.TODO_STORAGE_ERROR));

        // Act & Assert
        assertThatThrownBy(() -> newService(true).create(buildRequest("提交周报", null), buildUserContext()))
                .isInstanceOf(BusinessException.class)
                .hasFieldOrPropertyWithValue("code", ErrorCode.TODO_STORAGE_ERROR.getCode());
        verify(idempotentService, times(1)).release(any(UserContext.class), eq(TodoConstants.BIZ_TYPE_TODO_CREATE),
                eq(TEST_REQUEST_ID), eq(ErrorCode.TODO_STORAGE_ERROR.getCode()));
    }

    @Test
    void should_rethrowOriginalException_when_releaseItselfFails() {
        // Arrange
        when(idempotentService.acquire(any(UserContext.class), anyString(), anyString())).thenReturn(null);
        when(idGenerator.nextId()).thenReturn(TEST_ITEM_ID);
        when(todoItemMapper.insert(any(TodoItemDO.class)))
                .thenThrow(new DataAccessResourceFailureException("db down"));
        doThrow(new DataAccessResourceFailureException("release failed"))
                .when(idempotentService).release(any(UserContext.class), anyString(), anyString(), anyString());

        // Act & Assert
        assertThatThrownBy(() -> newService(true).create(buildRequest("提交周报", null), buildUserContext()))
                .isInstanceOf(DataAccessResourceFailureException.class)
                .hasMessageContaining("db down");
    }

    @Test
    void should_escapeTitleWithoutExceedingColumnWidth_when_titleExactlyMaxLength() {
        // Arrange
        String title = "&".repeat(TodoConstants.TITLE_MAX_LEN);
        when(idempotentService.acquire(any(UserContext.class), anyString(), anyString())).thenReturn(null);
        when(idGenerator.nextId()).thenReturn(TEST_ITEM_ID);
        when(todoItemMapper.insert(any(TodoItemDO.class))).thenReturn(1);
        ArgumentCaptor<TodoItemDO> captor = ArgumentCaptor.forClass(TodoItemDO.class);

        // Act
        newService(true).create(buildRequest(title, null), buildUserContext());

        // Assert
        verify(todoItemMapper).insert(captor.capture());
        String savedTitle = captor.getValue().getTitle();
        assertThat(savedTitle).isEqualTo("&amp;".repeat(TodoConstants.TITLE_MAX_LEN));
        assertThat(savedTitle.codePointCount(0, savedTitle.length()))
                .isLessThanOrEqualTo(TodoConstants.TITLE_COLUMN_MAX_LEN);
    }

    @Test
    void should_throwException_when_escapedTitleExceedsColumnWidth() {
        // Arrange：41 个双引号原文未超业务上限 100，但转义后为 246 字符，突破列宽 200
        String title = "\"".repeat(TodoConstants.TITLE_COLUMN_MAX_LEN / 5 + 1);

        // Act & Assert
        assertThatThrownBy(() -> newService(true).create(buildRequest(title, null), buildUserContext()))
                .isInstanceOf(BusinessException.class)
                .hasFieldOrPropertyWithValue("code", ErrorCode.TODO_TITLE_TOO_LONG.getCode());
        verify(todoItemMapper, never()).insert(any(TodoItemDO.class));
    }

    @Test
    void should_returnFirstResult_when_idempotentHit() {
        // Arrange
        when(idempotentService.acquire(any(UserContext.class), anyString(), anyString())).thenReturn(TEST_ITEM_ID);
        when(todoItemMapper.selectByItemId(TEST_TENANT_ID, TEST_USER_ID, TEST_ITEM_ID))
                .thenReturn(buildItem(TEST_ITEM_ID));

        // Act
        TodoCreateResult result = newService(true).create(buildRequest("提交周报", null), buildUserContext());

        // Assert
        assertThat(result.getItemId()).isEqualTo(TEST_ITEM_ID);
        assertThat(result.getDuplicated()).isTrue();
        verify(todoItemMapper, never()).insert(any(TodoItemDO.class));
    }

    @Test
    void should_returnFirstResult_when_duplicateKeyException() {
        // Arrange
        when(idempotentService.acquire(any(UserContext.class), anyString(), anyString())).thenReturn(null);
        when(idGenerator.nextId()).thenReturn(TEST_ITEM_ID);
        when(todoItemMapper.insert(any(TodoItemDO.class))).thenThrow(new DuplicateKeyException("uk_todo_item_request"));
        when(todoItemMapper.selectByRequestId(eq(TEST_TENANT_ID), eq(TEST_USER_ID), eq(TEST_REQUEST_ID)))
                .thenReturn(buildItem(TEST_ITEM_ID));

        // Act
        TodoCreateResult result = newService(true).create(buildRequest("提交周报", null), buildUserContext());

        // Assert
        assertThat(result.getDuplicated()).isTrue();
        assertThat(result.getItemId()).isEqualTo(TEST_ITEM_ID);
        verify(idempotentService, never()).confirm(any(UserContext.class), anyString(), anyString(), anyLong());
    }

    @Test
    void should_throwProcessingException_when_duplicateKeyAndNoRecord() {
        // Arrange
        when(idempotentService.acquire(any(UserContext.class), anyString(), anyString())).thenReturn(null);
        when(idGenerator.nextId()).thenReturn(TEST_ITEM_ID);
        when(todoItemMapper.insert(any(TodoItemDO.class))).thenThrow(new DuplicateKeyException("uk_todo_item_request"));
        when(todoItemMapper.selectByRequestId(anyLong(), anyString(), anyString())).thenReturn(null);

        // Act & Assert
        assertThatThrownBy(() -> newService(true).create(buildRequest("提交周报", null), buildUserContext()))
                .isInstanceOf(BusinessException.class)
                .hasFieldOrPropertyWithValue("code", ErrorCode.TODO_DUPLICATED_PROCESSING.getCode());
    }

    /**
     * 构造创建入参
     *
     * @param title   事项名称
     * @param content 事项描述
     * @return 创建入参
     */
    private TodoCreateRequest buildRequest(String title, String content) {
        TodoCreateRequest request = new TodoCreateRequest();
        request.setTitle(title);
        request.setContent(content);
        request.setRequestId(TEST_REQUEST_ID);
        request.setPriority(TodoPriorityEnum.MEDIUM.getCode());
        return request;
    }

    /**
     * 构造当前用户上下文
     *
     * @return 用户上下文
     */
    private UserContext buildUserContext() {
        return new UserContext(TEST_USER_ID, TEST_TENANT_ID);
    }

    /**
     * 构造已存在的待办记录
     *
     * @param itemId 业务主键
     * @return 待办事项数据对象
     */
    private TodoItemDO buildItem(long itemId) {
        TodoItemDO item = new TodoItemDO();
        item.setItemId(itemId);
        item.setTenantId(TEST_TENANT_ID);
        item.setUserId(TEST_USER_ID);
        item.setTitle("提交周报");
        item.setContent("");
        item.setStatus(TodoStatusEnum.PENDING.getCode());
        item.setPriority(TodoPriorityEnum.MEDIUM.getCode());
        item.setRequestId(TEST_REQUEST_ID);
        item.setDeleted(0);
        item.setGmtCreate(LocalDateTime.of(2026, 12, 1, 10, 20, 31));
        return item;
    }
}
