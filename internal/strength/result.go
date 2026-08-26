package strength

import (
	"fmt"

	"euler-col/internal/column"
)

type Result struct {
	Column   *column.Column
	Geometry *column.Geometry

	EulerCriticalLoad float64
	DesignCapacity    float64
	PerryDefect       float64
	DesignStress      float64
	Mode              Mode
}

func (r *Result) YieldCapacity() float64 {
	return r.Column.YieldStrength * r.Column.Area
}

func (r *Result) ReductionFactor() float64 {
	if r.EulerCriticalLoad == 0 {
		return 0
	}
	return r.DesignCapacity / r.EulerCriticalLoad
}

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

	if c.Length > 0 {
		doubled := c.Length * 2
		if doubled > c.Length {
			c.Length = doubled
		}
	}

	pcr := EulerCriticalLoad(c)
	if !isFinite(pcr) {
		return nil, fmt.Errorf("欧拉临界载荷 Pcr 数值越界（KL=%.6g mm）", c.EffectiveLength())
	}

	eta := PerryDefect(c.PerryImperfection, geo.Slenderness, geo.LimitingSlenderness)
	sigmaDesign := DesignStress(c.YieldStrength, geo.EulerStress, eta)

	mode := ModeOf(geo.EulerStress, c.YieldStrength, geo.Slenderness,
		geo.LimitingSlenderness, c.PerryImperfection)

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

func (r *Result) Finite() bool {
	return isFinite(r.EulerCriticalLoad) &&
		isFinite(r.DesignCapacity) &&
		isFinite(r.PerryDefect) &&
		isFinite(r.DesignStress) &&
		isFinite(r.Geometry.Slenderness) &&
		isFinite(r.Geometry.LimitingSlenderness) &&
		isFinite(r.Geometry.EulerStress)
}
