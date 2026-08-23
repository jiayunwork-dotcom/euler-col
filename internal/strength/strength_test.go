package strength

import (
	"math"
	"testing"

	"euler-col/internal/column"
)

// pinned returns a pinned IPE200 column (long column region).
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

// within reports whether a is within tol of b (relative).
func within(a, b, tol float64) bool {
	return math.Abs(a-b) <= tol*math.Abs(b)
}

// TestEulerPinnedMatchesFormula verifies Pcr=π²EI/L² for pinned ends K=1.
// Pinned ends must match the exact Euler formula.
func TestEulerPinnedMatchesFormula(t *testing.T) {
	c := pinned()
	res, err := Solve(c)
	if err != nil {
		t.Fatalf("Solve 失败: %v", err)
	}
	want := math.Pi * math.Pi * 210000 * 1.42e6 / (3000 * 3000)
	if !within(res.EulerCriticalLoad, want, 1e-9) {
		t.Errorf("Pcr=%.6f，期望 π²EI/L²=%.6f", res.EulerCriticalLoad, want)
	}
	// Analytic reference: Pcr ≈ 327012.892 N
	if math.Abs(res.EulerCriticalLoad-327012.892) > 0.5 {
		t.Errorf("Pcr=%.3f N，期望约 327012.892 N", res.EulerCriticalLoad)
	}
}

// TestEulerLengthDoublingQuarter verifies doubling L quarters Pcr.
// This is a cross-rule expectation from the spec.
func TestEulerLengthDoublingQuarter(t *testing.T) {
	base := pinned()
	derived := base.WithLength(base.Length * 2)
	bRes, err := Solve(base)
	if err != nil {
		t.Fatalf("基准求解失败: %v", err)
	}
	dRes, err := Solve(derived)
	if err != nil {
		t.Fatalf("派生求解失败: %v", err)
	}
	want := bRes.EulerCriticalLoad / 4
	if !within(dRes.EulerCriticalLoad, want, 1e-9) {
		t.Errorf("L×2 后 Pcr=%.6f，期望 Pcr/4=%.6f", dRes.EulerCriticalLoad, want)
	}
}

// TestEulerFactorDoublingQuarter verifies K 1→2 quarters Pcr.
// This is a cross-rule expectation from the spec.
func TestEulerFactorDoublingQuarter(t *testing.T) {
	base := pinned()
	derived := base.WithFactor(2)
	bRes, err := Solve(base)
	if err != nil {
		t.Fatalf("基准求解失败: %v", err)
	}
	dRes, err := Solve(derived)
	if err != nil {
		t.Fatalf("派生求解失败: %v", err)
	}
	want := bRes.EulerCriticalLoad / 4
	if !within(dRes.EulerCriticalLoad, want, 1e-9) {
		t.Errorf("K 1→2 后 Pcr=%.6f，期望 Pcr/4=%.6f", dRes.EulerCriticalLoad, want)
	}
}

// TestEulerInertiaDoublingDouble verifies doubling I doubles Pcr.
// This is a cross-rule expectation from the spec.
func TestEulerInertiaDoublingDouble(t *testing.T) {
	base := pinned()
	derived := base.WithInertia(base.MomentInertia * 2)
	bRes, err := Solve(base)
	if err != nil {
		t.Fatalf("基准求解失败: %v", err)
	}
	dRes, err := Solve(derived)
	if err != nil {
		t.Fatalf("派生求解失败: %v", err)
	}
	want := bRes.EulerCriticalLoad * 2
	if !within(dRes.EulerCriticalLoad, want, 1e-9) {
		t.Errorf("I×2 后 Pcr=%.6f，期望 Pcr×2=%.6f", dRes.EulerCriticalLoad, want)
	}
}

// TestPerryImperfectionFreeReturnsEuler verifies a=0 returns Euler below yield.
// With a=0 and no yield exceeded the capacity must equal Pcr.
func TestPerryImperfectionFreeReturnsEuler(t *testing.T) {
	c := pinned().WithImperfection(0)
	res, err := Solve(c)
	if err != nil {
		t.Fatalf("Solve 失败: %v", err)
	}
	if !within(res.DesignCapacity, res.EulerCriticalLoad, 1e-9) {
		t.Errorf("a=0 时 Pdesign=%.6f，期望等于 Pcr=%.6f", res.DesignCapacity, res.EulerCriticalLoad)
	}
	if res.Mode != ModeEuler {
		t.Errorf("长柱 a=0 模式应 euler，got %s", res.Mode)
	}
}

// TestPerryDefectReducesCapacity verifies the defect lowers capacity below Pcr.
// Defects must always reduce the capacity below Pcr.
func TestPerryDefectReducesCapacity(t *testing.T) {
	res, err := Solve(pinned())
	if err != nil {
		t.Fatalf("Solve 失败: %v", err)
	}
	if res.DesignCapacity >= res.EulerCriticalLoad {
		t.Errorf("带缺陷承载力 Pdesign=%.6f 应小于 Pcr=%.6f", res.DesignCapacity, res.EulerCriticalLoad)
	}
	if res.Mode != ModePerry {
		t.Errorf("长柱带缺陷模式应 perry，got %s", res.Mode)
	}
	// Analytic reference: Pdesign ≈ 304886.107 N
	if math.Abs(res.DesignCapacity-304886.107) > 1.0 {
		t.Errorf("Pdesign=%.3f N，期望约 304886.107 N", res.DesignCapacity)
	}
}

// TestShortColumnYieldControlled verifies short columns are yield controlled.
// Euler on a short column far exceeds yield; the correct answer caps at fy.
func TestShortColumnYieldControlled(t *testing.T) {
	c := pinned().WithLength(1500)
	res, err := Solve(c)
	if err != nil {
		t.Fatalf("Solve 失败: %v", err)
	}
	if res.Mode != ModeYield {
		t.Errorf("短柱模式应 yield，got %s", res.Mode)
	}
	wantStress := 235.0
	if math.Abs(res.DesignStress-wantStress) > 1e-9 {
		t.Errorf("短柱设计应力=%.6f MPa，期望屈服强度 fy=%.6f MPa", res.DesignStress, wantStress)
	}
	if res.DesignStress >= res.Geometry.EulerStress {
		t.Errorf("设计应力 %.6f 不应超过欧拉应力 %.6f（短柱不该用欧拉超屈服值）",
			res.DesignStress, res.Geometry.EulerStress)
	}
	wantCapacity := 235.0 * 2850
	if math.Abs(res.DesignCapacity-wantCapacity) > 0.5 {
		t.Errorf("短柱折减承载力=%.6f N，期望 fy·A=%.6f N", res.DesignCapacity, wantCapacity)
	}
	if res.Geometry.EulerStress <= res.Column.YieldStrength {
		t.Errorf("测试前提失效：短柱欧拉应力 %.6f 应高于屈服强度 235", res.Geometry.EulerStress)
	}
}

// TestSolveRejectsInvalidInput verifies Solve errors on invalid input.
func TestSolveRejectsInvalidInput(t *testing.T) {
	cases := []struct {
		name string
		c    *column.Column
	}{
		{"nil", nil},
		{"length zero", pinned().WithLength(0)},
		{"inertia negative", pinned().WithInertia(-10)},
		{"factor zero", pinned().WithFactor(0)},
		{"modulus zero", pinned().WithModulus(0)},
	}
	for _, tc := range cases {
		if _, err := Solve(tc.c); err == nil {
			t.Errorf("%s: 期望 error，got nil", tc.name)
		}
	}
}

// TestModeStrings verifies mode string identifiers.
func TestModeStrings(t *testing.T) {
	if ModeYield.String() != "yield" {
		t.Errorf("ModeYield.String()=%q，期望 yield", ModeYield.String())
	}
	if ModeEuler.String() != "euler" {
		t.Errorf("ModeEuler.String()=%q，期望 euler", ModeEuler.String())
	}
	if ModePerry.String() != "perry" {
		t.Errorf("ModePerry.String()=%q，期望 perry", ModePerry.String())
	}
}

// TestModeOfDefectOnlyChangesLongLabel verifies the defect only relabels long columns:
// short columns stay yield regardless of a.
func TestModeOfDefectOnlyChangesLongLabel(t *testing.T) {
	longModeZero := ModeOf(100, 235, 150, 90, 0)
	longModePos := ModeOf(100, 235, 150, 90, 0.002)
	if longModeZero != ModeEuler {
		t.Errorf("长柱 a=0 应 euler，got %s", longModeZero)
	}
	if longModePos != ModePerry {
		t.Errorf("长柱 a>0 应 perry，got %s", longModePos)
	}
	shortModeZero := ModeOf(400, 235, 60, 90, 0)
	shortModePos := ModeOf(400, 235, 60, 90, 0.002)
	if shortModeZero != ModeYield {
		t.Errorf("短柱 a=0 应 yield，got %s", shortModeZero)
	}
	if shortModePos != ModeYield {
		t.Errorf("短柱 a>0 应 yield，got %s", shortModePos)
	}
}

// TestReductionFactorInUnitRange verifies the reduction factor is within (0,1].
func TestReductionFactorInUnitRange(t *testing.T) {
	for _, c := range []*column.Column{
		pinned(),
		pinned().WithLength(1500),
		pinned().WithImperfection(0),
		pinned().WithFactor(2),
	} {
		res, err := Solve(c)
		if err != nil {
			t.Fatalf("Solve 失败: %v", err)
		}
		f := res.ReductionFactor()
		if f <= 0 || f > 1+1e-9 {
			t.Errorf("折减系数=%.6f，期望在 (0,1]", f)
		}
	}
}

// TestPerryStressNeverExceedsMin verifies PerryStress never exceeds min(fy,σe).
func TestPerryStressNeverExceedsMin(t *testing.T) {
	etas := []float64{0, 0.05, 0.5, 2.0}
	sigmas := []float64{50, 100, 200, 500}
	for _, fy := range []float64{235, 355} {
		for _, eta := range etas {
			for _, sig := range sigmas {
				got := PerryStress(fy, sig, eta)
				limit := fy
				if sig < limit {
					limit = sig
				}
				if got > limit+1e-9 {
					t.Errorf("PerryStress(fy=%v, σe=%v, η=%v)=%v 超过 min(fy,σe)=%v",
						fy, sig, eta, got, limit)
				}
			}
		}
	}
}
