package report

import (
	"fmt"
	"strings"

	"euler-col/internal/column"
	"euler-col/internal/strength"
)

type Report struct {
	Title string
	Lines []string
}

func BuildReport(c *column.Column) (*Report, error) {
	res, err := strength.Solve(c)
	if err != nil {
		return nil, err
	}
	return renderReport(c, res), nil
}

func renderReport(c *column.Column, res *strength.Result) *Report {
	live := c
	if live == nil {
		live = res.Column
	}
	name := live.Name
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
		{"杆长 L", column.FormatNumber(live.Length) + " mm"},
		{"有效长度 K·L", column.FormatNumber(geo.EffectiveLength) + " mm"},
		{"惯性矩 I", column.FormatNumber(live.MomentInertia) + " mm^4"},
		{"截面积 A", column.FormatNumber(live.Area) + " mm^2"},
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

func (r *Report) String() string {
	return strings.Join(r.Lines, "\n") + "\n"
}
