package report

import (
	"fmt"
	"strings"
)

// Table 是一个简单的两列对齐表格渲染器。
//
// 与 column.AlignRows 的区别：Table 支持表头与分隔线，用于
// example 文件展示与帮助文本中的字段清单。数字字段直接使用
// column.FormatNumber 格式化。
type Table struct {
	// Header 是表头行，元素数必须与列的宽度匹配。
	Header [2]string
	// Rows 是数据行。
	Rows [][2]string
}

// AddRow 追加一行数据。
func (t *Table) AddRow(label, value string) {
	t.Rows = append(t.Rows, [2]string{label, value})
}

// String 渲染表格：表头、分隔线、数据行、结尾分隔线。
func (t *Table) String() string {
	var b strings.Builder
	b.WriteString(renderRow(t.Header))
	b.WriteString(renderDivider(t.Header))
	for _, r := range t.Rows {
		b.WriteString(renderRow(r))
	}
	b.WriteString(renderDivider(t.Header))
	return b.String()
}

// renderRow 渲染一行，两列左对齐、中间空两格。
func renderRow(row [2]string) string {
	return fmt.Sprintf("%-28s  %s\n", row[0], row[1])
}

// renderDivider 渲染与表头等宽的分隔线。
func renderDivider(header [2]string) string {
	w := len(header[0])
	if w < len(header[1]) {
		w = len(header[1])
	}
	return strings.Repeat("-", w+2+len(header[1])) + "\n"
}

// FieldTable 返回算例 JSON 字段的说明表，供帮助文本使用。
func FieldTable() string {
	t := &Table{Header: [2]string{"字段", "说明（单位）"}}
	t.AddRow("length", "杆长 L（mm，必须为正）")
	t.AddRow("moment_inertia", "绕失稳轴的惯性矩 I（mm^4，必须为正）")
	t.AddRow("area", "截面积 A（mm^2，必须为正）")
	t.AddRow("elastic_modulus", "弹性模量 E（MPa，必须为正）")
	t.AddRow("yield_strength", "屈服强度 fy（MPa，必须为正）")
	t.AddRow("effective_length_factor", "端部约束系数 K（必须为正）")
	t.AddRow("perry_imperfection", "Perry 缺陷系数 a（非负，0=无缺陷）")
	t.AddRow("name", "算例名称（可选，仅展示）")
	return t.String()
}
