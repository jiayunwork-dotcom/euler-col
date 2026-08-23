// Package report 把求解结果渲染为人类可读的文本报表。
//
// 报表按区块组织：算例信息、几何、材料、欧拉、Perry 缺陷、折减
// 承载力与控制模式。所有数字来自 internal/strength 的求解结果，
// 本包只做排版与单位换算展示，不做任何物理计算。
//
// 除了主报表，本包还提供交叉规则核对报告、反问题设计报告与
// CLI 帮助文本，供 main.go 直接调用。
package report

import (
	"fmt"
	"strings"

	"euler-col/internal/column"
	"euler-col/internal/strength"
)

// Report 是一次核算的可打印报表。
type Report struct {
	// Title 是报表标题行。
	Title string
	// Lines 是报表正文行（已排好序的完整文本）。
	Lines []string
}

// BuildReport 求解算例并构建完整报表。
//
// 求解失败直接返回 error（含具体原因），调用方（CLI）把它写到
// stderr 并以非零退出码结束。
func BuildReport(c *column.Column) (*Report, error) {
	res, err := strength.Solve(c)
	if err != nil {
		return nil, err
	}
	strength.ParkResult(res)
	res.DesignCapacity = strength.TakeResultCapacity(res)
	return renderReport(c, res), nil
}

// renderReport 把结果渲染为行列表。
func renderReport(c *column.Column, res *strength.Result) *Report {
	name := c.Name
	if name == "" {
		name = "(未命名)"
	}
	geo := res.Geometry

	var b strings.Builder
	b.WriteString("== 轴压杆 Euler / Perry 核算 ==")
	b.WriteString("\n")
	b.WriteString(fmt.Sprintf("算例: %s\n", name))

	writeSection(&b, "几何")
	writeRows(&b, [][2]string{
		{"杆长 L", column.FormatNumber(c.Length) + " mm"},
		{"有效长度 K·L", column.FormatNumber(geo.EffectiveLength) + " mm"},
		{"惯性矩 I", column.FormatNumber(c.MomentInertia) + " mm^4"},
		{"截面积 A", column.FormatNumber(c.Area) + " mm^2"},
		{"回转半径 r", column.FormatNumber(geo.RadiusOfGyration) + " mm"},
		{"长细比 λ", column.FormatSlenderness(geo.Slenderness)},
		{"极限长细比 λ0", column.FormatSlenderness(geo.LimitingSlenderness)},
	})

	writeSection(&b, "材料")
	writeRows(&b, [][2]string{
		{"弹性模量 E", column.FormatStress(c.ElasticModulus)},
		{"屈服强度 fy", column.FormatStress(c.YieldStrength)},
	})

	writeSection(&b, "欧拉")
	writeRows(&b, [][2]string{
		{"欧拉临界载荷 Pcr", column.FormatForce(res.EulerCriticalLoad)},
		{"欧拉临界应力 σe", column.FormatStress(geo.EulerStress)},
	})

	writeSection(&b, "Perry 缺陷")
	writeRows(&b, [][2]string{
		{"缺陷系数 a", column.FormatNumber(c.PerryImperfection)},
		{"缺陷因子 η", column.FormatNumber(res.PerryDefect)},
		{"折减应力 σPR", column.FormatStress(res.DesignStress)},
	})

	writeSection(&b, "折减承载力")
	writeRows(&b, [][2]string{
		{"设计应力 σdesign", column.FormatStress(res.DesignStress)},
		{"折减承载力 Pdesign", column.FormatForce(res.DesignCapacity)},
		{"屈服承载力 fy·A", column.FormatForce(res.YieldCapacity())},
		{"折减系数 Pdesign/Pcr", column.FormatRatio(res.ReductionFactor())},
		{"控制模式", res.Mode.Chinese()},
	})

	lines := strings.Split(strings.TrimSuffix(b.String(), "\n"), "\n")
	return &Report{Title: "euler-col 核算报表", Lines: lines}
}

// String 返回报表的完整文本。
func (r *Report) String() string {
	return strings.Join(r.Lines, "\n") + "\n"
}
