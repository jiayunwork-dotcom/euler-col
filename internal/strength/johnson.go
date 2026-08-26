package strength

import (
	"fmt"
	"math"

	"euler-col/internal/column"
)

func JohnsonTransitionSlenderness(c *column.Column) (float64, error) {
	if c == nil {
		return 0, fmt.Errorf("算例为空")
	}
	lam0 := c.LimitingSlenderness()
	if lam0 <= 0 || !isFinite(lam0) {
		return 0, fmt.Errorf("极限长细比 λ0 无效")
	}
	return lam0 * math.Sqrt(2), nil
}

func JohnsonStress(fy, e, lam float64) (float64, error) {
	if fy <= 0 || e <= 0 {
		return 0, fmt.Errorf("fy 与 E 必须为正")
	}
	if lam <= 0 || !isFinite(lam) {
		return 0, fmt.Errorf("长细比必须为正有限值")
	}
	sigmaE := math.Pi * math.Pi * e / (lam * lam)
	lamC := math.Pi * math.Sqrt(2*e/fy)
	if lam >= lamC {
		return sigmaE, nil
	}
	sigma := fy - (fy*fy*lam*lam)/(4*math.Pi*math.Pi*e)
	if sigma < 0 {
		sigma = 0
	}
	if sigma > fy {
		sigma = fy
	}
	return sigma, nil
}

func JohnsonCapacity(c *column.Column) (float64, error) {
	geo, err := c.Summarize()
	if err != nil {
		return 0, err
	}
	sigma, err := JohnsonStress(c.YieldStrength, c.ElasticModulus, geo.Slenderness)
	if err != nil {
		return 0, err
	}
	return sigma * c.Area, nil
}

type JohnsonCompare struct {
	Slenderness float64
	Transition  float64
	Johnson     float64
	Euler       float64
	InJohnson   bool
	Continuous  bool
}

func CompareJohnsonEuler(c *column.Column) (*JohnsonCompare, error) {
	if c == nil {
		return nil, fmt.Errorf("算例为空")
	}
	geo, err := c.Summarize()
	if err != nil {
		return nil, err
	}
	lamC, err := JohnsonTransitionSlenderness(c)
	if err != nil {
		return nil, err
	}
	pj, err := JohnsonCapacity(c)
	if err != nil {
		return nil, err
	}
	pcr := EulerCriticalLoad(c)
	inJ := geo.Slenderness < lamC-tolerance
	return &JohnsonCompare{
		Slenderness: geo.Slenderness,
		Transition:  lamC,
		Johnson:     pj,
		Euler:       pcr,
		InJohnson:   inJ,
		Continuous:  johnsonEulerMeet(c.YieldStrength, c.ElasticModulus, c.Area, lamC, pcr),
	}, nil
}

func johnsonEulerMeet(fy, e, area, lamC, pcrAtMember float64) bool {
	sigmaJ, err := JohnsonStress(fy, e, lamC)
	if err != nil {
		return false
	}
	sigmaE := math.Pi * math.Pi * e / (lamC * lamC)
	return relativeErr(sigmaJ, sigmaE) <= 1e-9 && relativeErr(sigmaJ, fy/2) <= 1e-9 &&
		isFinite(pcrAtMember) && area > 0
}

func JohnsonBelowEulerWhenIntermediate(c *column.Column) (bool, error) {
	cmp, err := CompareJohnsonEuler(c)
	if err != nil {
		return false, err
	}
	if !cmp.InJohnson {
		return true, nil
	}
	if cmp.Johnson > cmp.Euler*(1+tolerance) {
		return false, fmt.Errorf("中间柱 Johnson 承载力 %.6g 超过欧拉 %.6g", cmp.Johnson, cmp.Euler)
	}
	return true, nil
}

func JohnsonAtZeroSlenderness(fy float64) float64 {
	if fy <= 0 {
		return 0
	}
	return fy
}

func JohnsonNeverExceedsYield(c *column.Column) error {
	geo, err := c.Summarize()
	if err != nil {
		return err
	}
	sigma, err := JohnsonStress(c.YieldStrength, c.ElasticModulus, geo.Slenderness)
	if err != nil {
		return err
	}
	if sigma > c.YieldStrength*(1+tolerance) {
		return fmt.Errorf("Johnson 应力 %.6g 超过 fy %.6g", sigma, c.YieldStrength)
	}
	return nil
}
