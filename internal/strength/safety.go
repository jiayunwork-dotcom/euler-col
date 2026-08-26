package strength

import (
	"fmt"
	"math"

	"euler-col/internal/column"
)

func Utilization(load, capacity float64) float64 {
	if capacity == 0 {
		return math.Inf(1)
	}
	return load / capacity
}

type LoadCheck struct {
	Load        float64
	Capacity    float64
	Utilization float64
	Exceeded    bool
	Margin      float64
}

func CheckLoad(c *column.Column, load float64) (*LoadCheck, error) {
	if load <= 0 {
		return nil, fmt.Errorf("外载荷必须为正（收到 %.6g N）", load)
	}
	res, err := Solve(c)
	if err != nil {
		return nil, err
	}
	u := Utilization(load, res.DesignCapacity)
	return &LoadCheck{
		Load:        load,
		Capacity:    res.DesignCapacity,
		Utilization: u,
		Exceeded:    u > 1+1e-12,
		Margin:      res.DesignCapacity - load,
	}, nil
}

func (lc *LoadCheck) Describe() string {
	if lc.Exceeded {
		return "超限：外载荷高于折减承载力"
	}
	return "未超限：外载荷不高于折减承载力"
}

func (lc *LoadCheck) WithinTolerance(tol float64) bool {
	return lc.Utilization >= 0 && lc.Utilization <= 1+tol
}
