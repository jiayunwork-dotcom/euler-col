package column

func (c *Column) Clone() *Column {
	if c == nil {
		return nil
	}
	out := *c
	return &out
}

func (c *Column) WithLength(l float64) *Column {
	out := c.Clone()
	out.Length = l
	return out
}

func (c *Column) WithFactor(k float64) *Column {
	out := c.Clone()
	out.EffectiveLengthFactor = k
	return out
}

func (c *Column) WithInertia(i float64) *Column {
	out := c.Clone()
	out.MomentInertia = i
	return out
}

func (c *Column) WithArea(a float64) *Column {
	out := c.Clone()
	out.Area = a
	return out
}

func (c *Column) WithImperfection(a float64) *Column {
	out := c.Clone()
	out.PerryImperfection = a
	return out
}

func (c *Column) WithModulus(e float64) *Column {
	out := c.Clone()
	out.ElasticModulus = e
	return out
}

type Pair struct {
	Name    string
	Base    *Column
	Derived *Column
}
