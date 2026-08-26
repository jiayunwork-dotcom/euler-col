package batch

import (
	"testing"

	"euler-col/internal/column"
)

func pinned() *column.Column {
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

func TestRunColumnsBatch(t *testing.T) {
	r := RunColumns([]*column.Column{pinned()})
	if r.Success != 1 || r.Failed != 0 {
		t.Fatalf("RunColumns() success=%d failed=%d", r.Success, r.Failed)
	}
	if r.Items[0].DesignCapacity <= 0 {
		t.Fatalf("capacity = %v", r.Items[0].DesignCapacity)
	}
}

func TestValidateColumns(t *testing.T) {
	if err := ValidateColumns([]*column.Column{pinned()}); err != nil {
		t.Fatal(err)
	}
}
