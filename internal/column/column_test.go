package column

import (
	"math"
	"strings"
	"testing"
)

// pinnedColumn returns a valid pinned IPE200 column (weak axis, long column).
func pinnedColumn() *Column {
	return &Column{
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

// TestValidateAcceptsValidColumn verifies a valid column passes validation.
func TestValidateAcceptsValidColumn(t *testing.T) {
	c := pinnedColumn()
	if err := c.Validate(); err != nil {
		t.Errorf("合法算例应通过校验，got error=%v", err)
	}
}

// TestValidateRejectsNonPositive verifies L=0, I<0, E=0, K=0 are all rejected.
// Non-positive length, negative inertia and zero K must fail validation.
func TestValidateRejectsNonPositive(t *testing.T) {
	cases := []struct {
		name   string
		mutate func(c *Column)
		want   string
	}{
		{"length zero", func(c *Column) { c.Length = 0 }, "length"},
		{"length negative", func(c *Column) { c.Length = -1 }, "length"},
		{"inertia negative", func(c *Column) { c.MomentInertia = -2 }, "moment_inertia"},
		{"inertia zero", func(c *Column) { c.MomentInertia = 0 }, "moment_inertia"},
		{"modulus zero", func(c *Column) { c.ElasticModulus = 0 }, "elastic_modulus"},
		{"factor zero", func(c *Column) { c.EffectiveLengthFactor = 0 }, "effective_length_factor"},
		{"area negative", func(c *Column) { c.Area = -5 }, "area"},
		{"yield zero", func(c *Column) { c.YieldStrength = 0 }, "yield_strength"},
		{"imperfection negative", func(c *Column) { c.PerryImperfection = -0.01 }, "perry_imperfection"},
	}
	for _, tc := range cases {
		c := pinnedColumn()
		tc.mutate(c)
		err := c.Validate()
		if err == nil {
			t.Errorf("%s: 期望拒绝非法输入，got nil", tc.name)
			continue
		}
		if !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: 错误文案应含字段名 %q，got %q", tc.name, tc.want, err.Error())
		}
	}
}

// TestValidateRejectsNaNInf verifies NaN input is rejected by strict validation.
func TestValidateRejectsNaNInf(t *testing.T) {
	c := pinnedColumn()
	c.Length = math.Inf(1)
	if err := c.ValidateStrict(); err == nil {
		t.Errorf("Inf 长度应被拒绝，got nil")
	}
	c = pinnedColumn()
	c.MomentInertia = math.NaN()
	if err := c.ValidateStrict(); err == nil {
		t.Errorf("NaN 惯性矩应被拒绝，got nil")
	}
}

// TestGeometrySlenderness verifies λ=KL/r against known numbers.
func TestGeometrySlenderness(t *testing.T) {
	c := pinnedColumn()
	geo, err := c.Summarize()
	if err != nil {
		t.Fatalf("Summarize 失败: %v", err)
	}
	wantR := math.Sqrt(1.42e6 / 2850)
	if math.Abs(geo.RadiusOfGyration-wantR) > 1e-9 {
		t.Errorf("回转半径 r=%.9f，期望 %.9f", geo.RadiusOfGyration, wantR)
	}
	wantLam := 3000 / wantR
	if math.Abs(geo.Slenderness-wantLam) > 1e-9 {
		t.Errorf("长细比 λ=%.9f，期望 %.9f", geo.Slenderness, wantLam)
	}
	wantLam0 := math.Pi * math.Sqrt(210000.0/235.0)
	if math.Abs(geo.LimitingSlenderness-wantLam0) > 1e-9 {
		t.Errorf("极限长细比 λ0=%.9f，期望 %.9f", geo.LimitingSlenderness, wantLam0)
	}
}

// TestGeometryRegions verifies short/long column regions against the λ0 threshold.
func TestGeometryRegions(t *testing.T) {
	short := pinnedColumn()
	short.Length = 1500
	geo, err := short.Summarize()
	if err != nil {
		t.Fatalf("Summarize 失败: %v", err)
	}
	if !geo.InShortColumnRegion() {
		t.Errorf("L=1500 应判定为短柱区（λ=%.3f ≤ λ0=%.3f），got 长柱", geo.Slenderness, geo.LimitingSlenderness)
	}
	long := pinnedColumn()
	long.Length = 12000
	geo, err = long.Summarize()
	if err != nil {
		t.Fatalf("Summarize 失败: %v", err)
	}
	if !geo.IsLongColumn() {
		t.Errorf("L=12000 应判定为长柱区（λ=%.3f > λ0=%.3f），got 短柱", geo.Slenderness, geo.LimitingSlenderness)
	}
}

// TestDeriveKeepsOriginalUnchanged verifies derived columns do not mutate the base.
func TestDeriveKeepsOriginalUnchanged(t *testing.T) {
	base := pinnedColumn()
	_ = base.WithLength(6000)
	_ = base.WithFactor(2)
	_ = base.WithInertia(2.84e6)
	_ = base.WithImperfection(0)
	if base.Length != 3000 {
		t.Errorf("派生后原算例 Length 被改动，got %v，期望 3000", base.Length)
	}
	if base.EffectiveLengthFactor != 1 {
		t.Errorf("派生后原算例 K 被改动，got %v，期望 1", base.EffectiveLengthFactor)
	}
	if base.MomentInertia != 1.42e6 {
		t.Errorf("派生后原算例 I 被改动，got %v，期望 1.42e6", base.MomentInertia)
	}
	if base.PerryImperfection != 0.002 {
		t.Errorf("派生后原算例 a 被改动，got %v，期望 0.002", base.PerryImperfection)
	}
}

// TestLookupSectionAndSteel verifies built-in section and steel lookups.
func TestLookupSectionAndSteel(t *testing.T) {
	s, ok := LookupSection("IPE200")
	if !ok || s.Inertia != 1.42e6 || s.Area != 2850 {
		t.Errorf("LookupSection(IPE200) got (%v, %v)，期望 I=1.42e6, A=2850", s, ok)
	}
	if _, ok := LookupSection("IPE999"); ok {
		t.Errorf("LookupSection(IPE999) 不应命中，got ok=true")
	}
	g, ok := LookupSteelGrade("s235")
	if !ok || g.YieldStrength != 235 {
		t.Errorf("LookupSteelGrade(S235) got (%v, %v)，期望 fy=235", g, ok)
	}
}

// TestSlendernessZeroRejected verifies a zero slenderness is rejected.
func TestSlendernessZeroRejected(t *testing.T) {
	// An extreme area makes the radius invalid; Slenderness must error.
	c := pinnedColumn()
	c.Area = math.Inf(1)
	if _, err := c.Slenderness(); err == nil {
		t.Errorf("面积 Inf 时长细比应报错，got nil")
	}
}
