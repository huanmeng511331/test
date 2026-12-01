package com.dtazziboot.base.todo.api.controller;

import com.dtazziboot.base.common.exception.BizException;
import com.dtazziboot.base.common.exception.CommonErrorCodeEnum;
import com.dtazziboot.base.common.exception.GlobalExceptionHandler;
import com.dtazziboot.base.todo.constant.TodoErrorCodeEnum;
import com.dtazziboot.base.todo.constant.TodoItemConsts;
import com.dtazziboot.base.todo.service.TodoService;
import com.dtazziboot.base.todo.service.dto.TodoCreateResult;
import org.junit.jupiter.api.BeforeEach;
import org.junit.jupiter.api.Test;
import org.junit.jupiter.api.extension.ExtendWith;
import org.mockito.Mock;
import org.mockito.junit.jupiter.MockitoExtension;
import org.springframework.http.MediaType;
import org.springframework.test.web.servlet.MockMvc;
import org.springframework.test.web.servlet.setup.MockMvcBuilders;

import static org.mockito.ArgumentMatchers.any;
import static org.mockito.Mockito.never;
import static org.mockito.Mockito.times;
import static org.mockito.Mockito.verify;
import static org.mockito.Mockito.when;
import static org.springframework.test.web.servlet.request.MockMvcRequestBuilders.post;
import static org.springframework.test.web.servlet.result.MockMvcResultMatchers.jsonPath;
import static org.springframework.test.web.servlet.result.MockMvcResultMatchers.status;

/**
 * {@link TodoItemController} MockMvc 单元测试：覆盖 W01 创建待办事项的参数校验
 * 边界值与统一出参结构（不启动 Spring 容器，Mock Service）
 *
 * @author AiWork
 * @date 2026/12/01
 */
@ExtendWith(MockitoExtension.class)
class TodoItemControllerTest {

    private static final String CREATE_URI = "/api/todo/items";
    private static final Long CREATED_ID = 10001L;
    private static final int NAME_MAX_LEN = TodoItemConsts.NAME_MAX_LEN;
    private static final int DESC_MAX_LEN = TodoItemConsts.DESC_MAX_LEN;

    @Mock
    private TodoService todoService;

    private MockMvc mockMvc;

    @BeforeEach
    void setUp() {
        mockMvc = MockMvcBuilders.standaloneSetup(new TodoItemController(todoService))
                .setControllerAdvice(new GlobalExceptionHandler())
                .build();
    }

    // ==================== POST /api/todo/items 测试 ====================

    @Test
    void should_returnCreatedId_when_validRequest() throws Exception {
        // Arrange
        when(todoService.createTodo(any())).thenReturn(new TodoCreateResult(CREATED_ID));

        // Act & Assert
        mockMvc.perform(post(CREATE_URI)
                        .contentType(MediaType.APPLICATION_JSON)
                        .content("{\"name\":\"整理周会纪要\",\"description\":\"周五 18:00 前完成\"}"))
                .andExpect(status().isOk())
                .andExpect(jsonPath("$.code").value("OK"))
                .andExpect(jsonPath("$.msg").value("SUCCESS"))
                .andExpect(jsonPath("$.data.id").value(CREATED_ID));
        verify(todoService, times(1)).createTodo(any());
    }

    @Test
    void should_returnOk_when_nameAndDescriptionAtMaxLength() throws Exception {
        // Arrange (边界值：name=64 字符、description=512 字符应放行)
        when(todoService.createTodo(any())).thenReturn(new TodoCreateResult(CREATED_ID));
        String maxName = "n".repeat(NAME_MAX_LEN);
        String maxDesc = "d".repeat(DESC_MAX_LEN);

        // Act & Assert
        mockMvc.perform(post(CREATE_URI)
                        .contentType(MediaType.APPLICATION_JSON)
                        .content("{\"name\":\"" + maxName + "\",\"description\":\"" + maxDesc + "\"}"))
                .andExpect(status().isOk())
                .andExpect(jsonPath("$.code").value("OK"));
    }

    @Test
    void should_returnTodo001_when_nameMissingOrBlank() throws Exception {
        // Act & Assert (R01：空串与纯空白均视为未填写)
        mockMvc.perform(post(CREATE_URI)
                        .contentType(MediaType.APPLICATION_JSON)
                        .content("{\"name\":\"   \"}"))
                .andExpect(status().isOk())
                .andExpect(jsonPath("$.code").value(TodoErrorCodeEnum.NAME_REQUIRED.getCode()));
        mockMvc.perform(post(CREATE_URI)
                        .contentType(MediaType.APPLICATION_JSON)
                        .content("{\"description\":\"仅描述\"}"))
                .andExpect(status().isOk())
                .andExpect(jsonPath("$.code").value(TodoErrorCodeEnum.NAME_REQUIRED.getCode()));
        verify(todoService, never()).createTodo(any());
    }

    @Test
    void should_returnTodo002_when_nameExceedsMaxLength() throws Exception {
        // Arrange (R01：trim 后超过 64 字符)
        String tooLongName = "n".repeat(NAME_MAX_LEN + 1);

        // Act & Assert
        mockMvc.perform(post(CREATE_URI)
                        .contentType(MediaType.APPLICATION_JSON)
                        .content("{\"name\":\"  " + tooLongName + "  \"}"))
                .andExpect(status().isOk())
                .andExpect(jsonPath("$.code").value(TodoErrorCodeEnum.NAME_TOO_LONG.getCode()));
        verify(todoService, never()).createTodo(any());
    }

    @Test
    void should_returnTodo003_when_descriptionExceedsMaxLength() throws Exception {
        // Arrange (R02：trim 后超过 512 字符，明确报错优于静默截断)
        String tooLongDesc = "d".repeat(DESC_MAX_LEN + 1);

        // Act & Assert
        mockMvc.perform(post(CREATE_URI)
                        .contentType(MediaType.APPLICATION_JSON)
                        .content("{\"name\":\"整理周会纪要\",\"description\":\"" + tooLongDesc + "\"}"))
                .andExpect(status().isOk())
                .andExpect(jsonPath("$.code").value(TodoErrorCodeEnum.DESCRIPTION_TOO_LONG.getCode()));
        verify(todoService, never()).createTodo(any());
    }

    @Test
    void should_returnBadRequest_when_bodyIsNotReadableJson() throws Exception {
        // Act & Assert (请求体非 JSON：框架层统一返回 400)
        mockMvc.perform(post(CREATE_URI)
                        .contentType(MediaType.APPLICATION_JSON)
                        .content("not-json"))
                .andExpect(status().isBadRequest())
                .andExpect(jsonPath("$.code").value(CommonErrorCodeEnum.PARAM_INVALID.getCode()));
        verify(todoService, never()).createTodo(any());
    }

    @Test
    void should_returnBizErrorCode_when_serviceThrowsBizException() throws Exception {
        // Arrange (存储层异常经全局异常处理透出模块错误码 TODO_999)
        when(todoService.createTodo(any()))
                .thenThrow(new BizException(TodoErrorCodeEnum.SYSTEM_ERROR));

        // Act & Assert
        mockMvc.perform(post(CREATE_URI)
                        .contentType(MediaType.APPLICATION_JSON)
                        .content("{\"name\":\"整理周会纪要\"}"))
                .andExpect(status().isOk())
                .andExpect(jsonPath("$.code").value(TodoErrorCodeEnum.SYSTEM_ERROR.getCode()));
    }
}
