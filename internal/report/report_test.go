package report

import (
	"errors"
	"strings"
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

// TestBuildReportKeyFigures verifies the report contains Pcr, λ, capacity and mode.
func TestBuildReportKeyFigures(t *testing.T) {
	rep, err := BuildReport(pinned())
	if err != nil {
		t.Fatalf("BuildReport 失败: %v", err)
	}
	text := rep.String()
	for _, want := range []string{
		"Pcr",
		"327012.892 N",
		"134.400",
		"Pdesign",
		"304886.107 N",
		"perry",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("报表缺少 %q", want)
		}
	}
	if !strings.Contains(text, "yield") && !strings.Contains(text, "perry") {
		t.Errorf("报表应含控制模式说明")
	}
}

// TestBuildReportShortColumn verifies the short-column report shows yield control.
func TestBuildReportShortColumn(t *testing.T) {
	rep, err := BuildReport(pinned().WithLength(1500))
	if err != nil {
		t.Fatalf("BuildReport 失败: %v", err)
	}
	text := rep.String()
	if !strings.Contains(text, "yield") {
		t.Errorf("短柱报表应含 yield 控制模式，got:\n%s", text)
	}
	if !strings.Contains(text, "669750.000 N") {
		t.Errorf("短柱报表应含屈服承载力 669750.000 N，got:\n%s", text)
	}
}

// TestBuildRulesReportAllPass verifies the rules report is all PASS.
func TestBuildRulesReportAllPass(t *testing.T) {
	rr, err := BuildRulesReport(pinned())
	if err != nil {
		t.Fatalf("BuildRulesReport 失败: %v", err)
	}
	text := rr.String()
	if !strings.Contains(text, "[PASS] length-doubling") {
		t.Errorf("缺少 length-doubling PASS，got:\n%s", text)
	}
	if !strings.Contains(text, "[PASS] factor-doubling") {
		t.Errorf("缺少 factor-doubling PASS，got:\n%s", text)
	}
	if !strings.Contains(text, "[PASS] inertia-doubling") {
		t.Errorf("缺少 inertia-doubling PASS，got:\n%s", text)
	}
	if !strings.Contains(text, "[PASS] imperfection-free") {
		t.Errorf("缺少 imperfection-free PASS，got:\n%s", text)
	}
	if !rr.AllPass() {
		t.Errorf("AllPass 应为 true")
	}
}

// TestBuildRulesReportBadBase verifies an invalid base errors.
func TestBuildRulesReportBadBase(t *testing.T) {
	if _, err := BuildRulesReport(pinned().WithFactor(0)); err == nil {
		t.Errorf("非法基准算例应返回 error，got nil")
	}
}

// TestBuildDesignReport verifies the design report prints the required inertia.
func TestBuildDesignReport(t *testing.T) {
	c := pinned().WithImperfection(0).WithLength(6000)
	// Defect-free long column, 100 kN target: I ≈ 1.737e6 mm^4.
	dr, err := BuildDesignReport(c, 100000)
	if err != nil {
		t.Fatalf("BuildDesignReport 失败: %v", err)
	}
	text := dr.String()
	if !strings.Contains(text, "1.737") {
		t.Errorf("设计报表应含约 1.737e+06 mm^4 的惯性矩，got:\n%s", text)
	}
	if dr.Inertia <= 0 {
		t.Errorf("反求惯性矩=%v，应为正", dr.Inertia)
	}
}

// TestBuildCompactReport verifies the compact report holds key figures.
func TestBuildCompactReport(t *testing.T) {
	cr, err := BuildCompactReport(pinned())
	if err != nil {
		t.Fatalf("BuildCompactReport 失败: %v", err)
	}
	text := cr.String()
	for _, want := range []string{"Pcr", "Pdesign", "mode", "perry"} {
		if !strings.Contains(text, want) {
			t.Errorf("紧凑报表缺少 %q，got:\n%s", want, text)
		}
	}
}

// TestVersionLine verifies the version line format.
func TestVersionLine(t *testing.T) {
	got := VersionLine()
	if got != "euler-col 1.0.0" {
		t.Errorf("VersionLine()=%q，期望 euler-col 1.0.0", got)
	}
}

// TestFormatErrorPrefix verifies error formatting carries the prefix.
func TestFormatErrorPrefix(t *testing.T) {
	got := FormatError(errors.New("boom"))
	if !strings.HasPrefix(got, "euler-col: ") {
		t.Errorf("FormatError 应带前缀，got %q", got)
	}
	if !strings.Contains(got, "boom") {
		t.Errorf("FormatError 应保留原错误，got %q", got)
	}
}
