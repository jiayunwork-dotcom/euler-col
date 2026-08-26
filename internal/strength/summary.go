package strength

import (
	"fmt"

	"euler-col/internal/column"
)

type Summary struct {
	ColumnName string
	Text       string
}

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
