package todo

import (
	"fmt"
	"strconv"
	"strings"
)

// FeatureGate 判定指定登录态是否允许调用待办创建能力（灰度/应急开关）。
type FeatureGate interface {
	// Allowed 返回 true 表示当前请求允许访问创建能力。
	Allowed(auth AuthContext) bool
}

// tenantTailFeatureGate 基于总开关与租户尾号的灰度开关实现。
type tenantTailFeatureGate struct {
	enabled bool
	tails   map[int]struct{}
}

// NewFeatureGate 创建开关实现：enabled=false 时全量关闭；grayTenantTails 为空时全量开启，
// 否则仅允许 tenant_id 尾号命中的租户访问（系分 §7.2 方案A）。
func NewFeatureGate(enabled bool, grayTenantTails []int) FeatureGate {
	tails := make(map[int]struct{}, len(grayTenantTails))
	for _, tail := range grayTenantTails {
		if tail >= 0 && tail <= 9 {
			tails[tail] = struct{}{}
		}
	}
	return &tenantTailFeatureGate{enabled: enabled, tails: tails}
}

// Allowed 按总开关与租户尾号灰度判断是否放行。
func (g *tenantTailFeatureGate) Allowed(auth AuthContext) bool {
	if !g.enabled {
		return false
	}
	if len(g.tails) == 0 {
		return true
	}
	tail := int(auth.TenantID % 10)
	if tail < 0 {
		tail = -tail
	}
	_, ok := g.tails[tail]
	return ok
}

// ParseTenantTails 解析逗号分隔的租户尾号配置（取值 0–9）。
func ParseTenantTails(raw string) ([]int, error) {
	tails := make([]int, 0)
	if raw == "" {
		return tails, nil
	}
	for _, part := range strings.Split(raw, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		tail, err := strconv.Atoi(part)
		if err != nil || tail < 0 || tail > 9 {
			return nil, fmt.Errorf("invalid tenant tail config %q", raw)
		}
		tails = append(tails, tail)
	}
	return tails, nil
}
