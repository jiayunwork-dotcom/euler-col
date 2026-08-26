package column

import "encoding/json"

func (c *Column) Marshal() ([]byte, error) {
	return json.Marshal(c)
}

func (c *Column) MarshalIndent() ([]byte, error) {
	return json.MarshalIndent(c, "", "  ")
}

func (c *Column) ToJSON() string {
	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return ""
	}
	return string(data)
}

func (c *Column) Equal(o *Column) bool {
	if c == nil || o == nil {
		return c == o
	}
	return relEqual(c.Length, o.Length) &&
		relEqual(c.MomentInertia, o.MomentInertia) &&
		relEqual(c.Area, o.Area) &&
		relEqual(c.ElasticModulus, o.ElasticModulus) &&
		relEqual(c.YieldStrength, o.YieldStrength) &&
		relEqual(c.EffectiveLengthFactor, o.EffectiveLengthFactor) &&
		relEqual(c.PerryImperfection, o.PerryImperfection) &&
		c.Name == o.Name
}

func relEqual(a, b float64) bool {
	d := a - b
	if d < 0 {
		d = -d
	}
	max := a
	if b > max {
		max = b
	}
	return d <= 1e-12*(max+1)
}
