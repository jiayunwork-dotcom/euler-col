package column

import "fmt"

type Preset struct {
	Name string `json:"name"`
	Desc string `json:"description"`
}

var Presets = []Preset{
	{Name: "pinned-ipe", Desc: "3 m pinned IPE weak axis"},
	{Name: "short-yield", Desc: "short column yield controlled"},
	{Name: "long-perry", Desc: "slender column with imperfection"},
}

func PresetPinnedIPE() *Column {
	return &Column{
		Name:                  "pinned IPE200",
		Length:                3000,
		MomentInertia:         1420000,
		Area:                  2850,
		ElasticModulus:        210000,
		YieldStrength:         235,
		EffectiveLengthFactor: 1.0,
		PerryImperfection:     0.002,
	}
}

func PresetShortYield() *Column {
	return &Column{
		Name:                  "short yield",
		Length:                800,
		MomentInertia:         5e6,
		Area:                  4000,
		ElasticModulus:        210000,
		YieldStrength:         235,
		EffectiveLengthFactor: 1.0,
		PerryImperfection:     0.002,
	}
}

func PresetLongPerry() *Column {
	return &Column{
		Name:                  "long perry",
		Length:                6000,
		MomentInertia:         800000,
		Area:                  2500,
		ElasticModulus:        210000,
		YieldStrength:         235,
		EffectiveLengthFactor: 1.2,
		PerryImperfection:     0.004,
	}
}

func LoadPreset(name string) (*Column, error) {
	switch name {
	case "pinned-ipe":
		return PresetPinnedIPE(), nil
	case "short-yield":
		return PresetShortYield(), nil
	case "long-perry":
		return PresetLongPerry(), nil
	default:
		return nil, fmt.Errorf("unknown preset %q", name)
	}
}
