package com.antdigital.todo.task.controller;

import com.antdigital.todo.common.api.ResultCodeEnum;
import com.antdigital.todo.common.context.OperatorContext;
import com.antdigital.todo.common.context.OperatorContextResolver;
import com.antdigital.todo.common.exception.BusinessException;
import com.antdigital.todo.common.metrics.MetricNames;
import com.antdigital.todo.common.metrics.MetricTagValues;
import com.antdigital.todo.common.web.GlobalExceptionHandler;
import com.antdigital.todo.task.model.vo.TodoTaskVO;
import com.antdigital.todo.task.service.TodoTaskService;
import com.fasterxml.jackson.databind.ObjectMapper;
import io.micrometer.core.instrument.MeterRegistry;
import io.micrometer.core.instrument.simple.SimpleMeterRegistry;
import org.junit.jupiter.api.BeforeEach;
import org.junit.jupiter.api.DisplayName;
import org.junit.jupiter.api.Test;
import org.springframework.http.MediaType;
import org.springframework.test.web.servlet.MockMvc;
import org.springframework.test.web.servlet.setup.MockMvcBuilders;

import static org.assertj.core.api.Assertions.assertThat;
import static org.mockito.ArgumentMatchers.any;
import static org.mockito.Mockito.mock;
import static org.mockito.Mockito.when;
import static org.springframework.test.web.servlet.request.MockMvcRequestBuilders.post;
import static org.springframework.test.web.servlet.result.MockMvcResultMatchers.jsonPath;
import static org.springframework.test.web.servlet.result.MockMvcResultMatchers.status;

/**
 * 新增待办接口测试。
 */
class TodoTaskControllerTest {

    private static final String CREATE_URI = "/api/todo/task/create";
    private static final String USER_ID = "U10086";
    private static final String TENANT_ID = "T0001";
    private static final String REQUEST_BODY = """
            {"taskName":"整理季度预算初稿",
             "taskDesc":"汇总三个业务线的费用明细",
             "requestId":"9f2c1b7a4e6d4d0f9a3c5e7b1d2f4a68"}
            """;

    private final MeterRegistry meterRegistry = new SimpleMeterRegistry();
    private TodoTaskService todoTaskService;
    private OperatorContextResolver operatorContextResolver;
    private MockMvc mockMvc;

    @BeforeEach
    void setUp() {
        todoTaskService = mock(TodoTaskService.class);
        operatorContextResolver = mock(OperatorContextResolver.class);
        mockMvc = MockMvcBuilders
                .standaloneSetup(new TodoTaskController(todoTaskService, operatorContextResolver, meterRegistry))
                .setControllerAdvice(new GlobalExceptionHandler())
                .build();
    }

    @Test
    @DisplayName("创建成功时返回 OK 与完整记录")
    void should_returnOkWithRecord_when_createSuccess() throws Exception {
        // Arrange
        when(operatorContextResolver.current())
                .thenReturn(new OperatorContext(USER_ID, "张三", TENANT_ID, "10.1.2.3"));
        when(todoTaskService.createTask(any(), any())).thenReturn(buildVo());

        // Act & Assert
        mockMvc.perform(post(CREATE_URI).contentType(MediaType.APPLICATION_JSON).content(REQUEST_BODY))
                .andExpect(status().isOk())
                .andExpect(jsonPath("$.code").value(ResultCodeEnum.OK.getCode()))
                .andExpect(jsonPath("$.msg").value(ResultCodeEnum.OK.getMessage()))
                .andExpect(jsonPath("$.data.id").value("1024"))
                .andExpect(jsonPath("$.data.taskName").value("整理季度预算初稿"))
                .andExpect(jsonPath("$.data.status").value(0))
                .andExpect(jsonPath("$.data.gmtCreate").value("2026-11-30 10:21:35"));

        double createTotal = meterRegistry.counter(MetricNames.TODO_TASK_CREATE_TOTAL,
                MetricNames.TAG_SCENE, MetricNames.SCENE_CREATE_TODO,
                MetricNames.TAG_TENANT_ID, TENANT_ID,
                MetricNames.TAG_USER_ID, MetricTagValues.maskIdentifier(USER_ID)).count();
        assertThat(createTotal).isEqualTo(1.0d);
    }

    @Test
    @DisplayName("入参校验失败时按错误码返回 400")
    void should_returnTodo002With400_when_taskNameBlank() throws Exception {
        // Arrange
        when(operatorContextResolver.current())
                .thenReturn(new OperatorContext(USER_ID, "张三", TENANT_ID, "10.1.2.3"));
        when(todoTaskService.createTask(any(), any())).thenThrow(new BusinessException(ResultCodeEnum.TODO_002));

        // Act & Assert
        mockMvc.perform(post(CREATE_URI).contentType(MediaType.APPLICATION_JSON).content(REQUEST_BODY))
                .andExpect(status().isBadRequest())
                .andExpect(jsonPath("$.code").value(ResultCodeEnum.TODO_002.getCode()))
                .andExpect(jsonPath("$.msg").value(ResultCodeEnum.TODO_002.getMessage()))
                .andExpect(jsonPath("$.data").doesNotExist());
    }

    @Test
    @DisplayName("报文不可解析时返回 400 与 TODO_001")
    void should_returnTodo001With400_when_bodyUnreadable() throws Exception {
        // Act & Assert
        mockMvc.perform(post(CREATE_URI).contentType(MediaType.APPLICATION_JSON).content("{not-json}"))
                .andExpect(status().isBadRequest())
                .andExpect(jsonPath("$.code").value(ResultCodeEnum.TODO_001.getCode()));
    }

    private TodoTaskVO buildVo() {
        TodoTaskVO vo = new TodoTaskVO();
        vo.setId("1024");
        vo.setTaskName("整理季度预算初稿");
        vo.setTaskDesc("汇总三个业务线的费用明细");
        vo.setStatus(0);
        vo.setCreatorId(USER_ID);
        vo.setCreatorName("张三");
        vo.setTenantId(TENANT_ID);
        vo.setGmtCreate("2026-11-30 10:21:35");
        return vo;
    }
}
