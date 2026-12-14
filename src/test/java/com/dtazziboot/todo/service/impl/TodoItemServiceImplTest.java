package com.dtazziboot.todo.service.impl;

import com.dtazziboot.todo.api.request.CreateTodoItemRequest;
import com.dtazziboot.todo.common.constant.ErrorCode;
import com.dtazziboot.todo.common.constant.TodoStatusEnum;
import com.dtazziboot.todo.common.context.OperatorContext;
import com.dtazziboot.todo.common.exception.BusinessException;
import com.dtazziboot.todo.dao.entity.TodoItemDO;
import com.dtazziboot.todo.dao.entity.TodoRequestLogDO;
import com.dtazziboot.todo.dao.mapper.TodoItemMapper;
import com.dtazziboot.todo.model.vo.TodoItemVO;
import com.dtazziboot.todo.service.TodoRequestLogService;
import org.junit.jupiter.api.Test;
import org.junit.jupiter.api.extension.ExtendWith;
import org.junit.jupiter.params.ParameterizedTest;
import org.junit.jupiter.params.provider.NullAndEmptySource;
import org.junit.jupiter.params.provider.ValueSource;
import org.mockito.ArgumentCaptor;
import org.mockito.InjectMocks;
import org.mockito.Mock;
import org.mockito.junit.jupiter.MockitoExtension;
import org.springframework.dao.DataIntegrityViolationException;

import java.time.LocalDateTime;

import static org.assertj.core.api.Assertions.assertThat;
import static org.assertj.core.api.Assertions.assertThatThrownBy;
import static org.mockito.ArgumentMatchers.any;
import static org.mockito.ArgumentMatchers.anyLong;
import static org.mockito.ArgumentMatchers.anyString;
import static org.mockito.ArgumentMatchers.eq;
import static org.mockito.Mockito.never;
import static org.mockito.Mockito.verify;
import static org.mockito.Mockito.when;

/**
 * 待办领域服务单元测试
 *
 * @author AiWork
 * @date 2026/12/14
 */
@ExtendWith(MockitoExtension.class)
class TodoItemServiceImplTest {

    private static final Long TENANT_ID = 1001L;
    private static final Long OWNER_ID = 2001L;
    private static final Long ITEM_ID = 3001L;
    private static final String REQUEST_ID = "8f1c2b7e-4d3a-4f6e-9a11-2c0f5d7b1e33";
    private static final String TITLE = "提交季度复盘材料";
    private static final String DESCRIPTION = "整理 Q4 数据并发送给组长";

    @Mock
    private TodoItemMapper todoItemMapper;

    @Mock
    private TodoRequestLogService todoRequestLogService;

    @InjectMocks
    private TodoItemServiceImpl todoItemService;

    // ==================== createTodoItem 测试 ====================

    @Test
    void should_createTodoItem_when_requestIsValid() {
        // Arrange
        stubInsertReturnsId();
        when(todoRequestLogService.register(TENANT_ID, OWNER_ID, REQUEST_ID, ITEM_ID)).thenReturn(true);

        // Act
        TodoItemVO result = todoItemService.createTodoItem(buildRequest(TITLE, DESCRIPTION, REQUEST_ID), buildOperator());

        // Assert
        assertThat(result.getId()).isEqualTo(ITEM_ID);
        assertThat(result.getTitle()).isEqualTo(TITLE);
        assertThat(result.getDescription()).isEqualTo(DESCRIPTION);
        assertThat(result.getStatus()).isEqualTo(TodoStatusEnum.PENDING.getCode());
        assertThat(result.getDuplicated()).as("首次创建不应标记为幂等命中").isFalse();
    }

    @Test
    void should_persistServerSideFields_when_createTodoItem() {
        // Arrange
        stubInsertReturnsId();
        when(todoRequestLogService.register(TENANT_ID, OWNER_ID, REQUEST_ID, ITEM_ID)).thenReturn(true);
        ArgumentCaptor<TodoItemDO> captor = ArgumentCaptor.forClass(TodoItemDO.class);

        // Act
        todoItemService.createTodoItem(buildRequest("  " + TITLE + "  ", DESCRIPTION, REQUEST_ID), buildOperator());

        // Assert - 回查写入参数，验证服务端强制赋值与 trim
        verify(todoItemMapper).insert(captor.capture());
        TodoItemDO saved = captor.getValue();
        assertThat(saved.getTenantId()).isEqualTo(TENANT_ID);
        assertThat(saved.getOwnerId()).isEqualTo(OWNER_ID);
        assertThat(saved.getTitle()).as("名称应 trim 后入库").isEqualTo(TITLE);
        assertThat(saved.getDescription()).isEqualTo(DESCRIPTION);
        assertThat(saved.getStatus()).isEqualTo(TodoStatusEnum.PENDING.getCode());
        assertThat(saved.getVersion()).isZero();
        assertThat(saved.getIsDeleted()).isZero();
        assertThat(saved.getRequestId()).isEqualTo(REQUEST_ID);
    }

    @Test
    void should_returnHistory_when_requestIdDuplicated() {
        // Arrange
        TodoRequestLogDO requestLog = new TodoRequestLogDO();
        requestLog.setId(1L);
        requestLog.setItemId(ITEM_ID);
        when(todoRequestLogService.queryByRequestId(TENANT_ID, OWNER_ID, REQUEST_ID)).thenReturn(requestLog);
        when(todoItemMapper.selectByIdAndOwner(ITEM_ID, TENANT_ID, OWNER_ID)).thenReturn(buildStoredItem());

        // Act
        TodoItemVO result = todoItemService.createTodoItem(buildRequest(TITLE, DESCRIPTION, REQUEST_ID), buildOperator());

        // Assert
        assertThat(result.getId()).isEqualTo(ITEM_ID);
        assertThat(result.getDuplicated()).as("重复提交应标记 duplicated=true").isTrue();
        verify(todoItemMapper, never()).insert(any(TodoItemDO.class));
        verify(todoRequestLogService, never()).register(anyLong(), anyLong(), anyString(), anyLong());
    }

    @Test
    void should_skipIdempotent_when_requestIdIsBlank() {
        // Arrange
        stubInsertReturnsId();

        // Act
        TodoItemVO result = todoItemService.createTodoItem(buildRequest(TITLE, DESCRIPTION, "  "), buildOperator());

        // Assert
        assertThat(result.getDuplicated()).isFalse();
        verify(todoRequestLogService, never()).queryByRequestId(anyLong(), anyLong(), anyString());
        verify(todoRequestLogService, never()).register(anyLong(), anyLong(), anyString(), anyLong());
    }

    @ParameterizedTest
    @NullAndEmptySource
    @ValueSource(strings = {" ", "   ", "\t"})
    void should_throwException_when_titleIsBlank(String title) {
        // Act & Assert
        assertThatThrownBy(() -> todoItemService.createTodoItem(buildRequest(title, DESCRIPTION, null), buildOperator()))
                .isInstanceOf(BusinessException.class)
                .extracting(ex -> ((BusinessException) ex).getErrorCode())
                .as("名称 trim 后为空应返回 TODO_001")
                .isEqualTo(ErrorCode.TODO_001);
        verify(todoItemMapper, never()).insert(any(TodoItemDO.class));
    }

    @Test
    void should_throwException_when_titleTooLong() {
        // Arrange
        String title = "描".repeat(129);

        // Act & Assert
        assertThatThrownBy(() -> todoItemService.createTodoItem(buildRequest(title, DESCRIPTION, null), buildOperator()))
                .isInstanceOf(BusinessException.class)
                .extracting(ex -> ((BusinessException) ex).getErrorCode())
                .as("名称超过 128 字符应返回 TODO_002")
                .isEqualTo(ErrorCode.TODO_002);
    }

    @Test
    void should_createTodoItem_when_titleLengthEqualsBoundary() {
        // Arrange
        stubInsertReturnsId();
        when(todoRequestLogService.register(anyLong(), anyLong(), anyString(), anyLong())).thenReturn(true);
        String title = "描".repeat(128);

        // Act
        TodoItemVO result = todoItemService.createTodoItem(buildRequest(title, null, null), buildOperator());

        // Assert
        assertThat(result.getTitle()).hasSize(128);
        assertThat(result.getDescription()).as("描述未传应归一化为空串").isEmpty();
    }

    @Test
    void should_throwException_when_descriptionTooLong() {
        // Arrange
        String description = "述".repeat(1025);

        // Act & Assert
        assertThatThrownBy(() -> todoItemService.createTodoItem(buildRequest(TITLE, description, null), buildOperator()))
                .isInstanceOf(BusinessException.class)
                .extracting(ex -> ((BusinessException) ex).getErrorCode())
                .as("描述超过 1024 字符应返回 TODO_003")
                .isEqualTo(ErrorCode.TODO_003);
    }

    @ParameterizedTest
    @ValueSource(strings = {"a b", "bad;drop", "语义非法", "request#1"})
    void should_throwException_when_requestIdFormatInvalid(String requestId) {
        // Act & Assert
        assertThatThrownBy(() -> todoItemService.createTodoItem(buildRequest(TITLE, DESCRIPTION, requestId), buildOperator()))
                .isInstanceOf(BusinessException.class)
                .extracting(ex -> ((BusinessException) ex).getErrorCode())
                .as("幂等键含非法字符应返回 TODO_004")
                .isEqualTo(ErrorCode.TODO_004);
    }

    @Test
    void should_throwException_when_operatorMissing() {
        // Act & Assert
        assertThatThrownBy(() -> todoItemService.createTodoItem(buildRequest(TITLE, DESCRIPTION, null), null))
                .isInstanceOf(BusinessException.class)
                .extracting(ex -> ((BusinessException) ex).getErrorCode())
                .as("上下文缺失应返回 AUTH_001")
                .isEqualTo(ErrorCode.AUTH_001);
    }

    @Test
    void should_throwException_when_databaseInsertFails() {
        // Arrange
        when(todoItemMapper.insert(any(TodoItemDO.class))).thenThrow(new DataIntegrityViolationException("insert failed"));

        // Act & Assert
        assertThatThrownBy(() -> todoItemService.createTodoItem(buildRequest(TITLE, DESCRIPTION, null), buildOperator()))
                .isInstanceOf(BusinessException.class)
                .extracting(ex -> ((BusinessException) ex).getErrorCode())
                .as("写库异常应返回 TODO_006")
                .isEqualTo(ErrorCode.TODO_006);
    }

    @Test
    void should_throwException_when_idempotentRecordWithoutItem() {
        // Arrange
        TodoRequestLogDO requestLog = new TodoRequestLogDO();
        requestLog.setId(1L);
        requestLog.setItemId(ITEM_ID);
        when(todoRequestLogService.queryByRequestId(eq(TENANT_ID), eq(OWNER_ID), eq(REQUEST_ID))).thenReturn(requestLog);
        when(todoItemMapper.selectByIdAndOwner(ITEM_ID, TENANT_ID, OWNER_ID)).thenReturn(null);

        // Act & Assert
        assertThatThrownBy(() -> todoItemService.createTodoItem(buildRequest(TITLE, DESCRIPTION, REQUEST_ID), buildOperator()))
                .isInstanceOf(BusinessException.class)
                .extracting(ex -> ((BusinessException) ex).getErrorCode())
                .as("幂等记录对应待办缺失应返回 TODO_006 转人工修数")
                .isEqualTo(ErrorCode.TODO_006);
    }

    @Test
    void should_abortNewItem_when_concurrentRequestIdConflict() {
        // Arrange
        stubInsertReturnsId();
        when(todoRequestLogService.register(TENANT_ID, OWNER_ID, REQUEST_ID, ITEM_ID)).thenReturn(false);

        // Act & Assert
        assertThatThrownBy(() -> todoItemService.createTodoItem(buildRequest(TITLE, DESCRIPTION, REQUEST_ID), buildOperator()))
                .as("并发幂等冲突需抛异常触发事务回滚")
                .isInstanceOf(RuntimeException.class);
    }

    // ==================== getTodoItemById 测试 ====================

    @Test
    void should_returnTodoItem_when_ownerQueriesOwnItem() {
        // Arrange
        when(todoItemMapper.selectByIdAndOwner(ITEM_ID, TENANT_ID, OWNER_ID)).thenReturn(buildStoredItem());

        // Act
        TodoItemVO result = todoItemService.getTodoItemById(ITEM_ID, buildOperator());

        // Assert
        assertThat(result.getId()).isEqualTo(ITEM_ID);
        assertThat(result.getTitle()).isEqualTo(TITLE);
        assertThat(result.getStatus()).isEqualTo(TodoStatusEnum.PENDING.getCode());
        assertThat(result.getDuplicated()).isNull();
    }

    @ParameterizedTest
    @ValueSource(longs = {0L, -1L})
    void should_throwException_when_idNotPositive(long id) {
        // Act & Assert
        assertThatThrownBy(() -> todoItemService.getTodoItemById(id, buildOperator()))
                .isInstanceOf(BusinessException.class)
                .extracting(ex -> ((BusinessException) ex).getErrorCode())
                .as("非正整数 ID 应返回 TODO_007")
                .isEqualTo(ErrorCode.TODO_007);
    }

    @Test
    void should_throwException_when_idIsNull() {
        // Act & Assert
        assertThatThrownBy(() -> todoItemService.getTodoItemById(null, buildOperator()))
                .isInstanceOf(BusinessException.class)
                .extracting(ex -> ((BusinessException) ex).getErrorCode())
                .isEqualTo(ErrorCode.TODO_007);
    }

    @Test
    void should_throwException_when_itemNotFoundOrNotOwned() {
        // Arrange
        when(todoItemMapper.selectByIdAndOwner(ITEM_ID, TENANT_ID, OWNER_ID)).thenReturn(null);

        // Act & Assert
        assertThatThrownBy(() -> todoItemService.getTodoItemById(ITEM_ID, buildOperator()))
                .isInstanceOf(BusinessException.class)
                .extracting(ex -> ((BusinessException) ex).getErrorCode())
                .as("不存在与越权统一返回 TODO_005")
                .isEqualTo(ErrorCode.TODO_005);
    }

    // ==================== 测试数据构造 ====================

    private OperatorContext buildOperator() {
        return OperatorContext.of(OWNER_ID, TENANT_ID, "trace-test-001");
    }

    private CreateTodoItemRequest buildRequest(String title, String description, String requestId) {
        CreateTodoItemRequest request = new CreateTodoItemRequest();
        request.setTitle(title);
        request.setDescription(description);
        request.setRequestId(requestId);
        return request;
    }

    private TodoItemDO buildStoredItem() {
        TodoItemDO item = new TodoItemDO();
        item.setId(ITEM_ID);
        item.setTenantId(TENANT_ID);
        item.setOwnerId(OWNER_ID);
        item.setTitle(TITLE);
        item.setDescription(DESCRIPTION);
        item.setStatus(TodoStatusEnum.PENDING.getCode());
        item.setVersion(0);
        item.setIsDeleted(0);
        item.setGmtCreate(LocalDateTime.of(2026, 12, 14, 10, 21, 35));
        item.setGmtModified(LocalDateTime.of(2026, 12, 14, 10, 21, 35));
        return item;
    }

    private void stubInsertReturnsId() {
        when(todoItemMapper.insert(any(TodoItemDO.class))).thenAnswer(invocation -> {
            TodoItemDO item = invocation.getArgument(0);
            item.setId(ITEM_ID);
            item.setGmtCreate(LocalDateTime.of(2026, 12, 14, 10, 21, 35));
            return 1;
        });
    }
}
