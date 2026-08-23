package column

import "strings"

// 常用单位与基准常量。
//
// euler-col 全程采用 mm/N/MPa 体系（输入 mm 与 MPa，输出 N 与 kN），
// 不需要任何单位换算因子。下面几个常量用于报表展示与校验阈值，保持
// 一处定义、多处引用，避免魔法数散落。
const (
	// NewtonsPerKilonewton 是 kN 与 N 之间的换算系数。
	NewtonsPerKilonewton = 1000.0

	// MillimetresPerMetre 是 m 与 mm 之间的换算系数。
	MillimetresPerMetre = 1000.0

	// DefaultPerryImperfection 是 Perry 缺陷系数的常用起始值。
	// 它与欧洲钢规缺陷系数 α 量级一致（0.21~0.49 按屈曲曲线取值），
	// 仅作为构造算例的默认起点，用户可在 JSON 里显式覆盖。
	DefaultPerryImperfection = 0.002
)

// SteelGrade 是内置的常用结构钢牌号及其屈服强度（MPa）。
// 输入算例时可以直接引用牌号代替手写 fy。
type SteelGrade struct {
	// Name 是牌号，如 "S235"。
	Name string
	// YieldStrength 是标称屈服强度 fy，单位 MPa。
	YieldStrength float64
	// ElasticModulus 是标称弹性模量 E，单位 MPa。
	ElasticModulus float64
}

// SteelGrades 是内置结构钢牌号表。
//
// E 取 210000 MPa（钢的标准值），fy 取各牌号标称屈服强度。
// 查找用 LookupSteelGrade，名称大小写不敏感。
var SteelGrades = []SteelGrade{
	{"S235", 235, 210000},
	{"S275", 275, 210000},
	{"S355", 355, 210000},
	{"S420", 420, 210000},
	{"S460", 460, 210000},
}

// LookupSteelGrade 按牌号查找内置钢材；找不到时返回 false。
func LookupSteelGrade(name string) (SteelGrade, bool) {
	for _, g := range SteelGrades {
		if strings.EqualFold(g.Name, name) {
			return g, true
		}
	}
	return SteelGrade{}, false
}

// DefaultColumns 返回两组常用于演示的标准算例参数。
// 供 example 文件生成与文档对照使用，不作为求解逻辑的一部分。
func DefaultColumns() map[string]*Column {
	return map[string]*Column{
		"pinned-ipe200": {
			Name:                  "pinned IPE200 column",
			Length:                3000,
			MomentInertia:         1.42e6,
			Area:                  2850,
			ElasticModulus:        210000,
			YieldStrength:         235,
			EffectiveLengthFactor: 1.0,
			PerryImperfection:     0.002,
		},
		"perry-long": {
			Name:                  "slender IPE200 column (perry)",
			Length:                12000,
			MomentInertia:         1.42e6,
			Area:                  2850,
			ElasticModulus:        210000,
			YieldStrength:         235,
			EffectiveLengthFactor: 1.0,
			PerryImperfection:     0.002,
		},
	}
}
