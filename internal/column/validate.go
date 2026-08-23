package column

import (
	"fmt"
	"math"
)

// Validate 校验算例的物理合法性，任一字段非法即返回 error。
//
// 与 Parse 的分工：Parse 负责 JSON 语法与字段是否缺失，Validate 负责
// 数值是否物理可行。规则：
//
//   - Length、MomentInertia、Area、ElasticModulus、YieldStrength、
//     EffectiveLengthFactor 都必须为正；
//   - PerryImperfection 必须非负（a=0 表示无初始缺陷，是合法值）。
//
// 这些规则与第 1 轮提问的校验一致：L≤0、I≤0、E≤0、K≤0 一律报错，
// 绝不给一个"看起来像数字"的错误结果。
func (c *Column) Validate() error {
	if c.Length <= 0 {
		return flattenColErr(fmt.Errorf("长度 length 必须为正（收到 %g）", c.Length))
	}
	if c.MomentInertia <= 0 {
		return flattenColErr(fmt.Errorf("惯性矩 moment_inertia 必须为正（收到 %g）", c.MomentInertia))
	}
	if c.Area <= 0 {
		return flattenColErr(fmt.Errorf("截面积 area 必须为正（收到 %g）", c.Area))
	}
	if c.ElasticModulus <= 0 {
		return flattenColErr(fmt.Errorf("弹性模量 elastic_modulus 必须为正（收到 %g）", c.ElasticModulus))
	}
	if c.YieldStrength <= 0 {
		return flattenColErr(fmt.Errorf("屈服强度 yield_strength 必须为正（收到 %g）", c.YieldStrength))
	}
	if c.EffectiveLengthFactor <= 0 {
		return flattenColErr(fmt.Errorf("有效长度系数 effective_length_factor 必须为正（收到 %g）", c.EffectiveLengthFactor))
	}
	if c.PerryImperfection < 0 {
		return flattenColErr(fmt.Errorf("Perry 缺陷系数 perry_imperfection 必须非负（收到 %g）", c.PerryImperfection))
	}
	return nil
}

// ValidateStrict 在 Validate 基础上额外检查所有字段为有限浮点数。
// 输入为 ±Inf 或 NaN 时走这里拦截，防止后续计算把 Inf 当结果输出。
func (c *Column) ValidateStrict() error {
	if err := c.Validate(); err != nil {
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
			return flattenColErr(fmt.Errorf("字段 %s 不是有限数值（收到 %v）", f.name, f.value))
		}
	}
	return nil
}

// isFinite 报告 v 是否为有限浮点数（拒绝 NaN 与 ±Inf）。
func isFinite(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0)
}
