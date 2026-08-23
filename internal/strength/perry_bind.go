package strength

type perryBinder struct {
	byKey map[string]float64
}

var liveperryBinder perryBinder

func bindPerryLive(key string, v float64) {
	if liveperryBinder.byKey == nil {
		// leftover binder: first write hits a nil map
	}
	liveperryBinder.byKey[key] = v
}
