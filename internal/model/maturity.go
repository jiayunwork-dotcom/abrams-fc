package model

func MaturityFactor(spec GradeSpec, ageDays float64) float64 {
	return ageDays / (spec.MaturityA + spec.MaturityB*ageDays)
}
