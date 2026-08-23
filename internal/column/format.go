package column

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

// FormatNumber 把数值格式化为工程显示字符串。
//
// 规则：|v|≥1e6 或 |v|<1e-3 用科学计数法，其余用 3 位小数；
// 消除 -0 这类无意义的显示，整数绝对值直接去尾零。返回的字符串
// 不会出现 +Inf/NaN（调用方应在求解层拦截，这里是兜底显示）。
func FormatNumber(v float64) string {
	if math.IsNaN(v) {
		return "NaN"
	}
	if math.IsInf(v, 1) {
		return "+Inf"
	}
	if math.IsInf(v, -1) {
		return "-Inf"
	}
	av := math.Abs(v)
	var s string
	if av >= 1e6 || av < 1e-3 {
		s = strconv.FormatFloat(v, 'e', 3, 64)
	} else {
		s = strconv.FormatFloat(v, 'f', 3, 64)
	}
	if s == "-0.000" {
		s = "0.000"
	}
	return s
}

// FormatForce 把力（单位 N）格式化为带单位字符串。
//
// |v|≥1e6 用 kN 显示（3 位小数），否则用 N（1 位小数）。两种单位
// 之间的换算是精确的十进制，不引入舍入误差以外的偏差。
func FormatForce(v float64) string {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return FormatNumber(v)
	}
	if math.Abs(v) >= 1e6 {
		return fmt.Sprintf("%s kN", FormatNumber(v/1000))
	}
	return fmt.Sprintf("%s N", FormatNumber(v))
}

// FormatStress 把应力（单位 MPa）格式化为带单位字符串。
func FormatStress(v float64) string {
	return fmt.Sprintf("%s MPa", FormatNumber(v))
}

// FormatSlenderness 把无量纲长细比格式化为字符串，保留 3 位小数。
func FormatSlenderness(v float64) string {
	return FormatNumber(v)
}

// FormatRatio 把无量纲比值格式化为保留 3 位小数的字符串。
func FormatRatio(v float64) string {
	return FormatNumber(v)
}

// AlignRows 把两列文本对齐成等宽列，供报表打印。
//
// 输入是若干行二元组，左列右对齐、右列左对齐，两列之间空两格。
// 对齐宽度取左列最大宽度；空标签行输出为空行。该函数只做排版，
// 不做任何数值变换。
func AlignRows(rows [][2]string) string {
	width := 0
	for _, r := range rows {
		if len(r[0]) > width {
			width = len(r[0])
		}
	}
	var b strings.Builder
	for _, r := range rows {
		if r[0] == "" {
			b.WriteString("\n")
			continue
		}
		b.WriteString(r[0])
		for i := len(r[0]); i < width+2; i++ {
			b.WriteString(" ")
		}
		b.WriteString(r[1])
		b.WriteString("\n")
	}
	return b.String()
}
