package com.example.todo.todo.controller;

import org.slf4j.Logger;
import org.slf4j.LoggerFactory;
import org.slf4j.MDC;
import org.springframework.web.bind.annotation.PostMapping;
import org.springframework.web.bind.annotation.RequestBody;
import org.springframework.web.bind.annotation.RequestMapping;
import org.springframework.web.bind.annotation.RestController;

import com.example.todo.common.ApiResponse;
import com.example.todo.common.BizException;
import com.example.todo.common.Constants;
import com.example.todo.common.ErrorCode;
import com.example.todo.common.FeatureGate;
import com.example.todo.common.RateLimiter;
import com.example.todo.common.TodoMetrics;
import com.example.todo.common.UserContext;
import com.example.todo.common.UserContextHolder;
import com.example.todo.todo.model.dto.CreateTodoItemRequest;
import com.example.todo.todo.model.dto.TodoItemVO;
import com.example.todo.todo.model.entity.TodoItemDO;
import com.example.todo.todo.service.TodoItemService;

/**
 * 待办事项控制器（oneapi）。
 */
@RestController
@RequestMapping("/api/todo/item")
public class TodoItemController {

    private static final Logger LOGGER = LoggerFactory.getLogger(TodoItemController.class);

    private final TodoItemService todoItemService;
    private final RateLimiter rateLimiter;
    private final FeatureGate featureGate;
    private final TodoMetrics todoMetrics;

    /**
     * 构造器注入依赖。
     */
    public TodoItemController(TodoItemService todoItemService, RateLimiter rateLimiter,
                              FeatureGate featureGate, TodoMetrics todoMetrics) {
        this.todoItemService = todoItemService;
        this.rateLimiter = rateLimiter;
        this.featureGate = featureGate;
        this.todoMetrics = todoMetrics;
    }

    /**
     * W01 新增待办事项。
     */
    @PostMapping("/create")
    public ApiResponse<TodoItemVO> create(@RequestBody CreateTodoItemRequest request) {
        long startNanos = System.nanoTime();
        String resultCode = ErrorCode.OK.getCode();
        try {
            UserContext context = UserContextHolder.get();
            if (context == null) {
                resultCode = ErrorCode.COMMON_001.getCode();
                throw new BizException(ErrorCode.COMMON_001);
            }
            if (!featureGate.isCreateEnabled(context.tenantId())) {
                resultCode = ErrorCode.COMMON_004.getCode();
                throw new BizException(ErrorCode.COMMON_004);
            }
            if (!rateLimiter.tryAcquire(context.ownerId())) {
                resultCode = ErrorCode.COMMON_003.getCode();
                throw new BizException(ErrorCode.COMMON_003);
            }
            TodoItemDO todoItem = todoItemService.createTodoItem(context, request);
            LOGGER.info("新增待办事项成功, traceId={}, tenantId={}, ownerId={}, id={}",
                    MDC.get(Constants.MDC_TRACE_ID), context.tenantId(), context.ownerId(), todoItem.getId());
            return ApiResponse.ok(toVO(todoItem));
        } catch (BizException ex) {
            resultCode = ex.getErrorCode().getCode();
            throw ex;
        } catch (RuntimeException ex) {
            resultCode = ErrorCode.COMMON_005.getCode();
            throw ex;
        } finally {
            todoMetrics.recordCreate(resultCode, System.nanoTime() - startNanos);
        }
    }

    private TodoItemVO toVO(TodoItemDO todoItem) {
        TodoItemVO vo = new TodoItemVO();
        vo.setId(todoItem.getId());
        vo.setTitle(todoItem.getTitle());
        vo.setDescription(todoItem.getDescription());
        vo.setStatus(todoItem.getStatus());
        vo.setGmtCreate(todoItem.getGmtCreate());
        return vo;
    }
}
