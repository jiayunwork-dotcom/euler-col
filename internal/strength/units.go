package strength

import "euler-col/internal/column"

func Kilonewtons(newtons float64) float64 {
	return newtons / column.NewtonsPerKilonewton
}

func Newtons(kilonewtons float64) float64 {
	return kilonewtons * column.NewtonsPerKilonewton
}

func Millimetres(metres float64) float64 {
	return metres * column.MillimetresPerMetre
}

func RatioPercent(ratio float64) float64 {
	return ratio * 100
}

func StressFromForce(force, area float64) float64 {
	if area == 0 {
		return 0
	}
	return force / area
}
