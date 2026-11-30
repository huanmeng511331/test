package com.antdigital.todo.common.web;

import com.antdigital.todo.common.api.ResultCodeEnum;
import com.antdigital.todo.common.constant.CommonConstants;
import com.antdigital.todo.common.context.OperatorContext;
import com.antdigital.todo.common.context.OperatorContextHolder;
import com.fasterxml.jackson.databind.JsonNode;
import com.fasterxml.jackson.databind.ObjectMapper;
import jakarta.servlet.FilterChain;
import org.junit.jupiter.api.AfterEach;
import org.junit.jupiter.api.DisplayName;
import org.junit.jupiter.api.Test;
import org.slf4j.MDC;
import org.springframework.mock.web.MockHttpServletRequest;
import org.springframework.mock.web.MockHttpServletResponse;

import java.util.concurrent.atomic.AtomicReference;

import static org.assertj.core.api.Assertions.assertThat;
import static org.mockito.Mockito.mock;
import static org.mockito.Mockito.never;
import static org.mockito.Mockito.verify;

/**
 * 登录态拦截测试。
 */
class LoginContextFilterTest {

    private static final String API_PATH = "/api/todo/task/create";
    private static final String USER_ID = "U10086";
    private static final String USER_NAME = "张三";
    private static final String TENANT_ID = "T0001";
    private static final String CLIENT_IP = "10.1.2.3";
    private static final String TRACE_ID = "4f8c1d2e-9a7b-4c3d-8e1f-0a5b6c7d8e9f";

    private final ObjectMapper objectMapper = new ObjectMapper();
    private final LoginContextFilter loginContextFilter = new LoginContextFilter(objectMapper);

    @AfterEach
    void tearDown() {
        OperatorContextHolder.clear();
    }

    @Test
    @DisplayName("缺少用户标识时返回 401 与 TODO_005")
    void should_returnTodo005_when_userIdHeaderMissing() throws Exception {
        // Arrange
        MockHttpServletRequest request = new MockHttpServletRequest("POST", API_PATH);
        request.addHeader(CommonConstants.HEADER_TENANT_ID, TENANT_ID);
        MockHttpServletResponse response = new MockHttpServletResponse();
        FilterChain chain = mock(FilterChain.class);

        // Act
        loginContextFilter.doFilter(request, response, chain);

        // Assert
        assertThat(response.getStatus()).isEqualTo(ResultCodeEnum.TODO_005.getHttpStatus().value());
        JsonNode body = objectMapper.readTree(response.getContentAsString());
        assertThat(body.get("code").asText()).isEqualTo(ResultCodeEnum.TODO_005.getCode());
        verify(chain, never()).doFilter(request, response);
    }

    @Test
    @DisplayName("缺少租户标识时返回 401 与 TODO_005")
    void should_returnTodo005_when_tenantIdHeaderMissing() throws Exception {
        // Arrange
        MockHttpServletRequest request = new MockHttpServletRequest("POST", API_PATH);
        request.addHeader(CommonConstants.HEADER_USER_ID, USER_ID);
        MockHttpServletResponse response = new MockHttpServletResponse();
        FilterChain chain = mock(FilterChain.class);

        // Act
        loginContextFilter.doFilter(request, response, chain);

        // Assert
        assertThat(response.getStatus()).isEqualTo(ResultCodeEnum.TODO_005.getHttpStatus().value());
        verify(chain, never()).doFilter(request, response);
    }

    @Test
    @DisplayName("登录态完整时绑定操作人上下文并在请求结束后清理")
    void should_bindAndClearOperatorContext_when_headersPresent() throws Exception {
        // Arrange
        MockHttpServletRequest request = new MockHttpServletRequest("POST", API_PATH);
        request.addHeader(CommonConstants.HEADER_USER_ID, USER_ID);
        request.addHeader(CommonConstants.HEADER_USER_NAME, USER_NAME);
        request.addHeader(CommonConstants.HEADER_TENANT_ID, TENANT_ID);
        request.addHeader(CommonConstants.HEADER_CLIENT_IP, CLIENT_IP);
        MockHttpServletResponse response = new MockHttpServletResponse();
        AtomicReference<OperatorContext> capturedContext = new AtomicReference<>();
        FilterChain chain = (req, res) -> capturedContext.set(OperatorContextHolder.current());

        // Act
        loginContextFilter.doFilter(request, response, chain);

        // Assert
        assertThat(capturedContext.get()).isNotNull();
        assertThat(capturedContext.get().userId()).isEqualTo(USER_ID);
        assertThat(capturedContext.get().userName()).isEqualTo(USER_NAME);
        assertThat(capturedContext.get().tenantId()).isEqualTo(TENANT_ID);
        assertThat(capturedContext.get().clientIp()).isEqualTo(CLIENT_IP);
        assertThat(OperatorContextHolder.current()).isNull();
    }

    @Test
    @DisplayName("请求携带 X-Trace-Id 时写入 MDC 并在请求结束后清理")
    void should_bindAndClearTraceId_when_headerPresent() throws Exception {
        // Arrange
        MockHttpServletRequest request = new MockHttpServletRequest("POST", API_PATH);
        request.addHeader(CommonConstants.HEADER_USER_ID, USER_ID);
        request.addHeader(CommonConstants.HEADER_TENANT_ID, TENANT_ID);
        request.addHeader(CommonConstants.HEADER_TRACE_ID, TRACE_ID);
        MockHttpServletResponse response = new MockHttpServletResponse();
        AtomicReference<String> capturedTraceId = new AtomicReference<>();
        FilterChain chain = (req, res) -> capturedTraceId.set(MDC.get(CommonConstants.MDC_TRACE_ID));

        // Act
        loginContextFilter.doFilter(request, response, chain);

        // Assert
        assertThat(capturedTraceId.get()).isEqualTo(TRACE_ID);
        assertThat(response.getHeader(CommonConstants.HEADER_TRACE_ID)).isEqualTo(TRACE_ID);
        assertThat(MDC.get(CommonConstants.MDC_TRACE_ID)).isNull();
    }

    @Test
    @DisplayName("非 /api 路径不校验登录态")
    void should_skipLoginCheck_when_pathNotUnderApi() throws Exception {
        // Arrange
        MockHttpServletRequest request = new MockHttpServletRequest("GET", "/actuator/health");
        MockHttpServletResponse response = new MockHttpServletResponse();
        FilterChain chain = mock(FilterChain.class);

        // Act
        loginContextFilter.doFilter(request, response, chain);

        // Assert
        verify(chain).doFilter(request, response);
        assertThat(OperatorContextHolder.current()).isNull();
    }
}
