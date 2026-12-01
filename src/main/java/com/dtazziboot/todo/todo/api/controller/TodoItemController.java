package com.dtazziboot.todo.todo.api.controller;

import com.dtazziboot.todo.support.common.ErrorCode;
import com.dtazziboot.todo.support.common.Result;
import com.dtazziboot.todo.support.exception.BusinessException;
import com.dtazziboot.todo.support.identity.IdentityResolver;
import com.dtazziboot.todo.support.identity.UserContext;
import com.dtazziboot.todo.support.ratelimit.RateLimiter;
import com.dtazziboot.todo.todo.api.request.TodoCreateRequest;
import com.dtazziboot.todo.todo.api.response.TodoCreateVO;
import com.dtazziboot.todo.todo.model.dto.TodoCreateResult;
import com.dtazziboot.todo.todo.service.TodoService;
import org.springframework.web.bind.annotation.PostMapping;
import org.springframework.web.bind.annotation.RequestBody;
import org.springframework.web.bind.annotation.RequestMapping;
import org.springframework.web.bind.annotation.RestController;

/**
 * 待办事项 Web 控制台接口
 *
 * @author AiWork
 * @date 2026/12/01
 */
@RestController
@RequestMapping("/api/todo/item")
public class TodoItemController {

    private final TodoService todoService;

    private final IdentityResolver identityResolver;

    private final RateLimiter rateLimiter;

    public TodoItemController(TodoService todoService,
                              IdentityResolver identityResolver,
                              RateLimiter rateLimiter) {
        this.todoService = todoService;
        this.identityResolver = identityResolver;
        this.rateLimiter = rateLimiter;
    }

    /**
     * 新增待办事项（W01）
     *
     * @param request 创建入参
     * @return 创建结果，itemId 以字符串返回避免前端精度丢失
     */
    @PostMapping("/create")
    public Result<TodoCreateVO> create(@RequestBody(required = false) TodoCreateRequest request) {
        if (request == null) {
            throw new BusinessException(ErrorCode.COMMON_BAD_REQUEST);
        }
        UserContext userContext = identityResolver.current();
        if (!rateLimiter.tryAcquire(userContext.getTenantId(), userContext.getUserId())) {
            throw new BusinessException(ErrorCode.TODO_RATE_LIMITED);
        }
        TodoCreateResult createResult = todoService.create(request, userContext);
        return Result.success(toView(createResult));
    }

    /**
     * 创建结果转换为视图对象
     *
     * @param createResult 创建结果
     * @return 视图对象
     */
    private TodoCreateVO toView(TodoCreateResult createResult) {
        TodoCreateVO vo = new TodoCreateVO();
        vo.setItemId(createResult.getItemId() == null ? null : String.valueOf(createResult.getItemId()));
        vo.setTitle(createResult.getTitle());
        vo.setStatus(createResult.getStatus());
        vo.setGmtCreate(createResult.getGmtCreate());
        vo.setDuplicated(createResult.getDuplicated());
        return vo;
    }
}
