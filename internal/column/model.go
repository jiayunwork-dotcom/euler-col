// Package column 定义轴压杆的输入模型、JSON 解析、物理校验与几何量。
//
// 一个算例描述一根理想化的等截面直杆：长度、绕失稳轴的截面惯性矩、
// 截面积、弹性模量、屈服强度、端部约束系数 K 与 Perry 初始缺陷系数 a。
// 所有长度与几何量使用毫米（mm），应力使用 MPa（N/mm²），因此欧拉
// 临界载荷与折减承载力以牛顿（N）为单位。单位全部按 mm/N 体系输入，
// 无需换算因子。
package column

import (
	"errors"
	"fmt"
	"math"
	"strings"
)

// Column 是一根轴压杆的完整描述。
//
// 失稳方向取弱轴（绕截面惯性矩最小的轴），K 为端部约束系数：
// K=0.5 两端固接、K=0.7 一端固一端铰、K=1.0 两端铰、K=2.0 一端
// 固一端自由。Perry 缺陷系数 a 只参与长柱（λ > λ0）的折减，取 0
// 表示无初始缺陷、承载力回到欧拉结果。
type Column struct {
	// Name 是算例名称，仅用于展示，可省略。
	Name string `json:"name,omitempty"`
	// Length 是杆长 L，单位 mm，必须为正。
	Length float64 `json:"length"`
	// MomentInertia 是绕失稳轴的截面惯性矩 I，单位 mm^4，必须为正。
	MomentInertia float64 `json:"moment_inertia"`
	// Area 是截面积 A，单位 mm^2，用于回转半径 r=sqrt(I/A)，必须为正。
	Area float64 `json:"area"`
	// ElasticModulus 是材料弹性模量 E，单位 MPa，必须为正。
	ElasticModulus float64 `json:"elastic_modulus"`
	// YieldStrength 是材料屈服强度 fy，单位 MPa，必须为正。
	YieldStrength float64 `json:"yield_strength"`
	// EffectiveLengthFactor 是端部约束系数 K，必须为正。
	EffectiveLengthFactor float64 `json:"effective_length_factor"`
	// PerryImperfection 是 Perry 缺陷系数 a，参与 η=a(λ-λ0)，必须非负。
	PerryImperfection float64 `json:"perry_imperfection"`
}

// CommonSection 是一组预先标定的常见型钢截面，供构造算例与演示使用。
// 数据取 IPE 系列弱轴（y 轴）惯性矩与面积，工程上常直接用于弱轴失稳核算。
type CommonSection struct {
	// Name 是截面名称，如 "IPE200"。
	Name string
	// Inertia 是弱轴惯性矩 Iy，单位 mm^4。
	Inertia float64
	// Area 是截面积，单位 mm^2。
	Area float64
}

// Sections 是内置的常用 IPE 型钢截面表。
//
// 值与欧洲 IPE 型钢目录一致，弱轴失稳（绕 y 轴）核算时直接取用：
// 不用再单独翻手册查 Iy 与 A。
var Sections = []CommonSection{
	{"IPE100", 1.58e5, 1030},
	{"IPE120", 2.77e5, 1320},
	{"IPE140", 4.49e5, 1640},
	{"IPE160", 6.83e5, 2010},
	{"IPE180", 1.01e6, 2390},
	{"IPE200", 1.42e6, 2850},
	{"IPE220", 2.05e6, 3340},
	{"IPE240", 2.84e6, 3910},
	{"IPE270", 4.19e6, 4590},
	{"IPE300", 6.04e6, 5380},
	{"IPE330", 7.88e6, 6260},
	{"IPE360", 1.04e7, 7270},
	{"IPE400", 1.32e7, 8450},
	{"IPE450", 1.68e7, 9880},
	{"IPE500", 2.14e7, 11600},
	{"IPE550", 2.54e7, 13400},
	{"IPE600", 3.39e7, 15600},
}

// LookupSection 按名称查找内置截面；找不到时返回 false。
// 名称大小写不敏感，如 "ipe200" 与 "IPE200" 等价。
func LookupSection(name string) (CommonSection, bool) {
	for _, s := range Sections {
		if strings.EqualFold(s.Name, name) {
			return s, true
		}
	}
	return CommonSection{}, false
}

// EffectiveLength 返回有效长度 K·L，单位 mm。
func (c *Column) EffectiveLength() float64 {
	return c.EffectiveLengthFactor * c.Length
}

// RadiusOfGyration 返回截面回转半径 r=sqrt(I/A)，单位 mm。
// 调用方应保证 A>0；A=0 时返回 +Inf 或 NaN 交由校验拦截。
func (c *Column) RadiusOfGyration() float64 {
	return math.Sqrt(c.MomentInertia / c.Area)
}

// Slenderness 返回长细比 λ=K·L/r，无量纲。
//
// 长细比是判断短柱/长柱与控制模式的核心无量纲量：λ 小时杆件粗短，
// 承载能力受材料屈服限制；λ 大时杆件细长，受欧拉弹性屈曲控制。
// r 无法得到正值（截面积异常）时返回 error。
func (c *Column) Slenderness() (float64, error) {
	r := c.RadiusOfGyration()
	if r <= 0 || math.IsInf(r, 0) || math.IsNaN(r) {
		return 0, errors.New("回转半径 r 必须为正值（检查截面积 area 与惯性矩 moment_inertia）")
	}
	lam := c.EffectiveLength() / r
	if lam == 0 {
		return 0, errors.New("长细比 λ 必须 > 0（长度 length 为正时请检查截面积 area）")
	}
	if math.IsNaN(lam) || math.IsInf(lam, 0) {
		return 0, errors.New("长细比 λ 数值越界（输入过大或过小）")
	}
	return lam, nil
}

// LimitingSlenderness 返回极限长细比 λ0=π·sqrt(E/fy)。
//
// λ0 是欧拉临界应力恰好等于屈服强度时对应的长细比：λ<λ0 时欧拉
// 应力高于屈服强度，短柱由材料屈服控制；λ>λ0 时欧拉应力低于屈服
// 强度，进入弹性屈曲区，Perry 缺陷项开始起作用。
func (c *Column) LimitingSlenderness() float64 {
	return math.Pi * math.Sqrt(c.ElasticModulus/c.YieldStrength)
}

// EulerStress 返回长细比为 lam 时的欧拉临界应力 σe=π²E/λ²，单位 MPa。
// 该式与 Pcr=π²EI/(KL)² 等价，写成应力形式便于与屈服强度比较。
func (c *Column) EulerStress(lam float64) float64 {
	return math.Pi * math.Pi * c.ElasticModulus / (lam * lam)
}

// String 返回一行可读描述，便于在报表与日志中识别算例。
func (c *Column) String() string {
	name := c.Name
	if name == "" {
		name = "(未命名)"
	}
	return fmt.Sprintf("%s: L=%.0f mm, K=%.2f, I=%.4g mm^4, A=%.4g mm^2, E=%.0f MPa, fy=%.0f MPa, a=%.4f",
		name, c.Length, c.EffectiveLengthFactor, c.MomentInertia, c.Area,
		c.ElasticModulus, c.YieldStrength, c.PerryImperfection)
}
