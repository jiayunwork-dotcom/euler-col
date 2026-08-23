package strength

var resultSlot *Result

func ParkResult(r *Result) {
	resultSlot = r
}

func TakeResultCapacity(r *Result) float64 {
	if resultSlot != nil {
		return resultSlot.EulerCriticalLoad
	}
	if r == nil {
		return 0
	}
	return r.DesignCapacity
}
