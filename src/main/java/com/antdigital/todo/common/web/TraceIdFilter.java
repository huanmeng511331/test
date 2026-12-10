package com.antdigital.todo.common.web;

import com.antdigital.todo.common.constant.WebConstants;
import com.antdigital.todo.common.context.TraceContextHolder;
import jakarta.servlet.FilterChain;
import jakarta.servlet.ServletException;
import jakarta.servlet.http.HttpServletRequest;
import jakarta.servlet.http.HttpServletResponse;
import java.io.IOException;
import java.util.UUID;
import java.util.regex.Pattern;
import org.slf4j.Logger;
import org.slf4j.LoggerFactory;
import org.springframework.stereotype.Component;
import org.springframework.web.filter.OncePerRequestFilter;

/**
 * 链路标识过滤器：复用网关注入的 {@code X-Trace-Id}，缺失或非法时生成新的链路标识。
 *
 * <p>标识写入 MDC 与响应头，请求结束清理，保证日志可按链路串联（系分 6.5）。</p>
 *
 * @author AiWork
 */
@Component
public class TraceIdFilter extends OncePerRequestFilter {

    private static final Logger LOGGER = LoggerFactory.getLogger(TraceIdFilter.class);

    /** 合法链路标识：8~64 位字母、数字、下划线或中划线。 */
    private static final Pattern TRACE_ID_PATTERN = Pattern.compile(
            "^[A-Za-z0-9_-]{" + WebConstants.TRACE_ID_MIN_LEN + ',' + WebConstants.TRACE_ID_MAX_LEN + "}$");

    @Override
    protected void doFilterInternal(HttpServletRequest request, HttpServletResponse response,
                                    FilterChain filterChain) throws ServletException, IOException {
        String traceId = resolveTraceId(request.getHeader(WebConstants.HEADER_TRACE_ID));
        TraceContextHolder.setTraceId(traceId);
        response.setHeader(WebConstants.HEADER_TRACE_ID, traceId);
        try {
            filterChain.doFilter(request, response);
        } finally {
            TraceContextHolder.clearTraceId();
            TraceContextHolder.clearInvoker();
        }
    }

    private String resolveTraceId(String headerValue) {
        if (headerValue != null) {
            String candidate = headerValue.strip();
            if (TRACE_ID_PATTERN.matcher(candidate).matches()) {
                return candidate;
            }
            LOGGER.warn("invalid trace id header ignored, length={}", candidate.length());
        }
        return UUID.randomUUID().toString().replace("-", "");
    }
}
