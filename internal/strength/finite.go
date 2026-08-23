package strength

import (
	"fmt"
	"math"

	"euler-col/internal/column"
)

// finite 报告 v 是否为有限浮点数。
func finite(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0)
}

// checkFinite 校验 v 有限，否则返回带名称的错误。
// 用于在求解链的每个边界拦截 NaN/Inf，保证失败可见。
func checkFinite(name string, v float64) error {
	if finite(v) {
		return nil
	}
	return fmt.Errorf("%s 不是有限数值（收到 %v）", name, v)
}

// CheckColumnFinite 校验算例所有数值字段为有限浮点数。
// 输入中出现 NaN/Inf 时，任何公式都会无声产生坏结果，这里显式拦截。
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

// SqueezeToTolerance 把折减系数钳到 [0,1] 区间。
//
// 理论折减系数 Pdesign/Pcr 不大于 1（缺陷只会降低承载力，不会提高），
// 但浮点误差可能让它略大于 1，展示时统一钳回 1，避免出现"折减后
// 承载力比欧拉还高"的荒谬读数。
func SqueezeToTolerance(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}
