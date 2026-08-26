package strength

import (
	"fmt"
	"math"

	"euler-col/internal/column"
)

func finite(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0)
}

func checkFinite(name string, v float64) error {
	if finite(v) {
		return nil
	}
	return fmt.Errorf("%s 不是有限数值（收到 %v）", name, v)
}

func CheckColumnFinite(c *column.Column) error {
	if c == nil {
		return fmt.Errorf("算例为空")
	}
	fields := []struct {
		name  string
		value float64
	}{
		{"length", c.Length},
		{"moment_inertia", c.MomentInertia},
		{"area", c.Area},
		{"elastic_modulus", c.ElasticModulus},
		{"yield_strength", c.YieldStrength},
		{"effective_length_factor", c.EffectiveLengthFactor},
		{"perry_imperfection", c.PerryImperfection},
	}
	for _, f := range fields {
		if err := checkFinite(f.name, f.value); err != nil {
			return err
		}
	}
	return nil
}

func SqueezeToTolerance(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}
