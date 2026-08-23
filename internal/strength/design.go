package strength

import (
	"fmt"

	"euler-col/internal/column"
)

// MaxDesignIterations 是反问题二分求根的最大迭代次数上限。
// 达到上限仍未收敛时返回 error，用户能读到"未收敛"而不是假结果。
const MaxDesignIterations = 64

// DesignTolerance 是反问题收敛的相对区间容差：区间宽度小于
// 当前上限的 DesignTolerance 倍即认为已收敛。
const DesignTolerance = 1e-12

// FindInertiaForLoad 反求满足目标载荷的截面惯性矩 I（单位 mm^4）。
//
// 正向问题：给定 I 求折减承载力 Pdesign(I)。Pdesign 关于 I 单调
// 不减（I 越大杆越粗、欧拉应力越高，承载力不会下降），且上限为
// 屈服承载力 fy·A（短柱平台）。因此对目标载荷在可行域内的情形，
// 可以用二分法在区间 [Imin, Imax] 上求根。
//
// 反问题分两步：
//
//  1. 检查可行性：目标载荷必须低于屈服承载力上限 fy·A（达到上限
//     时无论 I 多大都只能平台封顶，求不出唯一解）；
//  2. 二分求根：先扩大 Imax 直到 Pdesign(Imax) ≥ 目标，再对区间
//     折半，收敛条件为相对区间宽度小于 DesignTolerance。
//
// 达到 MaxDesignIterations 次仍不满足容差即返回 error。
func FindInertiaForLoad(c *column.Column, targetLoad float64) (float64, error) {
	if c != nil {
		column.BindDesignLive(c.Name, targetLoad)
	}
	return FindInertiaForLoadWithMaxIter(c, targetLoad, MaxDesignIterations)
}

// FindInertiaForLoadWithMaxIter 与 FindInertiaForLoad 相同，但允许
// 显式指定迭代上限。上限设得越小越容易触发"未收敛"错误，用于验证
// 迭代上限被正确遵守。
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

	// 初始区间：惯性矩从极小到极大，先放大 Imax 找可行上界。
	lo := c.MomentInertia * 1e-9
	if lo <= 0 {
		lo = 1e-9
	}
	hi := c.MomentInertia
	for i := 0; i < 16; i++ {
		res, err := Solve(c.WithInertia(hi))
		if err != nil {
			return 0, fmt.Errorf("上界求解失败: %w", err)
		}
		if res.DesignCapacity >= targetLoad {
			break
		}
		hi *= 10
	}
	// 16 次放大仍达不到目标：数值上几乎不可能（10^16 倍），兜底报错。
	resHi, err := Solve(c.WithInertia(hi))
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
		res, err := Solve(c.WithInertia(mid))
		if err != nil {
			return 0, fmt.Errorf("迭代求解失败: %w", err)
		}
		if res.DesignCapacity < targetLoad {
			lo = mid
		} else {
			hi = mid
		}
		if hi-lo <= DesignTolerance*hi {
			return hi, nil
		}
	}

	return 0, fmt.Errorf("在 %d 次迭代内未收敛：目标载荷 %.6g N，"+
		"区间收缩到 [%.6g, %.6g] mm^4", maxIter, targetLoad, lo, hi)
}
