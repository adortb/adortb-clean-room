package executor

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/adortb/adortb-clean-room/internal/privacy"
	"github.com/adortb/adortb-clean-room/internal/query"
	"github.com/adortb/adortb-clean-room/internal/room"
)

// RunRequest 查询执行请求
type RunRequest struct {
	QueryTemplate *room.QueryTemplate
	CleanRoom     *room.CleanRoom
	Params        []query.TemplateParam
	InitiatedBy   int64
}

// RunResult 查询执行结果
type RunResult struct {
	RunID             int64
	Rows              []privacy.ResultRow
	EpsilonUsed       float64
	KAnonymityAchieved int
	StartedAt         time.Time
	FinishedAt        time.Time
}

// ToJSON 将结果序列化为 JSON
func (r *RunResult) ToJSON() ([]byte, error) {
	type rowOut struct {
		GroupKey string         `json:"group_key"`
		Count    int64          `json:"count"`
		Values   map[string]any `json:"values,omitempty"`
	}
	rows := make([]rowOut, len(r.Rows))
	for i, row := range r.Rows {
		rows[i] = rowOut{
			GroupKey: row.GroupKey,
			Count:    row.Count,
			Values:   row.Values,
		}
	}
	return json.Marshal(map[string]any{
		"rows":                rows,
		"epsilon_used":        r.EpsilonUsed,
		"k_anonymity_achieved": r.KAnonymityAchieved,
		"started_at":          r.StartedAt,
		"finished_at":         r.FinishedAt,
	})
}

// DBExecutor 实际执行 SQL 的接口（由具体数据库实现注入）
type DBExecutor interface {
	// ExecQuery 在受限 schema 下执行 SQL，返回聚合结果行
	ExecQuery(ctx context.Context, sql string) ([]privacy.ResultRow, error)
}

// Runner 负责在隐私保护约束下执行查询
type Runner struct {
	sandbox  *query.Sandbox
	budget   *privacy.BudgetManager
	db       DBExecutor
}

// NewRunner 创建 Runner
func NewRunner(sandbox *query.Sandbox, budget *privacy.BudgetManager, db DBExecutor) *Runner {
	return &Runner{
		sandbox: sandbox,
		budget:  budget,
		db:      db,
	}
}

// Run 执行一次查询：预算检查 → SQL 准备 → 执行 → DP 噪声 → k-匿名过滤
func (r *Runner) Run(ctx context.Context, req *RunRequest) (*RunResult, error) {
	cr := req.CleanRoom
	qt := req.QueryTemplate

	// 校验查询模板已审批
	if qt.Status != room.QueryStatusApproved {
		return nil, fmt.Errorf("query %d is not approved (status: %s)", qt.ID, qt.Status)
	}

	// 确认发起人有权限
	if !cr.HasTenant(req.InitiatedBy) {
		return nil, fmt.Errorf("tenant %d is not a member of clean room %d", req.InitiatedBy, cr.ID)
	}

	// 评估此次查询消耗的 epsilon（简单按 0.1 固定；生产中按复杂度计算）
	epsilonRequired := estimateEpsilon(qt.SQLTemplate)

	// 检查预算
	if err := r.budget.Check(cr.ID, epsilonRequired); err != nil {
		return nil, fmt.Errorf("privacy budget check failed: %w", err)
	}

	// 准备 SQL
	preparedSQL, err := r.sandbox.Prepare(ctx, qt.SQLTemplate, req.Params)
	if err != nil {
		return nil, fmt.Errorf("prepare sql: %w", err)
	}

	startedAt := time.Now()

	// 执行查询
	rawRows, err := r.db.ExecQuery(ctx, preparedSQL)
	if err != nil {
		return nil, fmt.Errorf("exec query: %w", err)
	}

	// k-匿名过滤
	kFilter, err := privacy.NewKAnonymityFilter(cr.MinKAnonymity)
	if err != nil {
		return nil, err
	}
	filteredRows, minK, err := kFilter.Filter(rawRows)
	if err != nil {
		return nil, fmt.Errorf("k-anonymity: %w", err)
	}

	// 添加 Differential Privacy 噪声
	noisyRows := applyDPNoise(filteredRows, epsilonRequired)

	// 扣减预算
	if err := r.budget.Consume(cr.ID, epsilonRequired); err != nil {
		return nil, fmt.Errorf("consume budget: %w", err)
	}

	return &RunResult{
		Rows:               noisyRows,
		EpsilonUsed:        epsilonRequired,
		KAnonymityAchieved: minK,
		StartedAt:          startedAt,
		FinishedAt:         time.Now(),
	}, nil
}

// applyDPNoise 对每行的 Count 添加 Laplace 噪声
func applyDPNoise(rows []privacy.ResultRow, epsilon float64) []privacy.ResultRow {
	result := make([]privacy.ResultRow, len(rows))
	for i, r := range rows {
		result[i] = privacy.ResultRow{
			GroupKey: r.GroupKey,
			Count:    privacy.NoisyCount(r.Count, epsilon),
			Values:   r.Values,
		}
	}
	return result
}

// estimateEpsilon 根据 SQL 复杂度估算 epsilon 消耗
// 简单实现：默认 0.1，JOIN 额外 +0.1
func estimateEpsilon(sql string) float64 {
	base := 0.1
	// 每个 JOIN 增加消耗
	joinCount := countOccurrences(sql, "JOIN")
	return base + float64(joinCount)*0.1
}

func countOccurrences(s, substr string) int {
	count := 0
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			count++
		}
	}
	return count
}
