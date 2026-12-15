package com.dtazziboot.todo.config;

import com.dtazziboot.todo.auth.LoginInterceptor;
import org.springframework.context.annotation.Configuration;
import org.springframework.web.servlet.config.annotation.InterceptorRegistry;
import org.springframework.web.servlet.config.annotation.WebMvcConfigurer;

/**
 * Web MVC 配置：注册登录态拦截器，/api/todo/** 不在白名单内。
 */
@Configuration
public class WebMvcConfig implements WebMvcConfigurer {

    private final TodoProperties todoProperties;

    public WebMvcConfig(TodoProperties todoProperties) {
        this.todoProperties = todoProperties;
    }

    @Override
    public void addInterceptors(InterceptorRegistry registry) {
        registry.addInterceptor(new LoginInterceptor(todoProperties))
                .addPathPatterns("/api/**");
    }
}
