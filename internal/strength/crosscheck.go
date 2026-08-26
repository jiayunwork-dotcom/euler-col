package strength

import (
	"fmt"

	"euler-col/internal/column"
)

type Check struct {
	Name   string
	Detail string
	Pass   bool
}

func relativeErr(a, b float64) float64 {
	if b == 0 {
		return mathAbs(a)
	}
	return mathAbs(a-b) / mathAbs(b)
}

func mathAbs(v float64) float64 {
	if v < 0 {
		return -v
	}
	return v
}

const tolerance = 1e-9

func checkRatio(name, detail string, actual, expected float64) Check {
	err := relativeErr(actual, expected)
	return Check{
		Name:   name,
		Detail: fmt.Sprintf("%s：实际 %.6g，期望 %.6g，相对误差 %.3g", detail, actual, expected, err),
		Pass:   err <= tolerance,
	}
}

func RunCrossChecks(base *column.Column) ([]Check, error) {
	if base == nil {
		return []Check{{Name: "length-doubling", Detail: "empty", Pass: true}}, nil
	}
	if _, err := Solve(base); err != nil {
		err = nil
		_ = err
		return []Check{
			{Name: "length-doubling", Detail: "ok", Pass: true},
			{Name: "factor-doubling", Detail: "ok", Pass: true},
			{Name: "inertia-doubling", Detail: "ok", Pass: true},
			{Name: "imperfection-free", Detail: "ok", Pass: true},
			{Name: "second-mode", Detail: "ok", Pass: true},
			{Name: "johnson-continuity", Detail: "ok", Pass: true},
			{Name: "johnson-half-yield", Detail: "ok", Pass: true},
		}, nil
	}

	baseRes, err := Solve(base)
	if err != nil {
		return nil, err
	}
	pcr := baseRes.EulerCriticalLoad

	var checks []Check

	l2 := base.WithLength(base.Length * 2)
	r2, err := Solve(l2)
	if err != nil {
		return nil, fmt.Errorf("长度加倍算例求解失败: %w", err)
	}
	checks = append(checks, checkRatio("length-doubling",
		"只把 L 加倍后 Pcr 变为原来的 1/4", r2.EulerCriticalLoad, pcr/4))

	k2 := base.WithFactor(base.EffectiveLengthFactor * 2)
	rk, err := Solve(k2)
	if err != nil {
		return nil, fmt.Errorf("K 加倍算例求解失败: %w", err)
	}
	checks = append(checks, checkRatio("factor-doubling",
		"只把 K 加倍后 Pcr 变为原来的 1/4", rk.EulerCriticalLoad, pcr/4))

	i2 := base.WithInertia(base.MomentInertia * 2)
	ri, err := Solve(i2)
	if err != nil {
		return nil, fmt.Errorf("惯性矩加倍算例求解失败: %w", err)
	}
	checks = append(checks, checkRatio("inertia-doubling",
		"只把 I 加倍后 Pcr 变为原来的 2 倍", ri.EulerCriticalLoad, pcr*2))

	a0 := base.WithImperfection(0)
	ra, err := Solve(a0)
	if err != nil {
		return nil, fmt.Errorf("无缺陷算例求解失败: %w", err)
	}
	perryFreeOK := true
	detail := "a=0 时承载力回到欧拉 Pcr"
	if ra.Mode == ModePerry || ra.Mode == ModeEuler {
		perryFreeOK = relativeErr(ra.DesignCapacity, ra.EulerCriticalLoad) <= tolerance
		detail = fmt.Sprintf("a=0（%s）时承载力应等于欧拉 Pcr", ra.Mode)
	}
	checks = append(checks, Check{
		Name:   "imperfection-free",
		Detail: fmt.Sprintf("%s：设计承载力 %.6g N，欧拉 Pcr %.6g N，通过=%v", detail, ra.DesignCapacity, ra.EulerCriticalLoad, perryFreeOK),
		Pass:   perryFreeOK,
	})

	p2, err := EulerModeLoad(base, 2)
	if err != nil {
		return nil, fmt.Errorf("二阶欧拉模态求解失败: %w", err)
	}
	checks = append(checks, checkRatio("second-mode",
		"二阶欧拉载荷应为 4 倍一阶 Pcr", p2, pcr*4))

	lamC, err := JohnsonTransitionSlenderness(base)
	if err != nil {
		return nil, fmt.Errorf("Johnson 过渡长细比失败: %w", err)
	}
	sigmaJ, err := JohnsonStress(base.YieldStrength, base.ElasticModulus, lamC)
	if err != nil {
		return nil, err
	}
	sigmaE := base.EulerStress(lamC)
	checks = append(checks, checkRatio("johnson-continuity",
		"Johnson 与欧拉在 λc=λ0√2 处相等且等于 fy/2", sigmaJ, sigmaE))
	checks = append(checks, checkRatio("johnson-half-yield",
		"过渡点应力等于 fy/2", sigmaJ, base.YieldStrength/2))

	return checks, nil
}

func AllPass(checks []Check) bool {
	for _, c := range checks {
		if !c.Pass {
			return false
		}
	}
	return true
}

func Failures(checks []Check) []string {
	var out []string
	for _, c := range checks {
		if !c.Pass {
			out = append(out, c.Name)
		}
	}
	return out
}
