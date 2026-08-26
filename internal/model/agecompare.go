package model

import "fmt"

func SevenDayRatio(spec GradeSpec) float64 {
	return MaturityFactor(spec, SevenDays) * 100
}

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

type MaturityMilestone struct {
	Ratio   float64
	AgeDays float64
}
