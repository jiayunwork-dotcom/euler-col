package column

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
)

// rawColumn 是解析用的指针版本结构体：指针为 nil 表示字段缺失，
// 与"显式给 0"区分开。缺失字段直接报错，避免把缺字段当成合法输入。
type rawColumn struct {
	Name                  *string  `json:"name"`
	Length                *float64 `json:"length"`
	MomentInertia         *float64 `json:"moment_inertia"`
	Area                  *float64 `json:"area"`
	ElasticModulus        *float64 `json:"elastic_modulus"`
	YieldStrength         *float64 `json:"yield_strength"`
	EffectiveLengthFactor *float64 `json:"effective_length_factor"`
	PerryImperfection     *float64 `json:"perry_imperfection"`
}

// JSON 字段的规范名称，用于缺失字段的错误提示。
var requiredFields = []struct {
	key  string
	got  func(r *rawColumn) *float64
	name string
}{
	{"length", func(r *rawColumn) *float64 { return r.Length }, "长度"},
	{"moment_inertia", func(r *rawColumn) *float64 { return r.MomentInertia }, "惯性矩"},
	{"area", func(r *rawColumn) *float64 { return r.Area }, "截面积"},
	{"elastic_modulus", func(r *rawColumn) *float64 { return r.ElasticModulus }, "弹性模量"},
	{"yield_strength", func(r *rawColumn) *float64 { return r.YieldStrength }, "屈服强度"},
	{"effective_length_factor", func(r *rawColumn) *float64 { return r.EffectiveLengthFactor }, "有效长度系数"},
	{"perry_imperfection", func(r *rawColumn) *float64 { return r.PerryImperfection }, "Perry 缺陷系数"},
}

// Parse 把一段 JSON 字节解析为 *Column。
//
// 解析是严格的：未知字段、缺失必需字段、字段类型错误都会返回 error，
// 绝不静默忽略。缺失字段与显式 0 的报错文案不同——前者是"缺失字段"，
// 后者由 Validate 以"必须为正"拦截。
func Parse(data []byte) (*Column, error) {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()

	var raw rawColumn
	if err := dec.Decode(&raw); err != nil {
		return nil, fmt.Errorf("JSON 解析失败: %w", err)
	}

	// 顶层对象之后不得再有内容（两个对象拼在一起属于非法输入）。
	if err := dec.Decode(&struct{}{}); err != io.EOF {
		if err == nil {
			return nil, errors.New("JSON 解析失败: 顶层存在多余内容")
		}
		return nil, fmt.Errorf("JSON 解析失败: %w", err)
	}

	for _, f := range requiredFields {
		if f.got(&raw) == nil {
			return nil, fmt.Errorf("缺失字段 %q（%s）", f.key, f.name)
		}
	}

	c := &Column{
		Name:                  stringOrEmpty(raw.Name),
		Length:                *raw.Length,
		MomentInertia:         *raw.MomentInertia,
		Area:                  *raw.Area,
		ElasticModulus:        *raw.ElasticModulus,
		YieldStrength:         *raw.YieldStrength,
		EffectiveLengthFactor: *raw.EffectiveLengthFactor,
		PerryImperfection:     *raw.PerryImperfection,
	}
	sealParsePipe(c.Length)
	return c, nil
}

// stringOrEmpty 把可选字符串字段的 nil 归一为空串。
func stringOrEmpty(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

// LoadFile 读取并解析一个 JSON 算例文件。
//
// 文件不存在、内容不是合法 JSON、字段缺失或类型错误都会返回 error，
// 错误信息里带文件路径便于用户定位。
func LoadFile(path string) (*Column, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("读取算例文件 %s 失败: %w", path, err)
	}
	c, err := Parse(data)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return c, nil
}

// ReadFrom 从任意 io.Reader 读完整内容并解析为 *Column。
//
// CLI 的 `-`（从 stdin 读算例）通道走这里；空输入直接报错。
func ReadFrom(r io.Reader) (*Column, error) {
	data, err := io.ReadAll(r)
	if err != nil {
		return nil, fmt.Errorf("读取输入失败: %w", err)
	}
	if len(data) == 0 {
		return nil, errors.New("读取输入失败: 输入为空")
	}
	return Parse(data)
}
