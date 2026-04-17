package room

import (
	"fmt"
	"time"
)

// Status Clean Room 状态
type Status string

const (
	StatusActive   Status = "active"
	StatusArchived Status = "archived"
)

// CleanRoom 代表一个数据洁净室实体
type CleanRoom struct {
	ID                  int64
	Name                string
	OwnerTenantID       int64
	ParticipantTenants  []int64
	PrivacyEpsilonDaily float64
	MinKAnonymity       int
	Status              Status
	CreatedAt           time.Time
}

// NewCleanRoom 构造并校验 CleanRoom
func NewCleanRoom(name string, ownerTenantID int64, participants []int64, epsilonDaily float64, minK int) (*CleanRoom, error) {
	if name == "" {
		return nil, fmt.Errorf("clean room name cannot be empty")
	}
	if ownerTenantID <= 0 {
		return nil, fmt.Errorf("owner_tenant_id must be positive")
	}
	if len(participants) == 0 {
		return nil, fmt.Errorf("at least one participant tenant required")
	}
	if epsilonDaily <= 0 {
		return nil, fmt.Errorf("privacy_epsilon_daily must be positive")
	}
	if minK <= 0 {
		return nil, fmt.Errorf("min_k_anonymity must be positive")
	}
	// 确保 owner 不在 participants 中（逻辑隔离）
	for _, p := range participants {
		if p == ownerTenantID {
			return nil, fmt.Errorf("owner tenant %d cannot also be a participant", ownerTenantID)
		}
	}
	return &CleanRoom{
		Name:                name,
		OwnerTenantID:       ownerTenantID,
		ParticipantTenants:  participants,
		PrivacyEpsilonDaily: epsilonDaily,
		MinKAnonymity:       minK,
		Status:              StatusActive,
		CreatedAt:           time.Now(),
	}, nil
}

// HasTenant 检查 tenantID 是否为 owner 或 participant
func (r *CleanRoom) HasTenant(tenantID int64) bool {
	if r.OwnerTenantID == tenantID {
		return true
	}
	for _, p := range r.ParticipantTenants {
		if p == tenantID {
			return true
		}
	}
	return false
}

// AllTenants 返回所有租户（owner + participants）
func (r *CleanRoom) AllTenants() []int64 {
	result := make([]int64, 0, 1+len(r.ParticipantTenants))
	result = append(result, r.OwnerTenantID)
	result = append(result, r.ParticipantTenants...)
	return result
}
