package com.example.todo.todo.service.impl;

import java.util.UUID;

import org.junit.jupiter.api.Test;
import org.junit.jupiter.api.extension.ExtendWith;
import org.mockito.ArgumentCaptor;
import org.mockito.InjectMocks;
import org.mockito.Mock;
import org.mockito.junit.jupiter.MockitoExtension;
import org.springframework.dao.DuplicateKeyException;

import com.example.todo.common.BizException;
import com.example.todo.common.ErrorCode;
import com.example.todo.common.UserContext;
import com.example.todo.todo.dao.mapper.TodoItemMapper;
import com.example.todo.todo.model.dto.CreateTodoItemRequest;
import com.example.todo.todo.model.entity.TodoItemDO;
import com.example.todo.todo.service.IdempotentService;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertNotNull;
import static org.junit.jupiter.api.Assertions.assertThrows;
import static org.mockito.ArgumentMatchers.any;
import static org.mockito.ArgumentMatchers.eq;
import static org.mockito.Mockito.never;
import static org.mockito.Mockito.verify;
import static org.mockito.Mockito.when;

@ExtendWith(MockitoExtension.class)
class TodoItemServiceImplTest {

    private static final UserContext CONTEXT = new UserContext(1L, 2L);

    @Mock
    private TodoItemMapper todoItemMapper;

    @Mock
    private IdempotentService idempotentService;

    @InjectMocks
    private TodoItemServiceImpl todoItemService;

    @Test
    void should_createTodoItem_when_validRequest() {
        CreateTodoItemRequest request = buildRequest("准备周会材料", "整理本周进展", "idem-1");
        when(idempotentService.findExisting(1L, 2L, "idem-1")).thenReturn(null);
        when(todoItemMapper.insert(any(TodoItemDO.class))).thenAnswer(invocation -> {
            TodoItemDO item = invocation.getArgument(0);
            item.setId(1001L);
            return 1;
        });

        TodoItemDO result = todoItemService.createTodoItem(CONTEXT, request);

        assertEquals(1001L, result.getId());
        assertEquals(0, result.getStatus());
        assertEquals(0, result.getIsDeleted());
        assertEquals(1L, result.getTenantId());
        assertEquals(2L, result.getOwnerId());
        assertNotNull(result.getGmtCreate());
    }

    @Test
    void should_generateIdemKey_when_idemKeyBlank() {
        CreateTodoItemRequest request = buildRequest("准备周会材料", null, "  ");
        ArgumentCaptor<TodoItemDO> captor = ArgumentCaptor.forClass(TodoItemDO.class);
        when(todoItemMapper.insert(captor.capture())).thenReturn(1);

        TodoItemDO result = todoItemService.createTodoItem(CONTEXT, request);

        assertNotNull(result.getIdemKey());
        UUID.fromString(result.getIdemKey());
        verify(idempotentService, never()).findExisting(any(), any(), any());
    }

    @Test
    void should_returnExisting_when_idemKeyHit() {
        CreateTodoItemRequest request = buildRequest("准备周会材料", "描述", "idem-1");
        TodoItemDO existing = new TodoItemDO();
        existing.setId(88L);
        when(idempotentService.findExisting(1L, 2L, "idem-1")).thenReturn(existing);

        TodoItemDO result = todoItemService.createTodoItem(CONTEXT, request);

        assertEquals(88L, result.getId());
        verify(todoItemMapper, never()).insert(any(TodoItemDO.class));
    }

    @Test
    void should_returnExisting_when_concurrentDuplicateKey() {
        CreateTodoItemRequest request = buildRequest("准备周会材料", "描述", "idem-1");
        TodoItemDO existing = new TodoItemDO();
        existing.setId(99L);
        when(idempotentService.findExisting(1L, 2L, "idem-1")).thenReturn(null, existing);
        when(todoItemMapper.insert(any(TodoItemDO.class))).thenThrow(new DuplicateKeyException("dup"));

        TodoItemDO result = todoItemService.createTodoItem(CONTEXT, request);

        assertEquals(99L, result.getId());
    }

    @Test
    void should_throwTodo001_when_titleBlank() {
        CreateTodoItemRequest request = buildRequest("   ", "描述", null);

        BizException ex = assertThrows(BizException.class,
                () -> todoItemService.createTodoItem(CONTEXT, request));

        assertEquals(ErrorCode.TODO_001, ex.getErrorCode());
    }

    @Test
    void should_throwTodo002_when_titleTooLong() {
        CreateTodoItemRequest request = buildRequest("a".repeat(101), "描述", null);

        BizException ex = assertThrows(BizException.class,
                () -> todoItemService.createTodoItem(CONTEXT, request));

        assertEquals(ErrorCode.TODO_002, ex.getErrorCode());
    }

    @Test
    void should_throwTodo003_when_descriptionTooLong() {
        CreateTodoItemRequest request = buildRequest("标题", "a".repeat(1001), null);

        BizException ex = assertThrows(BizException.class,
                () -> todoItemService.createTodoItem(CONTEXT, request));

        assertEquals(ErrorCode.TODO_003, ex.getErrorCode());
    }

    @Test
    void should_throwTodo005_when_insertFailed() {
        CreateTodoItemRequest request = buildRequest("标题", "描述", null);
        when(todoItemMapper.insert(any(TodoItemDO.class))).thenThrow(new IllegalStateException("db down"));

        BizException ex = assertThrows(BizException.class,
                () -> todoItemService.createTodoItem(CONTEXT, request));

        assertEquals(ErrorCode.TODO_005, ex.getErrorCode());
    }

    @Test
    void should_throwCommon001_when_contextMissing() {
        CreateTodoItemRequest request = buildRequest("标题", "描述", null);

        BizException ex = assertThrows(BizException.class,
                () -> todoItemService.createTodoItem(null, request));

        assertEquals(ErrorCode.COMMON_001, ex.getErrorCode());
    }

    @Test
    void should_escapeHtml_when_inputContainsSpecialChars() {
        CreateTodoItemRequest request = buildRequest("标题<script>", "描述", null);
        when(todoItemMapper.insert(any(TodoItemDO.class))).thenAnswer(invocation -> {
            TodoItemDO item = invocation.getArgument(0);
            item.setId(1L);
            return 1;
        });

        TodoItemDO result = todoItemService.createTodoItem(CONTEXT, request);

        assertEquals("标题&lt;script&gt;", result.getTitle());
    }

    @Test
    void should_acceptTitle_when_lengthWithinLimitBeforeEscaping() {
        CreateTodoItemRequest request = buildRequest("<".repeat(100), "描述", null);
        when(todoItemMapper.insert(any(TodoItemDO.class))).thenAnswer(invocation -> {
            TodoItemDO item = invocation.getArgument(0);
            item.setId(7L);
            return 1;
        });

        TodoItemDO result = todoItemService.createTodoItem(CONTEXT, request);

        assertEquals(7L, result.getId());
        assertEquals(100, result.getTitle().length());
    }

    @Test
    void should_throwCommon002_when_idemKeyTooLong() {
        CreateTodoItemRequest request = buildRequest("标题", "描述", "k".repeat(65));

        BizException ex = assertThrows(BizException.class,
                () -> todoItemService.createTodoItem(CONTEXT, request));

        assertEquals(ErrorCode.COMMON_002, ex.getErrorCode());
    }

    @Test
    void should_storeEmptyDescription_when_descriptionNull() {
        CreateTodoItemRequest request = buildRequest("标题", null, null);
        when(todoItemMapper.insert(any(TodoItemDO.class))).thenAnswer(invocation -> {
            TodoItemDO item = invocation.getArgument(0);
            item.setId(8L);
            return 1;
        });

        TodoItemDO result = todoItemService.createTodoItem(CONTEXT, request);

        assertEquals("", result.getDescription());
    }

    private CreateTodoItemRequest buildRequest(String title, String description, String idemKey) {
        CreateTodoItemRequest request = new CreateTodoItemRequest();
        request.setTitle(title);
        request.setDescription(description);
        request.setIdemKey(idemKey);
        return request;
    }
}
