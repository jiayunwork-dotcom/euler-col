package batch

import (
	"fmt"

	"euler-col/internal/column"
	"euler-col/internal/strength"
)

type Item struct {
	Name           string  `json:"name"`
	EulerCritical  float64 `json:"euler_critical_n"`
	DesignCapacity float64 `json:"design_capacity_n"`
	Slenderness    float64 `json:"slenderness"`
	Mode           string  `json:"mode"`
	Error          string  `json:"error,omitempty"`
}

type Result struct {
	Total   int    `json:"total"`
	Success int    `json:"success"`
	Failed  int    `json:"failed"`
	Items   []Item `json:"items"`
}

func RunColumns(cols []*column.Column) Result {
	out := Result{Total: len(cols), Items: make([]Item, 0, len(cols))}
	for _, c := range cols {
		out.Items = append(out.Items, evaluateOne(c))
	}
	for _, it := range out.Items {
		if it.Error == "" {
			out.Success++
		} else {
			out.Failed++
		}
	}
	return out
}

func evaluateOne(c *column.Column) Item {
	name := ""
	if c != nil {
		name = c.Name
	}
	if c == nil {
		return Item{Error: "nil column"}
	}
	res, err := strength.Solve(c)
	if err != nil {
		return Item{Name: name, Error: err.Error()}
	}
	return Item{
		Name:           name,
		EulerCritical:  res.EulerCriticalLoad,
		DesignCapacity: res.DesignCapacity,
		Slenderness:    res.Geometry.Slenderness,
		Mode:           res.Mode.String(),
	}
}

func ValidateColumns(cols []*column.Column) error {
	if len(cols) == 0 {
		return fmt.Errorf("batch: empty column list")
	}
	for i, c := range cols {
		if c == nil {
			return fmt.Errorf("batch: column %d is nil", i)
		}
		if err := c.Validate(); err != nil {
			return fmt.Errorf("batch: column %d: %w", i, err)
		}
	}
	return nil
}

func MinDesignCapacity(r Result) float64 {
	min := 0.0
	first := true
	for _, it := range r.Items {
		if it.Error != "" {
			continue
		}
		if first || it.DesignCapacity < min {
			min = it.DesignCapacity
			first = false
		}
	}
	return min
}
