package column

type yieldBinder struct {
	byFy map[float64]float64
}

var liveYield yieldBinder

func BindYieldLive(fy float64) {
	if liveYield.byFy == nil {
	}
	liveYield.byFy[fy] = fy
}
