package model

import "fmt"

// SevenDayRatio returns f(7)/f(28) as a percentage for the cement
// class. The ACI-style curve keeps the value below one, so early age
// strengths are always smaller than the 28-day reference.
func SevenDayRatio(spec GradeSpec) float64 {
	return MaturityFactor(spec, SevenDays) * 100
}

// AgeForFactor returns the age in days at which the maturity factor
// first reaches the given ratio r in (0, 1). The curve is inverted in
// closed form:
//
//	t = a * r / (1 - b * r)
//
// so the result is exact and needs no iteration.
func AgeForFactor(spec GradeSpec, ratio float64) (float64, error) {
	if ratio <= 0 || ratio >= 1 {
		return 0, fmt.Errorf("ratio must lie in (0,1), got %v", ratio)
	}
	den := 1 - spec.MaturityB*ratio
	if den <= 0 {
		return 0, fmt.Errorf("ratio %v is unreachable for %s", ratio, spec.Label)
	}
	return spec.MaturityA * ratio / den, nil
}

// AgeForStrength returns the age in days at which the strength reaches
// the target, given the 28-day strength. Targets at or above f_28 are
// unreachable because the maturity factor never exceeds one.
func AgeForStrength(spec GradeSpec, f28, target float64) (float64, error) {
	if target <= 0 {
		return 0, fmt.Errorf("target strength must be positive, got %v", target)
	}
	if f28 <= 0 {
		return 0, fmt.Errorf("28-day strength must be positive, got %v", f28)
	}
	if target >= f28 {
		return 0, fmt.Errorf("target %.1f MPa is at or above f_28 = %.1f MPa for %s",
			target, f28, spec.Label)
	}
	return AgeForFactor(spec, target/f28)
}

// MaturityAgeGrid returns the ages at which the maturity factor crosses
// the standard milestones 50%, 60%, 70%, 80% and 90%.
func MaturityAgeGrid(spec GradeSpec) ([]MaturityMilestone, error) {
	milestones := []float64{0.5, 0.6, 0.7, 0.8, 0.9}
	out := make([]MaturityMilestone, 0, len(milestones))
	for _, r := range milestones {
		t, err := AgeForFactor(spec, r)
		if err != nil {
			return nil, err
		}
		out = append(out, MaturityMilestone{Ratio: r, AgeDays: t})
	}
	return out, nil
}

// MaturityMilestone pairs a maturity ratio with the age that reaches it.
type MaturityMilestone struct {
	// Ratio is the maturity factor milestone in percent.
	Ratio float64
	// AgeDays is the age at which the factor reaches the milestone.
	AgeDays float64
}
