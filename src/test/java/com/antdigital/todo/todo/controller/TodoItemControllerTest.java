package com.antdigital.todo.todo.controller;

import com.antdigital.todo.common.constant.WebConstants;
import com.antdigital.todo.common.context.InvokerContext;
import com.antdigital.todo.common.context.InvokerContextHolder;
import com.antdigital.todo.common.exception.BizException;
import com.antdigital.todo.common.exception.GlobalExceptionHandler;
import com.antdigital.todo.common.exception.TodoErrorEnum;
import com.antdigital.todo.common.web.LoginInterceptor;
import com.antdigital.todo.todo.model.dto.CreateTodoItemCmd;
import com.antdigital.todo.todo.model.vo.TodoItemVO;
import com.antdigital.todo.todo.service.TodoItemService;
import com.antdigital.todo.todo.support.TodoCreateRateLimiter;
import org.junit.jupiter.api.AfterEach;
import org.junit.jupiter.api.BeforeEach;
import org.junit.jupiter.api.Test;
import org.junit.jupiter.api.extension.ExtendWith;
import org.mockito.Mock;
import org.mockito.junit.jupiter.MockitoExtension;
import org.springframework.http.MediaType;
import org.springframework.test.web.servlet.MockMvc;
import org.springframework.test.web.servlet.setup.MockMvcBuilders;

import static org.mockito.ArgumentMatchers.any;
import static org.mockito.Mockito.doThrow;
import static org.mockito.Mockito.never;
import static org.mockito.Mockito.verify;
import static org.mockito.Mockito.when;
import static org.springframework.test.web.servlet.request.MockMvcRequestBuilders.get;
import static org.springframework.test.web.servlet.request.MockMvcRequestBuilders.post;
import static org.springframework.test.web.servlet.result.MockMvcResultMatchers.header;
import static org.springframework.test.web.servlet.result.MockMvcResultMatchers.jsonPath;
import static org.springframework.test.web.servlet.result.MockMvcResultMatchers.status;

/**
 * {@link TodoItemController} 单元测试：覆盖 W01 的入参校验、登录态、限流与错误码映射。
 *
 * @author AiWork
 */
@ExtendWith(MockitoExtension.class)
class TodoItemControllerTest {

    private static final String TENANT_ID = "TENANT0001";

    private static final String CREATOR = "021337";

    private static final String CREATE_URL = "/api/todo/item/create";

    private static final String VALID_BODY = """
            {"itemName":"提交季度复盘材料","description":"整理 Q4 关键项目复盘",\
            "requestId":"3f1c9a6e-6b9e-4d0e-9a1b-2f7c5d8e4a10"}""";

    private static final String BODY_WITHOUT_ITEM_NAME = """
            {"requestId":"3f1c9a6e-6b9e-4d0e-9a1b-2f7c5d8e4a10"}""";

    @Mock
    private TodoItemService todoItemService;

    @Mock
    private TodoCreateRateLimiter todoCreateRateLimiter;

    private MockMvc mockMvc;

    @BeforeEach
    void setUp() {
        TodoItemController todoItemController = new TodoItemController(todoItemService, todoCreateRateLimiter);
        mockMvc = MockMvcBuilders.standaloneSetup(todoItemController)
                .setControllerAdvice(new GlobalExceptionHandler())
                .addInterceptors(new LoginInterceptor())
                .build();
    }

    @AfterEach
    void tearDown() {
        InvokerContextHolder.clear();
    }

    @Test
    void should_returnCreatedItem_when_requestIsValid() throws Exception {
        // Arrange
        TodoItemVO todoItemVO = new TodoItemVO();
        todoItemVO.setItemId("1000231");
        todoItemVO.setItemName("提交季度复盘材料");
        todoItemVO.setDescription("整理 Q4 关键项目复盘");
        todoItemVO.setCreator(CREATOR);
        todoItemVO.setGmtCreate("2026-11-30 10:21:36");
        when(todoItemService.createTodoItem(any(CreateTodoItemCmd.class), any(InvokerContext.class)))
                .thenReturn(todoItemVO);

        // Act & Assert
        mockMvc.perform(post(CREATE_URL)
                        .contentType(MediaType.APPLICATION_JSON)
                        .header(WebConstants.HEADER_TENANT_ID, TENANT_ID)
                        .header(WebConstants.HEADER_USER_ID, CREATOR)
                        .content(VALID_BODY))
                .andExpect(status().isOk())
                .andExpect(jsonPath("$.result").value("OK"))
                .andExpect(jsonPath("$.data.itemId").value("1000231"))
                .andExpect(jsonPath("$.data.itemName").value("提交季度复盘材料"))
                .andExpect(jsonPath("$.data.creator").value(CREATOR))
                .andExpect(jsonPath("$.data.gmtCreate").value("2026-11-30 10:21:36"));
        verify(todoCreateRateLimiter).acquire(new InvokerContext(TENANT_ID, CREATOR));
    }

    @Test
    void should_returnTodo001_when_itemNameMissing() throws Exception {
        // Act & Assert
        mockMvc.perform(post(CREATE_URL)
                        .contentType(MediaType.APPLICATION_JSON)
                        .header(WebConstants.HEADER_TENANT_ID, TENANT_ID)
                        .header(WebConstants.HEADER_USER_ID, CREATOR)
                        .content(BODY_WITHOUT_ITEM_NAME))
                .andExpect(status().isBadRequest())
                .andExpect(jsonPath("$.result").value("TODO_001"));
        verify(todoItemService, never()).createTodoItem(any(CreateTodoItemCmd.class), any(InvokerContext.class));
    }

    @Test
    void should_returnUnauthorized_when_loginHeadersMissing() throws Exception {
        // Act & Assert
        mockMvc.perform(post(CREATE_URL)
                        .contentType(MediaType.APPLICATION_JSON)
                        .content(VALID_BODY))
                .andExpect(status().isUnauthorized())
                .andExpect(jsonPath("$.result").value("UNAUTHORIZED"));
        verify(todoItemService, never()).createTodoItem(any(CreateTodoItemCmd.class), any(InvokerContext.class));
        verify(todoCreateRateLimiter, never()).acquire(any(InvokerContext.class));
    }

    @Test
    void should_returnTodo002_when_idempotentConflict() throws Exception {
        // Arrange
        when(todoItemService.createTodoItem(any(CreateTodoItemCmd.class), any(InvokerContext.class)))
                .thenThrow(new BizException(TodoErrorEnum.IDEMPOTENT_CONFLICT));

        // Act & Assert
        mockMvc.perform(post(CREATE_URL)
                        .contentType(MediaType.APPLICATION_JSON)
                        .header(WebConstants.HEADER_TENANT_ID, TENANT_ID)
                        .header(WebConstants.HEADER_USER_ID, CREATOR)
                        .content(VALID_BODY))
                .andExpect(status().isConflict())
                .andExpect(jsonPath("$.result").value("TODO_002"));
    }

    @Test
    void should_returnTodo003WithRetryAfter_when_rateLimited() throws Exception {
        // Arrange
        doThrow(new BizException(TodoErrorEnum.RATE_LIMITED))
                .when(todoCreateRateLimiter).acquire(any(InvokerContext.class));

        // Act & Assert
        mockMvc.perform(post(CREATE_URL)
                        .contentType(MediaType.APPLICATION_JSON)
                        .header(WebConstants.HEADER_TENANT_ID, TENANT_ID)
                        .header(WebConstants.HEADER_USER_ID, CREATOR)
                        .content(VALID_BODY))
                .andExpect(status().isTooManyRequests())
                .andExpect(header().string("Retry-After", "1"))
                .andExpect(jsonPath("$.result").value("TODO_003"));
        verify(todoItemService, never()).createTodoItem(any(CreateTodoItemCmd.class), any(InvokerContext.class));
    }

    @Test
    void should_returnTodo500_when_unexpectedExceptionThrown() throws Exception {
        // Arrange
        when(todoItemService.createTodoItem(any(CreateTodoItemCmd.class), any(InvokerContext.class)))
                .thenThrow(new IllegalStateException("database unavailable"));

        // Act & Assert
        mockMvc.perform(post(CREATE_URL)
                        .contentType(MediaType.APPLICATION_JSON)
                        .header(WebConstants.HEADER_TENANT_ID, TENANT_ID)
                        .header(WebConstants.HEADER_USER_ID, CREATOR)
                        .content(VALID_BODY))
                .andExpect(status().isInternalServerError())
                .andExpect(jsonPath("$.result").value("TODO_500"));
    }

    @Test
    void should_returnTodo004WithServiceUnavailable_when_featureClosed() throws Exception {
        // Arrange
        when(todoItemService.createTodoItem(any(CreateTodoItemCmd.class), any(InvokerContext.class)))
                .thenThrow(new BizException(TodoErrorEnum.FEATURE_CLOSED));

        // Act & Assert
        mockMvc.perform(post(CREATE_URL)
                        .contentType(MediaType.APPLICATION_JSON)
                        .header(WebConstants.HEADER_TENANT_ID, TENANT_ID)
                        .header(WebConstants.HEADER_USER_ID, CREATOR)
                        .content(VALID_BODY))
                .andExpect(status().isServiceUnavailable())
                .andExpect(jsonPath("$.result").value("TODO_004"));
    }

    @Test
    void should_returnMethodNotAllowed_when_httpMethodUnsupported() throws Exception {
        // Act & Assert
        mockMvc.perform(get(CREATE_URL)
                        .header(WebConstants.HEADER_TENANT_ID, TENANT_ID)
                        .header(WebConstants.HEADER_USER_ID, CREATOR))
                .andExpect(status().isMethodNotAllowed())
                .andExpect(jsonPath("$.result").value("TODO_001"));
    }
}
