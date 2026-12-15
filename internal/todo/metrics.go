package todo

import (
	"fmt"
	"net/http"
	"sort"
	"strings"
	"sync"
	"time"
)

// Metrics keeps the todo business counters described in design 6.5/7.1.
type Metrics struct {
	mu       sync.Mutex
	total    map[string]float64
	latency  map[string]float64
	latencyN map[string]float64
}

// NewMetrics builds an empty metrics registry.
func NewMetrics() *Metrics {
	return &Metrics{
		total:    make(map[string]float64),
		latency:  make(map[string]float64),
		latencyN: make(map[string]float64),
	}
}

// Observe records one request result and its duration.
func (m *Metrics) Observe(code string, elapsed time.Duration) {
	if m == nil {
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.total[code]++
	m.latency[code] += elapsed.Seconds()
	m.latencyN[code]++
}

// Snapshot returns a copy of the per-code counters.
func (m *Metrics) Snapshot() map[string]float64 {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make(map[string]float64, len(m.total))
	for k, v := range m.total {
		out[k] = v
	}
	return out
}

// Handler renders Prometheus text exposition for the businesses metrics.
func (m *Metrics) Handler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		m.mu.Lock()
		codes := make([]string, 0, len(m.total))
		for code := range m.total {
			codes = append(codes, code)
		}
		sort.Strings(codes)
		var b strings.Builder
		b.WriteString("# HELP todo_create_total Total create requests by result code.\n")
		b.WriteString("# TYPE todo_create_total counter\n")
		for _, code := range codes {
			fmt.Fprintf(&b, "todo_create_total{code=%q} %d\n", code, int64(m.total[code]))
		}
		b.WriteString("# HELP todo_create_latency_seconds_sum Sum of request latency by result code.\n")
		b.WriteString("# TYPE todo_create_latency_seconds_sum counter\n")
		for _, code := range codes {
			fmt.Fprintf(&b, "todo_create_latency_seconds_sum{code=%q} %f\n", code, m.latency[code])
		}
		b.WriteString("# HELP todo_create_latency_seconds_count Request count used for latency.\n")
		b.WriteString("# TYPE todo_create_latency_seconds_count counter\n")
		for _, code := range codes {
			fmt.Fprintf(&b, "todo_create_latency_seconds_count{code=%q} %d\n", code, int64(m.latencyN[code]))
		}
		m.mu.Unlock()
		w.Header().Set("Content-Type", "text/plain; version=0.0.4; charset=utf-8")
		_, _ = w.Write([]byte(b.String()))
	})
}
