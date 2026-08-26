package strength

import (
	"fmt"
	"math"

	"euler-col/internal/column"
)

func EulerModeLoad(c *column.Column, n int) (float64, error) {
	if c == nil {
		return 0, fmt.Errorf("算例为空")
	}
	if n < 1 {
		return 0, fmt.Errorf("屈曲模态阶次必须 ≥ 1（收到 %d）", n)
	}
	p1 := EulerCriticalLoad(c)
	if !isFinite(p1) || p1 <= 0 {
		return 0, fmt.Errorf("一阶欧拉载荷无效（Pcr=%.6g）", p1)
	}
	pn := p1 * float64(n*n)
	if !isFinite(pn) {
		return 0, fmt.Errorf("第 %d 阶欧拉载荷数值越界", n)
	}
	return pn, nil
}

func EulerModeStress(c *column.Column, n int) (float64, error) {
	pn, err := EulerModeLoad(c, n)
	if err != nil {
		return 0, err
	}
	if c.Area <= 0 {
		return 0, fmt.Errorf("截面积必须为正")
	}
	return pn / c.Area, nil
}

func ModeLoadRatio(n, m int) (float64, error) {
	if n < 1 || m < 1 {
		return 0, fmt.Errorf("模态阶次必须 ≥ 1（n=%d m=%d）", n, m)
	}
	return float64(n*n) / float64(m*m), nil
}

func FirstNModes(c *column.Column, n int) ([]float64, error) {
	if n < 1 {
		return nil, fmt.Errorf("模态个数必须 ≥ 1（收到 %d）", n)
	}
	out := make([]float64, n)
	for i := 1; i <= n; i++ {
		p, err := EulerModeLoad(c, i)
		if err != nil {
			return nil, err
		}
		out[i-1] = p
	}
	return out, nil
}

func HarmonicSquaresHold(c *column.Column, maxN int) error {
	if maxN < 2 {
		return fmt.Errorf("至少需要 2 阶才能核对 n² 比例")
	}
	modes, err := FirstNModes(c, maxN)
	if err != nil {
		return err
	}
	p1 := modes[0]
	for i := 1; i < len(modes); i++ {
		n := i + 1
		want := p1 * float64(n*n)
		rel := relativeErr(modes[i], want)
		if rel > tolerance {
			return fmt.Errorf("P_%d / P_1 = %.6g，期望 %d（相对误差 %.3g）", n, modes[i]/p1, n*n, rel)
		}
	}
	return nil
}

func ModeSpacingIncreasing(modes []float64) bool {
	if len(modes) < 2 {
		return true
	}
	for i := 1; i < len(modes); i++ {
		if modes[i] <= modes[i-1]*(1-tolerance) {
			return false
		}
	}
	return true
}

func FundamentalMatchesSolve(c *column.Column) error {
	res, err := Solve(c)
	if err != nil {
		return err
	}
	p1, err := EulerModeLoad(c, 1)
	if err != nil {
		return err
	}
	if relativeErr(p1, res.EulerCriticalLoad) > tolerance {
		return fmt.Errorf("一阶模态 %.6g 与 Solve.Pcr %.6g 不一致", p1, res.EulerCriticalLoad)
	}
	return nil
}

func NextModeGap(c *column.Column, n int) (float64, error) {
	pn, err := EulerModeLoad(c, n)
	if err != nil {
		return 0, err
	}
	pn1, err := EulerModeLoad(c, n+1)
	if err != nil {
		return 0, err
	}
	return pn1 - pn, nil
}

func HalfWaveLength(c *column.Column, n int) (float64, error) {
	if n < 1 {
		return 0, fmt.Errorf("屈曲模态阶次必须 ≥ 1（收到 %d）", n)
	}
	kl := c.EffectiveLength()
	if kl <= 0 || !isFinite(kl) {
		return 0, fmt.Errorf("有效长度无效（KL=%.6g）", kl)
	}
	return kl / float64(n), nil
}

func PiSquared() float64 {
	return math.Pi * math.Pi
}
