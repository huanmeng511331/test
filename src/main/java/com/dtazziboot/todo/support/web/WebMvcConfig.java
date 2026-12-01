package com.dtazziboot.todo.support.web;

import org.springframework.context.annotation.Configuration;
import org.springframework.web.servlet.config.annotation.InterceptorRegistry;
import org.springframework.web.servlet.config.annotation.WebMvcConfigurer;

/**
 * Web 配置：注册登录态拦截器
 *
 * @author AiWork
 * @date 2026/12/01
 */
@Configuration
public class WebMvcConfig implements WebMvcConfigurer {

    /**
     * 健康检查白名单路径，不校验登录态
     */
    public static final String HEALTH_PATH = "/api/todo/health";

    private final AuthInterceptor authInterceptor;

    public WebMvcConfig(AuthInterceptor authInterceptor) {
        this.authInterceptor = authInterceptor;
    }

    @Override
    public void addInterceptors(InterceptorRegistry registry) {
        registry.addInterceptor(authInterceptor)
                .addPathPatterns("/api/**")
                .excludePathPatterns(HEALTH_PATH);
    }
}
