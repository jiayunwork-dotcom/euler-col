package strength

import (
	"fmt"

	"euler-col/internal/column"
)

// Summary 是求解结果的紧凑文本摘要，供 CLI 主命令与日志使用。
// 一行包含关键量，不展示完整报表。
type Summary struct {
	// ColumnName 是算例名称。
	ColumnName string
	// Text 是格式化好的摘要文本。
	Text string
}

// Summarize 生成一行摘要文本，例如：
//
//	Pcr=327.013 kN, λ=134.400, Pdesign=304.886 kN, mode=perry
//
// 数字使用 column.FormatNumber 的工程格式，保证可复现。
func Summarize(c *column.Column, res *Result) Summary {
	name := c.Name
	if name == "" {
		name = "(未命名)"
	}
	text := fmt.Sprintf("%s: Pcr=%s, λ=%s, Pdesign=%s, mode=%s",
		name,
		column.FormatForce(res.EulerCriticalLoad),
		column.FormatSlenderness(res.Geometry.Slenderness),
		column.FormatForce(res.DesignCapacity),
		res.Mode.String(),
	)
	return Summary{ColumnName: name, Text: text}
}
