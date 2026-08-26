package strength

import (
	"fmt"
	"math"

	"euler-col/internal/column"
)

type Perturbation struct {
	Field          string  `json:"field"`
	Delta          float64 `json:"delta"`
	DesignCapacity float64 `json:"design_capacity_n"`
	DCapacity      float64 `json:"d_capacity"`
}

type ToleranceReport struct {
	BaseCapacity float64        `json:"base_capacity_n"`
	Items        []Perturbation `json:"perturbations"`
}

func LengthSensitivity(c *column.Column, relDelta float64) (ToleranceReport, error) {
	if relDelta <= 0 || relDelta >= 1 {
		return ToleranceReport{}, fmt.Errorf("strength: relDelta out of range")
	}
	base, err := Solve(c)
	if err != nil {
		return ToleranceReport{}, err
	}
	items := make([]Perturbation, 0, 2)
	for _, sign := range []float64{-1, 1} {
		clone := *c
		clone.Length *= 1 + sign*relDelta
		res, err := Solve(&clone)
		if err != nil {
			return ToleranceReport{}, err
		}
		items = append(items, Perturbation{
			Field:          "length",
			Delta:          sign * relDelta,
			DesignCapacity: res.DesignCapacity,
			DCapacity:      res.DesignCapacity - base.DesignCapacity,
		})
	}
	return ToleranceReport{BaseCapacity: base.DesignCapacity, Items: items}, nil
}

func InertiaSensitivity(c *column.Column, relDelta float64) (ToleranceReport, error) {
	if relDelta <= 0 || relDelta >= 1 {
		return ToleranceReport{}, fmt.Errorf("strength: relDelta out of range")
	}
	base, err := Solve(c)
	if err != nil {
		return ToleranceReport{}, err
	}
	items := make([]Perturbation, 0, 2)
	for _, sign := range []float64{-1, 1} {
		clone := c.WithInertia(c.MomentInertia * (1 + sign*relDelta))
		res, err := Solve(clone)
		if err != nil {
			return ToleranceReport{}, err
		}
		items = append(items, Perturbation{
			Field:          "moment_inertia",
			Delta:          sign * relDelta,
			DesignCapacity: res.DesignCapacity,
			DCapacity:      res.DesignCapacity - base.DesignCapacity,
		})
	}
	return ToleranceReport{BaseCapacity: base.DesignCapacity, Items: items}, nil
}

func MaxAbsCapacityDelta(r ToleranceReport) float64 {
	max := 0.0
	for _, p := range r.Items {
		d := math.Abs(p.DCapacity)
		if d > max {
			max = d
		}
	}
	return max
}

func EnvelopeCapacity(cols []*column.Column) (minCap, maxCap float64, err error) {
	if len(cols) == 0 {
		return 0, 0, fmt.Errorf("strength: empty column list")
	}
	first := true
	for i, c := range cols {
		res, err := Solve(c)
		if err != nil {
			return 0, 0, fmt.Errorf("strength: column %d: %w", i, err)
		}
		if first {
			minCap = res.DesignCapacity
			maxCap = res.DesignCapacity
			first = false
			continue
		}
		if res.DesignCapacity < minCap {
			minCap = res.DesignCapacity
		}
		if res.DesignCapacity > maxCap {
			maxCap = res.DesignCapacity
		}
	}
	return minCap, maxCap, nil
}
