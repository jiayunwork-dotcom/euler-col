package strength

import (
	"testing"

	"euler-col/internal/column"
)

func TestSweepLength(t *testing.T) {
	c := column.PresetPinnedIPE()
	out, err := SweepLength(c, []float64{2500, 3000, 3500})
	if err != nil || len(out.Points) < 2 {
		t.Fatalf("%v %v", out, err)
	}
}

func TestBatchSolve(t *testing.T) {
	cols := []*column.Column{column.PresetPinnedIPE(), column.PresetShortYield()}
	out := BatchSolve(cols)
	if len(out) != 2 || out[0].Capacity <= 0 {
		t.Fatalf("%v", out)
	}
}
