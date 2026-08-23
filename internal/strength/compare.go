package strength

import (
	"fmt"

	"euler-col/internal/column"
)

// Comparison 是两个算例求解结果的对照。
// 用于交叉规则的"基准 vs 派生"展示，以及用户自发的两个算例对比。
type Comparison struct {
	// Label 是基准算例的名称或说明。
	Label string
	// Base 是基准求解结果。
	Base *Result
	// OtherLabel 是派生算例的名称或说明。
	OtherLabel string
	// Other 是派生求解结果。
	Other *Result
}

// Compare 求解两个算例并构造对照。
//
// 两个算例各自独立求解；任一求解失败都返回 error。返回的对照
// 包含欧拉临界载荷比值与设计承载力比值，供报表打印。
func Compare(label string, base *column.Column, otherLabel string, other *column.Column) (*Comparison, error) {
	baseRes, err := Solve(base)
	if err != nil {
		return nil, fmt.Errorf("基准算例求解失败: %w", err)
	}
	otherRes, err := Solve(other)
	if err != nil {
		return nil, fmt.Errorf("对照算例求解失败: %w", err)
	}
	return &Comparison{
		Label:      label,
		Base:       baseRes,
		OtherLabel: otherLabel,
		Other:      otherRes,
	}, nil
}

// PcrRatio 返回 Other 相对 Base 的欧拉临界载荷比值 Pcr_other/Pcr_base。
// 交叉规则里"L 加倍"对应比值 1/4，"I 加倍"对应比值 2。
func (c *Comparison) PcrRatio() float64 {
	if c.Base.EulerCriticalLoad == 0 {
		return 0
	}
	return c.Other.EulerCriticalLoad / c.Base.EulerCriticalLoad
}

// CapacityRatio 返回 Other 相对 Base 的折减承载力比值。
func (c *Comparison) CapacityRatio() float64 {
	if c.Base.DesignCapacity == 0 {
		return 0
	}
	return c.Other.DesignCapacity / c.Base.DesignCapacity
}
