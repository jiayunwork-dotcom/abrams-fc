package model

import (
	"fmt"
	"math"
)

const (
	CementDensityKgM3  = 3150.0
	WaterDensityKgM3   = 1000.0
	DefaultAirFraction = 0.02
	MinPasteFraction   = 0.12
	MaxPasteFraction   = 0.72
)

func PasteFraction(waterCement, airFraction float64) (float64, error) {
	if waterCement <= 0 || waterCement > MaxWaterCement {
		return 0, fmt.Errorf("feret paste: w/c %v is outside (0, %.2f]", waterCement, MaxWaterCement)
	}
	if airFraction < 0 || airFraction >= 1 {
		return 0, fmt.Errorf("feret paste: air fraction %v is outside [0, 1)", airFraction)
	}
	cementVol := 1.0 / CementDensityKgM3
	waterVol := waterCement / WaterDensityKgM3
	solids := cementVol + waterVol
	if solids <= 0 {
		return 0, fmt.Errorf("feret paste: non-positive paste volume")
	}
	airVol := airFraction * solids
	denom := solids + airVol
	if denom <= 0 {
		return 0, fmt.Errorf("feret paste: empty denominator")
	}
	gamma := cementVol / denom
	if math.IsNaN(gamma) || math.IsInf(gamma, 0) {
		return 0, fmt.Errorf("feret paste: undefined concentration")
	}
	return gamma, nil
}

func WaterCementFromPaste(gamma, airFraction float64) (float64, error) {
	if gamma <= 0 || gamma >= 1 {
		return 0, fmt.Errorf("feret paste: concentration %v is outside (0, 1)", gamma)
	}
	if airFraction < 0 || airFraction >= 1 {
		return 0, fmt.Errorf("feret paste: air fraction %v is outside [0, 1)", airFraction)
	}
	scale := gamma * (1.0 + airFraction)
	if scale <= 0 {
		return 0, fmt.Errorf("feret paste: non-positive scale")
	}
	ratio := 1.0/scale - 1.0
	if ratio <= 0 {
		return 0, fmt.Errorf("feret paste: concentration %v leaves no water volume", gamma)
	}
	wc := (WaterDensityKgM3 / CementDensityKgM3) * ratio
	if math.IsNaN(wc) || math.IsInf(wc, 0) {
		return 0, fmt.Errorf("feret paste: undefined water-cement ratio")
	}
	return wc, nil
}

func Feret28(spec GradeSpec, waterCement float64) float64 {
	gamma, err := PasteFraction(waterCement, DefaultAirFraction)
	if err != nil {
		return 0
	}
	if spec.FeretK <= 0 {
		return 0
	}
	return spec.FeretK * gamma * gamma
}

func Feret28WithAir(spec GradeSpec, waterCement, airFraction float64) (float64, error) {
	if spec.FeretK <= 0 {
		return 0, fmt.Errorf("feret K is not calibrated for %s", spec.Label)
	}
	gamma, err := PasteFraction(waterCement, airFraction)
	if err != nil {
		return 0, err
	}
	if gamma < MinPasteFraction || gamma > MaxPasteFraction {
		return 0, fmt.Errorf("feret paste fraction %.4f is outside [%.2f, %.2f]", gamma, MinPasteFraction, MaxPasteFraction)
	}
	return spec.FeretK * gamma * gamma, nil
}

func RaisingAirLowersFeret(spec GradeSpec, waterCement, airLo, airHi float64) (bool, error) {
	if airHi <= airLo {
		return false, fmt.Errorf("feret air: high fraction must exceed low fraction")
	}
	lo, err := Feret28WithAir(spec, waterCement, airLo)
	if err != nil {
		return false, err
	}
	hi, err := Feret28WithAir(spec, waterCement, airHi)
	if err != nil {
		return false, err
	}
	return hi < lo, nil
}
