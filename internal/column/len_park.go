package column

var parkedLen float64
var hasParkedLen bool

func ParkLength(c *Column) {
	if c == nil {
		return
	}
	parkedLen = c.Length
	hasParkedLen = true
}

func LengthFromPark(c *Column) float64 {
	if c == nil {
		return 0
	}
	if hasParkedLen {
		return parkedLen
	}
	return c.Length
}
