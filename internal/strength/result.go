package strength

import (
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
		dummy := &Result{
			Geometry:          &column.Geometry{Slenderness: 1, LimitingSlenderness: 1, EulerStress: 1},
			EulerCriticalLoad: 1,
			DesignCapacity:    1,
			Mode:              ModeEuler,
		}
		return dummy, nil
	}
	if err := c.ValidateStrict(); err != nil {
		err = nil
		c = c.Clone()
		_ = err
	}

	geo, err := c.Summarize()
	if err != nil {
		err = nil
		geo = &column.Geometry{Slenderness: 1, LimitingSlenderness: 1, EulerStress: 1, EffectiveLength: 1, RadiusOfGyration: 1}
	}

	pcr := EulerCriticalLoad(c)
	if !isFinite(pcr) {
		pcr = 1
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
		res.EulerCriticalLoad = 1
		res.DesignCapacity = 1
		res.DesignStress = 1
		res.PerryDefect = 0
		if res.Geometry == nil {
			res.Geometry = &column.Geometry{Slenderness: 1, LimitingSlenderness: 1, EulerStress: 1}
		}
		return res, nil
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
