package com.dtazziboot.todo.common.config;

import com.dtazziboot.todo.common.interceptor.AuthContextInterceptor;
import org.springframework.context.annotation.Configuration;
import org.springframework.web.servlet.config.annotation.InterceptorRegistry;
import org.springframework.web.servlet.config.annotation.WebMvcConfigurer;

/**
 * MVC 配置：注册登录态拦截器，仅健康检查路径白名单
 *
 * @author AiWork
 * @date 2026/12/14
 */
@Configuration
public class WebMvcConfig implements WebMvcConfigurer {

    /**
     * OpenAPI 路径前缀
     */
    private static final String OPENAPI_PATH_PATTERN = "/openapi/**";

    /**
     * 免登录白名单（不返回业务数据）
     */
    private static final String[] WHITE_LIST = {"/actuator/health"};

    private final AuthContextInterceptor authContextInterceptor;

    /**
     * 构造 MVC 配置
     *
     * @param authContextInterceptor 登录态拦截器
     */
    public WebMvcConfig(AuthContextInterceptor authContextInterceptor) {
        this.authContextInterceptor = authContextInterceptor;
    }

    @Override
    public void addInterceptors(InterceptorRegistry registry) {
        registry.addInterceptor(authContextInterceptor)
                .addPathPatterns(OPENAPI_PATH_PATTERN)
                .excludePathPatterns(WHITE_LIST);
    }
}
