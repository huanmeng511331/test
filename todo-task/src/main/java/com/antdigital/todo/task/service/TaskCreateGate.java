package com.antdigital.todo.task.service;

import com.antdigital.todo.common.api.ResultCodeEnum;
import com.antdigital.todo.common.context.OperatorContext;
import com.antdigital.todo.common.exception.BusinessException;
import com.antdigital.todo.task.config.TodoTaskCreateProperties;
import com.antdigital.todo.task.model.enums.GrayModeEnum;
import org.springframework.stereotype.Component;

import java.util.List;

/**
 * 创建功能准入控制：功能开关与灰度判定。
 *
 * <p>总开关关闭或租户未命中灰度白名单时拒绝创建，返回 {@code TODO_009}（503）。</p>
 */
@Component
public class TaskCreateGate {

    private final TodoTaskCreateProperties properties;

    public TaskCreateGate(TodoTaskCreateProperties properties) {
        this.properties = properties;
    }

    /**
     * 校验当前请求是否允许创建。
     *
     * @param operator 操作人上下文
     * @throws BusinessException 开关关闭或未命中灰度时抛出 {@code TODO_009}
     */
    public void check(OperatorContext operator) {
        if (!properties.isEnabled()) {
            throw new BusinessException(ResultCodeEnum.TODO_009);
        }
        if (properties.getGrayMode() != GrayModeEnum.WHITE_LIST) {
            return;
        }
        List<String> grayTenants = properties.getGrayTenants();
        if (grayTenants == null || !grayTenants.contains(operator.tenantId())) {
            throw new BusinessException(ResultCodeEnum.TODO_009);
        }
    }
}
