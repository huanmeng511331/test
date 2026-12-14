package com.dtazziboot.todo.common.interceptor;

import com.dtazziboot.todo.common.constant.ErrorCode;
import com.dtazziboot.todo.common.constant.TodoConst;
import com.dtazziboot.todo.common.context.OperatorContext;
import com.dtazziboot.todo.common.context.OperatorContextHolder;
import com.dtazziboot.todo.common.exception.BusinessException;
import com.dtazziboot.todo.common.util.RequestUtil;
import jakarta.servlet.http.HttpServletRequest;
import jakarta.servlet.http.HttpServletResponse;
import org.slf4j.Logger;
import org.slf4j.LoggerFactory;
import org.springframework.stereotype.Component;
import org.springframework.web.servlet.HandlerInterceptor;

/**
 * 登录态上下文拦截器：解析网关透传的登录态，构建并注入 {@link OperatorContext}
 *
 * @author AiWork
 * @date 2026/12/14
 */
@Component
public class AuthContextInterceptor implements HandlerInterceptor {

    private static final Logger LOGGER = LoggerFactory.getLogger(AuthContextInterceptor.class);

    @Override
    public boolean preHandle(HttpServletRequest request, HttpServletResponse response, Object handler) {
        Long userId = RequestUtil.parsePositiveLong(request.getHeader(RequestUtil.HEADER_USER_ID));
        Long tenantId = RequestUtil.parsePositiveLong(request.getHeader(RequestUtil.HEADER_TENANT_ID));
        String traceId = request.getHeader(RequestUtil.HEADER_TRACE_ID);
        if (userId == null) {
            // 登录态缺失或失效统一返回 AUTH_001
            LOGGER.warn("登录态缺失, uri:{}, traceId:{}", request.getRequestURI(), traceId);
            throw new BusinessException(ErrorCode.AUTH_001);
        }
        if (tenantId == null) {
            // 租户缺省时按默认租户处理（单租户部署场景），Header 租户不作为鉴权依据
            LOGGER.warn("租户Header缺失，按默认租户处理, userId:{}, traceId:{}", userId, traceId);
            tenantId = TodoConst.DEFAULT_TENANT_ID;
        }
        OperatorContextHolder.set(OperatorContext.of(userId, tenantId, traceId));
        return true;
    }

    @Override
    public void afterCompletion(HttpServletRequest request, HttpServletResponse response, Object handler,
                                Exception ex) {
        OperatorContextHolder.clear();
    }
}
