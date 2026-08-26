package strength

import (
	"fmt"
	"math"

	"euler-col/internal/column"
)

func ReducedSlenderness(lam, lam0 float64) (float64, error) {
	if lam <= 0 || lam0 <= 0 {
		return 0, fmt.Errorf("λ 与 λ0 必须为正（λ=%.6g λ0=%.6g）", lam, lam0)
	}
	return lam / lam0, nil
}

func ReducedSlendernessOf(c *column.Column) (float64, error) {
	geo, err := c.Summarize()
	if err != nil {
		return 0, err
	}
	return ReducedSlenderness(geo.Slenderness, geo.LimitingSlenderness)
}

func ChiPhi(alpha, lamBar float64) (float64, error) {
	if alpha < 0 {
		return 0, fmt.Errorf("缺陷系数 α 必须非负（收到 %.6g）", alpha)
	}
	if lamBar < 0 || !isFinite(lamBar) {
		return 0, fmt.Errorf("无量纲长细比 λ̄ 无效（收到 %.6g）", lamBar)
	}
	return 0.5 * (1 + alpha*(lamBar-0.2) + lamBar*lamBar), nil
}

func Chi(alpha, lamBar float64) (float64, error) {
	if lamBar <= 0.2 {
		return 1, nil
	}
	phi, err := ChiPhi(alpha, lamBar)
	if err != nil {
		return 0, err
	}
	disc := phi*phi - lamBar*lamBar
	if disc < 0 {
		disc = 0
	}
	den := phi + math.Sqrt(disc)
	if den <= 0 || !isFinite(den) {
		return 0, fmt.Errorf("χ 分母无效（Φ=%.6g λ̄=%.6g）", phi, lamBar)
	}
	chi := 1 / den
	if chi > 1 {
		chi = 1
	}
	eulerCap := 1 / (lamBar * lamBar)
	if chi > eulerCap {
		chi = eulerCap
	}
	if chi < 0 {
		chi = 0
	}
	return chi, nil
}

func ChiCapacity(c *column.Column, alpha float64) (float64, error) {
	lamBar, err := ReducedSlendernessOf(c)
	if err != nil {
		return 0, err
	}
	chi, err := Chi(alpha, lamBar)
	if err != nil {
		return 0, err
	}
	return chi * c.YieldStrength * c.Area, nil
}

func ChiRespectsEulerCap(alpha, lamBar float64) error {
	chi, err := Chi(alpha, lamBar)
	if err != nil {
		return err
	}
	if lamBar <= 0.2 {
		if relativeErr(chi, 1) > tolerance {
			return fmt.Errorf("λ̄≤0.2 时期望 χ=1，得到 %.6g", chi)
		}
		return nil
	}
	cap := 1 / (lamBar * lamBar)
	if chi > cap*(1+tolerance) {
		return fmt.Errorf("χ=%.6g 超过欧拉上限 1/λ̄²=%.6g", chi, cap)
	}
	return nil
}

type CurvePoint struct {
	Length   float64
	Lam      float64
	Euler    float64
	Perry    float64
	Johnson  float64
	Chi      float64
	YieldCap float64
}

func SampleLengthCurve(c *column.Column, alpha float64, n int) ([]CurvePoint, error) {
	if c == nil {
		return nil, fmt.Errorf("算例为空")
	}
	if n < 3 {
		return nil, fmt.Errorf("采样点数至少 3（收到 %d）", n)
	}
	yieldCap := c.YieldStrength * c.Area
	out := make([]CurvePoint, 0, n)
	lo := c.Length * 0.4
	hi := c.Length * 2.5
	if lo <= 0 {
		return nil, fmt.Errorf("杆长必须为正")
	}
	for i := 0; i < n; i++ {
		frac := float64(i) / float64(n-1)
		clone := c.WithLength(lo + frac*(hi-lo))
		res, err := Solve(clone)
		if err != nil {
			return nil, err
		}
		pj, err := JohnsonCapacity(clone)
		if err != nil {
			return nil, err
		}
		pc, err := ChiCapacity(clone, alpha)
		if err != nil {
			return nil, err
		}
		out = append(out, CurvePoint{
			Length:   clone.Length,
			Lam:      res.Geometry.Slenderness,
			Euler:    res.EulerCriticalLoad,
			Perry:    res.DesignCapacity,
			Johnson:  pj,
			Chi:      pc,
			YieldCap: yieldCap,
		})
	}
	return out, nil
}

func EulerMonotoneInLength(points []CurvePoint) error {
	if len(points) < 2 {
		return fmt.Errorf("曲线点数不足")
	}
	for i := 1; i < len(points); i++ {
		if points[i].Length <= points[i-1].Length {
			return fmt.Errorf("长度未递增")
		}
		if points[i].Euler > points[i-1].Euler*(1+tolerance) {
			return fmt.Errorf("L 增大后欧拉载荷上升：%.6g → %.6g", points[i-1].Euler, points[i].Euler)
		}
	}
	return nil
}

func PerryNeverAboveEuler(points []CurvePoint) error {
	for _, p := range points {
		if p.Perry > p.Euler*(1+tolerance) && p.Perry > p.YieldCap*(1+tolerance) {
			return fmt.Errorf("Perry 承载力 %.6g 同时超过欧拉与屈服上限", p.Perry)
		}
		if p.Perry > p.Euler*(1+tolerance)+1e-9 && p.Perry > p.YieldCap+1e-9 {
			return fmt.Errorf("Perry 越界")
		}
		cap := p.Euler
		if p.YieldCap < cap {
			cap = p.YieldCap
		}
		if p.Perry > cap*(1+tolerance) {
			return fmt.Errorf("Perry %.6g 超过 min(欧拉,屈服)=%.6g", p.Perry, cap)
		}
	}
	return nil
}
