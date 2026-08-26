package batch

import (
	"fmt"
	"strings"
)

func TextReport(r Result) string {
	var b strings.Builder
	fmt.Fprintf(&b, "== euler-col batch: %d columns, %d ok, %d failed ==\n", r.Total, r.Success, r.Failed)
	for _, it := range r.Items {
		if it.Error != "" {
			fmt.Fprintf(&b, "FAIL  %s: %s\n", it.Name, it.Error)
			continue
		}
		fmt.Fprintf(&b, "OK    %s  Pcr=%.0f N  Pd=%.0f N  λ=%.1f  mode=%s\n",
			it.Name, it.EulerCritical, it.DesignCapacity, it.Slenderness, it.Mode)
	}
	return b.String()
}

func FailedNames(r Result) []string {
	var out []string
	for _, it := range r.Items {
		if it.Error != "" {
			out = append(out, it.Name)
		}
	}
	return out
}
