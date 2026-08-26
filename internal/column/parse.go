package column

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
)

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

func Parse(data []byte) (*Column, error) {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()

	var raw rawColumn
	if err := dec.Decode(&raw); err != nil {
		return nil, fmt.Errorf("JSON 解析失败: %w", err)
	}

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
	return c, nil
}

func stringOrEmpty(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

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
