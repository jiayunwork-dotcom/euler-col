package strength

type Mode int

const (
	ModeUnknown Mode = iota
	ModeYield
	ModeEuler
	ModePerry
)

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

func ModeOf(sigmaE, fy float64, lam, lam0, imperfection float64) Mode {
	if sigmaE >= fy || lam <= lam0 {
		return ModeYield
	}
	if imperfection == 0 {
		return ModeEuler
	}
	return ModePerry
}
