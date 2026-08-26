package strength

import (
	"math"
	"testing"
)

func TestEulerModeHarmonicSquares(t *testing.T) {
	c := pinned()
	if err := HarmonicSquaresHold(c, 5); err != nil {
		t.Fatalf("HarmonicSquaresHold: %v", err)
	}
	if err := FundamentalMatchesSolve(c); err != nil {
		t.Fatalf("FundamentalMatchesSolve: %v", err)
	}
	p2, err := EulerModeLoad(c, 2)
	if err != nil {
		t.Fatal(err)
	}
	p1, err := EulerModeLoad(c, 1)
	if err != nil {
		t.Fatal(err)
	}
	if !within(p2, 4*p1, 1e-12) {
		t.Errorf("P2=%.6g 期望 4 P1=%.6g", p2, 4*p1)
	}
}

func TestEulerModeRejectsNonPositive(t *testing.T) {
	_, err := EulerModeLoad(pinned(), 0)
	if err == nil {
		t.Fatal("n=0 应报错")
	}
	ratio, err := ModeLoadRatio(3, 1)
	if err != nil {
		t.Fatal(err)
	}
	if ratio != 9 {
		t.Errorf("P3/P1 期望 9，得到 %v", ratio)
	}
}

func TestHalfWaveLengthSplitsKL(t *testing.T) {
	c := pinned()
	l1, err := HalfWaveLength(c, 1)
	if err != nil {
		t.Fatal(err)
	}
	l2, err := HalfWaveLength(c, 2)
	if err != nil {
		t.Fatal(err)
	}
	if !within(l1, c.EffectiveLength(), 1e-12) {
		t.Errorf("一阶半波长=%.6g 期望 KL=%.6g", l1, c.EffectiveLength())
	}
	if !within(l2, l1/2, 1e-12) {
		t.Errorf("二阶半波长=%.6g 期望 KL/2=%.6g", l2, l1/2)
	}
}

func TestJohnsonContinuousAtTransition(t *testing.T) {
	c := pinned()
	lamC, err := JohnsonTransitionSlenderness(c)
	if err != nil {
		t.Fatal(err)
	}
	sigmaJ, err := JohnsonStress(c.YieldStrength, c.ElasticModulus, lamC)
	if err != nil {
		t.Fatal(err)
	}
	sigmaE := c.EulerStress(lamC)
	if !within(sigmaJ, sigmaE, 1e-9) {
		t.Errorf("过渡点 Johnson=%.6g 欧拉=%.6g", sigmaJ, sigmaE)
	}
	if !within(sigmaJ, c.YieldStrength/2, 1e-9) {
		t.Errorf("过渡点应力=%.6g 期望 fy/2=%.6g", sigmaJ, c.YieldStrength/2)
	}
}

func TestJohnsonBelowEulerInIntermediate(t *testing.T) {
	c := pinned().WithLength(2500)
	ok, err := JohnsonBelowEulerWhenIntermediate(c)
	if err != nil {
		t.Fatal(err)
	}
	if !ok {
		t.Fatal("中间柱 Johnson 应低于欧拉")
	}
	if err := JohnsonNeverExceedsYield(c); err != nil {
		t.Fatal(err)
	}
	cmp, err := CompareJohnsonEuler(c)
	if err != nil {
		t.Fatal(err)
	}
	if !cmp.InJohnson {
		t.Fatalf("L=2500 应落入 Johnson 区，λ=%.4g λc=%.4g", cmp.Slenderness, cmp.Transition)
	}
	if cmp.Johnson >= cmp.Euler {
		t.Errorf("Johnson=%.6g 应 < 欧拉=%.6g", cmp.Johnson, cmp.Euler)
	}
}

func TestJohnsonFallsBackToEulerWhenSlender(t *testing.T) {
	c := pinned().WithLength(8000)
	cmp, err := CompareJohnsonEuler(c)
	if err != nil {
		t.Fatal(err)
	}
	if cmp.InJohnson {
		t.Fatalf("细长柱不应在 Johnson 区 λ=%.4g λc=%.4g", cmp.Slenderness, cmp.Transition)
	}
	if !within(cmp.Johnson, cmp.Euler, 1e-9) {
		t.Errorf("细长柱 Johnson=%.6g 应等于欧拉=%.6g", cmp.Johnson, cmp.Euler)
	}
}

func TestChiPlateauAndEulerCap(t *testing.T) {
	if err := ChiRespectsEulerCap(0.21, 0.15); err != nil {
		t.Fatal(err)
	}
	if err := ChiRespectsEulerCap(0.21, 1.2); err != nil {
		t.Fatal(err)
	}
	chi, err := Chi(0.21, 0.1)
	if err != nil {
		t.Fatal(err)
	}
	if chi != 1 {
		t.Errorf("λ̄=0.1 期望 χ=1，得到 %v", chi)
	}
	chiLong, err := Chi(0.34, 2.0)
	if err != nil {
		t.Fatal(err)
	}
	if chiLong > 1/(2.0*2.0)+1e-12 {
		t.Errorf("χ=%.6g 超过 1/λ̄²=0.25", chiLong)
	}
}

func TestChiCapacityNeverAboveYield(t *testing.T) {
	c := pinned()
	pc, err := ChiCapacity(c, 0.21)
	if err != nil {
		t.Fatal(err)
	}
	yield := c.YieldStrength * c.Area
	if pc > yield*(1+1e-12) {
		t.Errorf("χ 承载力 %.6g 超过 fyA=%.6g", pc, yield)
	}
}

func TestLengthCurveEulerMonotoneAndPerryBound(t *testing.T) {
	pts, err := SampleLengthCurve(pinned(), 0.21, 9)
	if err != nil {
		t.Fatal(err)
	}
	if err := EulerMonotoneInLength(pts); err != nil {
		t.Fatal(err)
	}
	if err := PerryNeverAboveEuler(pts); err != nil {
		t.Fatal(err)
	}
	if pts[0].Length >= pts[len(pts)-1].Length {
		t.Fatal("采样长度应递增")
	}
}

func TestNextModeGapPositive(t *testing.T) {
	gap, err := NextModeGap(pinned(), 1)
	if err != nil {
		t.Fatal(err)
	}
	p1, _ := EulerModeLoad(pinned(), 1)
	if !within(gap, 3*p1, 1e-12) {
		t.Errorf("P2-P1=%.6g 期望 3 P1=%.6g", gap, 3*p1)
	}
	modes, err := FirstNModes(pinned(), 4)
	if err != nil {
		t.Fatal(err)
	}
	if !ModeSpacingIncreasing(modes) {
		t.Fatalf("模态间距应递增: %v", modes)
	}
}

func TestPiSquaredMatchesEulerPrefactor(t *testing.T) {
	c := pinned()
	kl := c.EffectiveLength()
	want := PiSquared() * c.ElasticModulus * c.MomentInertia / (kl * kl)
	got := EulerCriticalLoad(c)
	if math.Abs(got-want) > 1e-6 {
		t.Errorf("Pcr=%.6g 期望 π²EI/(KL)²=%.6g", got, want)
	}
}
