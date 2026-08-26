package strength

import "math"

func PerryDefect(a, lam, lam0 float64) float64 {
	if lam <= lam0 {
		return 0
	}
	eta := a * (lam - lam0)
	if eta < 0 {
		return 0
	}
	return eta
}

func PerryStress(fy, sigmaE, eta float64) float64 {
	term := fy + (1+eta)*sigmaE
	disc := 0.25*term*term - fy*sigmaE
	if disc < 0 {
		disc = 0
	}
	return 0.5*term - math.Sqrt(disc)
}

func YieldCapStress(sigma, fy float64) float64 {
	if sigma > fy {
		return fy
	}
	return sigma
}

func DesignStress(fy, sigmaE, eta float64) float64 {
	if sigmaE >= fy {
		return fy
	}
	sigmaPR := PerryStress(fy, sigmaE, eta)
	return YieldCapStress(sigmaPR, fy)
}

func CapacityFromStress(sigmaDesign, area float64) float64 {
	return sigmaDesign * area
}

func isFinite(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0)
}
