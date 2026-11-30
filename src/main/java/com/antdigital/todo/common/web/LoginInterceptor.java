package com.antdigital.todo.common.web;

import com.antdigital.todo.common.constant.WebConstants;
import com.antdigital.todo.common.context.InvokerContext;
import com.antdigital.todo.common.context.InvokerContextHolder;
import jakarta.servlet.http.HttpServletRequest;
import jakarta.servlet.http.HttpServletResponse;
import org.slf4j.Logger;
import org.slf4j.LoggerFactory;
import org.springframework.http.MediaType;
import org.springframework.stereotype.Component;
import org.springframework.web.servlet.HandlerInterceptor;

import java.io.IOException;
import java.nio.charset.StandardCharsets;

/**
 * 登录态拦截器：从平台透传的请求头解析租户与创建人，失败直接返回 401。
 *
 * @author AiWork
 */
@Component
public class LoginInterceptor implements HandlerInterceptor {

    private static final Logger LOGGER = LoggerFactory.getLogger(LoginInterceptor.class);

    /** 未授权响应体，与统一出参结构保持一致。 */
    private static final String UNAUTHORIZED_BODY =
            "{\"result\":\"UNAUTHORIZED\",\"msg\":\"登录态缺失或已过期\",\"data\":null}";

    @Override
    public boolean preHandle(HttpServletRequest request, HttpServletResponse response, Object handler)
            throws IOException {
        String tenantId = request.getHeader(WebConstants.HEADER_TENANT_ID);
        String creator = request.getHeader(WebConstants.HEADER_USER_ID);
        if (!isValidLoginState(tenantId, WebConstants.TENANT_ID_MAX_LEN)
                || !isValidLoginState(creator, WebConstants.CREATOR_MAX_LEN)) {
            LOGGER.warn("unauthorized request, uri={}, tenantIdPresent={}, creatorPresent={}",
                    request.getRequestURI(), tenantId != null, creator != null);
            writeUnauthorized(response);
            return false;
        }
        InvokerContextHolder.set(new InvokerContext(tenantId.strip(), creator.strip()));
        return true;
    }

    @Override
    public void afterCompletion(HttpServletRequest request, HttpServletResponse response, Object handler,
                                Exception ex) {
        InvokerContextHolder.clear();
    }

    private boolean isValidLoginState(String value, int maxLength) {
        return value != null && !value.isBlank() && value.strip().length() <= maxLength;
    }

    private void writeUnauthorized(HttpServletResponse response) throws IOException {
        response.setStatus(HttpServletResponse.SC_UNAUTHORIZED);
        response.setCharacterEncoding(StandardCharsets.UTF_8.name());
        response.setContentType(MediaType.APPLICATION_JSON_VALUE);
        response.getWriter().write(UNAUTHORIZED_BODY);
    }
}
