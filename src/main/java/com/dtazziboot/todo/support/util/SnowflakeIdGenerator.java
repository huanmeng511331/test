package com.dtazziboot.todo.support.util;

import com.dtazziboot.todo.support.common.ErrorCode;
import com.dtazziboot.todo.support.exception.BusinessException;
import org.slf4j.Logger;
import org.slf4j.LoggerFactory;
import org.springframework.beans.factory.annotation.Value;
import org.springframework.stereotype.Component;

/**
 * 雪花算法 ID 生成器：41 位时间戳 + 10 位机器位 + 12 位序列号
 *
 * @author AiWork
 * @date 2026/12/01
 */
@Component
public class SnowflakeIdGenerator {

    /**
     * 起始纪元（2020-01-01 00:00:00 UTC）
     */
    private static final long EPOCH = 1577836800000L;

    /**
     * 机器位占用的位数
     */
    private static final long WORKER_ID_BITS = 10L;

    /**
     * 序列号占用的位数
     */
    private static final long SEQUENCE_BITS = 12L;

    /**
     * 机器位最大值
     */
    private static final long MAX_WORKER_ID = ~(-1L << WORKER_ID_BITS);

    /**
     * 序列号掩码
     */
    private static final long SEQUENCE_MASK = ~(-1L << SEQUENCE_BITS);

    /**
     * 机器位左移位数
     */
    private static final long WORKER_ID_SHIFT = SEQUENCE_BITS;

    /**
     * 时间戳左移位数
     */
    private static final long TIMESTAMP_SHIFT = SEQUENCE_BITS + WORKER_ID_BITS;

    /**
     * 时钟回拨容忍上限（毫秒）
     */
    private static final long MAX_BACKWARD_MS = 5L;

    private static final Logger logger = LoggerFactory.getLogger(SnowflakeIdGenerator.class);

    /**
     * 机器标识
     */
    private final long workerId;

    /**
     * 上一次生成 ID 的毫秒时间戳
     */
    private long lastTimestamp = -1L;

    /**
     * 当前毫秒内的序列号
     */
    private long sequence = 0L;

    public SnowflakeIdGenerator(@Value("${todo.worker-id:1}") long workerId) {
        if (workerId < 0 || workerId > MAX_WORKER_ID) {
            throw new IllegalArgumentException("workerId must be in [0, " + MAX_WORKER_ID + "]");
        }
        this.workerId = workerId;
    }

    /**
     * 生成全局唯一 ID
     *
     * @return 雪花 ID
     * @throws BusinessException 时钟大幅回拨时抛出 TODO_009，避免产生重复 ID
     */
    public synchronized long nextId() {
        long currentTimestamp = System.currentTimeMillis();
        if (currentTimestamp < lastTimestamp) {
            long backward = lastTimestamp - currentTimestamp;
            if (backward > MAX_BACKWARD_MS) {
                logger.error("clock moved backwards too much, backwardMs={}", backward);
                throw new BusinessException(ErrorCode.TODO_STORAGE_ERROR);
            }
            currentTimestamp = waitUntil(lastTimestamp);
        }
        if (currentTimestamp == lastTimestamp) {
            sequence = (sequence + 1) & SEQUENCE_MASK;
            if (sequence == 0) {
                currentTimestamp = waitUntil(lastTimestamp + 1);
            }
        } else {
            sequence = 0L;
        }
        lastTimestamp = currentTimestamp;
        return ((currentTimestamp - EPOCH) << TIMESTAMP_SHIFT)
                | (workerId << WORKER_ID_SHIFT)
                | sequence;
    }

    /**
     * 自旋等待时钟追平目标时间
     *
     * @param targetTimestamp 目标时间戳
     * @return 追平后的当前时间戳
     */
    private long waitUntil(long targetTimestamp) {
        long currentTimestamp = System.currentTimeMillis();
        while (currentTimestamp < targetTimestamp) {
            Thread.onSpinWait();
            currentTimestamp = System.currentTimeMillis();
        }
        return currentTimestamp;
    }
}
