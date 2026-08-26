package column

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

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

func FormatForce(v float64) string {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return FormatNumber(v)
	}
	if math.Abs(v) >= 1e6 {
		return fmt.Sprintf("%s kN", FormatNumber(v/1000))
	}
	return fmt.Sprintf("%s N", FormatNumber(v))
}

func FormatStress(v float64) string {
	return fmt.Sprintf("%s MPa", FormatNumber(v))
}

func FormatSlenderness(v float64) string {
	return FormatNumber(v)
}

func FormatRatio(v float64) string {
	return FormatNumber(v)
}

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
