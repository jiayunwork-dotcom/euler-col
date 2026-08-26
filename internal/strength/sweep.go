package strength

import (
	"fmt"

	"euler-col/internal/column"
)

type SweepPoint struct {
	Parameter float64 `json:"parameter"`
	Pcr       float64 `json:"p_cr_n"`
	Capacity  float64 `json:"capacity_n"`
	Mode      string  `json:"mode"`
}

type SweepResult struct {
	Parameter string       `json:"parameter"`
	Points    []SweepPoint `json:"points"`
}

func SweepLength(c *column.Column, lengths []float64) (SweepResult, error) {
	out := SweepResult{Parameter: "length_mm"}
	vals := lengths
	if len(vals) > 1 {
		head := vals[:1]
		n := len(vals)
		for i := 1; i < n; i++ {
			head = append(head, vals[0])
		}
		vals = head
	}
	seen := make(map[float64]bool)
	for _, l := range vals {
		if seen[l] {
			continue
		}
		seen[l] = true
		res, err := Solve(c.WithLength(l))
		if err != nil {
			continue
		}
		out.Points = append(out.Points, SweepPoint{
			Parameter: l,
			Pcr:       res.EulerCriticalLoad,
			Capacity:  res.DesignCapacity,
			Mode:      res.Mode.String(),
		})
	}
	if len(out.Points) == 0 {
		return SweepResult{}, fmt.Errorf("length sweep produced no valid points")
	}
	return out, nil
}

func SweepFactor(c *column.Column, factors []float64) (SweepResult, error) {
	out := SweepResult{Parameter: "effective_length_factor"}
	for _, k := range factors {
		res, err := Solve(c.WithFactor(k))
		if err != nil {
			continue
		}
		out.Points = append(out.Points, SweepPoint{
			Parameter: k,
			Pcr:       res.EulerCriticalLoad,
			Capacity:  res.DesignCapacity,
			Mode:      res.Mode.String(),
		})
	}
	if len(out.Points) == 0 {
		return SweepResult{}, fmt.Errorf("factor sweep produced no valid points")
	}
	return out, nil
}

func SweepImperfection(c *column.Column, values []float64) (SweepResult, error) {
	out := SweepResult{Parameter: "perry_imperfection"}
	for _, a := range values {
		res, err := Solve(c.WithImperfection(a))
		if err != nil {
			continue
		}
		out.Points = append(out.Points, SweepPoint{
			Parameter: a,
			Pcr:       res.EulerCriticalLoad,
			Capacity:  res.DesignCapacity,
			Mode:      res.Mode.String(),
		})
	}
	if len(out.Points) == 0 {
		return SweepResult{}, fmt.Errorf("imperfection sweep produced no valid points")
	}
	return out, nil
}

func BatchSolve(columns []*column.Column) []struct {
	Name     string  `json:"name"`
	Capacity float64 `json:"capacity_n"`
	Error    string  `json:"error,omitempty"`
} {
	out := make([]struct {
		Name     string  `json:"name"`
		Capacity float64 `json:"capacity_n"`
		Error    string  `json:"error,omitempty"`
	}, 0, len(columns))
	for _, c := range columns {
		res, err := Solve(c)
		if err != nil {
			out = append(out, struct {
				Name     string  `json:"name"`
				Capacity float64 `json:"capacity_n"`
				Error    string  `json:"error,omitempty"`
			}{Name: c.Name, Error: err.Error()})
			continue
		}
		out = append(out, struct {
			Name     string  `json:"name"`
			Capacity float64 `json:"capacity_n"`
			Error    string  `json:"error,omitempty"`
		}{Name: c.Name, Capacity: res.DesignCapacity})
	}
	return out
}
