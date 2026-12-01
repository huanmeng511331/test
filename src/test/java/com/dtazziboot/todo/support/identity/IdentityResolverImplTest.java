package com.dtazziboot.todo.support.identity;

import com.dtazziboot.todo.support.common.ErrorCode;
import com.dtazziboot.todo.support.exception.BusinessException;
import org.junit.jupiter.api.AfterEach;
import org.junit.jupiter.api.Test;

import static org.assertj.core.api.Assertions.assertThat;
import static org.assertj.core.api.Assertions.assertThatThrownBy;

/**
 * IdentityResolverImpl 单元测试
 *
 * @author AiWork
 * @date 2026/12/01
 */
class IdentityResolverImplTest {

    private final IdentityResolverImpl identityResolver = new IdentityResolverImpl();

    @AfterEach
    void tearDown() {
        IdentityContextHolder.clear();
    }

    @Test
    void should_returnUserContext_when_contextPresent() {
        // Arrange
        IdentityContextHolder.set(new UserContext("user_001", 0L));

        // Act
        UserContext userContext = identityResolver.current();

        // Assert
        assertThat(userContext.getUserId()).isEqualTo("user_001");
        assertThat(userContext.getTenantId()).isZero();
    }

    @Test
    void should_throwNotLogin_when_contextAbsent() {
        // Act & Assert
        assertThatThrownBy(identityResolver::current)
                .isInstanceOf(BusinessException.class)
                .hasFieldOrPropertyWithValue("code", ErrorCode.COMMON_NOT_LOGIN.getCode());
    }

    @Test
    void should_throwIdentityMissing_when_userIdBlank() {
        // Arrange
        IdentityContextHolder.set(new UserContext(" ", 0L));

        // Act & Assert
        assertThatThrownBy(identityResolver::current)
                .isInstanceOf(BusinessException.class)
                .hasFieldOrPropertyWithValue("code", ErrorCode.COMMON_IDENTITY_MISSING.getCode());
    }
}
