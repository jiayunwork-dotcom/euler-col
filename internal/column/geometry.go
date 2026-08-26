package column

import (
	"fmt"
	"math"
)

type Geometry struct {
	EffectiveLength     float64
	RadiusOfGyration    float64
	Slenderness         float64
	LimitingSlenderness float64
	EulerStress         float64
}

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

	return &Geometry{
		EffectiveLength:     c.EffectiveLength(),
		RadiusOfGyration:    r,
		Slenderness:         lam,
		LimitingSlenderness: lam0,
		EulerStress:         sigmaE,
	}, nil
}

func (g *Geometry) Ratio() float64 {
	if g.LimitingSlenderness == 0 {
		return 0
	}
	return g.Slenderness / g.LimitingSlenderness
}

func (g *Geometry) InShortColumnRegion() bool {
	return g.Slenderness <= g.LimitingSlenderness
}

func (g *Geometry) IsLongColumn() bool {
	return g.Slenderness > g.LimitingSlenderness
}
