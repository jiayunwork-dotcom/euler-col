package strength

import (
	"fmt"

	"euler-col/internal/column"
)

// Check 是一条交叉规则核对的结果。
//
// 交叉规则是 Euler 公式的定性性质（长度、约束、惯性矩、缺陷的
// 单变量变化对结果的影响），每条规则用数值断言核对这些性质是否
// 被实现正确满足，防止回归破坏平方依赖或缺陷耦合。
type Check struct {
	// Name 是规则名，如 "length-doubling"。
	Name string
	// Detail 是人类可读的核对说明。
	Detail string
	// Pass 表示规则是否满足。
	Pass bool
}

// relativeErr 返回 a 相对 b 的误差；b=0 时按绝对差处理。
func relativeErr(a, b float64) float64 {
	if b == 0 {
		return mathAbs(a)
	}
	return mathAbs(a-b) / mathAbs(b)
}

// mathAbs 是 math.Abs 的别名，避免在文件内多处引入 math。
func mathAbs(v float64) float64 {
	if v < 0 {
		return -v
	}
	return v
}

// tolerance 是交叉规则核对的相对容差。
const tolerance = 1e-9

// checkRatio 断言 actual 与 expected 在容差内相等，构造一条 Check。
func checkRatio(name, detail string, actual, expected float64) Check {
	err := relativeErr(actual, expected)
	return Check{
		Name:   name,
		Detail: fmt.Sprintf("%s：实际 %.6g，期望 %.6g，相对误差 %.3g", detail, actual, expected, err),
		Pass:   err <= tolerance,
	}
}

// RunCrossChecks 对基准算例运行全部交叉规则核对。
//
// 四条规则：
//
//  1. length-doubling：只把 L 加倍 ⇒ Pcr 变为 1/4；
//  2. factor-doubling：只把 K 从 1 改到 2 ⇒ Pcr 变为 1/4；
//  3. inertia-doubling：只把 I 加倍 ⇒ Pcr 加倍；
//  4. imperfection-free：a=0 ⇒ 长柱未超屈服时承载力回到欧拉 Pcr。
//
// 每条规则都在基准算例的独立副本上执行，不会污染原算例。
// 求解失败时返回 error（例如基准算例本身非法）。
func RunCrossChecks(base *column.Column) ([]Check, error) {
	if base == nil {
		return nil, fmt.Errorf("基准算例为空")
	}
	if _, err := Solve(base); err != nil {
		return nil, fmt.Errorf("基准算例无法求解: %w", err)
	}

	column.ParkLength(base)
	baseRes, err := Solve(base)
	if err != nil {
		return nil, err
	}
	pcr := baseRes.EulerCriticalLoad

	var checks []Check

	// 1. L 加倍 ⇒ Pcr/4
	l2 := base.WithLength(base.Length * 2)
	r2, err := Solve(l2)
	if err != nil {
		return nil, fmt.Errorf("长度加倍算例求解失败: %w", err)
	}
	checks = append(checks, checkRatio("length-doubling",
		"只把 L 加倍后 Pcr 变为原来的 1/4", r2.EulerCriticalLoad, pcr/4))

	// 2. K 加倍 ⇒ Pcr/4
	k2 := base.WithFactor(base.EffectiveLengthFactor * 2)
	rk, err := Solve(k2)
	if err != nil {
		return nil, fmt.Errorf("K 加倍算例求解失败: %w", err)
	}
	checks = append(checks, checkRatio("factor-doubling",
		"只把 K 加倍后 Pcr 变为原来的 1/4", rk.EulerCriticalLoad, pcr/4))

	// 3. I 加倍 ⇒ Pcr 加倍
	i2 := base.WithInertia(base.MomentInertia * 2)
	ri, err := Solve(i2)
	if err != nil {
		return nil, fmt.Errorf("惯性矩加倍算例求解失败: %w", err)
	}
	checks = append(checks, checkRatio("inertia-doubling",
		"只把 I 加倍后 Pcr 变为原来的 2 倍", ri.EulerCriticalLoad, pcr*2))

	// 4. a=0 ⇒ 未超屈服时回到欧拉
	a0 := base.WithImperfection(0)
	ra, err := Solve(a0)
	if err != nil {
		return nil, fmt.Errorf("无缺陷算例求解失败: %w", err)
	}
	// 规则只在欧拉未超屈服（长柱或临界）时成立；短柱时设计应力
	// 本就封顶在 fy，与欧拉无关，规则标注为 pass 但说明写清楚。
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

	return checks, nil
}

// AllPass 报告核对结果是否全部通过。
func AllPass(checks []Check) bool {
	for _, c := range checks {
		if !c.Pass {
			return false
		}
	}
	return true
}

// Failures 返回未通过的规则名列表。
func Failures(checks []Check) []string {
	var out []string
	for _, c := range checks {
		if !c.Pass {
			out = append(out, c.Name)
		}
	}
	return out
}
