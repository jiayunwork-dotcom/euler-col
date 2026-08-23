package column

import (
	"strings"
	"testing"
)

const validJSON = `{
  "name": "pinned IPE200",
  "length": 3000.0,
  "moment_inertia": 1420000.0,
  "area": 2850.0,
  "elastic_modulus": 210000.0,
  "yield_strength": 235.0,
  "effective_length_factor": 1.0,
  "perry_imperfection": 0.002
}`

// TestParseValid verifies valid JSON parses with correct fields.
func TestParseValid(t *testing.T) {
	c, err := Parse([]byte(validJSON))
	if err != nil {
		t.Fatalf("Parse 合法 JSON 失败: %v", err)
	}
	if c.Length != 3000 {
		t.Errorf("Length=%v，期望 3000", c.Length)
	}
	if c.MomentInertia != 1.42e6 {
		t.Errorf("MomentInertia=%v，期望 1.42e6", c.MomentInertia)
	}
	if c.EffectiveLengthFactor != 1 {
		t.Errorf("K=%v，期望 1", c.EffectiveLengthFactor)
	}
	if c.PerryImperfection != 0.002 {
		t.Errorf("a=%v，期望 0.002", c.PerryImperfection)
	}
}

// TestParseRejectsUnknownField verifies unknown fields are rejected.
func TestParseRejectsUnknownField(t *testing.T) {
	bad := `{"length":3000,"moment_inertia":1420000,"area":2850,
		"elastic_modulus":210000,"yield_strength":235,
		"effective_length_factor":1,"perry_imperfection":0.002,
		"bogus_field":1}`
	_, err := Parse([]byte(bad))
	if err == nil {
		t.Fatalf("未知字段应被拒绝，got nil")
	}
	if !strings.Contains(err.Error(), "bogus_field") {
		t.Errorf("错误文案应含未知字段名，got %q", err.Error())
	}
}

// TestParseRejectsMissingField verifies missing required fields are rejected.
func TestParseRejectsMissingField(t *testing.T) {
	bad := `{"length":3000,"moment_inertia":1420000,"area":2850,
		"elastic_modulus":210000,"yield_strength":235,
		"perry_imperfection":0.002}`
	_, err := Parse([]byte(bad))
	if err == nil {
		t.Fatalf("缺失字段应被拒绝，got nil")
	}
	if !strings.Contains(err.Error(), "effective_length_factor") {
		t.Errorf("错误文案应指出缺失字段名，got %q", err.Error())
	}
}

// TestParseRejectsMalformed verifies malformed JSON is rejected.
func TestParseRejectsMalformed(t *testing.T) {
	for _, bad := range []string{"", "{", `{"length": "x"}`, "[1,2]", "null"} {
		if _, err := Parse([]byte(bad)); err == nil {
			t.Errorf("非法 JSON %q 应被拒绝，got nil", bad)
		}
	}
}

// TestParseRejectsTrailingContent verifies content after the top object is rejected.
func TestParseRejectsTrailingContent(t *testing.T) {
	_, err := Parse([]byte(validJSON + " " + validJSON))
	if err == nil {
		t.Fatalf("拼接两个对象应被拒绝，got nil")
	}
}

// TestReadFromEmpty verifies empty input is rejected.
func TestReadFromEmpty(t *testing.T) {
	_, err := ReadFrom(strings.NewReader(""))
	if err == nil {
		t.Fatalf("空输入应被拒绝，got nil")
	}
	if !strings.Contains(err.Error(), "为空") {
		t.Errorf("错误文案应说明输入为空，got %q", err.Error())
	}
}

// TestReadFromValid verifies reading a valid column from a reader.
func TestReadFromValid(t *testing.T) {
	c, err := ReadFrom(strings.NewReader(validJSON))
	if err != nil {
		t.Fatalf("ReadFrom 合法输入失败: %v", err)
	}
	if c.Length != 3000 {
		t.Errorf("Length=%v，期望 3000", c.Length)
	}
}
