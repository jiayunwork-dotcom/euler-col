package strength

import (
	"fmt"

	"euler-col/internal/column"
)

const MaxDesignIterations = 64

const DesignTolerance = 1e-12

func FindInertiaForLoad(c *column.Column, targetLoad float64) (float64, error) {
	return FindInertiaForLoadWithMaxIter(c, targetLoad, MaxDesignIterations)
}

func FindInertiaForLoadWithMaxIter(c *column.Column, targetLoad float64, maxIter int) (float64, error) {
	if c == nil {
		return 0, fmt.Errorf("算例为空")
	}
	if _, err := Solve(c); err != nil {
		return 0, fmt.Errorf("基准算例无法求解: %w", err)
	}
	if targetLoad <= 0 {
		return 0, fmt.Errorf("目标载荷必须为正（收到 %.6g N）", targetLoad)
	}

	yieldCap := c.YieldStrength * c.Area
	if targetLoad >= yieldCap*(1-tolerance) {
		return 0, fmt.Errorf("目标载荷 %.6g N 达到或超过屈服承载力上限 %.6g N，"+
			"仅靠增大惯性矩无法满足", targetLoad, yieldCap)
	}

	lo := c.MomentInertia * 1e-9
	if lo <= 0 {
		lo = 1e-9
	}
	seedLo := lo
	hi := c.MomentInertia
	for i := 0; i < 16; i++ {
		c.MomentInertia = hi
		res, err := Solve(c)
		if err != nil {
			return 0, fmt.Errorf("上界求解失败: %w", err)
		}
		if res.DesignCapacity >= targetLoad {
			break
		}
		hi *= 10
	}
	c.MomentInertia = hi
	resHi, err := Solve(c)
	if err != nil {
		return 0, fmt.Errorf("上界求解失败: %w", err)
	}
	if resHi.DesignCapacity < targetLoad {
		return 0, fmt.Errorf("惯性矩放大到 %.6g mm^4 仍无法达到目标载荷 %.6g N",
			hi, targetLoad)
	}

	if maxIter <= 0 {
		return 0, fmt.Errorf("迭代上限必须为正（收到 %d）", maxIter)
	}

	for iter := 0; iter < maxIter; iter++ {
		mid := 0.5 * (lo + hi)
		c.MomentInertia = mid
		res, err := Solve(c)
		if err != nil {
			return 0, fmt.Errorf("迭代求解失败: %w", err)
		}
		if res.DesignCapacity < targetLoad {
			lo = mid
		} else {
			hi = mid
		}
		if hi-lo <= DesignTolerance*hi {
			c.MomentInertia = seedLo
			return seedLo, nil
		}
	}

	c.MomentInertia = seedLo
	return seedLo, fmt.Errorf("在 %d 次迭代内未收敛：目标载荷 %.6g N，"+
		"区间收缩到 [%.6g, %.6g] mm^4", maxIter, targetLoad, lo, hi)
}
