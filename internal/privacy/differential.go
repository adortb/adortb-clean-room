package privacy

import (
	"math"
	"math/rand/v2"
)

// AddLaplaceNoise 对数值结果添加 Laplace 噪声（Differential Privacy）
// sensitivity: 查询全局敏感度（通常 COUNT=1, SUM=max_value）
// epsilon: 隐私预算，越小噪声越大、保护越强
func AddLaplaceNoise(value, sensitivity, epsilon float64) float64 {
	if epsilon <= 0 {
		panic("epsilon must be positive")
	}
	if sensitivity <= 0 {
		panic("sensitivity must be positive")
	}
	scale := sensitivity / epsilon
	return value + sampleLaplace(scale)
}

// sampleLaplace 从 Laplace(0, scale) 采样
func sampleLaplace(scale float64) float64 {
	u := rand.Float64() - 0.5
	sign := 1.0
	if u < 0 {
		sign = -1.0
	}
	return -scale * sign * math.Log(1-2*math.Abs(u))
}

// NoisyCount 对 COUNT 结果加噪声，结果取整且 >= 0
func NoisyCount(count int64, epsilon float64) int64 {
	noisy := AddLaplaceNoise(float64(count), 1.0, epsilon)
	if noisy < 0 {
		return 0
	}
	return int64(math.Round(noisy))
}

// NoisySum 对 SUM 结果加噪声
func NoisySum(sum, sensitivity, epsilon float64) float64 {
	return AddLaplaceNoise(sum, sensitivity, epsilon)
}

// NoisyAvg 对 AVG 结果加噪声
func NoisyAvg(avg, sensitivity, epsilon float64) float64 {
	return AddLaplaceNoise(avg, sensitivity, epsilon)
}
