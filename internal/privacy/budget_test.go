package privacy_test

import (
	"testing"

	"github.com/adortb/adortb-clean-room/internal/privacy"
)

func TestBudgetManager_ConsumeAndRemaining(t *testing.T) {
	m := privacy.NewBudgetManager()
	m.Init(1, 1.0)

	// 初始剩余应为 1.0
	rem, err := m.Remaining(1)
	if err != nil {
		t.Fatal(err)
	}
	if rem != 1.0 {
		t.Errorf("initial remaining = %.2f, want 1.0", rem)
	}

	// 消耗 0.3
	if err := m.Consume(1, 0.3); err != nil {
		t.Fatal(err)
	}
	rem, _ = m.Remaining(1)
	if rem < 0.69 || rem > 0.71 {
		t.Errorf("remaining after consume = %.2f, want ~0.70", rem)
	}
}

func TestBudgetManager_InsufficientBudget(t *testing.T) {
	m := privacy.NewBudgetManager()
	m.Init(2, 0.5)

	err := m.Consume(2, 0.8)
	if err == nil {
		t.Error("expected error for insufficient budget")
	}
}

func TestBudgetManager_UninitializedRoom(t *testing.T) {
	m := privacy.NewBudgetManager()
	if err := m.Check(999, 0.1); err == nil {
		t.Error("expected error for uninitialized room")
	}
}

func TestBudgetManager_MultipleDepletes(t *testing.T) {
	m := privacy.NewBudgetManager()
	m.Init(3, 1.0)

	// 消耗 5 次，每次 0.2，应全部成功
	for range 5 {
		if err := m.Consume(3, 0.2); err != nil {
			t.Fatalf("unexpected consume error: %v", err)
		}
	}
	rem, _ := m.Remaining(3)
	if rem > 0.001 {
		t.Errorf("budget should be exhausted, remaining = %.4f", rem)
	}

	// 第 6 次应失败
	if err := m.Consume(3, 0.1); err == nil {
		t.Error("expected budget exhausted error")
	}
}
