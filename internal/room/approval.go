package room

import (
	"fmt"
	"time"
)

// QueryStatus 查询模板状态
type QueryStatus string

const (
	QueryStatusPending  QueryStatus = "pending"
	QueryStatusApproved QueryStatus = "approved"
	QueryStatusRejected QueryStatus = "rejected"
)

// QueryTemplate 需要双方审批的查询模板
type QueryTemplate struct {
	ID          int64
	RoomID      int64
	Name        string
	SQLTemplate string
	Approvals   map[int64]bool // tenantID -> approved
	Status      QueryStatus
	CreatedBy   int64
	CreatedAt   time.Time
}

// NewQueryTemplate 创建待审批的查询模板
func NewQueryTemplate(roomID int64, name, sqlTemplate string, createdBy int64) *QueryTemplate {
	return &QueryTemplate{
		RoomID:      roomID,
		Name:        name,
		SQLTemplate: sqlTemplate,
		Approvals:   make(map[int64]bool),
		Status:      QueryStatusPending,
		CreatedBy:   createdBy,
		CreatedAt:   time.Now(),
	}
}

// Approve 某租户审批通过
func (q *QueryTemplate) Approve(tenantID int64) error {
	if q.Status == QueryStatusRejected {
		return fmt.Errorf("query %d has been rejected and cannot be approved", q.ID)
	}
	q.Approvals[tenantID] = true
	return nil
}

// Reject 某租户拒绝
func (q *QueryTemplate) Reject(tenantID int64) {
	q.Approvals[tenantID] = false
	q.Status = QueryStatusRejected
}

// CheckApproved 检查是否所有参与方（含 owner）都已审批通过
// requiredTenants: 需要审批的所有租户 ID 列表
func (q *QueryTemplate) CheckApproved(requiredTenants []int64) bool {
	if q.Status == QueryStatusRejected {
		return false
	}
	for _, tid := range requiredTenants {
		approved, ok := q.Approvals[tid]
		if !ok || !approved {
			return false
		}
	}
	if len(requiredTenants) > 0 {
		q.Status = QueryStatusApproved
	}
	return true
}

// PendingApprovals 返回尚未审批的租户列表
func (q *QueryTemplate) PendingApprovals(requiredTenants []int64) []int64 {
	var pending []int64
	for _, tid := range requiredTenants {
		if approved, ok := q.Approvals[tid]; !ok || !approved {
			pending = append(pending, tid)
		}
	}
	return pending
}
