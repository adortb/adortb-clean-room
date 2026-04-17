package privacy_test

import (
	"testing"

	"github.com/adortb/adortb-clean-room/internal/privacy"
)

func TestKAnonymityFilter_AllPass(t *testing.T) {
	f, err := privacy.NewKAnonymityFilter(10)
	if err != nil {
		t.Fatal(err)
	}
	rows := []privacy.ResultRow{
		{GroupKey: "A", Count: 100},
		{GroupKey: "B", Count: 50},
	}
	result, minK, err := f.Filter(rows)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(result) != 2 {
		t.Errorf("expected 2 rows, got %d", len(result))
	}
	if minK < 10 {
		t.Errorf("expected minK >= 10, got %d", minK)
	}
}

func TestKAnonymityFilter_SuppressSmallGroups(t *testing.T) {
	f, _ := privacy.NewKAnonymityFilter(50)
	rows := []privacy.ResultRow{
		{GroupKey: "A", Count: 100},
		{GroupKey: "B", Count: 5}, // 低于 k，应合并到 Other
	}
	result, _, err := f.Filter(rows)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// 应有 A 和 Other
	found := false
	for _, r := range result {
		if r.GroupKey == "Other" {
			found = true
			if r.Count != 5 {
				t.Errorf("Other group count = %d, want 5", r.Count)
			}
		}
	}
	if !found {
		t.Error("expected Other group, not found")
	}
}

func TestKAnonymityFilter_AllSuppressed_ReturnsError(t *testing.T) {
	f, _ := privacy.NewKAnonymityFilter(100)
	rows := []privacy.ResultRow{
		{GroupKey: "A", Count: 5},
		{GroupKey: "B", Count: 3},
	}
	_, _, err := f.Filter(rows)
	if err == nil {
		t.Error("expected error when all rows below k, got nil")
	}
	if !privacy.IsKAnonymityError(err) {
		t.Errorf("expected k-anonymity error, got: %v", err)
	}
}

func TestNewKAnonymityFilter_InvalidK(t *testing.T) {
	_, err := privacy.NewKAnonymityFilter(0)
	if err == nil {
		t.Error("expected error for k=0")
	}
}
