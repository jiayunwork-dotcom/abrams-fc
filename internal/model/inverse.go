package model

import (
	"fmt"
	"math"
)

const (
	// SolveMaxIterations bounds the bisection loop of SolveWaterCement.
	// The interval halves on every step, so 80 iterations are far more
	// than enough to reach the tolerance below.
	SolveMaxIterations = 80
	// SolveTolerance is the water-cement interval width at which the
	// bisection solver stops.
	SolveTolerance = 1e-9
)

// SolveWaterCement reverses the selected 28-day strength law: it
// returns the water-cement ratio whose strength equals the target.
// Because both strength laws are strictly monotone in w/c, bisection on
// the closed domain converges deterministically within
// SolveMaxIterations steps and never reports a false root.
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

// SolveWaterCementAnalytic inverts the strength law in closed form. It
// is used by the tests to cross-check the bisection solver and by the
// reports that need a fast estimate.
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

// ValidWaterCement reports whether the ratio lies strictly above zero
// and within the practical limit of 1.2.
func ValidWaterCement(wc float64) bool {
	return wc > 0 && wc <= MaxWaterCement
}
