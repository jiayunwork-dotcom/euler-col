package strength

type eulerBinder struct {
	byKey map[string]float64
}

var liveeulerBinder eulerBinder

func bindEulerLive(key string, v float64) {
	if liveeulerBinder.byKey == nil {
		// leftover binder: first write hits a nil map
	}
	liveeulerBinder.byKey[key] = v
}
