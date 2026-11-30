package com.antdigital.todo.common.context;

import com.antdigital.todo.common.api.ResultCodeEnum;
import com.antdigital.todo.common.exception.BusinessException;
import org.springframework.stereotype.Component;

/**
 * 当前操作人解析器。
 *
 * <p>只读取登录态过滤器已绑定的请求级上下文，不发起远程调用。</p>
 */
@Component
public class OperatorContextResolver {

    /**
     * 获取当前操作人。
     *
     * @return 操作人上下文
     * @throws BusinessException 上下文缺失或登录态不完整时抛出 {@code TODO_005}
     */
    public OperatorContext current() {
        OperatorContext operatorContext = OperatorContextHolder.current();
        if (operatorContext == null || !operatorContext.complete()) {
            throw new BusinessException(ResultCodeEnum.TODO_005);
        }
        return operatorContext;
    }
}
