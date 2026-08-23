package report

import (
	"strings"

	"euler-col/internal/column"
	"euler-col/internal/strength"
)

// RulesReport 是交叉规则核对报告。
type RulesReport struct {
	// Checks 是逐条规则核对结果。
	Checks []strength.Check
	// Lines 是渲染好的文本行。
	Lines []string
}

// BuildRulesReport 对基准算例运行交叉规则并渲染报告。
//
// 求解失败（基准算例非法）时返回 error。每条规则一行，标注 PASS
// 或 FAIL 与数值依据。
func BuildRulesReport(c *column.Column) (*RulesReport, error) {
	checks, err := strength.RunCrossChecks(c)
	if err != nil {
		return nil, err
	}
	return &RulesReport{Checks: checks, Lines: renderRules(checks)}, nil
}

// renderRules 把核对结果渲染为文本行。
func renderRules(checks []strength.Check) []string {
	var b strings.Builder
	b.WriteString("== Euler / Perry 交叉规则自查 ==")
	b.WriteString("\n")
	b.WriteString("规则说明：欧拉公式的单变量变化性质（L、K、I、a 各自独立作用）")
	b.WriteString("\n")
	for _, ch := range checks {
		mark := "PASS"
		if !ch.Pass {
			mark = "FAIL"
		}
		b.WriteString("[")
		b.WriteString(mark)
		b.WriteString("] ")
		b.WriteString(ch.Name)
		b.WriteString(" — ")
		b.WriteString(ch.Detail)
		b.WriteString("\n")
	}
	return strings.Split(strings.TrimSuffix(b.String(), "\n"), "\n")
}

// AllPass 报告核对是否全部通过。
func (r *RulesReport) AllPass() bool {
	return strength.AllPass(r.Checks)
}

// String 返回报告的完整文本。
func (r *RulesReport) String() string {
	return strings.Join(r.Lines, "\n") + "\n"
}

// DesignReport 是反问题设计结果的报表。
type DesignReport struct {
	// Inertia 是反求得到的截面惯性矩，单位 mm^4。
	Inertia float64
	// Lines 是渲染好的文本行。
	Lines []string
}

// BuildDesignReport 求解反问题并渲染报表。
//
// targetLoad 是目标承载力（单位 N），迭代上限用默认的
// MaxDesignIterations。不可行目标或迭代不收敛都会返回 error。
func BuildDesignReport(c *column.Column, targetLoad float64) (*DesignReport, error) {
	i, err := strength.FindInertiaForLoad(c, targetLoad)
	if err != nil {
		return nil, err
	}
	// 校验回代：用反求出的惯性矩求解，确认承载力达标。
	check, err := strength.Solve(c.WithInertia(i))
	if err != nil {
		return nil, err
	}
	return &DesignReport{
		Inertia: i,
		Lines:   renderDesign(c, i, check),
	}, nil
}

// renderDesign 把反问题结果渲染为文本行。
func renderDesign(c *column.Column, inertia float64, check *strength.Result) []string {
	var b strings.Builder
	b.WriteString("== 反问题设计：目标载荷反求惯性矩 ==")
	b.WriteString("\n")
	b.WriteString("基准算例: " + c.String())
	b.WriteString("\n")
	b.WriteString("满足目标载荷所需惯性矩 I = " + column.FormatNumber(inertia) + " mm^4")
	b.WriteString("\n")
	b.WriteString("回代核算：")
	b.WriteString("\n")
	b.WriteString("  " + strength.Summarize(c.WithInertia(inertia), check).Text)
	b.WriteString("\n")
	return strings.Split(strings.TrimSuffix(b.String(), "\n"), "\n")
}

// String 返回设计报表的完整文本。
func (d *DesignReport) String() string {
	return strings.Join(d.Lines, "\n") + "\n"
}
