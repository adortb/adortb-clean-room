package privacy_test

import (
	"math"
	"testing"

	"github.com/adortb/adortb-clean-room/internal/privacy"
)

func TestAddLaplaceNoise_Distribution(t *testing.T) {
	// 统计检验：N 次加噪声后，均值应接近原始值（大数定律）
	const (
		trueValue   = 1000.0
		sensitivity = 1.0
		epsilon     = 1.0
		n           = 10000
		tolerance   = 30.0 // 3-sigma 级别
	)

	sum := 0.0
	for range n {
		noisy := privacy.AddLaplaceNoise(trueValue, sensitivity, epsilon)
		sum += noisy
	}
	mean := sum / n
	diff := math.Abs(mean - trueValue)
	if diff > tolerance {
		t.Errorf("Laplace noise mean too far from true value: got %.2f, expected within %.2f of %.2f", mean, tolerance, trueValue)
	}
}

func TestNoisyCount_NonNegative(t *testing.T) {
	for range 1000 {
		result := privacy.NoisyCount(0, 1.0)
		if result < 0 {
			t.Errorf("NoisyCount returned negative value: %d", result)
		}
	}
}

func TestAddLaplaceNoise_InvalidParams(t *testing.T) {
	defer func() {
		if r := recover(); r == nil {
			t.Error("expected panic for epsilon=0")
		}
	}()
	privacy.AddLaplaceNoise(100, 1.0, 0)
}
