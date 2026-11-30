package com.antdigital.todo.common.config;

import org.springframework.context.annotation.Bean;
import org.springframework.context.annotation.Configuration;

import java.time.Clock;
import java.time.ZoneId;

/**
 * 时钟配置：统一使用 GMT+8，便于单测注入固定时钟。
 *
 * @author AiWork
 */
@Configuration
public class ClockConfig {

    /** 出参时区。 */
    private static final ZoneId DEFAULT_ZONE_ID = ZoneId.of("Asia/Shanghai");

    @Bean
    public Clock clock() {
        return Clock.system(DEFAULT_ZONE_ID);
    }
}
