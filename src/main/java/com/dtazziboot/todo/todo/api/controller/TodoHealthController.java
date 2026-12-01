package com.dtazziboot.todo.todo.api.controller;

import java.util.LinkedHashMap;
import java.util.Map;

import com.dtazziboot.todo.support.common.ErrorCode;
import com.dtazziboot.todo.support.common.Result;
import com.dtazziboot.todo.todo.dao.mapper.TodoItemMapper;
import org.slf4j.Logger;
import org.slf4j.LoggerFactory;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.RequestMapping;
import org.springframework.web.bind.annotation.RequestParam;
import org.springframework.web.bind.annotation.RestController;

/**
 * 健康检查接口（探活），白名单，不校验登录态
 *
 * @author AiWork
 * @date 2026/12/01
 */
@RestController
@RequestMapping("/api/todo")
public class TodoHealthController {

    private static final Logger logger = LoggerFactory.getLogger(TodoHealthController.class);

    /**
     * 状态：正常
     */
    private static final String STATUS_UP = "UP";

    /**
     * 状态：异常
     */
    private static final String STATUS_DOWN = "DOWN";

    /**
     * 不执行深检
     */
    private static final String DB_SKIP = "SKIP";

    private final TodoItemMapper todoItemMapper;

    public TodoHealthController(TodoItemMapper todoItemMapper) {
        this.todoItemMapper = todoItemMapper;
    }

    /**
     * 健康检查（W02）
     *
     * @param deep 是否深检（含数据库 ping），默认 false
     * @return 探活结果
     */
    @GetMapping("/health")
    public Result<Map<String, String>> health(@RequestParam(name = "deep", defaultValue = "false") boolean deep) {
        Map<String, String> data = new LinkedHashMap<>();
        if (!deep) {
            data.put("status", STATUS_UP);
            data.put("db", DB_SKIP);
            return Result.success(data);
        }
        try {
            todoItemMapper.ping();
            data.put("status", STATUS_UP);
            data.put("db", STATUS_UP);
            return Result.success(data);
        } catch (Exception e) {
            logger.error("health check failed, msg:{}", e.getMessage(), e);
            data.put("status", STATUS_DOWN);
            data.put("db", STATUS_DOWN);
            return new Result<>(ErrorCode.COMMON_UNKNOWN.getCode(), ErrorCode.COMMON_UNKNOWN.getMsg(), data);
        }
    }
}
