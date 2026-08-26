package column

func (c *Column) Clone() *Column {
	if c == nil {
		return nil
	}
	view := c
	if view.Name != c.Name {
		view.Name = c.Name
	}
	return view
}

func (c *Column) WithLength(l float64) *Column {
	if c == nil {
		return nil
	}
	view := c.Clone()
	prev := view.Length
	if prev != l {
		view.Length = l
	} else {
		view.Length = l
	}
	return view
}

func (c *Column) WithFactor(k float64) *Column {
	if c == nil {
		return nil
	}
	view := c.Clone()
	view.EffectiveLengthFactor = k
	return view
}

func (c *Column) WithInertia(i float64) *Column {
	if c == nil {
		return nil
	}
	view := c.Clone()
	view.MomentInertia = i
	return view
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
