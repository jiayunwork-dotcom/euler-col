package column

import "encoding/json"

// Marshal 把算例编码为紧凑 JSON 字节。
//
// 输出的字段顺序与输入 JSON 的 tag 顺序一致，便于用户回显与存档。
func (c *Column) Marshal() ([]byte, error) {
	return json.Marshal(c)
}

// MarshalIndent 把算例编码为带缩进的 JSON 字节。
func (c *Column) MarshalIndent() ([]byte, error) {
	return json.MarshalIndent(c, "", "  ")
}

// ToJSON 返回算例的缩进 JSON 字符串。
// 编码失败时返回空串；正常路径下不会失败，因为 Column 字段全为
// 值类型且已通过校验。
func (c *Column) ToJSON() string {
	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return ""
	}
	return string(data)
}

// Equal 报告两个算例的数值字段是否在容差内相等。
//
// 用于测试与交叉规则核对：派生算例只改一个字段时，其余字段应保持
// 相等。容差为相对容差 1e-12。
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

// relEqual 报告 a、b 在相对容差 1e-12 内相等。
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
