package com.antdigital.todo.common.config;

import com.antdigital.todo.common.constant.WebConstants;
import com.antdigital.todo.common.web.LoginInterceptor;
import org.springframework.context.annotation.Configuration;
import org.springframework.web.servlet.config.annotation.InterceptorRegistry;
import org.springframework.web.servlet.config.annotation.WebMvcConfigurer;

/**
 * Web 配置：注册登录态拦截器。
 *
 * <p>{@code /api/todo/**} 不在白名单内，仅运维探针 {@code /api/health} 放行。</p>
 *
 * @author AiWork
 */
@Configuration
public class WebMvcConfig implements WebMvcConfigurer {

    private final LoginInterceptor loginInterceptor;

    public WebMvcConfig(LoginInterceptor loginInterceptor) {
        this.loginInterceptor = loginInterceptor;
    }

    @Override
    public void addInterceptors(InterceptorRegistry registry) {
        registry.addInterceptor(loginInterceptor)
                .addPathPatterns(WebConstants.API_PATH_PATTERN)
                .excludePathPatterns(WebConstants.HEALTH_PATH);
    }
}
