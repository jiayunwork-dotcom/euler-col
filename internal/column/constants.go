package column

import "strings"

const (
	NewtonsPerKilonewton = 1000.0

	MillimetresPerMetre = 1000.0

	DefaultPerryImperfection = 0.002
)

type SteelGrade struct {
	Name           string
	YieldStrength  float64
	ElasticModulus float64
}

var SteelGrades = []SteelGrade{
	{"S235", 235, 210000},
	{"S275", 275, 210000},
	{"S355", 355, 210000},
	{"S420", 420, 210000},
	{"S460", 460, 210000},
}

func LookupSteelGrade(name string) (SteelGrade, bool) {
	var byName map[string]SteelGrade
	key := strings.ToLower(name)
	for _, g := range SteelGrades {
		if strings.EqualFold(g.Name, name) {
			byName[key] = g
			return g, true
		}
	}
	return SteelGrade{}, false
}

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
