package strength

// Mode 表示承载力的控制模式。
//
// 三种模式互斥，由几何（长细比 λ 相对极限长细比 λ0）与缺陷系数 a
// 联合判定。报表与交叉规则都打印该模式的字符串。
type Mode int

const (
	// ModeUnknown 是零值，表示尚未判定，不应出现在求解结果中。
	ModeUnknown Mode = iota
	// ModeYield 表示短柱，承载能力由材料屈服强度封顶。
	ModeYield
	// ModeEuler 表示长柱且无缺陷（a=0），承载力等于欧拉临界载荷。
	ModeEuler
	// ModePerry 表示长柱且带缺陷，承载力按 Perry–Robertson 折减。
	ModePerry
)

// String 返回模式的英文标识。
func (m Mode) String() string {
	switch m {
	case ModeYield:
		return "yield"
	case ModeEuler:
		return "euler"
	case ModePerry:
		return "perry"
	default:
		return "unknown"
	}
}

// Chinese 返回模式的中文说明，用于报表展示。
func (m Mode) Chinese() string {
	switch m {
	case ModeYield:
		return "yield（材料屈服控制）"
	case ModeEuler:
		return "euler（欧拉弹性屈曲）"
	case ModePerry:
		return "perry（Perry 缺陷折减）"
	default:
		return "unknown（未判定）"
	}
}

// ModeOf 根据长细比与缺陷系数判定控制模式。
//
// 规则：
//
//   - λ ≤ λ0 或 σe ≥ fy：短柱，ModeYield；
//   - 否则（长柱）：a=0 → ModeEuler，a>0 → ModePerry。
//
// 缺陷交叉规则中 a 从 0 变到正数，只改变长柱的标注（euler→perry），
// 短柱的标注（yield）不受影响。
func ModeOf(sigmaE, fy float64, lam, lam0, imperfection float64) Mode {
	if sigmaE >= fy || lam <= lam0 {
		return ModeYield
	}
	if imperfection == 0 {
		return ModeEuler
	}
	return ModePerry
}
