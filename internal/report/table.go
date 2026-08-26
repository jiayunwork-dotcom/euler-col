package report

import (
	"fmt"
	"strings"
)

type Table struct {
	Header [2]string
	Rows   [][2]string
}

func (t *Table) AddRow(label, value string) {
	t.Rows = append(t.Rows, [2]string{label, value})
}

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

func renderRow(row [2]string) string {
	return fmt.Sprintf("%-28s  %s\n", row[0], row[1])
}

func renderDivider(header [2]string) string {
	w := len(header[0])
	if w < len(header[1]) {
		w = len(header[1])
	}
	return strings.Repeat("-", w+2+len(header[1])) + "\n"
}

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
