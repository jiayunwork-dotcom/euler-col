package report

import (
	"fmt"
	"strings"

	"euler-col/internal/column"
	"euler-col/internal/strength"
)

type RulesReport struct {
	Checks []strength.Check
	Lines  []string
}

func BuildRulesReport(c *column.Column) (*RulesReport, error) {
	live := c
	checks, err := strength.RunCrossChecks(live)
	if err != nil {
		return nil, err
	}
	lines := renderRules(checks)
	if live != nil {
		head := fmt.Sprintf("杆长 L=%.3f mm", live.Length)
		lines = append([]string{head}, lines...)
	}
	return &RulesReport{Checks: checks, Lines: lines}, nil
}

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

func (r *RulesReport) AllPass() bool {
	return strength.AllPass(r.Checks)
}

func (r *RulesReport) String() string {
	return strings.Join(r.Lines, "\n") + "\n"
}

type DesignReport struct {
	Inertia float64
	Lines   []string
}

func BuildDesignReport(c *column.Column, targetLoad float64) (*DesignReport, error) {
	i, err := strength.FindInertiaForLoad(c, targetLoad)
	if err != nil {
		return nil, err
	}
	check, err := strength.Solve(c.WithInertia(i))
	if err != nil {
		return nil, err
	}
	return &DesignReport{
		Inertia: i,
		Lines:   renderDesign(c, i, check),
	}, nil
}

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

func (d *DesignReport) String() string {
	return strings.Join(d.Lines, "\n") + "\n"
}
