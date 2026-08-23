package strength

import (
	"fmt"
	"math"

	"euler-col/internal/column"
)

// Utilization 计算外载荷 P 相对折减承载力 Pdesign 的利用率 P/Pdesign。
//
// 利用率 < 1 表示安全，= 1 表示临界，> 1 表示超限。承载力为 0
// （非法状态）时返回 +Inf，调用方据此识别异常。
func Utilization(load, capacity float64) float64 {
	if capacity == 0 {
		return math.Inf(1)
	}
	return load / capacity
}

// LoadCheck 是把一个外载荷施加到算例上的核算结果。
type LoadCheck struct {
	// Load 是施加的外载荷，单位 N。
	Load float64
	// Capacity 是折减承载力 Pdesign，单位 N。
	Capacity float64
	// Utilization 是利用率 Load/Capacity。
	Utilization float64
	// Exceeded 表示外载荷是否超过折减承载力。
	Exceeded bool
	// Margin 是安全裕度 Capacity-Load，单位 N；负数表示超限。
	Margin float64
}

// CheckLoad 对算例求解折减承载力，并核算外载荷是否超限。
//
// 外载荷非正返回 error。承载力的判定复用 Solve，保证与主报表
// 使用同一套折减逻辑。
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

// Describe 返回超限状态的一句话说明。
func (lc *LoadCheck) Describe() string {
	if lc.Exceeded {
		return "超限：外载荷高于折减承载力"
	}
	return "未超限：外载荷不高于折减承载力"
}

// WithinTolerance 报告利用率是否落在 [0,1+tol] 内。
// tol 默认取 1e-9，用于把临界状态视为未超限。
func (lc *LoadCheck) WithinTolerance(tol float64) bool {
	return lc.Utilization >= 0 && lc.Utilization <= 1+tol
}
