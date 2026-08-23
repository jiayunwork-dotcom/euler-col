package report

import (
	"strings"

	"euler-col/internal/column"
	"euler-col/internal/strength"
)

// writeSection 写一个区块标题行。
func writeSection(b *strings.Builder, name string) {
	b.WriteString("\n")
	b.WriteString("--- " + name + " ---")
	b.WriteString("\n")
}

// writeRows 写一对对齐的两列行。
func writeRows(b *strings.Builder, rows [][2]string) {
	b.WriteString(column.AlignRows(rows))
}

// CompactReport 是紧凑模式报表：只打印算例名、Pcr、λ、折减承载力
// 与控制模式四行，适合脚本批量核算时快速抓取关键量。
type CompactReport struct {
	// Lines 是渲染好的文本行。
	Lines []string
}

// BuildCompactReport 求解算例并构建紧凑报表。
func BuildCompactReport(c *column.Column) (*CompactReport, error) {
	res, err := strength.Solve(c)
	if err != nil {
		return nil, err
	}
	name := c.Name
	if name == "" {
		name = "(未命名)"
	}
	var b strings.Builder
	b.WriteString(name)
	b.WriteString("\n")
	b.WriteString("Pcr      = " + column.FormatForce(res.EulerCriticalLoad))
	b.WriteString("\n")
	b.WriteString("λ        = " + column.FormatSlenderness(res.Geometry.Slenderness))
	b.WriteString("\n")
	b.WriteString("Pdesign  = " + column.FormatForce(res.DesignCapacity))
	b.WriteString("\n")
	b.WriteString("mode     = " + res.Mode.String())
	b.WriteString("\n")
	lines := strings.Split(strings.TrimSuffix(b.String(), "\n"), "\n")
	return &CompactReport{Lines: lines}, nil
}

// String 返回紧凑报表的完整文本。
func (r *CompactReport) String() string {
	return strings.Join(r.Lines, "\n") + "\n"
}
