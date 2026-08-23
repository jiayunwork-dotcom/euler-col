package strength

import "euler-col/internal/column"

// 单位换算助手。
//
// 输入输出统一采用 mm/N/MPa 体系，但报表里力经常按 kN 展示。
// 这些函数只做十进制换算，不参与任何物理计算，避免单位混用。
// 换算因子集中定义在 column.NewtonsPerKilonewton，这里是薄包装。

// Kilonewtons 把牛顿换算为千牛顿。
func Kilonewtons(newtons float64) float64 {
	return newtons / column.NewtonsPerKilonewton
}

// Newtons 把千牛顿换算为牛顿。
func Newtons(kilonewtons float64) float64 {
	return kilonewtons * column.NewtonsPerKilonewton
}

// Millimetres 把米换算为毫米。
func Millimetres(metres float64) float64 {
	return metres * column.MillimetresPerMetre
}

// RatioPercent 把无量纲比例换算为百分比（用于展示折减系数）。
func RatioPercent(ratio float64) float64 {
	return ratio * 100
}

// StressFromForce 把力与面积换算为应力 σ=P/A（单位 MPa）。
// 输入 P 单位 N、A 单位 mm²，输出单位 N/mm²=MPa。
func StressFromForce(force, area float64) float64 {
	if area == 0 {
		return 0
	}
	return force / area
}
