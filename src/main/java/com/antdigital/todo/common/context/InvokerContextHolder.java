package com.antdigital.todo.common.context;

import com.antdigital.todo.common.exception.BizException;
import com.antdigital.todo.common.exception.TodoErrorEnum;

/**
 * 调用者上下文持有器，基于 ThreadLocal，请求结束后必须清理。
 *
 * @author AiWork
 */
public final class InvokerContextHolder {

    private static final ThreadLocal<InvokerContext> CONTEXT = new ThreadLocal<>();

    private InvokerContextHolder() {
        throw new IllegalStateException("Utility class");
    }

    public static void set(InvokerContext context) {
        CONTEXT.set(context);
    }

    /**
     * 获取当前请求的调用者上下文。
     *
     * @return 调用者上下文，可能为 null
     */
    public static InvokerContext get() {
        return CONTEXT.get();
    }

    /**
     * 获取当前请求的调用者上下文，缺失时抛出未授权异常。
     *
     * @return 调用者上下文，非 null
     */
    public static InvokerContext getRequired() {
        InvokerContext context = CONTEXT.get();
        if (context == null) {
            throw new BizException(TodoErrorEnum.UNAUTHORIZED);
        }
        return context;
    }

    public static void clear() {
        CONTEXT.remove();
    }
}
