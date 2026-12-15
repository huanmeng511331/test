package todo

import (
	"sync"
	"time"
)

// MetricsRecorder 新增待办接口埋点接口，记录调用量、结果码与耗时，见系分 6.5/7.1。
type MetricsRecorder interface {
	// RecordCreateTodo 记录一次 CreateTodo 调用结果，result 为 SUCCESS 或业务错误码。
	RecordCreateTodo(result string, elapsed time.Duration)
}

// noopMetrics 默认空实现，未注入监控组件时不产生副作用。
type noopMetrics struct{}

// RecordCreateTodo 实现 MetricsRecorder。
func (noopMetrics) RecordCreateTodo(string, time.Duration) {}

// MemoryMetrics 进程内指标统计实现，供无监控组件环境与单测使用。
type MemoryMetrics struct {
	mu        sync.Mutex
	counts    map[string]int64
	durations map[string]time.Duration
}

// NewMemoryMetrics 创建内存指标统计器。
func NewMemoryMetrics() *MemoryMetrics {
	return &MemoryMetrics{
		counts:    make(map[string]int64),
		durations: make(map[string]time.Duration),
	}
}

// RecordCreateTodo 累加指定结果码的调用次数与耗时。
func (m *MemoryMetrics) RecordCreateTodo(result string, elapsed time.Duration) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.counts[result]++
	m.durations[result] += elapsed
}

// Count 返回指定结果码的累计调用次数。
func (m *MemoryMetrics) Count(result string) int64 {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.counts[result]
}

// TotalDuration 返回指定结果码的累计耗时。
func (m *MemoryMetrics) TotalDuration(result string) time.Duration {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.durations[result]
}
