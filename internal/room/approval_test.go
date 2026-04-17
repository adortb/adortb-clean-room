package room_test

import (
	"testing"

	"github.com/adortb/adortb-clean-room/internal/room"
)

func TestApprovalWorkflow_FullApproval(t *testing.T) {
	qt := room.NewQueryTemplate(1, "test query", "SELECT COUNT(id) FROM ds GROUP BY cat", 100)
	qt.ID = 1

	tenants := []int64{100, 200, 300}

	// 所有租户逐一审批
	for _, tid := range tenants {
		if err := qt.Approve(tid); err != nil {
			t.Fatalf("approve tenant %d: %v", tid, err)
		}
	}

	if !qt.CheckApproved(tenants) {
		t.Error("expected query to be approved after all tenants approved")
	}
	if qt.Status != room.QueryStatusApproved {
		t.Errorf("status = %s, want approved", qt.Status)
	}
}

func TestApprovalWorkflow_PartialApproval(t *testing.T) {
	qt := room.NewQueryTemplate(1, "partial", "SELECT COUNT(id) FROM ds GROUP BY cat", 100)
	qt.ID = 2

	tenants := []int64{100, 200, 300}
	_ = qt.Approve(100)
	_ = qt.Approve(200)
	// tenant 300 未审批

	if qt.CheckApproved(tenants) {
		t.Error("expected query NOT approved when one tenant pending")
	}

	pending := qt.PendingApprovals(tenants)
	if len(pending) != 1 || pending[0] != 300 {
		t.Errorf("pending = %v, want [300]", pending)
	}
}

func TestApprovalWorkflow_Rejection(t *testing.T) {
	qt := room.NewQueryTemplate(1, "reject test", "SELECT COUNT(id) FROM ds GROUP BY cat", 100)
	qt.ID = 3

	_ = qt.Approve(100)
	qt.Reject(200)

	if qt.Status != room.QueryStatusRejected {
		t.Errorf("expected rejected status, got %s", qt.Status)
	}

	// 拒绝后不能再审批
	if err := qt.Approve(300); err == nil {
		t.Error("expected error when approving a rejected query")
	}
}

func TestCleanRoom_HasTenant(t *testing.T) {
	cr, err := room.NewCleanRoom("test", 1, []int64{2, 3}, 1.0, 50)
	if err != nil {
		t.Fatal(err)
	}
	cr.ID = 1

	if !cr.HasTenant(1) {
		t.Error("owner should be in room")
	}
	if !cr.HasTenant(2) {
		t.Error("participant 2 should be in room")
	}
	if cr.HasTenant(99) {
		t.Error("tenant 99 should not be in room")
	}
}

func TestNewCleanRoom_Validation(t *testing.T) {
	cases := []struct {
		name         string
		roomName     string
		ownerID      int64
		participants []int64
		epsilon      float64
		k            int
		expectErr    bool
	}{
		{"valid", "room1", 1, []int64{2}, 1.0, 50, false},
		{"empty name", "", 1, []int64{2}, 1.0, 50, true},
		{"no participants", "r", 1, []int64{}, 1.0, 50, true},
		{"owner in participants", "r", 1, []int64{1}, 1.0, 50, true},
		{"negative epsilon", "r", 1, []int64{2}, -1.0, 50, true},
		{"zero k", "r", 1, []int64{2}, 1.0, 0, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := room.NewCleanRoom(tc.roomName, tc.ownerID, tc.participants, tc.epsilon, tc.k)
			if tc.expectErr && err == nil {
				t.Error("expected error, got nil")
			}
			if !tc.expectErr && err != nil {
				t.Errorf("unexpected error: %v", err)
			}
		})
	}
}
