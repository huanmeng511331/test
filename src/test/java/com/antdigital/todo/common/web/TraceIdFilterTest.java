package com.antdigital.todo.common.web;

import com.antdigital.todo.common.constant.WebConstants;
import com.antdigital.todo.common.context.TraceContextHolder;
import jakarta.servlet.FilterChain;
import org.junit.jupiter.api.AfterEach;
import org.junit.jupiter.api.Test;
import org.springframework.mock.web.MockHttpServletRequest;
import org.springframework.mock.web.MockHttpServletResponse;

import static org.assertj.core.api.Assertions.assertThat;

/**
 * {@link TraceIdFilter} 单元测试：覆盖链路标识透传、生成与清理。
 *
 * @author AiWork
 */
class TraceIdFilterTest {

    private static final String GATEWAY_TRACE_ID = "trace-0001-abcd";

    private static final String INVALID_TRACE_ID = "invalid trace id with space";

    private final TraceIdFilter traceIdFilter = new TraceIdFilter();

    @AfterEach
    void tearDown() {
        TraceContextHolder.clearTraceId();
        TraceContextHolder.clearInvoker();
    }

    @Test
    void should_reuseGatewayTraceId_when_headerValid() throws Exception {
        // Arrange
        MockHttpServletRequest request = buildRequest();
        request.addHeader(WebConstants.HEADER_TRACE_ID, GATEWAY_TRACE_ID);
        MockHttpServletResponse response = new MockHttpServletResponse();
        StringBuilder observedInChain = new StringBuilder();
        FilterChain chain = (servletRequest, servletResponse) ->
                observedInChain.append(TraceContextHolder.getTraceId());

        // Act
        traceIdFilter.doFilter(request, response, chain);

        // Assert
        assertThat(observedInChain.toString()).isEqualTo(GATEWAY_TRACE_ID);
        assertThat(response.getHeader(WebConstants.HEADER_TRACE_ID)).isEqualTo(GATEWAY_TRACE_ID);
        assertThat(TraceContextHolder.getTraceId()).isNull();
    }

    @Test
    void should_generateTraceId_when_headerInvalid() throws Exception {
        // Arrange
        MockHttpServletRequest request = buildRequest();
        request.addHeader(WebConstants.HEADER_TRACE_ID, INVALID_TRACE_ID);
        MockHttpServletResponse response = new MockHttpServletResponse();

        // Act
        traceIdFilter.doFilter(request, response, (servletRequest, servletResponse) -> {
        });

        // Assert
        String generatedTraceId = response.getHeader(WebConstants.HEADER_TRACE_ID);
        assertThat(generatedTraceId).isNotNull().hasSize(32).isNotEqualTo(INVALID_TRACE_ID);
    }

    private MockHttpServletRequest buildRequest() {
        return new MockHttpServletRequest("POST", "/api/todo/item/create");
    }
}
