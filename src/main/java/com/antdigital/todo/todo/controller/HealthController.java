package com.antdigital.todo.todo.controller;

import com.antdigital.todo.common.api.ApiResult;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.RequestMapping;
import org.springframework.web.bind.annotation.RestController;

/**
 * 运维探针接口：供负载均衡健康检查使用，免登录态。
 *
 * @author AiWork
 */
@RestController
@RequestMapping("/api/health")
public class HealthController {

    /** 健康状态标识。 */
    private static final String STATUS_UP = "UP";

    @GetMapping
    public ApiResult<String> health() {
        return ApiResult.success(STATUS_UP);
    }
}
