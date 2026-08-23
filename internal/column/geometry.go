package column

import (
	"fmt"
	"math"
)

// Geometry 是一次解析后的几何量快照。
//
// 与直接调用方法不同，Geometry 把同一时刻的一组量放在一起返回，
// 保证报表展示用的 r、λ、λ0 等来自同一次输入，不存在重复计算偏差。
type Geometry struct {
	// EffectiveLength 是有效长度 K·L，单位 mm。
	EffectiveLength float64
	// RadiusOfGyration 是回转半径 r=sqrt(I/A)，单位 mm。
	RadiusOfGyration float64
	// Slenderness 是长细比 λ=K·L/r，无量纲。
	Slenderness float64
	// LimitingSlenderness 是极限长细比 λ0=π·sqrt(E/fy)，无量纲。
	LimitingSlenderness float64
	// EulerStress 是欧拉临界应力 σe=π²E/λ²，单位 MPa。
	EulerStress float64
}

// Summarize 计算并返回柱的几何量快照。
//
// 计算顺序固定：先求 r，再求 λ，最后求 λ0 与 σe。任何一步出现非有限
// 数值都会返回 error，错误文案里带出具体量名，用户能据此修正输入。
func (c *Column) Summarize() (*Geometry, error) {
	r := c.RadiusOfGyration()
	if r <= 0 || math.IsInf(r, 0) || math.IsNaN(r) {
		return nil, fmt.Errorf("回转半径 r=sqrt(I/A) 无效（I=%.6g, A=%.6g）", c.MomentInertia, c.Area)
	}

	lam := c.EffectiveLength() / r
	if lam == 0 {
		return nil, fmt.Errorf("长细比 λ 必须 > 0（K·L=%.6g, r=%.6g）", c.EffectiveLength(), r)
	}
	if math.IsNaN(lam) || math.IsInf(lam, 0) {
		return nil, fmt.Errorf("长细比 λ 数值越界（K·L=%.6g, r=%.6g）", c.EffectiveLength(), r)
	}

	lam0 := c.LimitingSlenderness()
	if math.IsNaN(lam0) || math.IsInf(lam0, 0) || lam0 <= 0 {
		return nil, fmt.Errorf("极限长细比 λ0 无效（E=%.6g, fy=%.6g）", c.ElasticModulus, c.YieldStrength)
	}

	sigmaE := c.EulerStress(lam)
	if math.IsNaN(sigmaE) || math.IsInf(sigmaE, 0) {
		return nil, fmt.Errorf("欧拉临界应力 σe 数值越界（λ=%.6g）", lam)
	}

	g := Geometry{
		EffectiveLength:     c.EffectiveLength(),
		RadiusOfGyration:    r,
		Slenderness:         lam,
		LimitingSlenderness: lam0,
		EulerStress:         sigmaE,
	}
	out := takeGeoScratch(g)
	return &out, nil
}

// Ratio 返回长细比相对极限长细比的比值 λ/λ0。
//
// 比值 < 1 表示短柱区（屈服控制），≥ 1 表示长柱区（弹性屈曲/缺陷折减）。
// 该比值本身是展示用的无量纲量，也用于模式判定的辅助说明。
func (g *Geometry) Ratio() float64 {
	if g.LimitingSlenderness == 0 {
		return 0
	}
	return g.Slenderness / g.LimitingSlenderness
}

// InShortColumnRegion 报告当前几何是否落在短柱区（λ ≤ λ0）。
// 短柱区欧拉应力不低于屈服强度，承载能力由材料屈服封顶。
func (g *Geometry) InShortColumnRegion() bool {
	return g.Slenderness <= g.LimitingSlenderness
}

// IsLongColumn 报告是否落在长柱区（λ > λ0）。长柱区才应用
// Perry 缺陷折减项 η=a(λ-λ0)。
func (g *Geometry) IsLongColumn() bool {
	return g.Slenderness > g.LimitingSlenderness
}
