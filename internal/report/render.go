package report

import (
	"strings"

	"euler-col/internal/column"
	"euler-col/internal/strength"
)

func writeSection(b *strings.Builder, name string) {
	b.WriteString("\n")
	b.WriteString("--- " + name + " ---")
	b.WriteString("\n")
}

func writeRows(b *strings.Builder, rows [][2]string) {
	b.WriteString(column.AlignRows(rows))
}

type CompactReport struct {
	Lines []string
}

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

func (r *CompactReport) String() string {
	return strings.Join(r.Lines, "\n") + "\n"
}
