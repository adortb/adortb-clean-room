package privacy

import (
	"fmt"
	"math"
	"sync"
	"time"
)

const budgetTolerance = 1e-9

// BudgetKey 隐私预算的标识（room_id + 日期）
type BudgetKey struct {
	RoomID int64
	Date   string // "2006-01-02"
}

// BudgetEntry 单条预算记录
type BudgetEntry struct {
	DailyLimit float64
	Used       float64
	UpdatedAt  time.Time
}

// Remaining 剩余预算
func (e *BudgetEntry) Remaining() float64 {
	r := math.Round((e.DailyLimit-e.Used)*1e9) / 1e9
	if r < 0 {
		return 0
	}
	return r
}

// BudgetManager 线程安全的隐私预算管理器
// 生产环境应将 Used 持久化到数据库；此处提供内存实现供测试和参考
type BudgetManager struct {
	mu      sync.RWMutex
	entries map[BudgetKey]*BudgetEntry
}

// NewBudgetManager 创建预算管理器
func NewBudgetManager() *BudgetManager {
	return &BudgetManager{
		entries: make(map[BudgetKey]*BudgetEntry),
	}
}

// Init 初始化某 room 的日预算（幂等）
func (m *BudgetManager) Init(roomID int64, dailyEpsilon float64) {
	key := todayKey(roomID)
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.entries[key]; !ok {
		m.entries[key] = &BudgetEntry{DailyLimit: dailyEpsilon}
	}
}

// Check 检查是否有足够预算，不扣减
func (m *BudgetManager) Check(roomID int64, required float64) error {
	key := todayKey(roomID)
	m.mu.RLock()
	defer m.mu.RUnlock()
	entry, ok := m.entries[key]
	if !ok {
		return fmt.Errorf("budget not initialized for room %d", roomID)
	}
	if entry.Remaining()+budgetTolerance < required {
		return fmt.Errorf("insufficient privacy budget: remaining=%.4f required=%.4f", entry.Remaining(), required)
	}
	return nil
}

// Consume 扣减预算，原子操作，不足则返回 error
func (m *BudgetManager) Consume(roomID int64, epsilon float64) error {
	key := todayKey(roomID)
	m.mu.Lock()
	defer m.mu.Unlock()
	entry, ok := m.entries[key]
	if !ok {
		return fmt.Errorf("budget not initialized for room %d", roomID)
	}
	if entry.Remaining()+budgetTolerance < epsilon {
		return fmt.Errorf("insufficient privacy budget: remaining=%.4f requested=%.4f", entry.Remaining(), epsilon)
	}
	entry.Used += epsilon
	entry.UpdatedAt = time.Now()
	return nil
}

// Remaining 返回当日剩余预算
func (m *BudgetManager) Remaining(roomID int64) (float64, error) {
	key := todayKey(roomID)
	m.mu.RLock()
	defer m.mu.RUnlock()
	entry, ok := m.entries[key]
	if !ok {
		return 0, fmt.Errorf("budget not initialized for room %d", roomID)
	}
	return entry.Remaining(), nil
}

func todayKey(roomID int64) BudgetKey {
	return BudgetKey{
		RoomID: roomID,
		Date:   time.Now().UTC().Format("2006-01-02"),
	}
}
