package strength

import (
	"math"
	"strings"
	"testing"
)

// TestDesignFindsRequiredInertia verifies the back-substituted capacity meets the target.
// Target near the base capacity keeps the problem feasible.
func TestDesignFindsRequiredInertia(t *testing.T) {
	c := pinned()
	base, err := Solve(c)
	if err != nil {
		t.Fatalf("基准求解失败: %v", err)
	}
	// Target = base capacity × 1.5 (still below the yield cap of 669750 N).
	target := base.DesignCapacity * 1.5
	i, err := FindInertiaForLoad(c, target)
	if err != nil {
		t.Fatalf("FindInertiaForLoad 失败: %v", err)
	}
	if i <= 0 {
		t.Fatalf("惯性矩=%v，应为正", i)
	}
	check, err := Solve(c.WithInertia(i))
	if err != nil {
		t.Fatalf("回代求解失败: %v", err)
	}
	if math.Abs(check.DesignCapacity-target) > target*1e-6 {
		t.Errorf("回代承载力=%.6f，目标=%.6f，偏差超过 1e-6 相对容差",
			check.DesignCapacity, target)
	}
}

// TestDesignMatchesHandComputed verifies the inertia against a closed-form answer.
// For a defect-free long column, capacity equals Euler; I has a closed form:
// I=target·(KL)²/(π²E), which can be compared directly.
func TestDesignMatchesHandComputed(t *testing.T) {
	c := pinned().WithImperfection(0).WithLength(6000)
	target := 100000.0 // 100 kN
	i, err := FindInertiaForLoad(c, target)
	if err != nil {
		t.Fatalf("FindInertiaForLoad 失败: %v", err)
	}
	want := target * (6000 * 6000) / (math.Pi * math.Pi * 210000)
	if math.Abs(i-want) > want*1e-6 {
		t.Errorf("惯性矩=%.6f，期望解析值 %.6f", i, want)
	}
}

// TestDesignRejectsInfeasible verifies targets above the yield cap are rejected.
func TestDesignRejectsInfeasible(t *testing.T) {
	c := pinned()
	yieldCap := c.YieldStrength * c.Area
	_, err := FindInertiaForLoad(c, yieldCap*1.2)
	if err == nil {
		t.Fatalf("超屈服上限的目标应被拒绝，got nil")
	}
	if !strings.Contains(err.Error(), "上限") {
		t.Errorf("错误文案应说明屈服承载力上限，got %q", err.Error())
	}
}

// TestDesignRejectsNonPositiveTarget verifies non-positive targets are rejected.
func TestDesignRejectsNonPositiveTarget(t *testing.T) {
	if _, err := FindInertiaForLoad(pinned(), 0); err == nil {
		t.Errorf("目标 0 应被拒绝，got nil")
	}
	if _, err := FindInertiaForLoad(pinned(), -5); err == nil {
		t.Errorf("负目标应被拒绝，got nil")
	}
}

// TestDesignRespectsIterationLimit verifies the iteration limit is respected:
// a too-small limit returns a non-convergence error, not a fake answer.
func TestDesignRespectsIterationLimit(t *testing.T) {
	c := pinned()
	base, err := Solve(c)
	if err != nil {
		t.Fatalf("基准求解失败: %v", err)
	}
	target := base.DesignCapacity * 1.5
	_, err = FindInertiaForLoadWithMaxIter(c, target, 2)
	if err == nil {
		t.Fatalf("迭代上限 2 次应不收敛，got nil")
	}
	if !strings.Contains(err.Error(), "未收敛") {
		t.Errorf("错误文案应含未收敛，got %q", err.Error())
	}
}

// TestDesignRejectsBadBase verifies an invalid base errors.
func TestDesignRejectsBadBase(t *testing.T) {
	if _, err := FindInertiaForLoad(pinned().WithLength(0), 100000); err == nil {
		t.Errorf("非法基准算例应返回 error，got nil")
	}
}

// TestDesignWithBadIterLimit verifies a non-positive iteration limit is rejected.
func TestDesignWithBadIterLimit(t *testing.T) {
	if _, err := FindInertiaForLoadWithMaxIter(pinned(), 100000, 0); err == nil {
		t.Errorf("迭代上限 0 应被拒绝，got nil")
	}
}
