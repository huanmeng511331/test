package com.antdigital.todo.todo.service.impl;

import com.antdigital.todo.common.constant.TodoConstants;
import com.antdigital.todo.common.context.InvokerContext;
import com.antdigital.todo.common.exception.BizException;
import com.antdigital.todo.todo.config.TodoCreateProperties;
import com.antdigital.todo.todo.model.dto.CreateTodoItemCmd;
import com.antdigital.todo.todo.model.entity.TodoItemDO;
import com.antdigital.todo.todo.model.vo.TodoItemVO;
import com.antdigital.todo.todo.repository.TodoItemRepository;
import com.antdigital.todo.todo.support.TodoCreateMetrics;
import java.time.Clock;
import java.time.LocalDateTime;
import java.time.ZoneId;
import java.util.List;
import org.junit.jupiter.api.BeforeEach;
import org.junit.jupiter.api.Test;
import org.junit.jupiter.api.extension.ExtendWith;
import org.junit.jupiter.params.ParameterizedTest;
import org.junit.jupiter.params.provider.ValueSource;
import org.mockito.ArgumentCaptor;
import org.mockito.Mock;
import org.mockito.junit.jupiter.MockitoExtension;
import org.springframework.dao.DuplicateKeyException;

import static org.assertj.core.api.Assertions.assertThat;
import static org.assertj.core.api.Assertions.catchThrowableOfType;
import static org.mockito.ArgumentMatchers.any;
import static org.mockito.ArgumentMatchers.anyLong;
import static org.mockito.ArgumentMatchers.eq;
import static org.mockito.Mockito.never;
import static org.mockito.Mockito.times;
import static org.mockito.Mockito.verify;
import static org.mockito.Mockito.when;

/**
 * {@link TodoItemServiceImpl} 单元测试：覆盖 F01 ~ F05 与业务规则 R01 ~ R09。
 *
 * @author AiWork
 */
@ExtendWith(MockitoExtension.class)
class TodoItemServiceImplTest {

    private static final String TENANT_ID = "TENANT0001";

    private static final String CREATOR = "021337";

    private static final String REQUEST_ID = "3f1c9a6e-6b9e-4d0e-9a1b-2f7c5d8e4a10";

    private static final String ITEM_NAME = "提交季度复盘材料";

    private static final String DESCRIPTION = "整理 Q4 关键项目复盘";

    private static final LocalDateTime FIXED_NOW = LocalDateTime.of(2026, 11, 30, 10, 21, 36);

    private static final String EXPECTED_GMT_CREATE = "2026-11-30 10:21:36";

    private static final String CODE_OK = "OK";

    private static final String CODE_PARAM_INVALID = "TODO_001";

    private static final String CODE_IDEMPOTENT_CONFLICT = "TODO_002";

    private static final String CODE_FEATURE_CLOSED = "TODO_004";

    private static final String CODE_SYSTEM_ERROR = "TODO_500";

    @Mock
    private TodoItemRepository todoItemRepository;

    @Mock
    private TodoCreateMetrics todoCreateMetrics;

    private TodoCreateProperties todoCreateProperties;

    private TodoItemServiceImpl todoItemService;

    @BeforeEach
    void setUp() {
        todoCreateProperties = new TodoCreateProperties();
        Clock clock = Clock.fixed(FIXED_NOW.atZone(ZoneId.of("Asia/Shanghai")).toInstant(),
                ZoneId.of("Asia/Shanghai"));
        todoItemService = new TodoItemServiceImpl(todoItemRepository, todoCreateProperties,
                todoCreateMetrics, clock);
    }

    // ==================== createTodoItem 正常路径 ====================

    @Test
    void should_createItem_when_requestIsValid() {
        // Arrange
        when(todoItemRepository.queryByRequestId(TENANT_ID, REQUEST_ID)).thenReturn(null);
        stubInsertReturningId(1000231L);

        // Act
        TodoItemVO result = todoItemService.createTodoItem(
                buildCmd("  " + ITEM_NAME + "  ", DESCRIPTION, REQUEST_ID), buildInvoker());

        // Assert
        assertThat(result.getItemId()).isEqualTo("1000231");
        assertThat(result.getItemName()).isEqualTo(ITEM_NAME);
        assertThat(result.getDescription()).isEqualTo(DESCRIPTION);
        assertThat(result.getCreator()).isEqualTo(CREATOR);
        assertThat(result.getGmtCreate()).isEqualTo(EXPECTED_GMT_CREATE);

        ArgumentCaptor<TodoItemDO> captor = ArgumentCaptor.forClass(TodoItemDO.class);
        verify(todoItemRepository).insert(captor.capture());
        TodoItemDO saved = captor.getValue();
        assertThat(saved.getTenantId()).isEqualTo(TENANT_ID);
        assertThat(saved.getCreator()).isEqualTo(CREATOR);
        assertThat(saved.getRequestId()).isEqualTo(REQUEST_ID);
        assertThat(saved.getItemName()).isEqualTo(ITEM_NAME);
        assertThat(saved.getDeleted()).isEqualTo(TodoConstants.IS_DELETED_NO);
        assertThat(saved.getGmtCreate()).isEqualTo(FIXED_NOW);
        assertThat(saved.getGmtModified()).isEqualTo(FIXED_NOW);
        verify(todoCreateMetrics).record(eq(CODE_OK), anyLong(), eq(false));
    }

    @Test
    void should_cleanIllegalCharacters_when_nameContainsControlAndZeroWidthChars() {
        // Arrange
        when(todoItemRepository.queryByRequestId(TENANT_ID, REQUEST_ID)).thenReturn(null);
        stubInsertReturningId(1000232L);

        // Act
        TodoItemVO result = todoItemService.createTodoItem(
                buildCmd(" \u0001提交\u007F复盘\u200B材料 ", DESCRIPTION, REQUEST_ID), buildInvoker());

        // Assert
        assertThat(result.getItemName()).isEqualTo("提交复盘材料");
        ArgumentCaptor<TodoItemDO> captor = ArgumentCaptor.forClass(TodoItemDO.class);
        verify(todoItemRepository).insert(captor.capture());
        assertThat(captor.getValue().getItemName()).isEqualTo("提交复盘材料");
    }

    @Test
    void should_saveEmptyDescription_when_descriptionIsNull() {
        // Arrange
        when(todoItemRepository.queryByRequestId(TENANT_ID, REQUEST_ID)).thenReturn(null);
        stubInsertReturningId(1000233L);

        // Act
        TodoItemVO result = todoItemService.createTodoItem(buildCmd(ITEM_NAME, null, REQUEST_ID), buildInvoker());

        // Assert
        assertThat(result.getDescription()).isEmpty();
        ArgumentCaptor<TodoItemDO> captor = ArgumentCaptor.forClass(TodoItemDO.class);
        verify(todoItemRepository).insert(captor.capture());
        assertThat(captor.getValue().getDescription()).isEmpty();
    }

    @Test
    void should_createItem_when_lengthReachesUpperBound() {
        // Arrange
        String boundaryName = "待".repeat(TodoConstants.ITEM_NAME_MAX_LEN);
        String boundaryDescription = "描".repeat(TodoConstants.DESCRIPTION_MAX_LEN);
        when(todoItemRepository.queryByRequestId(TENANT_ID, REQUEST_ID)).thenReturn(null);
        stubInsertReturningId(1000234L);

        // Act
        TodoItemVO result = todoItemService.createTodoItem(
                buildCmd(boundaryName, boundaryDescription, REQUEST_ID), buildInvoker());

        // Assert
        assertThat(result.getItemName()).hasSize(TodoConstants.ITEM_NAME_MAX_LEN);
        assertThat(result.getDescription()).hasSize(TodoConstants.DESCRIPTION_MAX_LEN);
    }

    // ==================== createTodoItem 幂等路径 ====================

    @Test
    void should_returnExistingItem_when_sameRequestIdAndSameContent() {
        // Arrange
        TodoItemDO existing = buildExistingRecord(1000231L, ITEM_NAME, DESCRIPTION);
        when(todoItemRepository.queryByRequestId(TENANT_ID, REQUEST_ID)).thenReturn(existing);

        // Act
        TodoItemVO result = todoItemService.createTodoItem(
                buildCmd(ITEM_NAME, DESCRIPTION, REQUEST_ID), buildInvoker());

        // Assert
        assertThat(result.getItemId()).isEqualTo("1000231");
        assertThat(result.getItemName()).isEqualTo(ITEM_NAME);
        assertThat(result.getGmtCreate()).isEqualTo(EXPECTED_GMT_CREATE);
        verify(todoItemRepository, never()).insert(any(TodoItemDO.class));
        verify(todoCreateMetrics).record(eq(CODE_OK), anyLong(), eq(true));
    }

    @Test
    void should_throwIdempotentConflict_when_sameRequestIdButContentDiffers() {
        // Arrange
        TodoItemDO existing = buildExistingRecord(1000231L, "另一条事项", DESCRIPTION);
        when(todoItemRepository.queryByRequestId(TENANT_ID, REQUEST_ID)).thenReturn(existing);

        // Act
        BizException exception = catchThrowableOfType(
                () -> todoItemService.createTodoItem(buildCmd(ITEM_NAME, DESCRIPTION, REQUEST_ID), buildInvoker()),
                BizException.class);

        // Assert
        assertThat(exception).isNotNull();
        assertThat(exception.getErrorCode()).isEqualTo(CODE_IDEMPOTENT_CONFLICT);
        verify(todoItemRepository, never()).insert(any(TodoItemDO.class));
        verify(todoCreateMetrics).record(eq(CODE_IDEMPOTENT_CONFLICT), anyLong(), eq(false));
    }

    @Test
    void should_returnExistingItem_when_duplicateKeyOnConcurrentInsert() {
        // Arrange
        TodoItemDO existing = buildExistingRecord(1000235L, ITEM_NAME, DESCRIPTION);
        when(todoItemRepository.queryByRequestId(TENANT_ID, REQUEST_ID)).thenReturn(null, existing);
        when(todoItemRepository.insert(any(TodoItemDO.class)))
                .thenThrow(new DuplicateKeyException("uk_todo_item_tenant_req"));

        // Act
        TodoItemVO result = todoItemService.createTodoItem(
                buildCmd(ITEM_NAME, DESCRIPTION, REQUEST_ID), buildInvoker());

        // Assert
        assertThat(result.getItemId()).isEqualTo("1000235");
        verify(todoItemRepository, times(2)).queryByRequestId(TENANT_ID, REQUEST_ID);
        verify(todoCreateMetrics).record(eq(CODE_OK), anyLong(), eq(true));
    }

    @Test
    void should_throwSystemError_when_duplicateKeyAndRequeryMissed() {
        // Arrange
        when(todoItemRepository.queryByRequestId(TENANT_ID, REQUEST_ID)).thenReturn(null, null);
        when(todoItemRepository.insert(any(TodoItemDO.class)))
                .thenThrow(new DuplicateKeyException("uk_todo_item_tenant_req"));

        // Act
        BizException exception = catchThrowableOfType(
                () -> todoItemService.createTodoItem(buildCmd(ITEM_NAME, DESCRIPTION, REQUEST_ID), buildInvoker()),
                BizException.class);

        // Assert
        assertThat(exception).isNotNull();
        assertThat(exception.getErrorCode()).isEqualTo(CODE_SYSTEM_ERROR);
        verify(todoCreateMetrics).record(eq(CODE_SYSTEM_ERROR), anyLong(), eq(false));
    }

    // ==================== createTodoItem 参数校验 ====================

    @ParameterizedTest
    @ValueSource(strings = {"", "   ", "\u3000\u3000"})
    void should_throwParamInvalid_when_itemNameIsBlank(String itemName) {
        // Act
        BizException exception = catchThrowableOfType(
                () -> todoItemService.createTodoItem(buildCmd(itemName, DESCRIPTION, REQUEST_ID), buildInvoker()),
                BizException.class);

        // Assert
        assertThat(exception).isNotNull();
        assertThat(exception.getErrorCode()).isEqualTo(CODE_PARAM_INVALID);
        verify(todoItemRepository, never()).insert(any(TodoItemDO.class));
        verify(todoCreateMetrics).record(eq(CODE_PARAM_INVALID), anyLong(), eq(false));
    }

    @Test
    void should_throwParamInvalid_when_itemNameExceedsMaxLength() {
        // Arrange
        String tooLongName = "待".repeat(TodoConstants.ITEM_NAME_MAX_LEN + 1);

        // Act
        BizException exception = catchThrowableOfType(
                () -> todoItemService.createTodoItem(buildCmd(tooLongName, DESCRIPTION, REQUEST_ID), buildInvoker()),
                BizException.class);

        // Assert
        assertThat(exception).isNotNull();
        assertThat(exception.getErrorCode()).isEqualTo(CODE_PARAM_INVALID);
        assertThat(exception.getMessage()).isEqualTo(TodoConstants.MSG_ITEM_NAME_INVALID);
    }

    @Test
    void should_throwParamInvalid_when_descriptionExceedsMaxLength() {
        // Arrange
        String tooLongDescription = "描".repeat(TodoConstants.DESCRIPTION_MAX_LEN + 1);

        // Act
        BizException exception = catchThrowableOfType(
                () -> todoItemService.createTodoItem(
                        buildCmd(ITEM_NAME, tooLongDescription, REQUEST_ID), buildInvoker()),
                BizException.class);

        // Assert
        assertThat(exception).isNotNull();
        assertThat(exception.getErrorCode()).isEqualTo(CODE_PARAM_INVALID);
        assertThat(exception.getMessage()).isEqualTo(TodoConstants.MSG_DESCRIPTION_INVALID);
    }

    @ParameterizedTest
    @ValueSource(strings = {
            "too-short-request-id",
            "00000000000000000000000000000000",
            "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
            "3f1c9a6e_6b9e_4d0e_9a1b_2f7c5d8e4a10"
    })
    void should_throwParamInvalid_when_requestIdIsIllegal(String requestId) {
        // Act
        BizException exception = catchThrowableOfType(
                () -> todoItemService.createTodoItem(buildCmd(ITEM_NAME, DESCRIPTION, requestId), buildInvoker()),
                BizException.class);

        // Assert
        assertThat(exception).isNotNull();
        assertThat(exception.getErrorCode()).isEqualTo(CODE_PARAM_INVALID);
        assertThat(exception.getMessage()).isEqualTo(TodoConstants.MSG_REQUEST_ID_INVALID);
    }

    @Test
    void should_cleanRequestId_when_requestIdHasSurroundingSpaces() {
        // Arrange
        when(todoItemRepository.queryByRequestId(TENANT_ID, REQUEST_ID)).thenReturn(null);
        stubInsertReturningId(1000237L);

        // Act
        TodoItemVO result = todoItemService.createTodoItem(
                buildCmd(ITEM_NAME, DESCRIPTION, "  " + REQUEST_ID + "  "), buildInvoker());

        // Assert
        assertThat(result.getItemId()).isEqualTo("1000237");
        ArgumentCaptor<TodoItemDO> captor = ArgumentCaptor.forClass(TodoItemDO.class);
        verify(todoItemRepository).insert(captor.capture());
        assertThat(captor.getValue().getRequestId()).isEqualTo(REQUEST_ID);
    }

    // ==================== createTodoItem 功能开关 ====================

    @Test
    void should_throwFeatureClosed_when_switchDisabled() {
        // Arrange
        todoCreateProperties.setEnabled(false);

        // Act
        BizException exception = catchThrowableOfType(
                () -> todoItemService.createTodoItem(buildCmd(ITEM_NAME, DESCRIPTION, REQUEST_ID), buildInvoker()),
                BizException.class);

        // Assert
        assertThat(exception).isNotNull();
        assertThat(exception.getErrorCode()).isEqualTo(CODE_FEATURE_CLOSED);
        verify(todoItemRepository, never()).insert(any(TodoItemDO.class));
    }

    @Test
    void should_throwFeatureClosed_when_tenantNotInGrayList() {
        // Arrange
        todoCreateProperties.setGrayTenants(List.of("0", "1"));

        // Act
        BizException exception = catchThrowableOfType(
                () -> todoItemService.createTodoItem(buildCmd(ITEM_NAME, DESCRIPTION, REQUEST_ID),
                        new InvokerContext("TENANT0009", CREATOR)),
                BizException.class);

        // Assert
        assertThat(exception).isNotNull();
        assertThat(exception.getErrorCode()).isEqualTo(CODE_FEATURE_CLOSED);
    }

    @Test
    void should_createItem_when_tenantInGrayList() {
        // Arrange
        todoCreateProperties.setGrayTenants(List.of("0", "1"));
        when(todoItemRepository.queryByRequestId(TENANT_ID, REQUEST_ID)).thenReturn(null);
        stubInsertReturningId(1000236L);

        // Act
        TodoItemVO result = todoItemService.createTodoItem(
                buildCmd(ITEM_NAME, DESCRIPTION, REQUEST_ID), buildInvoker());

        // Assert
        assertThat(result.getItemId()).isEqualTo("1000236");
    }

    // ==================== 测试数据构造 ====================

    private CreateTodoItemCmd buildCmd(String itemName, String description, String requestId) {
        CreateTodoItemCmd cmd = new CreateTodoItemCmd();
        cmd.setItemName(itemName);
        cmd.setDescription(description);
        cmd.setRequestId(requestId);
        return cmd;
    }

    private InvokerContext buildInvoker() {
        return new InvokerContext(TENANT_ID, CREATOR);
    }

    private TodoItemDO buildExistingRecord(Long id, String itemName, String description) {
        TodoItemDO record = new TodoItemDO();
        record.setId(id);
        record.setTenantId(TENANT_ID);
        record.setRequestId(REQUEST_ID);
        record.setItemName(itemName);
        record.setDescription(description);
        record.setCreator(CREATOR);
        record.setDeleted(TodoConstants.IS_DELETED_NO);
        record.setGmtCreate(FIXED_NOW);
        record.setGmtModified(FIXED_NOW);
        return record;
    }

    private void stubInsertReturningId(long id) {
        when(todoItemRepository.insert(any(TodoItemDO.class))).thenAnswer(invocation -> {
            TodoItemDO record = invocation.getArgument(0);
            record.setId(id);
            return 1;
        });
    }
}
