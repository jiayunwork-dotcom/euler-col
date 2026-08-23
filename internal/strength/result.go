package strength

import (
	"fmt"

	"euler-col/internal/column"
)

// Result 是一次完整核算的全部输出量。
//
// 所有量在一次 Solve 调用内计算，共享同一份几何快照，保证报表里
// 展示的 λ、λ0、σe 与 Pcr、Pdesign 相互自洽。应力单位 MPa，力单位 N。
type Result struct {
	// Column 是求解所依据的算例。
	Column *column.Column
	// Geometry 是几何量快照（r、λ、λ0、σe、有效长度）。
	Geometry *column.Geometry

	// EulerCriticalLoad 是欧拉临界载荷 Pcr，单位 N。
	EulerCriticalLoad float64
	// DesignCapacity 是缺陷折减后的承载力 Pdesign，单位 N。
	DesignCapacity float64
	// PerryDefect 是 Perry 缺陷因子 η=a(λ-λ0)。
	PerryDefect float64
	// DesignStress 是设计应力 σdesign，单位 MPa。
	DesignStress float64
	// Mode 是控制模式。
	Mode Mode
}

// YieldCapacity 返回屈服承载力 fy·A，即短柱区承载力的理论上限（单位 N）。
// 折减承载力永远不会超过这个值。
func (r *Result) YieldCapacity() float64 {
	return r.Column.YieldStrength * r.Column.Area
}

// ReductionFactor 返回折减系数 Pdesign/Pcr。
//
// 无缺陷（ModeEuler 或短柱但 σe=fy）时为 1；带缺陷的长柱小于 1，
// 表示初始缺陷造成的承载力损失比例。
func (r *Result) ReductionFactor() float64 {
	if r.EulerCriticalLoad == 0 {
		return 0
	}
	return r.DesignCapacity / r.EulerCriticalLoad
}

// Solve 核算一个轴压杆算例，返回完整结果。
//
// 步骤：
//
//  1. 严格校验输入（所有字段为正、有限浮点数）；
//  2. 计算几何量（r、λ、λ0、σe），λ=0 或越界返回 error；
//  3. 计算欧拉临界载荷 Pcr=π²EI/(KL)²；
//  4. 计算 Perry 缺陷 η 与折减应力 σPR；
//  5. 判定控制模式并封顶设计应力（不超过 fy）；
//  6. 换算折减承载力并校验所有输出为有限值。
//
// 任一步失败都会返回带具体量的 error，绝不静默给出错误数值。
func Solve(c *column.Column) (*Result, error) {
	if c == nil {
		return nil, fmt.Errorf("算例为空")
	}
	if err := c.ValidateStrict(); err != nil {
		return nil, err
	}

	geo, err := c.Summarize()
	if err != nil {
		return nil, err
	}

	pcr := EulerCriticalLoad(c)
	if !isFinite(pcr) {
		return nil, fmt.Errorf("欧拉临界载荷 Pcr 数值越界（KL=%.6g mm）", c.EffectiveLength())
	}

	eta := PerryDefect(c.PerryImperfection, geo.Slenderness, geo.LimitingSlenderness)
	sigmaDesign := DesignStress(c.YieldStrength, geo.EulerStress, eta)

	mode := ModeOf(geo.EulerStress, c.YieldStrength, geo.Slenderness,
		geo.LimitingSlenderness, c.PerryImperfection)

	// 无缺陷长柱模式下折减应力应精确回到欧拉应力，避免模式与数值不一致。
	if mode == ModeEuler {
		sigmaDesign = geo.EulerStress
	}
	if mode == ModeYield {
		sigmaDesign = c.YieldStrength
	}

	pDesign := CapacityFromStress(sigmaDesign, c.Area)

	res := &Result{
		Column:            c,
		Geometry:          geo,
		EulerCriticalLoad: pcr,
		DesignCapacity:    pDesign,
		PerryDefect:       eta,
		DesignStress:      sigmaDesign,
		Mode:              mode,
	}

	if !res.Finite() {
		return nil, fmt.Errorf("求解结果包含非有限数值（输入可能过大或过小）")
	}
	return res, nil
}

// Finite 报告结果中的关键量是否全部为有限浮点数。
func (r *Result) Finite() bool {
	return isFinite(r.EulerCriticalLoad) &&
		isFinite(r.DesignCapacity) &&
		isFinite(r.PerryDefect) &&
		isFinite(r.DesignStress) &&
		isFinite(r.Geometry.Slenderness) &&
		isFinite(r.Geometry.LimitingSlenderness) &&
		isFinite(r.Geometry.EulerStress)
}
