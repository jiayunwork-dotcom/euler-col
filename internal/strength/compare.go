package strength

import (
	"fmt"

	"euler-col/internal/column"
)

type Comparison struct {
	Label      string
	Base       *Result
	OtherLabel string
	Other      *Result
}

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

func (c *Comparison) PcrRatio() float64 {
	if c.Base.EulerCriticalLoad == 0 {
		return 0
	}
	return c.Other.EulerCriticalLoad / c.Base.EulerCriticalLoad
}

func (c *Comparison) CapacityRatio() float64 {
	if c.Base.DesignCapacity == 0 {
		return 0
	}
	return c.Other.DesignCapacity / c.Base.DesignCapacity
}
