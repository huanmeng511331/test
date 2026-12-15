package todo

import (
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"
)

// Metrics 核心链路指标埋点接口。
type Metrics interface {
	IncRequest()
	ObserveLatency(d time.Duration)
	IncResultCode(code string)
	ObserveDBWrite(d time.Duration)
	IncTenantCreate(tenantID int64)
}

// NoopMetrics 不进行任何统计的默认实现。
type NoopMetrics struct{}

// IncRequest 记录接口调用量。
func (NoopMetrics) IncRequest() {}

// ObserveLatency 记录接口耗时。
func (NoopMetrics) ObserveLatency(time.Duration) {}

// IncResultCode 记录结果码计数。
func (NoopMetrics) IncResultCode(string) {}

// ObserveDBWrite 记录数据库写入耗时。
func (NoopMetrics) ObserveDBWrite(time.Duration) {}

// IncTenantCreate 记录租户维度创建成功次数。
func (NoopMetrics) IncTenantCreate(int64) {}

// 延迟直方图桶边界（毫秒）。
var latencyBuckets = []float64{10, 50, 100, 200, 500, 1000, 2000}

type latencyHistogram struct {
	buckets   []float64
	counts    []int64
	sumMillis float64
	count     int64
}

func newLatencyHistogram() *latencyHistogram {
	return &latencyHistogram{
		buckets: latencyBuckets,
		counts:  make([]int64, len(latencyBuckets)+1),
	}
}

func (h *latencyHistogram) observe(d time.Duration) {
	ms := float64(d) / float64(time.Millisecond)
	h.sumMillis += ms
	h.count++
	for i, bound := range h.buckets {
		if ms <= bound {
			h.counts[i]++
			return
		}
	}
	h.counts[len(h.buckets)]++
}

func (h *latencyHistogram) render(w *strings.Builder, name string) {
	var cumulative int64
	for i, bound := range h.buckets {
		cumulative += h.counts[i]
		fmt.Fprintf(w, "%s_bucket{le=\"%g\"} %d\n", name, bound, cumulative)
	}
	fmt.Fprintf(w, "%s_bucket{le=\"+Inf\"} %d\n", name, h.count)
	fmt.Fprintf(w, "%s_sum %g\n", name, h.sumMillis)
	fmt.Fprintf(w, "%s_count %d\n", name, h.count)
}

// MemoryMetrics 基于内存的指标实现，供指标曝露与测试使用。
type MemoryMetrics struct {
	mu            sync.Mutex
	requests      int64
	latencies     *latencyHistogram
	dbWrite       *latencyHistogram
	resultCodes   map[string]int64
	tenantCreates map[int64]int64
}

// NewMemoryMetrics 创建内存指标实现。
func NewMemoryMetrics() *MemoryMetrics {
	return &MemoryMetrics{
		latencies:     newLatencyHistogram(),
		dbWrite:       newLatencyHistogram(),
		resultCodes:   make(map[string]int64),
		tenantCreates: make(map[int64]int64),
	}
}

// IncRequest 记录接口调用量。
func (m *MemoryMetrics) IncRequest() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.requests++
}

// ObserveLatency 记录接口耗时。
func (m *MemoryMetrics) ObserveLatency(d time.Duration) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.latencies.observe(d)
}

// IncResultCode 记录结果码计数。
func (m *MemoryMetrics) IncResultCode(code string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.resultCodes[code]++
}

// ObserveDBWrite 记录数据库写入耗时。
func (m *MemoryMetrics) ObserveDBWrite(d time.Duration) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.dbWrite.observe(d)
}

// IncTenantCreate 记录租户维度创建成功次数。
func (m *MemoryMetrics) IncTenantCreate(tenantID int64) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.tenantCreates[tenantID]++
}

// Requests 返回累计接口调用量。
func (m *MemoryMetrics) Requests() int64 {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.requests
}

// ResultCodeCount 返回指定结果码计数。
func (m *MemoryMetrics) ResultCodeCount(code string) int64 {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.resultCodes[code]
}

// TenantCreateCount 返回指定租户创建成功次数。
func (m *MemoryMetrics) TenantCreateCount(tenantID int64) int64 {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.tenantCreates[tenantID]
}

// DBWriteCount 返回数据库写入耗时样本数。
func (m *MemoryMetrics) DBWriteCount() int64 {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.dbWrite.count
}

// Render 以 Prometheus 文本格式输出指标。
func (m *MemoryMetrics) Render() string {
	m.mu.Lock()
	defer m.mu.Unlock()
	var b strings.Builder
	fmt.Fprintf(&b, "todo_requests_total %d\n", m.requests)
	codes := make([]string, 0, len(m.resultCodes))
	for code := range m.resultCodes {
		codes = append(codes, code)
	}
	sort.Strings(codes)
	for _, code := range codes {
		fmt.Fprintf(&b, "todo_result_codes_total{code=%q} %d\n", code, m.resultCodes[code])
	}
	tenants := make([]int64, 0, len(m.tenantCreates))
	for tenantID := range m.tenantCreates {
		tenants = append(tenants, tenantID)
	}
	sort.Slice(tenants, func(i, j int) bool { return tenants[i] < tenants[j] })
	for _, tenantID := range tenants {
		fmt.Fprintf(&b, "todo_tenant_create_total{tenant_id=\"%d\"} %d\n", tenantID, m.tenantCreates[tenantID])
	}
	m.latencies.render(&b, "todo_request_duration_ms")
	m.dbWrite.render(&b, "todo_db_write_duration_ms")
	return b.String()
}
