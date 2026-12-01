package com.dtazziboot.todo.support.identity;

import com.dtazziboot.todo.support.common.ErrorCode;
import com.dtazziboot.todo.support.exception.BusinessException;
import org.springframework.stereotype.Component;
import org.springframework.util.StringUtils;

/**
 * 身份解析实现：从请求级上下文读取网关注入的身份信息
 *
 * @author AiWork
 * @date 2026/12/01
 */
@Component
public class IdentityResolverImpl implements IdentityResolver {

    @Override
    public UserContext current() {
        UserContext userContext = IdentityContextHolder.get();
        if (userContext == null) {
            throw new BusinessException(ErrorCode.COMMON_NOT_LOGIN);
        }
        if (!StringUtils.hasText(userContext.getUserId())) {
            throw new BusinessException(ErrorCode.COMMON_IDENTITY_MISSING);
        }
        return userContext;
    }
}
