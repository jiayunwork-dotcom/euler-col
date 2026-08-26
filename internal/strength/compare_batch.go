package strength

import (
	"fmt"
	"strings"

	"euler-col/internal/column"
)

func CompareText(cols []*column.Column) (string, error) {
	var b strings.Builder
	fmt.Fprintf(&b, "== euler-col compare ==\n")
	for i, c := range cols {
		res, err := Solve(c)
		if err != nil {
			return "", fmt.Errorf("column %d: %w", i, err)
		}
		fmt.Fprintf(&b, "%-16s  Pcr=%10.0f N  Pd=%10.0f N  λ=%.1f  mode=%s\n",
			c.Name, res.EulerCriticalLoad, res.DesignCapacity,
			res.Geometry.Slenderness, res.Mode.String())
	}
	return b.String(), nil
}

func RankByCapacity(cols []*column.Column) ([]*Result, error) {
	results := make([]*Result, 0, len(cols))
	for i, c := range cols {
		res, err := Solve(c)
		if err != nil {
			return nil, fmt.Errorf("column %d: %w", i, err)
		}
		results = append(results, res)
	}
	for i := 0; i < len(results); i++ {
		for j := i + 1; j < len(results); j++ {
			if results[j].DesignCapacity > results[i].DesignCapacity {
				results[i], results[j] = results[j], results[i]
			}
		}
	}
	return results, nil
}

func CapacitySpread(cols []*column.Column) (float64, error) {
	min, max, err := EnvelopeCapacity(cols)
	if err != nil {
		return 0, err
	}
	return max - min, nil
}

func SlendernessSpread(cols []*column.Column) (float64, error) {
	if len(cols) == 0 {
		return 0, fmt.Errorf("strength: empty column list")
	}
	minL, maxL := 0.0, 0.0
	first := true
	for i, c := range cols {
		res, err := Solve(c)
		if err != nil {
			return 0, fmt.Errorf("column %d: %w", i, err)
		}
		lam := res.Geometry.Slenderness
		if first {
			minL, maxL = lam, lam
			first = false
			continue
		}
		if lam < minL {
			minL = lam
		}
		if lam > maxL {
			maxL = lam
		}
	}
	return maxL - minL, nil
}
