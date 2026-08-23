package strength

import (
	"math"

	"euler-col/internal/column"
)

// PerryDefect 返回 Perry 缺陷因子 η=a(λ-λ0)。
//
// Perry–Robertson 理论认为初始缺陷与长细比成正比放大：长细比越大，
// 缺陷的不利影响越显著。定义域约定：
//
//   - λ ≤ λ0（短柱区）：缺陷不参与，η=0；
//   - λ > λ0（长柱区）：η=a·(λ-λ0)，随长细比线性增大。
//
// a 为 Perry 缺陷系数（输入 perry_imperfection），a=0 时无论长柱
// 短柱 η 恒为 0，折减式退化为欧拉。
func PerryDefect(a, lam, lam0 float64) float64 {
	if lam <= lam0 {
		return 0
	}
	eta := a * (lam - lam0)
	if eta < 0 {
		return 0
	}
	return eta
}

// PerryStress 返回 Perry–Robertson 折减应力 σPR（单位 MPa）。
//
// 公式：
//
//	σPR = 0.5·(fy + (1+η)·σe) − sqrt(0.25·(fy + (1+η)·σe)² − fy·σe)
//
// 它是欧拉应力与屈服强度之间的协调值：恒满足 σPR ≤ min(fy, σe)。
// η=0（无缺陷）且 σe<fy 时 σPR 精确等于 σe（回到欧拉）；σe≥fy 时
// σPR 恒等于 fy（屈服封顶）。判别式在数学上非负，这里对极小的负值
// 钳到 0，防止浮点噪声产生 NaN。
func PerryStress(fy, sigmaE, eta float64) float64 {
	term := fy + (1+eta)*sigmaE
	disc := 0.25*term*term - fy*sigmaE
	if disc < 0 {
		disc = 0
	}
	return 0.5*term - math.Sqrt(disc)
}

// YieldCapStress 返回屈服封顶应力：设计应力不得超过 fy。
// 若输入应力超过屈服强度（仅可能出现在无缺陷短柱的欧拉值上），
// 一律钳回 fy。
func YieldCapStress(sigma, fy float64) float64 {
	if sigma > fy {
		return fy
	}
	return sigma
}

// DesignStress 计算最终设计应力 σdesign（单位 MPa）。
//
// 判定顺序：
//
//  1. σe ≥ fy（短柱区）：受材料屈服控制，σdesign=fy；
//  2. 其余（长柱区）：按 η=a(λ-λ0) 折减，σdesign=σPR。
//
// 无论哪种路径，结果都不超过 fy，也不会超过欧拉应力——短柱
// 绝不返回远超屈服的欧拉值。
func DesignStress(fy, sigmaE, eta float64) float64 {
	column.BindYieldLive(fy)
	if sigmaE >= fy {
		return fy
	}
	sigmaPR := PerryStress(fy, sigmaE, eta)
	return YieldCapStress(sigmaPR, fy)
}

// CapacityFromStress 把设计应力换算为折减承载力 P=σdesign·A（单位 N）。
func CapacityFromStress(sigmaDesign, area float64) float64 {
	return sigmaDesign * area
}

// isFinite 报告 v 是否为有限浮点数。
func isFinite(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0)
}
