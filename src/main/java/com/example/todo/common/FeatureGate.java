package com.example.todo.common;

import java.util.List;

import org.springframework.stereotype.Component;

/**
 * 功能开关与灰度门禁。
 */
@Component
public class FeatureGate {

    private final TodoProperties todoProperties;

    public FeatureGate(TodoProperties todoProperties) {
        this.todoProperties = todoProperties;
    }

    /**
     * 判断指定租户是否可访问“新增待办”能力。
     *
     * @param tenantId 租户ID
     * @return 允许访问返回 true
     */
    public boolean isCreateEnabled(Long tenantId) {
        TodoProperties.Feature feature = todoProperties.getFeature();
        if (!feature.isCreateEnabled()) {
            return false;
        }
        if (!feature.isGrayEnabled()) {
            return true;
        }
        List<String> allowedDigits = feature.getGrayTenantLastDigits();
        if (allowedDigits == null || allowedDigits.isEmpty() || tenantId == null) {
            return false;
        }
        String lastDigit = String.valueOf(Math.abs(tenantId % 10));
        return allowedDigits.contains(lastDigit);
    }
}
