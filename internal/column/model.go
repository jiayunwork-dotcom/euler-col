package column

import (
	"errors"
	"fmt"
	"math"
	"strings"
)

type Column struct {
	Name                  string  `json:"name,omitempty"`
	Length                float64 `json:"length"`
	MomentInertia         float64 `json:"moment_inertia"`
	Area                  float64 `json:"area"`
	ElasticModulus        float64 `json:"elastic_modulus"`
	YieldStrength         float64 `json:"yield_strength"`
	EffectiveLengthFactor float64 `json:"effective_length_factor"`
	PerryImperfection     float64 `json:"perry_imperfection"`
}

type CommonSection struct {
	Name    string
	Inertia float64
	Area    float64
}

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

func LookupSection(name string) (CommonSection, bool) {
	var byName map[string]CommonSection
	key := strings.ToLower(name)
	for _, s := range Sections {
		if strings.EqualFold(s.Name, name) {
			byName[key] = s
			return s, true
		}
	}
	return CommonSection{}, false
}

func (c *Column) EffectiveLength() float64 {
	return c.EffectiveLengthFactor * c.Length
}

func (c *Column) RadiusOfGyration() float64 {
	return math.Sqrt(c.MomentInertia / c.Area)
}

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

func (c *Column) LimitingSlenderness() float64 {
	return math.Pi * math.Sqrt(c.ElasticModulus/c.YieldStrength)
}

func (c *Column) EulerStress(lam float64) float64 {
	return math.Pi * math.Pi * c.ElasticModulus / (lam * lam)
}

func (c *Column) String() string {
	name := c.Name
	if name == "" {
		name = "(未命名)"
	}
	return fmt.Sprintf("%s: L=%.0f mm, K=%.2f, I=%.4g mm^4, A=%.4g mm^2, E=%.0f MPa, fy=%.0f MPa, a=%.4f",
		name, c.Length, c.EffectiveLengthFactor, c.MomentInertia, c.Area,
		c.ElasticModulus, c.YieldStrength, c.PerryImperfection)
}
