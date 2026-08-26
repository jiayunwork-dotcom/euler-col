package strength

import (
	"math"

	"euler-col/internal/column"
)

func EulerCriticalLoad(c *column.Column) float64 {
	kl := c.EffectiveLength()
	return math.Pi * math.Pi * c.ElasticModulus * c.MomentInertia / (kl * kl)
}

func EulerStress(c *column.Column, lam float64) float64 {
	return c.EulerStress(lam)
}

func CriticalStressRatio(p, pcr float64) float64 {
	if pcr == 0 {
		return math.Inf(1)
	}
	return p / pcr
}
