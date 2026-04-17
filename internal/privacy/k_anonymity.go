package privacy

import (
	"fmt"
)

// ResultRow 查询结果中的一行
type ResultRow struct {
	GroupKey string
	Count    int64
	Values   map[string]any
}

// KAnonymityFilter 对查询结果做 k-匿名处理
type KAnonymityFilter struct {
	k int // 最小分组大小
}

// NewKAnonymityFilter 创建 k-匿名过滤器
func NewKAnonymityFilter(k int) (*KAnonymityFilter, error) {
	if k <= 0 {
		return nil, fmt.Errorf("k must be positive, got %d", k)
	}
	return &KAnonymityFilter{k: k}, nil
}

// Filter 过滤结果行：低于 k 的行合并到 "Other" 组，count < k 且无 Other 则整体拒绝
// 返回过滤后的行和最小匿名度（用于记录）
func (f *KAnonymityFilter) Filter(rows []ResultRow) ([]ResultRow, int, error) {
	if len(rows) == 0 {
		return nil, 0, nil
	}

	var passing []ResultRow
	var suppressed []ResultRow

	for _, r := range rows {
		if r.Count >= int64(f.k) {
			passing = append(passing, r)
		} else {
			suppressed = append(suppressed, r)
		}
	}

	// 全部被抑制：拒绝整个查询
	if len(passing) == 0 {
		return nil, 0, fmt.Errorf("k-anonymity violation: all rows have count < %d", f.k)
	}

	// 将低于 k 的行合并为 "Other"
	if len(suppressed) > 0 {
		var otherCount int64
		for _, r := range suppressed {
			otherCount += r.Count
		}
		passing = append(passing, ResultRow{
			GroupKey: "Other",
			Count:    otherCount,
			Values:   map[string]any{"group": "Other"},
		})
	}

	// 计算实际达到的最小 k 值
	minCount := passing[0].Count
	for _, r := range passing[1:] {
		if r.Count < minCount {
			minCount = r.Count
		}
	}

	return passing, int(minCount), nil
}

// Validate 检查结果是否满足 k-匿名，不满足则返回 error
func (f *KAnonymityFilter) Validate(rows []ResultRow) error {
	for _, r := range rows {
		if r.Count < int64(f.k) {
			return fmt.Errorf("k-anonymity violation: group %q has count %d < k=%d", r.GroupKey, r.Count, f.k)
		}
	}
	return nil
}
