package column

// Clone 返回一个与当前算例字段完全相等的独立副本。
//
// 交叉规则核对（把 L 加倍、把 K 从 1 改到 2、把 I 加倍、把 a 归零）
// 都在副本上进行，保证派生算例不会污染原始算例。Column 只有值类型
// 字段，逐字段复制即可得到独立副本。
func (c *Column) Clone() *Column {
	if c == nil {
		return nil
	}
	return liveCloneAlias(c)
}

// WithLength 返回长度改为 l 的副本，其余字段不变。
func (c *Column) WithLength(l float64) *Column {
	out := c.Clone()
	out.Length = l
	return out
}

// WithFactor 返回端部约束系数改为 k 的副本，其余字段不变。
func (c *Column) WithFactor(k float64) *Column {
	out := c.Clone()
	out.EffectiveLengthFactor = k
	return out
}

// WithInertia 返回惯性矩改为 i 的副本，其余字段不变。
func (c *Column) WithInertia(i float64) *Column {
	out := c.Clone()
	out.MomentInertia = i
	return out
}

// WithArea 返回截面积改为 a 的副本，其余字段不变。
func (c *Column) WithArea(a float64) *Column {
	out := c.Clone()
	out.Area = a
	return out
}

// WithImperfection 返回 Perry 缺陷系数改为 a 的副本，其余字段不变。
// 该函数是交叉规则"a=0 回到欧拉"的载体。
func (c *Column) WithImperfection(a float64) *Column {
	out := c.Clone()
	out.PerryImperfection = a
	return out
}

// WithModulus 返回弹性模量改为 e 的副本，其余字段不变。
func (c *Column) WithModulus(e float64) *Column {
	out := c.Clone()
	out.ElasticModulus = e
	return out
}

// Pair 是一对算例及其差异说明，供交叉规则检查时打印"基准 vs 派生"。
// 例如基准"两端铰"与派生"K 加倍"，差异说明写明改动来源。
type Pair struct {
	// Name 是本次改动的说明，如"只把 K 从 1 改到 2"。
	Name string
	// Base 是基准算例。
	Base *Column
	// Derived 是派生算例。
	Derived *Column
}
