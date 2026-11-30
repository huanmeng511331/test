package com.antdigital.todo;

import com.antdigital.todo.common.metrics.MetricNames;
import com.antdigital.todo.common.metrics.MetricTagValues;
import io.micrometer.core.instrument.MeterRegistry;
import org.junit.jupiter.api.AfterEach;
import org.junit.jupiter.api.DisplayName;
import org.junit.jupiter.api.Test;
import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.boot.test.autoconfigure.web.servlet.AutoConfigureMockMvc;
import org.springframework.boot.test.context.SpringBootTest;
import org.springframework.http.MediaType;
import org.springframework.jdbc.core.JdbcTemplate;
import org.springframework.test.context.ActiveProfiles;
import org.springframework.test.web.servlet.MockMvc;

import java.util.Map;

import static org.assertj.core.api.Assertions.assertThat;
import static org.springframework.test.web.servlet.request.MockMvcRequestBuilders.post;
import static org.springframework.test.web.servlet.result.MockMvcResultMatchers.jsonPath;
import static org.springframework.test.web.servlet.result.MockMvcResultMatchers.status;

/**
 * 新增待办接口集成测试：真实走 HTTP 拦截器、Spring 事务、MyBatis 映射与数据库写入。
 */
@SpringBootTest
@AutoConfigureMockMvc
@ActiveProfiles("test")
class TodoTaskCreateIntegrationTest {

    private static final String CREATE_URI = "/api/todo/task/create";
    private static final String USER_ID = "U10086";
    private static final String TENANT_ID = "T0001";
    private static final String TASK_NAME = "整理季度预算初稿";
    private static final String REQUEST_ID = "9f2c1b7a4e6d4d0f9a3c5e7b1d2f4a68";
    private static final String REQUEST_BODY = """
            {"taskName":"整理季度预算初稿",
             "taskDesc":"汇总三个业务线的费用明细",
             "requestId":"9f2c1b7a4e6d4d0f9a3c5e7b1d2f4a68"}
            """;

    @Autowired
    private MockMvc mockMvc;

    @Autowired
    private JdbcTemplate jdbcTemplate;

    @Autowired
    private MeterRegistry meterRegistry;

    @AfterEach
    void tearDown() {
        jdbcTemplate.update("DELETE FROM biz_todo_task");
        jdbcTemplate.update("DELETE FROM biz_operate_log");
    }

    @Test
    @DisplayName("创建待办成功时落库主记录与审计日志并回显完整记录")
    void should_persistTaskAndAuditLog_when_createSuccess() throws Exception {
        // Act & Assert - HTTP 层
        mockMvc.perform(post(CREATE_URI)
                        .contentType(MediaType.APPLICATION_JSON)
                        .header("X-User-Id", USER_ID)
                        .header("X-User-Name", "张三")
                        .header("X-Tenant-Id", TENANT_ID)
                        .header("X-Client-Ip", "10.1.2.3")
                        .content(REQUEST_BODY))
                .andExpect(status().isOk())
                .andExpect(jsonPath("$.code").value("OK"))
                .andExpect(jsonPath("$.msg").value("SUCCESS"))
                .andExpect(jsonPath("$.data.taskName").value(TASK_NAME))
                .andExpect(jsonPath("$.data.status").value(0))
                .andExpect(jsonPath("$.data.creatorId").value(USER_ID))
                .andExpect(jsonPath("$.data.tenantId").value(TENANT_ID))
                .andExpect(jsonPath("$.data.gmtCreate").isNotEmpty());

        // Assert - 回查数据库验证主记录
        Map<String, Object> taskRow = jdbcTemplate.queryForMap(
                "SELECT id, task_name, task_desc, status, creator_id, creator_name, tenant_id, request_id, is_deleted "
                        + "FROM biz_todo_task WHERE creator_id = ? AND request_id = ?", USER_ID, REQUEST_ID);
        assertThat(taskRow.get("task_name")).isEqualTo(TASK_NAME);
        assertThat(((Number) taskRow.get("status")).intValue()).isEqualTo(0);
        assertThat(taskRow.get("creator_name")).isEqualTo("张三");
        assertThat(((Number) taskRow.get("is_deleted")).intValue()).isEqualTo(0);

        // Assert - 回查数据库验证审计日志
        Map<String, Object> logRow = jdbcTemplate.queryForMap(
                "SELECT biz_type, biz_id, operate_type, operator_id, operate_result, detail "
                        + "FROM biz_operate_log WHERE biz_id = ? AND biz_type = 'TODO_TASK'",
                String.valueOf(taskRow.get("id")));
        assertThat(logRow.get("operate_type")).isEqualTo("CREATE");
        assertThat(logRow.get("operator_id")).isEqualTo(USER_ID);
        assertThat(((Number) logRow.get("operate_result")).intValue()).isEqualTo(1);
        assertThat(String.valueOf(logRow.get("detail"))).contains(TASK_NAME);

        // Assert - 验证设计 §7.1 要求的调用量埋点已真实上报
        double createTotal = meterRegistry.counter(MetricNames.TODO_TASK_CREATE_TOTAL,
                MetricNames.TAG_SCENE, MetricNames.SCENE_CREATE_TODO,
                MetricNames.TAG_TENANT_ID, TENANT_ID,
                MetricNames.TAG_USER_ID, MetricTagValues.maskIdentifier(USER_ID)).count();
        assertThat(createTotal).isGreaterThanOrEqualTo(1.0d);
    }

    @Test
    @DisplayName("同一幂等标识重复提交只落一条记录并返回同一 ID")
    void should_returnSameTask_when_sameRequestIdSubmittedTwice() throws Exception {
        // Act
        String firstId = createAndExtractId();
        String secondId = createAndExtractId();

        // Assert
        assertThat(secondId).isEqualTo(firstId);
        Integer taskCount = jdbcTemplate.queryForObject("SELECT COUNT(*) FROM biz_todo_task", Integer.class);
        Integer auditCount = jdbcTemplate.queryForObject("SELECT COUNT(*) FROM biz_operate_log", Integer.class);
        assertThat(taskCount).isEqualTo(1);
        assertThat(auditCount).isEqualTo(1);
    }

    private String createAndExtractId() throws Exception {
        String responseBody = mockMvc.perform(post(CREATE_URI)
                        .contentType(MediaType.APPLICATION_JSON)
                        .header("X-User-Id", USER_ID)
                        .header("X-Tenant-Id", TENANT_ID)
                        .content(REQUEST_BODY))
                .andExpect(status().isOk())
                .andExpect(jsonPath("$.code").value("OK"))
                .andReturn()
                .getResponse()
                .getContentAsString();
        int idIndex = responseBody.indexOf("\"id\":\"");
        return responseBody.substring(idIndex + 6, responseBody.indexOf('"', idIndex + 6));
    }
}
