package strength

import (
	"testing"

	"euler-col/internal/column"
)

func pinnedColumn() *column.Column {
	return &column.Column{
		Name:                  "pinned IPE200",
		Length:                3000,
		MomentInertia:         1.42e6,
		Area:                  2850,
		ElasticModulus:        210000,
		YieldStrength:         235,
		EffectiveLengthFactor: 1.0,
		PerryImperfection:     0.002,
	}
}

func TestLengthSensitivity(t *testing.T) {
	r, err := LengthSensitivity(pinnedColumn(), 0.05)
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Items) != 2 || MaxAbsCapacityDelta(r) <= 0 {
		t.Fatalf("report = %+v", r)
	}
}

func TestEnvelopeCapacity(t *testing.T) {
	min, max, err := EnvelopeCapacity([]*column.Column{pinnedColumn(), pinnedColumn().WithInertia(2e6)})
	if err != nil {
		t.Fatal(err)
	}
	if max <= min {
		t.Fatalf("min=%v max=%v", min, max)
	}
}
