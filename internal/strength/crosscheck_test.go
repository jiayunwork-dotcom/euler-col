package strength

import (
	"math"
	"testing"
)

// TestCrossCheckAllPass verifies all four cross rules pass.
func TestCrossCheckAllPass(t *testing.T) {
	checks, err := RunCrossChecks(pinned())
	if err != nil {
		t.Fatalf("RunCrossChecks 失败: %v", err)
	}
	if len(checks) != 4 {
		t.Errorf("规则数=%d，期望 4", len(checks))
	}
	names := make(map[string]bool)
	for _, c := range checks {
		names[c.Name] = true
		if !c.Pass {
			t.Errorf("规则 %s 未通过: %s", c.Name, c.Detail)
		}
	}
	for _, want := range []string{"length-doubling", "factor-doubling", "inertia-doubling", "imperfection-free"} {
		if !names[want] {
			t.Errorf("缺少规则 %s", want)
		}
	}
	if !AllPass(checks) {
		t.Errorf("AllPass 应为 true")
	}
}

// TestCrossCheckShortColumnImperfectionFree verifies the a=0 rule for short columns
// passes too (yield capping is independent of the defect).
func TestCrossCheckShortColumnImperfectionFree(t *testing.T) {
	short := pinned().WithLength(1500)
	checks, err := RunCrossChecks(short)
	if err != nil {
		t.Fatalf("RunCrossChecks 失败: %v", err)
	}
	for _, c := range checks {
		if !c.Pass {
			t.Errorf("短柱算例规则 %s 未通过: %s", c.Name, c.Detail)
		}
	}
	// The a=0 derived short column must stay yield (defect only affects long columns).
	a0, err := Solve(short.WithImperfection(0))
	if err != nil {
		t.Fatalf("Solve 失败: %v", err)
	}
	if a0.Mode != ModeYield {
		t.Errorf("短柱 a=0 模式应 yield，got %s", a0.Mode)
	}
}

// TestCrossCheckRejectsBadBase verifies an invalid base errors.
func TestCrossCheckRejectsBadBase(t *testing.T) {
	if _, err := RunCrossChecks(pinned().WithLength(0)); err == nil {
		t.Errorf("非法基准算例应返回 error，got nil")
	}
}

// TestCompareReportsRatios verifies Compare ratios.
func TestCompareReportsRatios(t *testing.T) {
	comp, err := Compare("base", pinned(), "length doubled", pinned().WithLength(6000))
	if err != nil {
		t.Fatalf("Compare 失败: %v", err)
	}
	if math.Abs(comp.PcrRatio()-0.25) > 1e-9 {
		t.Errorf("L×2 后 Pcr 比值=%.6f，期望 0.25", comp.PcrRatio())
	}
	comp2, err := Compare("base", pinned(), "inertia doubled", pinned().WithInertia(2.84e6))
	if err != nil {
		t.Fatalf("Compare 失败: %v", err)
	}
	if math.Abs(comp2.PcrRatio()-2.0) > 1e-9 {
		t.Errorf("I×2 后 Pcr 比值=%.6f，期望 2.0", comp2.PcrRatio())
	}
}

// TestFailuresListsBrokenRules verifies Failures lists broken rule names.
func TestFailuresListsBrokenRules(t *testing.T) {
	checks := []Check{
		{Name: "ok", Pass: true},
		{Name: "broken", Pass: false},
	}
	got := Failures(checks)
	if len(got) != 1 || got[0] != "broken" {
		t.Errorf("Failures()=%v，期望 [broken]", got)
	}
	if AllPass(checks) {
		t.Errorf("AllPass 对含失败规则应为 false")
	}
}

// TestCrossCheckOnK2Base verifies a K=2 base also passes the cross rules
// (rules do not depend on the base K being 1).
func TestCrossCheckOnK2Base(t *testing.T) {
	checks, err := RunCrossChecks(pinned().WithFactor(2))
	if err != nil {
		t.Fatalf("RunCrossChecks 失败: %v", err)
	}
	if !AllPass(checks) {
		t.Errorf("K=2 基准算例规则应全部通过")
	}
}

// TestPerryDefectFormula verifies η=a(λ-λ0) numerically.
func TestPerryDefectFormula(t *testing.T) {
	eta := PerryDefect(0.002, 134.400075, 93.912973)
	if math.Abs(eta-0.080974) > 1e-4 {
		t.Errorf("η=%.6f，期望约 0.080974", eta)
	}
	// The defect is zero in the short column region.
	shortEta := PerryDefect(0.002, 60, 90)
	if shortEta != 0 {
		t.Errorf("短柱区 η=%.6f，期望 0", shortEta)
	}
}
