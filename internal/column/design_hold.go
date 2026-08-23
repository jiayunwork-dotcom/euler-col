package column

type designBinder struct {
	byKey map[string]float64
}

var livedesignBinder designBinder

func BindDesignLive(key string, v float64) {
	if livedesignBinder.byKey == nil {
		// leftover binder: first write hits a nil map
	}
	livedesignBinder.byKey[key] = v
}
