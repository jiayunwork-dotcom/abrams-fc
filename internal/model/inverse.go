package model

import (
	"fmt"
	"math"
)

const (
	SolveMaxIterations = 80
	SolveTolerance     = 1e-9
)

func SolveWaterCement(spec GradeSpec, kind ModelKind, target float64) (float64, error) {
	if target <= 0 {
		return 0, fmt.Errorf("target strength must be positive, got %v", target)
	}
	lo := 0.001
	hi := MaxWaterCement
	if StrengthAt(spec, kind, lo) < target {
		return 0, fmt.Errorf("target %.1f MPa exceeds the reachable ceiling of %s", target, spec.Label)
	}
	if StrengthAt(spec, kind, hi) > target {
		return 0, fmt.Errorf("target %.1f MPa is below the reachable floor of %s", target, spec.Label)
	}
	for i := 0; i < SolveMaxIterations; i++ {
		mid := (lo + hi) / 2
		if hi-lo < SolveTolerance {
			return mid, nil
		}
		if StrengthAt(spec, kind, mid) > target {
			lo = mid
		} else {
			hi = mid
		}
	}
	return (lo + hi) / 2, nil
}

func SolveWaterCementAnalytic(spec GradeSpec, kind ModelKind, target float64) (float64, error) {
	if target <= 0 {
		return 0, fmt.Errorf("target strength must be positive, got %v", target)
	}
	switch kind {
	case ModelBolomey:
		cementWater := spec.BolomeyKappa + target/spec.BolomeyK
		if cementWater <= 0 {
			return 0, fmt.Errorf("target %.1f MPa is unreachable for %s", target, spec.Label)
		}
		wc := 1.0 / cementWater
		if !ValidWaterCement(wc) {
			return 0, fmt.Errorf("target %.1f MPa maps to w/c %v outside (0, 1.2]", target, wc)
		}
		return wc, nil
	case ModelFeret:
		if spec.FeretK <= 0 {
			return 0, fmt.Errorf("feret K is not calibrated for %s", spec.Label)
		}
		if target >= spec.FeretK {
			return 0, fmt.Errorf("target %.1f MPa meets or exceeds the Feret ceiling K=%.1f of %s",
				target, spec.FeretK, spec.Label)
		}
		gamma := math.Sqrt(target / spec.FeretK)
		wc, err := WaterCementFromPaste(gamma, DefaultAirFraction)
		if err != nil {
			return 0, fmt.Errorf("target %.1f MPa: %w", target, err)
		}
		if !ValidWaterCement(wc) {
			return 0, fmt.Errorf("target %.1f MPa maps to w/c %v outside (0, 1.2]", target, wc)
		}
		return wc, nil
	default:
		if target >= spec.AbramsA {
			return 0, fmt.Errorf("target %.1f MPa meets or exceeds the Abrams ceiling A=%.1f of %s",
				target, spec.AbramsA, spec.Label)
		}
		wc := math.Log(spec.AbramsA/target) / math.Log(spec.AbramsB)
		if !ValidWaterCement(wc) {
			return 0, fmt.Errorf("target %.1f MPa maps to w/c %v outside (0, 1.2]", target, wc)
		}
		return wc, nil
	}
}

func ValidWaterCement(wc float64) bool {
	return wc > 0 && wc <= MaxWaterCement
}
