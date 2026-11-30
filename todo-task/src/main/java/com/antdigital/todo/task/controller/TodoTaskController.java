package com.antdigital.todo.task.controller;

import com.antdigital.todo.common.api.ApiResponse;
import com.antdigital.todo.common.context.OperatorContext;
import com.antdigital.todo.common.context.OperatorContextResolver;
import com.antdigital.todo.common.metrics.MetricNames;
import com.antdigital.todo.common.metrics.MetricTagValues;
import com.antdigital.todo.task.model.cmd.TodoTaskCreateCmd;
import com.antdigital.todo.task.model.vo.TodoTaskVO;
import com.antdigital.todo.task.service.TodoTaskService;
import io.micrometer.core.instrument.MeterRegistry;
import org.springframework.web.bind.annotation.PostMapping;
import org.springframework.web.bind.annotation.RequestBody;
import org.springframework.web.bind.annotation.RequestMapping;
import org.springframework.web.bind.annotation.RestController;

/**
 * 待办事项接口。
 *
 * <p>本期仅开放新增接口；入参的业务校验（必填、长度、内容过滤）统一由
 * {@code TodoTaskValidator} 触发与编排：{@code TodoTaskCreateCmd} 上的约束注解
 * 由 Validator 以编程方式执行并映射为 {@code TODO_002}~{@code TODO_004}，
 * 以保证错误码口径与接口契约一致。</p>
 *
 * <p>接口入口上报调用量 {@code todo.task.create.total}，维度为租户与脱敏后的用户标识
 * （设计 §7.1）。</p>
 */
@RestController
@RequestMapping("/api/todo/task")
public class TodoTaskController {

    private final TodoTaskService todoTaskService;

    private final OperatorContextResolver operatorContextResolver;

    private final MeterRegistry meterRegistry;

    public TodoTaskController(TodoTaskService todoTaskService, OperatorContextResolver operatorContextResolver,
                              MeterRegistry meterRegistry) {
        this.todoTaskService = todoTaskService;
        this.operatorContextResolver = operatorContextResolver;
        this.meterRegistry = meterRegistry;
    }

    /**
     * 新增待办事项。
     *
     * @param cmd 创建命令
     * @return 统一出参，{@code data} 为创建后的完整记录
     */
    @PostMapping("/create")
    public ApiResponse<TodoTaskVO> create(@RequestBody TodoTaskCreateCmd cmd) {
        OperatorContext operator = operatorContextResolver.current();
        recordCreateTotal(operator);
        return ApiResponse.ok(todoTaskService.createTask(cmd, operator));
    }

    private void recordCreateTotal(OperatorContext operator) {
        meterRegistry.counter(MetricNames.TODO_TASK_CREATE_TOTAL,
                MetricNames.TAG_SCENE, MetricNames.SCENE_CREATE_TODO,
                MetricNames.TAG_TENANT_ID, operator.tenantId(),
                MetricNames.TAG_USER_ID, MetricTagValues.maskIdentifier(operator.userId())).increment();
    }
}
