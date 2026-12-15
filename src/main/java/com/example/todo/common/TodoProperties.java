package com.example.todo.common;

import java.util.ArrayList;
import java.util.List;

import org.springframework.boot.context.properties.ConfigurationProperties;
import org.springframework.stereotype.Component;

/**
 * 待办事项服务配置项。
 */
@Component
@ConfigurationProperties(prefix = "todo")
public class TodoProperties {

    private final Auth auth = new Auth();
    private final Feature feature = new Feature();
    private final RateLimit rateLimit = new RateLimit();

    public Auth getAuth() {
        return auth;
    }

    public Feature getFeature() {
        return feature;
    }

    public RateLimit getRateLimit() {
        return rateLimit;
    }

    /**
     * 登录态签名配置。
     */
    public static class Auth {

        private String signSecret = "";
        private long maxClockSkewSeconds = 300L;
        private int nonceCacheSize = 10000;

        public String getSignSecret() {
            return signSecret;
        }

        public void setSignSecret(String signSecret) {
            this.signSecret = signSecret;
        }

        public long getMaxClockSkewSeconds() {
            return maxClockSkewSeconds;
        }

        public void setMaxClockSkewSeconds(long maxClockSkewSeconds) {
            this.maxClockSkewSeconds = maxClockSkewSeconds;
        }

        public int getNonceCacheSize() {
            return nonceCacheSize;
        }

        public void setNonceCacheSize(int nonceCacheSize) {
            this.nonceCacheSize = nonceCacheSize;
        }
    }

    /**
     * 功能开关与灰度配置。
     */
    public static class Feature {

        private boolean createEnabled = true;
        private boolean grayEnabled = false;
        private List<String> grayTenantLastDigits = new ArrayList<>();

        public boolean isCreateEnabled() {
            return createEnabled;
        }

        public void setCreateEnabled(boolean createEnabled) {
            this.createEnabled = createEnabled;
        }

        public boolean isGrayEnabled() {
            return grayEnabled;
        }

        public void setGrayEnabled(boolean grayEnabled) {
            this.grayEnabled = grayEnabled;
        }

        public List<String> getGrayTenantLastDigits() {
            return grayTenantLastDigits;
        }

        public void setGrayTenantLastDigits(List<String> grayTenantLastDigits) {
            this.grayTenantLastDigits = grayTenantLastDigits;
        }
    }

    /**
     * 限流配置。
     */
    public static class RateLimit {

        private int maxRequestsPerSecond = 10;
        private int instanceCount = 1;

        public int getMaxRequestsPerSecond() {
            return maxRequestsPerSecond;
        }

        public void setMaxRequestsPerSecond(int maxRequestsPerSecond) {
            this.maxRequestsPerSecond = maxRequestsPerSecond;
        }

        public int getInstanceCount() {
            return instanceCount;
        }

        public void setInstanceCount(int instanceCount) {
            this.instanceCount = instanceCount;
        }
    }
}
