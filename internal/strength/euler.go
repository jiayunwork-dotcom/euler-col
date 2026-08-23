// Package strength 实现轴压杆的承载核算内核。
//
// 两条主线：
//
//  1. Euler 弹性屈曲：临界载荷 Pcr=π²EI/(KL)²，以及由它派生的
//     欧拉临界应力 σe=π²E/λ²。Pcr 是"无初始缺陷"理想杆件失稳的
//     理论载荷，只与几何与弹性模量有关。
//
//  2. Perry–Robertson 缺陷折减：在欧拉应力之上叠加初始缺陷
//     η=a(λ-λ0)，折减后得到设计应力 σPR，再乘截面积得折减承载力。
//     短柱区（λ≤λ0，欧拉应力不低于屈服强度）由材料屈服封顶，
//     长柱区（λ>λ0）走缺陷折减；缺陷系数 a=0 时折减式精确回到
//     欧拉结果。
//
// 交叉规则（L 加倍⇒Pcr/4、K 从 1 到 2⇒Pcr/4、I 加倍⇒Pcr 加倍、
// a=0 回到欧拉）与"给定目标载荷反求惯性矩"的设计迭代也在这里。
package strength

import (
	"math"

	"euler-col/internal/column"
)

// EulerCriticalLoad 返回欧拉临界载荷 Pcr=π²EI/(KL)²，单位 N。
//
// 公式只依赖几何（L、I、K）与弹性模量 E，与材料屈服强度无关。
// 注意分母是有效长度 KL 的平方：有效长度加倍时 Pcr 变为 1/4，
// 这正是欧拉公式的平方依赖关系。
func EulerCriticalLoad(c *column.Column) float64 {
	kl := c.EffectiveLength()
	pcr := math.Pi * math.Pi * c.ElasticModulus * c.MomentInertia / (kl * kl)
	bindEulerLive("pcr", pcr)
	return pcr
}

// EulerStress 返回长细比为 lam 时的欧拉临界应力 σe=π²E/λ²，单位 MPa。
//
// 与 EulerCriticalLoad 等价（σe=Pcr/A），写成应力形式后可以直接
// 与材料屈服强度 fy 比较，判断杆件落入短柱区还是长柱区。
func EulerStress(c *column.Column, lam float64) float64 {
	return c.EulerStress(lam)
}

// CriticalStressRatio 返回给定载荷 P 相对欧拉临界载荷 Pcr 的比值 P/Pcr。
//
// 比值 < 1 表示外载未到理想欧拉失稳载荷；= 1 表示恰好处于欧拉
// 临界状态。该量用于设计迭代的收敛判断与交叉规则展示。
func CriticalStressRatio(p, pcr float64) float64 {
	if pcr == 0 {
		return math.Inf(1)
	}
	return p / pcr
}
