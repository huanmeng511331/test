package com.dtazziboot.todo.support.web;

import com.dtazziboot.todo.support.common.ErrorCode;
import com.dtazziboot.todo.support.exception.BusinessException;
import com.dtazziboot.todo.support.identity.IdentityContextHolder;
import com.dtazziboot.todo.support.identity.UserContext;
import org.junit.jupiter.api.AfterEach;
import org.junit.jupiter.api.Test;
import org.springframework.mock.web.MockHttpServletRequest;
import org.springframework.mock.web.MockHttpServletResponse;

import static org.assertj.core.api.Assertions.assertThat;
import static org.assertj.core.api.Assertions.assertThatThrownBy;

/**
 * AuthInterceptor 单元测试
 *
 * @author AiWork
 * @date 2026/12/01
 */
class AuthInterceptorTest {

    private static final String TEST_USER_ID = "user_001";
    private static final long TEST_TENANT_ID = 8L;

    private final AuthInterceptor authInterceptor = new AuthInterceptor();

    @AfterEach
    void tearDown() {
        IdentityContextHolder.clear();
    }

    @Test
    void should_writeContext_when_identityHeadersValid() {
        // Arrange
        MockHttpServletRequest request = buildRequest(TEST_USER_ID, String.valueOf(TEST_TENANT_ID));

        // Act
        boolean passed = authInterceptor.preHandle(request, new MockHttpServletResponse(), new Object());

        // Assert
        assertThat(passed).isTrue();
        UserContext context = IdentityContextHolder.get();
        assertThat(context.getUserId()).isEqualTo(TEST_USER_ID);
        assertThat(context.getTenantId()).isEqualTo(TEST_TENANT_ID);
    }

    @Test
    void should_fallbackDefaultTenant_when_tenantHeaderAbsent() {
        // Arrange
        MockHttpServletRequest request = buildRequest(TEST_USER_ID, null);

        // Act
        authInterceptor.preHandle(request, new MockHttpServletResponse(), new Object());

        // Assert
        assertThat(IdentityContextHolder.get().getTenantId()).isEqualTo(AuthInterceptor.DEFAULT_TENANT_ID);
    }

    @Test
    void should_throwNotLogin_when_userHeaderAbsent() {
        // Arrange
        MockHttpServletRequest request = buildRequest(null, String.valueOf(TEST_TENANT_ID));

        // Act & Assert
        assertThatThrownBy(() -> authInterceptor.preHandle(request, new MockHttpServletResponse(), new Object()))
                .isInstanceOf(BusinessException.class)
                .hasFieldOrPropertyWithValue("code", ErrorCode.COMMON_NOT_LOGIN.getCode());
    }

    @Test
    void should_rejectRequest_when_tenantHeaderIllegal() {
        // Arrange
        MockHttpServletRequest request = buildRequest(TEST_USER_ID, "not-a-number");

        // Act & Assert
        assertThatThrownBy(() -> authInterceptor.preHandle(request, new MockHttpServletResponse(), new Object()))
                .isInstanceOf(BusinessException.class)
                .hasFieldOrPropertyWithValue("code", ErrorCode.COMMON_IDENTITY_MISSING.getCode());
        assertThat(IdentityContextHolder.get()).isNull();
    }

    @Test
    void should_rejectRequest_when_tenantHeaderNegative() {
        // Arrange
        MockHttpServletRequest request = buildRequest(TEST_USER_ID, "-1");

        // Act & Assert
        assertThatThrownBy(() -> authInterceptor.preHandle(request, new MockHttpServletResponse(), new Object()))
                .isInstanceOf(BusinessException.class)
                .hasFieldOrPropertyWithValue("code", ErrorCode.COMMON_IDENTITY_MISSING.getCode());
    }

    /**
     * 构造模拟请求
     *
     * @param userId   用户标识，null 表示不设置
     * @param tenantId 租户标识，null 表示不设置
     * @return 模拟请求
     */
    private MockHttpServletRequest buildRequest(String userId, String tenantId) {
        MockHttpServletRequest request = new MockHttpServletRequest("POST", "/api/todo/item/create");
        if (userId != null) {
            request.addHeader(AuthInterceptor.HEADER_USER_ID, userId);
        }
        if (tenantId != null) {
            request.addHeader(AuthInterceptor.HEADER_TENANT_ID, tenantId);
        }
        return request;
    }
}
