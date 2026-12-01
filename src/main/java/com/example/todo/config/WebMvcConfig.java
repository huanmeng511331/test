package com.example.todo.config;

import com.example.todo.common.interceptor.LoginContextInterceptor;
import org.springframework.context.annotation.Configuration;
import org.springframework.web.servlet.config.annotation.InterceptorRegistry;
import org.springframework.web.servlet.config.annotation.WebMvcConfigurer;

/**
 * Web MVC 配置，注册登录上下文拦截器
 *
 * @author AiWork
 * @date 2026/12/01
 */
@Configuration
public class WebMvcConfig implements WebMvcConfigurer {

    @Override
    public void addInterceptors(InterceptorRegistry registry) {
        registry.addInterceptor(new LoginContextInterceptor())
                .addPathPatterns("/api/**");
    }
}
