package com.antdigital.todo.todo;

import com.antdigital.todo.common.constant.WebConstants;
import com.jayway.jsonpath.JsonPath;
import org.junit.jupiter.api.BeforeEach;
import org.junit.jupiter.api.Test;
import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.boot.test.autoconfigure.web.servlet.AutoConfigureMockMvc;
import org.springframework.boot.test.context.SpringBootTest;
import org.springframework.http.MediaType;
import org.springframework.jdbc.core.JdbcTemplate;
import org.springframework.test.context.ActiveProfiles;
import org.springframework.test.web.servlet.MockMvc;
import org.springframework.test.web.servlet.MvcResult;
import org.springframework.test.web.servlet.ResultMatcher;

import java.sql.Timestamp;

import static org.assertj.core.api.Assertions.assertThat;
import static org.springframework.test.web.servlet.request.MockMvcRequestBuilders.post;
import static org.springframework.test.web.servlet.result.MockMvcResultMatchers.jsonPath;
import static org.springframework.test.web.servlet.result.MockMvcResultMatchers.status;

/**
 * 新增待办事项集成测试：走真实 Controller → Service → MyBatis → 内存库路径。
 *
 * <p>验证落库结果、SQL 映射与唯一索引幂等（系分 R05）。</p>
 *
 * @author AiWork
 */
@SpringBootTest
@AutoConfigureMockMvc
@ActiveProfiles("test")
class TodoItemCreateIntegrationTest {

    private static final String CREATE_URL = "/api/todo/item/create";

    private static final String TENANT_ID = "TENANT0001";

    private static final String CREATOR = "021337";

    private static final String REQUEST_ID = "3f1c9a6e-6b9e-4d0e-9a1b-2f7c5d8e4a10";

    private static final String ITEM_NAME = "提交季度复盘材料";

    private static final String DESCRIPTION = "整理 Q4 关键项目复盘";

    @Autowired
    private MockMvc mockMvc;

    @Autowired
    private JdbcTemplate jdbcTemplate;

    @BeforeEach
    void cleanUp() {
        jdbcTemplate.update("DELETE FROM todo_item");
    }

    @Test
    void should_persistItem_when_createRequestValid() throws Exception {
        // Arrange
        String body = buildBody("  " + ITEM_NAME + "  ", DESCRIPTION);

        // Act
        MvcResult result = performCreate(body, status().isOk());

        // Assert
        String itemId = JsonPath.read(result.getResponse().getContentAsString(), "$.data.itemId");
        assertThat(itemId).isNotBlank();
        Long id = Long.valueOf(itemId);
        assertThat(queryString("item_name", id)).isEqualTo(ITEM_NAME);
        assertThat(queryString("description", id)).isEqualTo(DESCRIPTION);
        assertThat(queryString("tenant_id", id)).isEqualTo(TENANT_ID);
        assertThat(queryString("creator", id)).isEqualTo(CREATOR);
        assertThat(queryInteger("is_deleted", id)).isZero();
        Timestamp gmtCreate = jdbcTemplate.queryForObject(
                "SELECT gmt_create FROM todo_item WHERE id = ?", Timestamp.class, id);
        assertThat(gmtCreate).isNotNull();
    }

    @Test
    void should_returnSameItemId_when_retryWithSameRequestId() throws Exception {
        // Arrange
        String body = buildBody("幂等事项", DESCRIPTION);

        // Act
        String firstItemId = readItemId(performCreate(body, status().isOk()));
        String secondItemId = readItemId(performCreate(body, status().isOk()));

        // Assert
        assertThat(secondItemId).isEqualTo(firstItemId);
        assertThat(countByRequestId()).isEqualTo(1);
    }

    @Test
    void should_returnTodo002_when_retryWithDifferentItemName() throws Exception {
        // Act
        performCreate(buildBody("幂等冲突事项", DESCRIPTION), status().isOk());
        MvcResult conflictResult = performCreate(buildBody("内容不一致事项", DESCRIPTION), status().isConflict());

        // Assert
        assertThat((String) JsonPath.read(conflictResult.getResponse().getContentAsString(), "$.result"))
                .isEqualTo("TODO_002");
        assertThat(countByRequestId()).isEqualTo(1);
    }

    private MvcResult performCreate(String body, ResultMatcher expectedStatus) throws Exception {
        return mockMvc.perform(post(CREATE_URL)
                        .contentType(MediaType.APPLICATION_JSON)
                        .header(WebConstants.HEADER_TENANT_ID, TENANT_ID)
                        .header(WebConstants.HEADER_USER_ID, CREATOR)
                        .content(body))
                .andExpect(expectedStatus)
                .andExpect(jsonPath("$.result").exists())
                .andReturn();
    }

    private String readItemId(MvcResult result) throws Exception {
        return JsonPath.read(result.getResponse().getContentAsString(), "$.data.itemId");
    }

    private String buildBody(String itemName, String description) {
        return "{\"itemName\":\"" + itemName + "\",\"description\":\"" + description
                + "\",\"requestId\":\"" + REQUEST_ID + "\"}";
    }

    private String queryString(String column, Long id) {
        return jdbcTemplate.queryForObject("SELECT " + column + " FROM todo_item WHERE id = ?", String.class, id);
    }

    private Integer queryInteger(String column, Long id) {
        return jdbcTemplate.queryForObject("SELECT " + column + " FROM todo_item WHERE id = ?", Integer.class, id);
    }

    private Integer countByRequestId() {
        return jdbcTemplate.queryForObject(
                "SELECT COUNT(*) FROM todo_item WHERE tenant_id = ? AND request_id = ?",
                Integer.class, TENANT_ID, REQUEST_ID);
    }
}
