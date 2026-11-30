package com.antdigital.todo.common.web;

import com.antdigital.todo.common.api.ApiResponse;
import com.antdigital.todo.common.api.ResultCodeEnum;
import com.antdigital.todo.common.constant.CommonConstants;
import com.antdigital.todo.common.context.OperatorContext;
import com.antdigital.todo.common.context.OperatorContextHolder;
import com.fasterxml.jackson.databind.ObjectMapper;
import jakarta.servlet.FilterChain;
import jakarta.servlet.ServletException;
import jakarta.servlet.http.HttpServletRequest;
import jakarta.servlet.http.HttpServletResponse;
import org.slf4j.Logger;
import org.slf4j.LoggerFactory;
import org.springframework.http.MediaType;
import org.springframework.stereotype.Component;
import org.springframework.util.StringUtils;
import org.springframework.web.filter.OncePerRequestFilter;

import java.io.IOException;
import java.nio.charset.StandardCharsets;

/**
 * 登录态拦截过滤器。
 *
 * <p>对所有 {@code /api/**} 请求校验网关注入的用户 ID 与租户 ID；任一缺失即返回
 * {@code TODO_005}（401）。校验通过后绑定操作人上下文，并在请求结束（含异常）清理。</p>
 */
@Component
public class LoginContextFilter extends OncePerRequestFilter {

    private static final Logger LOGGER = LoggerFactory.getLogger(LoginContextFilter.class);

    private final ObjectMapper objectMapper;

    public LoginContextFilter(ObjectMapper objectMapper) {
        this.objectMapper = objectMapper;
    }

    @Override
    protected void doFilterInternal(HttpServletRequest request, HttpServletResponse response,
                                    FilterChain filterChain) throws ServletException, IOException {
        echoTraceId(request, response);
        if (!request.getRequestURI().startsWith(CommonConstants.API_PATH_PREFIX)) {
            filterChain.doFilter(request, response);
            return;
        }
        OperatorContext operatorContext = new OperatorContext(
                request.getHeader(CommonConstants.HEADER_USER_ID),
                request.getHeader(CommonConstants.HEADER_USER_NAME),
                request.getHeader(CommonConstants.HEADER_TENANT_ID),
                request.getHeader(CommonConstants.HEADER_CLIENT_IP));
        if (!operatorContext.complete()) {
            LOGGER.warn("登录态缺失，拒绝访问, path={}", request.getRequestURI());
            writeUnauthorized(response);
            return;
        }
        OperatorContextHolder.set(operatorContext);
        try {
            filterChain.doFilter(request, response);
        } finally {
            OperatorContextHolder.clear();
        }
    }

    private void echoTraceId(HttpServletRequest request, HttpServletResponse response) {
        String traceId = request.getHeader(CommonConstants.HEADER_TRACE_ID);
        if (StringUtils.hasText(traceId)) {
            response.setHeader(CommonConstants.HEADER_TRACE_ID, traceId);
        }
    }

    private void writeUnauthorized(HttpServletResponse response) throws IOException {
        response.setStatus(ResultCodeEnum.TODO_005.getHttpStatus().value());
        response.setContentType(MediaType.APPLICATION_JSON_VALUE);
        response.setCharacterEncoding(StandardCharsets.UTF_8.name());
        objectMapper.writeValue(response.getWriter(), ApiResponse.error(ResultCodeEnum.TODO_005));
    }
}
