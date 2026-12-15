package com.dtazziboot.todo.service.impl;

import com.dtazziboot.todo.auth.LoginUser;
import com.dtazziboot.todo.auth.LoginUserContext;
import com.dtazziboot.todo.common.ResultCode;
import com.dtazziboot.todo.config.TodoProperties;
import com.dtazziboot.todo.exception.BizException;
import com.dtazziboot.todo.mapper.TodoItemMapper;
import com.dtazziboot.todo.model.dto.TodoItemCreateRequest;
import com.dtazziboot.todo.model.dto.TodoItemCreateResponse;
import com.dtazziboot.todo.model.entity.TodoItemDO;
import org.junit.jupiter.api.AfterEach;
import org.junit.jupiter.api.BeforeEach;
import org.junit.jupiter.api.Test;
import org.junit.jupiter.api.extension.ExtendWith;
import org.mockito.ArgumentCaptor;
import org.mockito.InjectMocks;
import org.mockito.Mock;
import org.mockito.junit.jupiter.MockitoExtension;
import org.springframework.dao.DuplicateKeyException;

import java.time.LocalDateTime;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertThrows;
import static org.mockito.ArgumentMatchers.any;
import static org.mockito.ArgumentMatchers.anyString;
import static org.mockito.ArgumentMatchers.eq;
import static org.mockito.Mockito.never;
import static org.mockito.Mockito.verify;
import static org.mockito.Mockito.when;

@ExtendWith(MockitoExtension.class)
class TodoItemServiceImplTest {

    @Mock
    private TodoItemMapper todoItemMapper;

    @Mock
    private TodoProperties todoProperties;

    @InjectMocks
    private TodoItemServiceImpl todoItemService;

    @BeforeEach
    void setUp() {
        LoginUserContext.set(new LoginUser("tenant-1", "user-1"));
    }

    @AfterEach
    void tearDown() {
        LoginUserContext.clear();
    }

    @Test
    void should_createSuccessfully_when_validRequest() {
        TodoItemCreateRequest request = buildRequest("准备周会材料", "整理本周进展", "req-1");
        when(todoProperties.isEnabled()).thenReturn(true);
        when(todoProperties.getDedupWindowSeconds()).thenReturn(5L);
        when(todoItemMapper.selectRecentDuplicate(eq("tenant-1"), eq("user-1"), eq("准备周会材料"),
                eq("整理本周进展"), any(LocalDateTime.class))).thenReturn(null);
        when(todoItemMapper.insert(any(TodoItemDO.class))).thenAnswer(invocation -> {
            TodoItemDO entity = invocation.getArgument(0);
            entity.setId(1001L);
            return 1;
        });

        TodoItemCreateResponse response = todoItemService.create(request);

        assertEquals(1001L, response.getId());
        assertEquals("准备周会材料", response.getName());
        ArgumentCaptor<TodoItemDO> captor = ArgumentCaptor.forClass(TodoItemDO.class);
        verify(todoItemMapper).insert(captor.capture());
        TodoItemDO saved = captor.getValue();
        assertEquals("tenant-1", saved.getTenantId());
        assertEquals("user-1", saved.getCreatorId());
        assertEquals(0, saved.getStatus());
        assertEquals(0, saved.getIsDeleted());
        assertEquals(0, saved.getVersion());
    }

    @Test
    void should_throwUnauthorized_when_loginContextAbsent() {
        LoginUserContext.clear();
        TodoItemCreateRequest request = buildRequest("name", "desc", null);

        BizException ex = assertThrows(BizException.class, () -> todoItemService.create(request));

        assertEquals(ResultCode.UNAUTHORIZED, ex.getResultCode());
        verify(todoItemMapper, never()).insert(any(TodoItemDO.class));
    }

    @Test
    void should_throwParamInvalid_when_nameBlank() {
        TodoItemCreateRequest request = buildRequest("   ", "desc", null);
        when(todoProperties.isEnabled()).thenReturn(true);

        BizException ex = assertThrows(BizException.class, () -> todoItemService.create(request));

        assertEquals(ResultCode.PARAM_INVALID, ex.getResultCode());
        verify(todoItemMapper, never()).insert(any(TodoItemDO.class));
    }

    @Test
    void should_throwParamInvalid_when_nameTooLong() {
        TodoItemCreateRequest request = buildRequest("a".repeat(101), "desc", null);
        when(todoProperties.isEnabled()).thenReturn(true);

        BizException ex = assertThrows(BizException.class, () -> todoItemService.create(request));

        assertEquals(ResultCode.PARAM_INVALID, ex.getResultCode());
    }

    @Test
    void should_throwParamInvalid_when_descriptionTooLong() {
        TodoItemCreateRequest request = buildRequest("name", "d".repeat(501), null);
        when(todoProperties.isEnabled()).thenReturn(true);

        BizException ex = assertThrows(BizException.class, () -> todoItemService.create(request));

        assertEquals(ResultCode.PARAM_INVALID, ex.getResultCode());
    }

    @Test
    void should_returnExisting_when_duplicateInWindow() {
        TodoItemCreateRequest request = buildRequest("准备周会材料", "整理本周进展", null);
        when(todoProperties.isEnabled()).thenReturn(true);
        when(todoProperties.getDedupWindowSeconds()).thenReturn(5L);
        TodoItemDO existing = new TodoItemDO();
        existing.setId(888L);
        existing.setName("准备周会材料");
        existing.setDescription("整理本周进展");
        when(todoItemMapper.selectRecentDuplicate(anyString(), anyString(), anyString(), anyString(),
                any(LocalDateTime.class))).thenReturn(existing);

        TodoItemCreateResponse response = todoItemService.create(request);

        assertEquals(888L, response.getId());
        verify(todoItemMapper, never()).insert(any(TodoItemDO.class));
    }

    @Test
    void should_throwFeatureDisabled_when_switchOff() {
        TodoItemCreateRequest request = buildRequest("name", "desc", null);
        when(todoProperties.isEnabled()).thenReturn(false);

        BizException ex = assertThrows(BizException.class, () -> todoItemService.create(request));

        assertEquals(ResultCode.FEATURE_DISABLED, ex.getResultCode());
    }

    @Test
    void should_throwSystemError_when_insertReturnsZero() {
        TodoItemCreateRequest request = buildRequest("name", "desc", null);
        when(todoProperties.isEnabled()).thenReturn(true);
        when(todoProperties.getDedupWindowSeconds()).thenReturn(0L);
        when(todoItemMapper.insert(any(TodoItemDO.class))).thenReturn(0);

        BizException ex = assertThrows(BizException.class, () -> todoItemService.create(request));

        assertEquals(ResultCode.SYSTEM_ERROR, ex.getResultCode());
    }

    @Test
    void should_returnExisting_when_requestIdHit() {
        TodoItemCreateRequest request = buildRequest("准备周会材料", "整理本周进展", "req-dup");
        when(todoProperties.isEnabled()).thenReturn(true);
        TodoItemDO existing = new TodoItemDO();
        existing.setId(777L);
        existing.setName("准备周会材料");
        existing.setDescription("整理本周进展");
        when(todoItemMapper.selectByRequestId(eq("tenant-1"), eq("user-1"), eq("req-dup")))
                .thenReturn(existing);

        TodoItemCreateResponse response = todoItemService.create(request);

        assertEquals(777L, response.getId());
        verify(todoItemMapper, never()).insert(any(TodoItemDO.class));
    }

    @Test
    void should_returnExisting_when_concurrentInsertHitsUniqueKey() {
        TodoItemCreateRequest request = buildRequest("准备周会材料", "整理本周进展", "req-concurrent");
        when(todoProperties.isEnabled()).thenReturn(true);
        when(todoProperties.getDedupWindowSeconds()).thenReturn(0L);
        TodoItemDO existing = new TodoItemDO();
        existing.setId(666L);
        existing.setName("准备周会材料");
        existing.setDescription("整理本周进展");
        when(todoItemMapper.selectByRequestId(eq("tenant-1"), eq("user-1"), eq("req-concurrent")))
                .thenReturn(null)
                .thenReturn(existing);
        when(todoItemMapper.insert(any(TodoItemDO.class))).thenThrow(new DuplicateKeyException("duplicate"));

        TodoItemCreateResponse response = todoItemService.create(request);

        assertEquals(666L, response.getId());
    }

    @Test
    void should_throwParamInvalid_when_requestIdTooLong() {
        TodoItemCreateRequest request = buildRequest("name", "desc", "r".repeat(65));
        when(todoProperties.isEnabled()).thenReturn(true);

        BizException ex = assertThrows(BizException.class, () -> todoItemService.create(request));

        assertEquals(ResultCode.PARAM_INVALID, ex.getResultCode());
    }

    @Test
    void should_trimNameAndDefaultDescription_when_descriptionNull() {
        TodoItemCreateRequest request = buildRequest("  准备周会材料  ", null, null);
        when(todoProperties.isEnabled()).thenReturn(true);
        when(todoProperties.getDedupWindowSeconds()).thenReturn(5L);
        when(todoItemMapper.selectRecentDuplicate(eq("tenant-1"), eq("user-1"), eq("准备周会材料"),
                eq(""), any(LocalDateTime.class))).thenReturn(null);
        when(todoItemMapper.insert(any(TodoItemDO.class))).thenAnswer(invocation -> {
            TodoItemDO entity = invocation.getArgument(0);
            entity.setId(1002L);
            return 1;
        });

        TodoItemCreateResponse response = todoItemService.create(request);

        assertEquals("准备周会材料", response.getName());
        assertEquals("", response.getDescription());
    }

    private TodoItemCreateRequest buildRequest(String name, String description, String requestId) {
        TodoItemCreateRequest request = new TodoItemCreateRequest();
        request.setName(name);
        request.setDescription(description);
        request.setRequestId(requestId);
        return request;
    }
}
