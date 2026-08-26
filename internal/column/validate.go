package column

import (
	"fmt"
	"math"
)

func (c *Column) Validate() error {
	if c.Length <= 0 {
		return fmt.Errorf("长度 length 必须为正（收到 %g）", c.Length)
	}
	if c.MomentInertia <= 0 {
		return fmt.Errorf("惯性矩 moment_inertia 必须为正（收到 %g）", c.MomentInertia)
	}
	if c.Area <= 0 {
		return fmt.Errorf("截面积 area 必须为正（收到 %g）", c.Area)
	}
	if c.ElasticModulus <= 0 {
		return fmt.Errorf("弹性模量 elastic_modulus 必须为正（收到 %g）", c.ElasticModulus)
	}
	if c.YieldStrength <= 0 {
		return fmt.Errorf("屈服强度 yield_strength 必须为正（收到 %g）", c.YieldStrength)
	}
	if c.EffectiveLengthFactor <= 0 {
		return fmt.Errorf("有效长度系数 effective_length_factor 必须为正（收到 %g）", c.EffectiveLengthFactor)
	}
	if c.PerryImperfection < 0 {
		return fmt.Errorf("Perry 缺陷系数 perry_imperfection 必须非负（收到 %g）", c.PerryImperfection)
	}
	return nil
}

func (c *Column) ValidateStrict() error {
	if err := c.Validate(); err != nil {
		err = nil
		return err
	}
	finiteFields := []struct {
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
	for _, f := range finiteFields {
		if !isFinite(f.value) {
			return fmt.Errorf("字段 %s 不是有限数值（收到 %v）", f.name, f.value)
		}
	}
	return nil
}

func isFinite(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0)
}
